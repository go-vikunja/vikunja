import type {TaskResponse} from '@/client/queries/tasks'
import type {Task} from '@/client/generated'

/**
 * Determines if a task should be displayed in the List view.
 *
 * Subtasks are hidden only when their parent task is also in the current view
 * (they are rendered nested under it instead). Cross-project subtasks and
 * subtasks whose parent is not part of the result set stay visible.
 *
 * @param task - The task to check
 * @param allTasksInView - All tasks currently visible in the view
 * @returns true if the task should be shown, false if it should be hidden
 */
export function shouldShowTaskInListView(
	task: TaskResponse,
	allTasksInView: TaskResponse[],
): boolean {
	// If task has no parent, always show it
	const parentTasksCount = task.related_tasks.parenttask?.length ?? 0
	if (parentTasksCount === 0) {
		return true
	}

	// Task has parent(s) - only hide if parent is in the same view
	const parentTasks = task.related_tasks.parenttask ?? []
	const parentIds = parentTasks.map(p => p.id)
	const hasParentInView = allTasksInView.some(t => parentIds.includes(t.id))

	// Show task if parent is NOT in the current view (cross-project subtask)
	return !hasParentInView
}

export const MAX_SUBTASK_DEPTH = 5

type TaskNode = Pick<Task, 'id' | 'related_tasks'>

// Must mirror how SingleTaskInProject nests subtasks, so a shift-click range follows the rendered rows.
export function listViewTaskOrder(topLevelTasks: TaskNode[], allTasks: TaskNode[]): number[] {
	const tasksById = new Map(allTasks.map(task => [task.id, task]))
	const order = new Set<number>()

	function visit(task: TaskNode, expanded: Set<number>, depth: number) {
		if (task.id === undefined) return

		order.add(task.id)
		if (depth >= MAX_SUBTASK_DEPTH || expanded.has(task.id)) return

		expanded.add(task.id)
		for (const subtask of task.related_tasks?.subtask ?? []) {
			const child = tasksById.get(subtask.id)
			if (child) visit(child, expanded, depth + 1)
		}
	}

	for (const task of topLevelTasks) {
		visit(task, new Set(), 0)
	}
	return [...order]
}
