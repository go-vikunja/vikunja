import {describe, expect, it, vi} from 'vitest'
import {defineComponent} from 'vue'
import {mount} from '@vue/test-utils'
import {createPinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

const sdk = vi.hoisted(() => ({
	tasksBulkUpdate: vi.fn(),
	projectsList: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({success: vi.fn()}))

import {normalizeTask} from '@/client/queries/tasks'
import {i18n} from '@/i18n'
import {useTaskDragState} from './useTaskDragState'
import {useTaskDragToProject} from './useTaskDragToProject'

const task = (id: number, project_id: number) => normalizeTask({id, project_id, title: `Task ${id}`})

function setup(tasks: ReturnType<typeof task>[], dropProjectId: number) {
	const sidebarItem = document.createElement('li')
	sidebarItem.dataset.projectId = String(dropProjectId)
	document.elementsFromPoint = () => [sidebarItem]
	let state!: ReturnType<typeof useTaskDragState>
	let drop!: ReturnType<typeof useTaskDragToProject>['handleTaskDropToProject']
	mount(defineComponent({
		setup() {
			state = useTaskDragState()
			drop = useTaskDragToProject().handleTaskDropToProject
			return () => null
		},
	}), {global: {plugins: [i18n, createPinia(), [VueQueryPlugin, {queryClient: new QueryClient()}]]}})
	state.setDraggedTasks(tasks)
	return {
		state,
		drop: () => drop({originalEvent: new MouseEvent('dragend', {clientX: 5, clientY: 5})}),
	}
}

describe('useTaskDragToProject', () => {
	it('keeps a drag that started while the previous move was pending', async () => {
		sdk.projectsList.mockResolvedValue({data: {items: [], total_pages: 1}})
		let respond = () => {}
		sdk.tasksBulkUpdate.mockReturnValue(new Promise(resolve => {
			respond = () => resolve({data: {tasks: []}})
		}))
		const {drop, state} = setup([task(1, 5), task(2, 5)], 9)
		const pending = drop()
		const next = [task(3, 5)]
		state.setDraggedTasks(next)
		await vi.waitFor(() => expect(sdk.tasksBulkUpdate).toHaveBeenCalled())
		respond()
		await pending
		expect(state.draggedTasks.value).toBe(next)
	})
})
