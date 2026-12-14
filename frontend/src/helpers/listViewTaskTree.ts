import type {TaskResponse} from '@/client/queries/tasks'
import type {CollapsedSubtasks} from './saveCollapsedSubtaskState'

const MAX_SUBTASK_DEPTH = 5

export interface ListViewTaskNode {
	task: TaskResponse
	subtasks: ListViewTaskNode[]
}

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

export function listViewTasks(nodes: ListViewTaskNode[]): TaskResponse[] {
	const tasks = new Map<number, TaskResponse>()

	function collect(node: ListViewTaskNode) {
		tasks.set(node.task.id, node.task)
		node.subtasks.forEach(collect)
	}

	nodes.forEach(collect)
	return [...tasks.values()]
}

/**
 * Drops the descendants of collapsed tasks, so they cannot be reached by bulk selection while
 * they are hidden. Collapsed nodes keep their own task and lose only their children.
 */
export function pruneCollapsedSubtasks(nodes: ListViewTaskNode[], collapsedSubtasks: CollapsedSubtasks): ListViewTaskNode[] {
	return nodes.map(node => collapsedSubtasks[node.task.id]
		? {task: node.task, subtasks: []}
		: {task: node.task, subtasks: pruneCollapsedSubtasks(node.subtasks, collapsedSubtasks)})
}
