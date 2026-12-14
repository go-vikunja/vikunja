import {describe, it, expect} from 'vitest'

import {normalizeTask, type TaskResponse} from '@/client/queries/tasks'
import {buildListViewTaskTree, listViewTasks, pruneCollapsedSubtasks, type ListViewTaskNode} from './listViewTaskTree'

function task(id: number, subtaskIds: number[] = []): TaskResponse {
	return normalizeTask({id, related_tasks: {subtask: subtaskIds.map(subId => ({id: subId}))}})
}

type Shape = [number, Shape[]]

function shape(nodes: ListViewTaskNode[]): Shape[] {
	return nodes.map(node => [node.task.id, shape(node.subtasks)])
}

describe('buildListViewTaskTree', () => {
	it('nests loaded subtasks in their order and skips subtasks that are not loaded', () => {
		const tasks = [task(1, [2, 3]), task(2, [4, 5]), task(3, [99, 6]), task(4), task(5), task(6)]

		expect(shape(buildListViewTaskTree([tasks[0]], tasks))).toEqual([
			[1, [
				[2, [[4, []], [5, []]]],
				[3, [[6, []]]],
			]],
		])
	})

	it('lists a shared subtask under every parent but expands it only at its first occurrence', () => {
		const tasks = [task(1, [2, 3]), task(2, [4]), task(3, [4]), task(4, [5]), task(5)]

		const tree = buildListViewTaskTree([tasks[0]], tasks)

		expect(shape(tree)).toEqual([
			[1, [
				[2, [[4, [[5, []]]]]],
				[3, [[4, []]]],
			]],
		])
		expect(listViewTasks(tree)).toEqual([tasks[0], tasks[1], tasks[3], tasks[4], tasks[2]])
	})

	it('stops nesting subtasks after five levels', () => {
		const tasks = Array.from({length: 10}, (_, i) => task(i + 1, i < 9 ? [i + 2] : []))

		expect(shape(buildListViewTaskTree([tasks[0]], tasks))).toEqual([
			[1, [[2, [[3, [[4, [[5, [[6, []]]]]]]]]]]],
		])
	})
})

describe('pruneCollapsedSubtasks', () => {
	function tree() {
		const tasks = [task(1, [2, 3]), task(2, [4]), task(3, [5]), task(4), task(5)]
		return buildListViewTaskTree([tasks[0]], tasks)
	}

	it('keeps the whole tree when nothing is collapsed', () => {
		expect(shape(pruneCollapsedSubtasks(tree(), {}))).toEqual(shape(tree()))
	})

	it('hides all deeper levels of a collapsed task', () => {
		expect(shape(pruneCollapsedSubtasks(tree(), {2: true}))).toEqual([
			[1, [
				[2, []],
				[3, [[5, []]]],
			]],
		])
	})

	it('keeps the collapsed task itself selectable', () => {
		const tasks = [task(1, [2]), task(2)]
		const pruned = pruneCollapsedSubtasks(buildListViewTaskTree([tasks[0]], tasks), {1: true})

		expect(listViewTasks(pruned)).toEqual([tasks[0]])
	})

	it('prunes each occurrence of a shared subtask independently', () => {
		const tasks = [task(1, [2, 3]), task(2, [4]), task(3, [4]), task(4)]
		const pruned = pruneCollapsedSubtasks(buildListViewTaskTree([tasks[0]], tasks), {3: true})

		expect(shape(pruned)).toEqual([
			[1, [
				[2, [[4, []]]],
				[3, []],
			]],
		])
	})
})
