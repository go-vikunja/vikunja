import {shallowRef} from 'vue'
import {createSharedComposable} from '@vueuse/core'
import type {TaskResponse} from '@/client/queries/tasks'

export const useTaskDragState = createSharedComposable(() => {
	const draggedTasks = shallowRef<TaskResponse[]>([])

	function setDraggedTasks(tasks: TaskResponse[]) {
		draggedTasks.value = tasks
	}

	function setDraggedTask(task: TaskResponse | null) {
		setDraggedTasks(task ? [task] : [])
	}

	return {draggedTasks, setDraggedTasks, setDraggedTask}
})
