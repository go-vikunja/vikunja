import {describe, expect, it} from 'vitest'
import {normalizeBucket} from '@/client/queries/kanban'
import {normalizeTask} from '@/client/queries/tasks'
import {
	bucketAcceptsTasks,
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
	it('counts cards of the bucket that are not loaded', () => {
		expect(bucketAcceptsTasks(bucket(1, {11: 100}, {count: 30, limit: 31}), [21, 22])).toBe(false)
	})

	it('lets a full bucket reorder its own cards but take none from other buckets', () => {
		const full = bucket(1, {11: 100, 12: 250}, {limit: 2})
		expect(bucketAcceptsTasks(full, [11, 12])).toBe(true)
		expect(bucketAcceptsTasks(full, [11, 21])).toBe(false)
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
})

describe('settleTaskGroup', () => {
	const board = [
		bucket(1, {11: 100, 12: 250, 13: 300}),
		bucket(2, {21: 100, 22: 250}),
	]
	const target = {bucket: 2, afterTaskId: 21}
	const answer = (id: number, bucket_id: number, position: number) => normalizeTask({
		id,
		bucket_id,
		position,
	})

	it('stores the returned positions without resorting around stale neighbours', () => {
		const settled = settleTaskGroup(placeTaskGroup(board, [11, 12], target), [
			answer(11, 2, 5000),
			answer(12, 2, 6000),
		], target)
		expect(layout(settled)).toEqual({1: [13], 2: [21, 11, 12, 22]})
		expect(settled[1].tasks.map(task => task.position)).toEqual([100, 5000, 6000, 250])
	})

	it('puts a card the server routed elsewhere back by its position', () => {
		const settled = settleTaskGroup(placeTaskGroup(board, [11, 12], target), [
			answer(11, 2, 150),
			answer(12, 1, 250),
		], target)
		expect(layout(settled)).toEqual({1: [12, 13], 2: [21, 11, 22]})
		expect(counts(settled)).toEqual([2, 3])
		expect(settled[0].tasks[0].bucket_id).toBe(1)
	})

	it('restores the order when another failed move rolled the board back', () => {
		const reorder = {bucket: 1, afterTaskId: 13}
		const settled = settleTaskGroup(board, [
			answer(11, 1, 500),
			answer(12, 1, 600),
		], reorder)
		expect(layout(settled)[1]).toEqual([13, 11, 12])
		expect(counts(settled)).toEqual([3, 2])
	})
})
