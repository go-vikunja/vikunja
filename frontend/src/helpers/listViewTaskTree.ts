import type {TaskResponse} from '@/client/queries/tasks'

export const MAX_SUBTASK_DEPTH = 5

export interface ListViewTaskNode {
	task: TaskResponse
	subtasks: ListViewTaskNode[]
}

/**
 * Builds the List view rows: each top-level task with its subtasks nested below it, in render order.
 */
export function buildListViewTaskTree(topLevelTasks: TaskResponse[], allTasks: TaskResponse[]): ListViewTaskNode[] {
	const tasksById = new Map(allTasks.map(task => [task.id, task]))

	// Subtasks form a DAG: without dedup, a task shared by several parents renders once per path.
	function build(task: TaskResponse, expanded: Set<number>, depth: number): ListViewTaskNode {
		if (depth >= MAX_SUBTASK_DEPTH || expanded.has(task.id)) {
			return {task, subtasks: []}
		}

		expanded.add(task.id)
		const subtasks = (task.related_tasks.subtask ?? []).flatMap(subtask => {
			const child = tasksById.get(subtask.id)
			return child ? [build(child, expanded, depth + 1)] : []
		})
		return {task, subtasks}
	}

	return topLevelTasks.map(task => build(task, new Set(), 0))
}

export function listViewTaskIds(nodes: ListViewTaskNode[]): number[] {
	const ids = new Set<number>()

	function collect(node: ListViewTaskNode) {
		ids.add(node.task.id)
		node.subtasks.forEach(collect)
	}

	nodes.forEach(collect)
	return [...ids]
}
