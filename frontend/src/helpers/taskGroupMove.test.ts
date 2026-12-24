import {describe, expect, it} from 'vitest'
import {normalizeBucket} from '@/client/queries/kanban'
import {
	bucketAcceptsTasks,
	findAfterTaskId,
	placeTaskGroup,
	settleTaskGroup,
} from './taskGroupMove'

function bucket(id: number, positions: Record<number, number>, rest: {count?: number, limit?: number} = {}) {
	const tasks = Object.entries(positions)
		.map(([taskId, position]) => ({
			id: Number(taskId),
			bucket_id: id,
			position,
		}))
		.sort((a, b) => a.position - b.position)
	return normalizeBucket({
		id,
		tasks,
		count: tasks.length,
		...rest,
	})
}

const layout = (buckets: ReturnType<typeof placeTaskGroup>) =>
	Object.fromEntries(buckets.map(({id, tasks}) => [id, tasks.map(task => task.id)]))
const counts = (buckets: ReturnType<typeof placeTaskGroup>) => buckets.map(({count}) => count)

describe('bucketAcceptsTasks', () => {
	it('counts every card that is not in the bucket yet', () => {
		const target = bucket(1, {11: 100, 12: 250}, {limit: 4})
		expect(bucketAcceptsTasks(target, [21, 22])).toBe(true)
		expect(bucketAcceptsTasks(target, [21, 22, 23])).toBe(false)
		expect(bucketAcceptsTasks(target, [11, 21, 22])).toBe(true)
	})

	it('counts cards of the bucket that are not loaded', () => {
		expect(bucketAcceptsTasks(bucket(1, {11: 100}, {count: 30, limit: 31}), [21, 22])).toBe(false)
	})

	it('lets a full bucket reorder its own cards but take none from other buckets', () => {
		const full = bucket(1, {11: 100, 12: 250}, {limit: 2})
		expect(bucketAcceptsTasks(full, [11, 12])).toBe(true)
		expect(bucketAcceptsTasks(full, [11, 21])).toBe(false)
	})

	it('accepts any number of cards without a limit', () => {
		expect(bucketAcceptsTasks(bucket(1, {11: 100}), [21, 22, 23])).toBe(true)
	})
})

describe('findAfterTaskId', () => {
	const {tasks} = bucket(1, {11: 100, 12: 250, 13: 300, 14: 700})

	it('skips selected cards above the drop point', () => {
		expect(findAfterTaskId(tasks, 14, [12, 13, 14])).toBe(11)
	})

	it('ignores selected cards below the drop point', () => {
		expect(findAfterTaskId(tasks, 13, [13, 14])).toBe(12)
	})

	it('finds nothing when only selected cards are above', () => {
		expect(findAfterTaskId(tasks, 12, [11, 12])).toBeUndefined()
		expect(findAfterTaskId(tasks, 11, [11])).toBeUndefined()
	})
})

describe('placeTaskGroup', () => {
	const board = [
		bucket(1, {11: 100, 12: 250, 13: 300}, {count: 40}),
		bucket(2, {21: 100, 22: 250}),
		bucket(3, {31: 100, 32: 250, 33: 300}),
	]

	it('gathers cards of several buckets after the given card and adjusts the counts', () => {
		const placed = placeTaskGroup(board, [12, 21, 33], {bucket: 3, afterTaskId: 31})
		expect(layout(placed)).toEqual({1: [11, 13], 2: [22], 3: [31, 12, 21, 33, 32]})
		expect(counts(placed)).toEqual([39, 1, 5])
		expect(placed[2].tasks.map(task => task.bucket_id)).toEqual([3, 3, 3, 3, 3])
	})

	it('places the group at the top without a card to go after', () => {
		expect(layout(placeTaskGroup(board, [11, 22], {bucket: 3}))[3]).toEqual([11, 22, 31, 32, 33])
	})

	it('reorders within a bucket without changing its count', () => {
		const placed = placeTaskGroup(board, [11, 12], {bucket: 1, afterTaskId: 13})
		expect(layout(placed)[1]).toEqual([13, 11, 12])
		expect(counts(placed)).toEqual([40, 2, 3])
	})

	it('leaves the given buckets untouched', () => {
		const before = structuredClone(board)
		placeTaskGroup(board, [12, 21], {bucket: 3})
		expect(board).toEqual(before)
	})

	it('changes nothing when the bucket or all cards are missing', () => {
		expect(placeTaskGroup(board, [11], {bucket: 9})).toBe(board)
		expect(placeTaskGroup(board, [99], {bucket: 3})).toBe(board)
	})
})

describe('settleTaskGroup', () => {
	const board = [
		bucket(1, {11: 100, 12: 250, 13: 300}),
		bucket(2, {21: 100, 22: 250}),
	]
	const target = {bucket: 2, afterTaskId: 21}

	it('stores the returned positions without resorting around stale neighbours', () => {
		const settled = settleTaskGroup(placeTaskGroup(board, [11, 12], target), [
			{id: 11, bucket: 2, position: 5000},
			{id: 12, bucket: 2, position: 6000},
		], target)
		expect(layout(settled)).toEqual({1: [13], 2: [21, 11, 12, 22]})
		expect(settled[1].tasks.map(task => task.position)).toEqual([100, 5000, 6000, 250])
	})

	it('puts a card the server routed elsewhere back by its position', () => {
		const settled = settleTaskGroup(placeTaskGroup(board, [11, 12], target), [
			{id: 11, bucket: 2, position: 150},
			{id: 12, bucket: 1, position: 250},
		], target)
		expect(layout(settled)).toEqual({1: [12, 13], 2: [21, 11, 22]})
		expect(counts(settled)).toEqual([2, 3])
		expect(settled[0].tasks[0].bucket_id).toBe(1)
	})

	it('orders by position on a board that does not show the card to go after', () => {
		const filtered = [
			bucket(1, {12: 250, 11: 900}),
			bucket(2, {22: 100, 23: 800}),
		]
		const settled = settleTaskGroup(placeTaskGroup(filtered, [11, 12], target), [
			{id: 11, bucket: 2, position: 300},
			{id: 12, bucket: 2, position: 500},
		], target)
		expect(layout(settled)[2]).toEqual([22, 11, 12, 23])
		expect(counts(settled)).toEqual([0, 4])
	})

	it('restores the order when another failed move rolled the board back', () => {
		const reorder = {bucket: 1, afterTaskId: 13}
		const settled = settleTaskGroup(board, [
			{id: 11, bucket: 1, position: 500},
			{id: 12, bucket: 1, position: 600},
		], reorder)
		expect(layout(settled)[1]).toEqual([13, 11, 12])
		expect(counts(settled)).toEqual([3, 2])
	})

	it('leaves a card alone when its bucket is not on the board', () => {
		const placed = placeTaskGroup(board, [11], target)
		expect(settleTaskGroup(placed, [{id: 11, bucket: 9, position: 1}], target)).toEqual(placed)
	})
})
