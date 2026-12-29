import {computed, shallowReactive, shallowRef} from 'vue'
import {createSharedComposable} from '@vueuse/core'
import type {TaskResponse} from '@/client/queries/tasks'

export const useTaskDragState = createSharedComposable(() => {
	const draggedTask = shallowRef<TaskResponse | null>(null)
	// Boards showing their drag copy, which they keep until the drop is saved
	const draggingBoards = shallowReactive(new Set<symbol>())
	return {
		draggedTask,
		setDraggedTask: (task: TaskResponse | null) => { draggedTask.value = task },
		setBoardDragging: (board: symbol, isDragging: boolean) => {
			if (isDragging) draggingBoards.add(board)
			else draggingBoards.delete(board)
		},
		isDragging: computed(() => draggedTask.value !== null || draggingBoards.size > 0),
	}
})
