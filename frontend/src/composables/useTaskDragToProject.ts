import {useI18n} from 'vue-i18n'

import type {TaskResponse} from '@/client/queries/tasks'
import {useBulkUpdateTasksMutation, useUpdateTaskMutation} from '@/client/queries/taskMutations'
import {useTaskDragState} from '@/composables/useTaskDragState'
import {useProjects} from '@/composables/useProjects'
import {success} from '@/message'

/**
 * Finds a project ID from elements at a given mouse position.
 * Searches through elements under the mouse and their parents for data-project-id attribute.
 */
function findProjectIdAtPosition(mouseX: number, mouseY: number): number | null {
	// Validate coordinates are finite numbers (required by elementsFromPoint)
	// This prevents errors on Firefox mobile where touch events may provide invalid coordinates
	if (!Number.isFinite(mouseX) || !Number.isFinite(mouseY)) {
		return null
	}

	const elementsUnderMouse = document.elementsFromPoint(mouseX, mouseY)

	for (const el of elementsUnderMouse) {
		if (!(el instanceof HTMLElement)) {
			continue
		}

		const withProjectId =
			el.dataset?.projectId != null
				? el
				: el.closest('[data-project-id]') as HTMLElement | null

		const projectId = withProjectId?.dataset.projectId
		if (projectId) {
			const parsed = parseInt(projectId, 10)
			if (!Number.isNaN(parsed)) {
				return parsed
			}
		}
	}

	return null
}

export interface TaskDragToProjectResult {
	moved: boolean
	targetProjectId: number | null
}

/**
 * Composable for handling task drag-and-drop to sidebar projects.
 *
 * Provides functionality to:
 * - Detect when a task is dropped over a sidebar project
 * - Move the task to the target project
 * - Show success/error notifications
 *
 * @returns Functions for handling drag start and checking for project drops
 */
export function useTaskDragToProject() {
	const {t} = useI18n({useScope: 'global'})
	const {draggedTasks, setDraggedTasks} = useTaskDragState()
	const updateTask = useUpdateTaskMutation()
	const bulkUpdateTasks = useBulkUpdateTasksMutation()
	const projectList = useProjects()

	async function moveTask(task: TaskResponse, targetProjectId: number) {
		await updateTask.mutateAsync({
			...task,
			id: task.id!,
			project_id: targetProjectId,
		})
		const project = projectList.projects[targetProjectId]?.title || t('project.title')
		success({message: t('task.movedToProject', {project})})
	}

	// The bulk update shows its own toast.
	async function moveGroup(tasks: TaskResponse[], targetProjectId: number) {
		await bulkUpdateTasks.mutateAsync({
			target: {kind: 'ids', taskIds: tasks.map(({id}) => id)},
			values: {project_id: targetProjectId},
		})
	}

	/**
	 * Attempts to move the dragged tasks to a project at the given mouse position.
	 * Should be called in the drag end handler.
	 *
	 * @param e - The drag event with originalEvent containing mouse coordinates
	 * @param onSuccess - Optional callback called for each moved task (e.g., to update local state)
	 * @returns Result indicating if tasks were moved and to which project
	 */
	async function handleTaskDropToProject(
		e: { originalEvent?: MouseEvent },
		onSuccess?: (task: TaskResponse, targetProjectId: number) => void,
	): Promise<TaskDragToProjectResult> {
		const dragged = draggedTasks.value

		if (dragged.length === 0 || !e.originalEvent) {
			setDraggedTasks([])
			return {moved: false, targetProjectId: null}
		}

		const mouseX = e.originalEvent.clientX
		const mouseY = e.originalEvent.clientY
		const targetProjectId = findProjectIdAtPosition(mouseX, mouseY)
		const tasks = dragged.filter(task => task.project_id !== targetProjectId)

		if (!targetProjectId || targetProjectId <= 0 || tasks.length === 0) {
			setDraggedTasks([])
			return {moved: false, targetProjectId}
		}

		try {
			if (dragged.length === 1) {
				await moveTask(dragged[0], targetProjectId)
			} else {
				await moveGroup(tasks, targetProjectId)
			}

			tasks.forEach(task => onSuccess?.(task, targetProjectId))

			return {moved: true, targetProjectId}
		} catch {
			return {moved: false, targetProjectId}
		} finally {
			// Always clears drag state - callers should not clear again
			if (draggedTasks.value === dragged) setDraggedTasks([])
		}
	}

	return {
		handleTaskDropToProject,
	}
}
