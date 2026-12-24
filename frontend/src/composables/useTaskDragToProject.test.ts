import {beforeEach, describe, expect, it, vi} from 'vitest'
import {defineComponent} from 'vue'
import {mount} from '@vue/test-utils'
import {createPinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

const sdk = vi.hoisted(() => ({
	patchTasksRead: vi.fn(),
	tasksBulkUpdate: vi.fn(),
	projectsList: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({error: vi.fn(), success: vi.fn()}))

import {normalizeTask} from '@/client/queries/tasks'
import {error, success} from '@/message'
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
	const onSuccess = vi.fn()
	return {
		state,
		onSuccess,
		drop: () => drop({originalEvent: new MouseEvent('dragend', {clientX: 5, clientY: 5})}, onSuccess),
	}
}

describe('useTaskDragToProject', () => {
	beforeEach(() => {
		vi.resetAllMocks()
		sdk.projectsList.mockResolvedValue({data: {items: [], total_pages: 1}})
		sdk.patchTasksRead.mockResolvedValue({data: {id: 1, project_id: 9}})
		sdk.tasksBulkUpdate.mockResolvedValue({data: {tasks: []}})
	})

	it('moves a single card with the single update', async () => {
		const {drop, state, onSuccess} = setup([task(1, 5)], 9)
		expect(await drop()).toEqual({moved: true, targetProjectId: 9})
		expect(sdk.patchTasksRead).toHaveBeenCalledTimes(1)
		expect(sdk.tasksBulkUpdate).not.toHaveBeenCalled()
		expect(onSuccess.mock.calls).toEqual([[expect.objectContaining({id: 1}), 9]])
		expect(success).toHaveBeenCalledTimes(1)
		expect(state.draggedTasks.value).toEqual([])
	})

	it('moves a group in one request with one toast and leaves out tasks already in the project', async () => {
		const {drop, onSuccess} = setup([task(1, 5), task(2, 9), task(3, 6)], 9)
		expect(await drop()).toEqual({moved: true, targetProjectId: 9})
		expect(sdk.tasksBulkUpdate.mock.calls).toEqual([[{
			body: expect.objectContaining({
				task_ids: [1, 3],
				fields: ['project_id'],
				values: {project_id: 9},
			}),
		}]])
		expect(sdk.patchTasksRead).not.toHaveBeenCalled()
		expect(onSuccess.mock.calls.map(([moved]) => moved.id)).toEqual([1, 3])
		expect(success).toHaveBeenCalledTimes(1)
	})

	it('requests nothing when the whole group is already in the project', async () => {
		const {drop, state, onSuccess} = setup([task(1, 9), task(2, 9)], 9)
		expect(await drop()).toEqual({moved: false, targetProjectId: 9})
		expect(sdk.tasksBulkUpdate).not.toHaveBeenCalled()
		expect(onSuccess).not.toHaveBeenCalled()
		expect(state.draggedTasks.value).toEqual([])
	})

	it('reports a failed group move once and as not moved', async () => {
		sdk.tasksBulkUpdate.mockRejectedValue(new Error('denied'))
		const {drop, onSuccess} = setup([task(1, 5), task(2, 5)], 9)
		expect(await drop()).toEqual({moved: false, targetProjectId: 9})
		expect(onSuccess).not.toHaveBeenCalled()
		expect(error).toHaveBeenCalledTimes(1)
		expect(success).not.toHaveBeenCalled()
	})

	it('keeps a drag that started while the previous move was pending', async () => {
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
