import {shallowMount, flushPromises} from '@vue/test-utils'
import {describe, expect, it, vi, beforeEach} from 'vitest'
import {createPinia} from 'pinia'
import {nextTick} from 'vue'
import {draggableFor} from '@/components/base/Draggable'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import Sortable from 'sortablejs'

const sdk = vi.hoisted(() => ({
	projectViewBucketsTasksList: vi.fn(),
	projectViewTasksList: vi.fn(),
	bucketsUpdate: vi.fn(),
	tasksBulkUpdate: vi.fn(),
	tasksCreate: vi.fn(),
}))
const {projectViewBucketsTasksList: loadBoard, projectViewTasksList: loadBucketPage, bucketsUpdate: updateBucket} = sdk

// Asymmetric positions: the midpoint between the neighbours must differ from the dragged bucket's own position.
const buckets = [
	{id: 1, title: 'First', position: 100, tasks: [{id: 11, title: 'Task 11'}], count: 1, limit: 0},
	{id: 2, title: 'Second', position: 250, tasks: [], count: 0, limit: 0},
	{id: 3, title: 'Third', position: 300, tasks: [], count: 0, limit: 0},
]

vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({error: vi.fn(), success: vi.fn()}))
const project = vi.hoisted(() => ({
	id: 1,
	title: 'Test',
	max_permission: 2,
	views: [{id: 10, view_kind: 'kanban', bucket_configuration_mode: 'manual'}],
}))
vi.mock('@/composables/useCurrentProject', () => ({
	useCurrentProject: () => ({
		currentProject: {value: project},
		isPending: {value: false},
	}),
}))

const drop = vi.hoisted(() => ({
	result: {moved: false, targetProjectId: null as number | null},
	task: {id: 11, title: 'Task 11'},
}))
vi.mock('@/composables/useTaskDragToProject', () => ({
	useTaskDragToProject: () => ({
		handleTaskDropToProject: async (
			_e: unknown,
			onSuccess?: (task: unknown, targetProjectId: number) => void,
		) => {
			if (drop.result.moved) onSuccess?.(drop.task, drop.result.targetProjectId!)
			return drop.result
		},
	}),
}))

vi.mock('@/stores/auth', () => ({
	useAuthStore: () => ({
		settings: {
			frontend_settings: {
				always_show_bucket_task_count: false,
				quick_add_magic_mode: 'vikunja',
				quick_add_default_reminders: [],
			},
		},
	}),
}))

vi.mock('@/client/queries/savedFilters', () => ({
	savedFilterQuery: (id: number) => ({
		queryKey: ['saved-filters', 'detail', id],
		queryFn: async () => null,
		enabled: false,
	}),
}))

vi.mock('@vueuse/router', () => ({
	useRouteQuery: () => ({value: undefined}),
}))

vi.mock('vue-router', () => ({
	useRoute: () => ({fullPath: '/', query: {}}),
	useRouter: () => ({push: vi.fn(), currentRoute: {value: {fullPath: '/', params: {}}}}),
}))

vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

import ProjectKanban from './ProjectKanban.vue'
import {projectKeys} from '@/client/queries/projects'

const draggable = draggableFor()

let queryClient: QueryClient

async function mountKanban(stubs: Record<string, unknown> = {}, projectId = 1) {
	queryClient = new QueryClient()
	// ProjectView only mounts a board once the project with its views is cached.
	queryClient.setQueryData(projectKeys.detail(project.id), project)
	const wrapper = shallowMount(ProjectKanban, {
		props: {
			isLoadingProject: false,
			projectId,
			viewId: 10,
			view: {id: 10, view_kind: 'kanban', bucket_configuration_mode: 'manual'},
		},
		global: {
			plugins: [createPinia(), [VueQueryPlugin, {queryClient}]],
			mocks: {$t: (key: string) => key},
			directives: {focus: () => {}, tooltip: () => {}, cy: () => {}},
			stubs: {
				ProjectWrapper: {template: '<div><slot name="default"/></div>'},
				...stubs,
			},
		},
	})

	await flushPromises()
	return wrapper
}

// vuedraggable is stubbed away by shallowMount, but the add task control lives in its footer slot.
const DRAGGABLE_STUB = {
	props: ['modelValue'],
	template: '<ul><template v-for="(element, index) in modelValue"><slot name="item" :element="element" :index="index" /></template><slot name="footer" /></ul>',
}

function dragEndEvent(bucketId: string) {
	const item = document.createElement('li')
	item.dataset.bucketId = bucketId
	// The DOM index sortable reports does not have to be a valid bucket index
	return {item, newIndex: 42}
}

function taskDragEndEvent(taskId: number, bucketIndex = 0) {
	const item = document.createElement('li')
	item.dataset.taskId = String(taskId)
	const list = document.createElement('ul')
	list.dataset.bucketIndex = String(bucketIndex)
	return {item, to: list, from: list, originalEvent: new MouseEvent('mouseup'), newIndex: 0}
}

// The bucket draggable comes first, each bucket renders its own task draggable after it.
function taskDraggable(wrapper: Awaited<ReturnType<typeof mountKanban>>) {
	return wrapper.findAllComponents(draggable)[1]
}

function cachedBoard() {
	const entries = queryClient.getQueriesData<{
		buckets: {id: number, tasks: {id: number}[], count: number}[],
	}>({queryKey: ['kanban']})
	return entries[0][1]
}

describe('ProjectKanban', () => {
	beforeEach(() => {
		updateBucket.mockClear()
		updateBucket.mockResolvedValue({data: {id: 2, position: 200}})
		loadBoard.mockClear()
		loadBoard.mockResolvedValue({data: {items: buckets}})
		loadBucketPage.mockClear()
		loadBucketPage.mockResolvedValue({data: {items: []}})
		sdk.tasksCreate.mockReset()
		drop.result = {moved: false, targetProjectId: null}
	})

	it('saves the position of the dropped bucket', async () => {
		const wrapper = await mountKanban()

		wrapper.findComponent(draggable).vm.$emit('end', dragEndEvent('2'))
		await flushPromises()

		expect(updateBucket).toHaveBeenCalledWith(expect.objectContaining({
			path: {project: 1, view: 10, bucket: 2},
			body: expect.objectContaining({position: 200}),
		}))
	})

	it('keeps the add bucket column while the board refetches in the background', async () => {
		const wrapper = await mountKanban()
		expect(wrapper.find('.new-bucket').exists()).toBe(true)

		loadBoard.mockReturnValue(new Promise(() => {}))
		queryClient.refetchQueries()
		await nextTick()

		expect(wrapper.find('.new-bucket').exists()).toBe(true)
	})

	it('does not load another bucket page while a task is dragged out of the bucket', async () => {
		const wrapper = await mountKanban()
		// The scroll handler is wired through vuedraggable's component-data, which the stub does not render.
		const vm = wrapper.vm as unknown as {
			updateTasks: (bucketId: number, tasks: unknown[]) => void,
			handleTaskContainerScroll: (id: number, el: HTMLElement) => void,
		}

		vm.updateTasks(1, [])
		vm.handleTaskContainerScroll(1, document.createElement('div'))
		await flushPromises()

		expect(loadBucketPage).not.toHaveBeenCalled()
	})

	it('only accepts tasks from other buckets, never projects from the sidebar', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TaskDraggable: DRAGGABLE_STUB})
		const target = new Sortable(document.createElement('ul'), {
			group: taskDraggable(wrapper).vm.$attrs.group as Sortable.GroupOptions,
		})
		const source = new Sortable(document.createElement('ul'), {group: 'tasks'})
		const sidebar = new Sortable(document.createElement('menu'), {group: 'projects'})
		const group = target.option('group') as Sortable.GroupOptions
		const item = document.createElement('li')
		const event = new Event('dragover') as Sortable.SortableEvent
		try {
			expect(group.checkPut!(target, source, item, event)).toBe(true)
			expect(group.checkPut!(target, sidebar, item, event)).toBe(false)
		} finally {
			target.destroy()
			source.destroy()
			sidebar.destroy()
			wrapper.unmount()
		}
	})

	it('keeps the displayed card order when another drag starts before a move is saved', async () => {
		const tasks = [{id: 11, position: 100}, {id: 12, position: 200}]
		loadBoard.mockResolvedValue({data: {items: [{...buckets[0], count: 2, tasks}, buckets[1]]}})
		const save = Promise.withResolvers<unknown>()
		sdk.tasksBulkUpdate.mockReturnValueOnce(save.promise)
		const wrapper = await mountKanban({BucketDraggable: false, TaskDraggable: false})
		const list = taskDraggable(wrapper)
		const first = taskDragEndEvent(12)
		list.vm.$emit('start', first)
		list.vm.$emit('update:modelValue', [tasks[1], tasks[0]])
		list.vm.$emit('end', first)
		await flushPromises()
		expect(sdk.tasksBulkUpdate).toHaveBeenCalledWith({body: {
			task_ids: [12],
			bucket_move: {bucket_id: 1, after_task_id: undefined},
		}})

		list.vm.$emit('start', taskDragEndEvent(11))
		await nextTick()
		const order = wrapper.findAll('[data-task-id]').map(card => card.attributes('data-task-id'))

		// Sortable moves the dragged node before it emits the model update.
		const card = wrapper.get('[data-task-id="11"]').element
		wrapper.findAll('ul.tasks')[1].element.append(card)
		save.resolve({data: {tasks: [{id: 12, bucket_id: 1, position: 50}]}})
		await flushPromises()
		expect(order).toEqual(['12', '11'])
		expect(wrapper.findAll('ul.tasks')[1].element.contains(card)).toBe(true)
		wrapper.unmount()
	})

	it('keeps the next bucket drag isolated from a failed save', async () => {
		const save = Promise.withResolvers<unknown>()
		updateBucket.mockReturnValueOnce(save.promise)
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TaskDraggable: DRAGGABLE_STUB})
		const list = wrapper.findComponent(draggable)
		list.vm.$emit('start')
		list.vm.$emit('update:modelValue', [buckets[1], buckets[0], buckets[2]])
		list.vm.$emit('end', dragEndEvent('2'))
		await flushPromises()

		list.vm.$emit('start')
		save.reject(new Error('save failed'))
		await flushPromises()
		const order = () => wrapper.findAll('[data-bucket-id]').map(bucket => bucket.attributes('data-bucket-id'))
		expect(order()).toEqual(['2', '1', '3'])

		list.vm.$emit('end', dragEndEvent('42'))
		await flushPromises()
		expect(order()).toEqual(['1', '2', '3'])
		wrapper.unmount()
	})

	it('marks the board as dragging while a task is dragged', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TaskDraggable: DRAGGABLE_STUB})
		const event = taskDragEndEvent(11)

		taskDraggable(wrapper).vm.$emit('start', event)
		await nextTick()
		expect(wrapper.find('.kanban').classes()).toContain('is-dragging')

		taskDraggable(wrapper).vm.$emit('end', event)
		await flushPromises()
		expect(wrapper.find('.kanban').classes()).not.toContain('is-dragging')
	})

	it('marks the board as dragging while a bucket is dragged', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TaskDraggable: DRAGGABLE_STUB})

		wrapper.findAllComponents(draggable)[0].vm.$emit('start')
		await nextTick()
		expect(wrapper.find('.kanban').classes()).toContain('is-dragging')

		wrapper.findAllComponents(draggable)[0].vm.$emit('end', dragEndEvent('2'))
		await flushPromises()
		expect(wrapper.find('.kanban').classes()).not.toContain('is-dragging')
	})

	it('does not refetch the board after a task was dropped on another project', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TaskDraggable: DRAGGABLE_STUB})
		drop.result = {moved: true, targetProjectId: 2}
		loadBoard.mockClear()

		taskDraggable(wrapper).vm.$emit('start', taskDragEndEvent(11))
		taskDraggable(wrapper).vm.$emit('end', taskDragEndEvent(11))
		await flushPromises()

		expect(loadBoard).not.toHaveBeenCalled()
	})

	it('drops the card from a saved filter board when the task moved to another project', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TaskDraggable: DRAGGABLE_STUB}, -2)
		drop.result = {moved: true, targetProjectId: 2}

		taskDraggable(wrapper).vm.$emit('start', taskDragEndEvent(11))
		taskDraggable(wrapper).vm.$emit('end', taskDragEndEvent(11))
		await flushPromises()

		expect(cachedBoard()?.buckets[0].tasks).toEqual([])
		expect(cachedBoard()?.buckets[0].count).toBe(0)
	})

	it('leaves a real project board to the mutation when the task moved to another project', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TaskDraggable: DRAGGABLE_STUB})
		drop.result = {moved: true, targetProjectId: 2}

		taskDraggable(wrapper).vm.$emit('start', taskDragEndEvent(11))
		taskDraggable(wrapper).vm.$emit('end', taskDragEndEvent(11))
		await flushPromises()

		expect(cachedBoard()?.buckets[0].tasks).toHaveLength(1)
		expect(cachedBoard()?.buckets[0].count).toBe(1)
	})

	it('re-enables the add task input once the create settles, without a board request', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TaskDraggable: DRAGGABLE_STUB})
		let resolveCreate!: (value: unknown) => void
		sdk.tasksCreate.mockImplementation(() => new Promise(resolve => { resolveCreate = resolve }))

		;(wrapper.vm as unknown as {toggleShowNewTaskInput: (id: number) => void}).toggleShowNewTaskInput(1)
		await nextTick()
		await wrapper.find('.bucket-footer input').setValue('New task')
		await wrapper.find('.bucket-footer input').trigger('keyup.enter')
		await flushPromises()
		expect(wrapper.find('.bucket-footer input').attributes('disabled')).toBeDefined()

		loadBoard.mockClear()
		resolveCreate({data: {id: 12, title: 'New task', project_id: 1, bucket_id: 1}})
		await flushPromises()

		expect(wrapper.find('.bucket-footer input').attributes('disabled')).toBeUndefined()
		expect(loadBoard).not.toHaveBeenCalled()
	})

	it('closes the add task input when the created task fills the bucket limit', async () => {
		loadBoard.mockResolvedValue({data: {items: [{...buckets[0], count: 1, limit: 2}, buckets[1], buckets[2]]}})
		sdk.tasksCreate.mockResolvedValue({data: {id: 12, title: 'New task', project_id: 1, bucket_id: 1}})
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TaskDraggable: DRAGGABLE_STUB})

		;(wrapper.vm as unknown as {toggleShowNewTaskInput: (id: number) => void}).toggleShowNewTaskInput(1)
		await nextTick()
		await wrapper.find('.bucket-footer input').setValue('New task')
		await wrapper.find('.bucket-footer input').trigger('keyup.enter')
		await flushPromises()

		expect(wrapper.find('.bucket-footer input').exists()).toBe(false)
	})

	it('does nothing when the dropped bucket is gone', async () => {
		const wrapper = await mountKanban()

		wrapper.findComponent(draggable).vm.$emit('end', dragEndEvent('42'))

		expect(updateBucket).not.toHaveBeenCalled()
	})

	describe('dragging a group of cards', () => {
		const card = (id: number, bucket_id: number, position: number) => ({
			id,
			bucket_id,
			position,
			project_id: 1,
			title: `Task ${id}`,
		})
		const board = [
			{...buckets[0], count: 4, tasks: [card(11, 1, 100), card(12, 1, 250), card(13, 1, 300), card(14, 1, 700)]},
			{...buckets[1], count: 3, tasks: [card(21, 2, 100), card(22, 2, 250), card(23, 2, 300)]},
			buckets[2],
		]

		beforeEach(() => {
			sdk.tasksBulkUpdate.mockReset()
			loadBoard.mockResolvedValue({data: {items: board}})
		})

		async function mountWithSelection(ids: number[], stub: typeof DRAGGABLE_STUB | false = DRAGGABLE_STUB) {
			const wrapper = await mountKanban({BucketDraggable: stub, TaskDraggable: stub})
			for (const id of ids) await wrapper.get(`[data-task-id="${id}"]`).trigger('click', {ctrlKey: true})
			const vm = wrapper.vm as unknown as {
				handleTaskDragStart: (e: unknown) => void,
				updateTasks: (bucketId: number, tasks: unknown[]) => void,
				handleTaskDrop: (e: unknown) => Promise<void>,
			}
			const layout = () => wrapper.findAll('.bucket[data-bucket-id]').map(bucket =>
				bucket.findAll('[data-task-id]').map(item => Number(item.attributes('data-task-id'))))
			const list = (index: number) => {
				const el = document.createElement('ul')
				el.dataset.bucketIndex = String(index)
				return el
			}
			const item = (id: number) => {
				const el = document.createElement('li')
				el.dataset.taskId = String(id)
				return el
			}

			// Same order as vuedraggable: the lists are updated before `end` fires.
			async function drag(id: number, from: number, to: number, index: number) {
				const oldIndex = layout()[from].indexOf(id)
				const lists = [list(0), list(1), list(2)]
				const event = {item: item(id), from: lists[from]}
				vm.handleTaskDragStart(event)
				await nextTick()
				return async () => {
					const shown = layout()
					const source = shown[from].filter(task => task !== id)
					const target = from === to ? source : shown[to]
					target.splice(index, 0, id)
					vm.updateTasks(to + 1, target.map(task => ({id: task})))
					if (from !== to) vm.updateTasks(from + 1, source.map(task => ({id: task})))
					void vm.handleTaskDrop({
						...event,
						to: from === to ? lists[from] : lists[to],
						oldIndex,
						newIndex: index,
						originalEvent: new MouseEvent('dragend'),
					})
					await flushPromises()
				}
			}
			return {wrapper, drag, layout}
		}

		const cachedLayout = () => cachedBoard()?.buckets.map(bucket => bucket.tasks.map(task => task.id))
		const moved = (tasks: [id: number, bucket: number, position: number][]) =>
			({data: {tasks: tasks.map(([id, bucket, position]) => card(id, bucket, position))}})

		it('requests nothing for a failed sidebar drop', async () => {
			const {wrapper, drag, layout} = await mountWithSelection([11, 22])
			drop.result = {moved: false, targetProjectId: 2}
			await (await drag(11, 0, 1, 1))()
			expect(sdk.tasksBulkUpdate).not.toHaveBeenCalled()
			expect(layout()).toEqual([[11, 12, 13, 14], [21, 22, 23], []])
			wrapper.unmount()
		})

		it('keeps a second move of the same cards when the first response arrives late', async () => {
			const first = Promise.withResolvers<unknown>()
			const second = Promise.withResolvers<unknown>()
			sdk.tasksBulkUpdate.mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise)
			const {wrapper, drag, layout} = await mountWithSelection([11, 12])
			const final = [[13, 14], [21, 22, 23], [11, 12]]
			await (await drag(11, 0, 1, 1))()
			expect(layout()).toEqual([[13, 14], [21, 11, 12, 22, 23], []])
			await (await drag(11, 1, 2, 0))()
			expect(layout()).toEqual(final)
			expect(sdk.tasksBulkUpdate).toHaveBeenCalledTimes(1)
			first.resolve(moved([[11, 2, 150], [12, 2, 200]]))
			await flushPromises()
			expect(sdk.tasksBulkUpdate).toHaveBeenCalledTimes(2)
			expect(layout()).toEqual(final)
			second.resolve(moved([[11, 3, 100], [12, 3, 200]]))
			await flushPromises()
			expect(layout()).toEqual(final)
			expect(cachedBoard()?.buckets.map(bucket => bucket.count)).toEqual([2, 3, 2])
			wrapper.unmount()
		})

		it('keeps a second move when the first one fails after it', async () => {
			const first = Promise.withResolvers<unknown>()
			const second = Promise.withResolvers<unknown>()
			sdk.tasksBulkUpdate.mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise)
			const {wrapper, drag} = await mountWithSelection([11, 12])
			await (await drag(11, 0, 1, 1))()
			await (await drag(11, 1, 2, 0))()
			loadBoard.mockReturnValue(new Promise(() => {}))
			first.reject(new Error('denied'))
			await flushPromises()
			second.resolve(moved([[11, 3, 100], [12, 3, 200]]))
			await flushPromises()
			expect(cachedLayout()).toEqual([[13, 14], [21, 22, 23], [11, 12]])
			expect(cachedBoard()?.buckets.map(bucket => bucket.count)).toEqual([2, 3, 2])
			wrapper.unmount()
		})

		it('shows the restored board when the first move fails during a second drag that goes nowhere', async () => {
			const first = Promise.withResolvers<unknown>()
			sdk.tasksBulkUpdate.mockReturnValueOnce(first.promise)
			const {wrapper, drag, layout} = await mountWithSelection([11, 12])
			await (await drag(11, 0, 1, 1))()
			const drop = await drag(11, 1, 1, 1)
			loadBoard.mockClear()
			first.reject(new Error('denied'))
			await flushPromises()
			expect(layout()).toEqual([[13, 14], [21, 11, 12, 22, 23], []])
			expect(loadBoard).not.toHaveBeenCalled()
			await drop()
			expect(layout()).toEqual([[11, 12, 13, 14], [21, 22, 23], []])
			expect(loadBoard).toHaveBeenCalledTimes(1)
			expect(sdk.tasksBulkUpdate).toHaveBeenCalledTimes(1)
			wrapper.unmount()
		})

		it.each([
			{
				name: 'both fail',
				settleFirst: (first: PromiseWithResolvers<unknown>) => first.reject(new Error('denied')),
				stored: board,
				expected: [[11, 12, 13, 14], [21, 22, 23], []],
			},
			{
				name: 'the first is saved in another bucket and the second fails',
				settleFirst: (first: PromiseWithResolvers<unknown>) => first.resolve(moved([[11, 3, 100], [12, 3, 250]])),
				stored: [
					{...board[0], count: 2, tasks: [card(13, 1, 300), card(14, 1, 700)]},
					board[1],
					{...board[2], count: 2, tasks: [card(11, 3, 100), card(12, 3, 250)]},
				],
				expected: [[13, 14], [21, 22, 23], [11, 12]],
			},
		])('shows the stored board after two overlapping moves when $name', async ({settleFirst, stored, expected}) => {
			const first = Promise.withResolvers<unknown>()
			const second = Promise.withResolvers<unknown>()
			sdk.tasksBulkUpdate.mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise)
			const {wrapper, drag, layout} = await mountWithSelection([11, 12])
			await (await drag(11, 0, 1, 1))()
			await (await drag(23, 1, 0, 0))()
			loadBoard.mockClear()
			loadBoard.mockResolvedValue({data: {items: stored}})
			settleFirst(first)
			await flushPromises()
			expect(loadBoard).not.toHaveBeenCalled()
			second.reject(new Error('denied'))
			await flushPromises()
			expect(layout()).toEqual(expected)
			wrapper.unmount()
		})

		it('refetches again when the next move cancels the refetch after a failed one', async () => {
			sdk.tasksBulkUpdate
				.mockRejectedValueOnce(new Error('denied'))
				.mockResolvedValueOnce(moved([[23, 1, 50]]))
			const {wrapper, drag} = await mountWithSelection([11, 12])
			loadBoard.mockClear()
			loadBoard.mockReturnValueOnce(new Promise(() => {}))
			await (await drag(11, 0, 1, 1))()
			expect(loadBoard).toHaveBeenCalledTimes(1)
			await (await drag(23, 1, 0, 0))()
			expect(loadBoard).toHaveBeenCalledTimes(2)
			wrapper.unmount()
		})

		it('loads no bucket page while the board is refetched after a failed move', async () => {
			loadBoard.mockResolvedValue({data: {items: [{...board[0], count: 6}, board[1], board[2]]}})
			sdk.tasksBulkUpdate.mockRejectedValueOnce(new Error('denied'))
			const {wrapper, drag} = await mountWithSelection([11, 12], false)
			const refetch = Promise.withResolvers<unknown>()
			loadBoard.mockReturnValue(refetch.promise)
			loadBucketPage.mockClear()
			await (await drag(11, 0, 1, 1))()
			expect(loadBucketPage).not.toHaveBeenCalled()

			loadBucketPage.mockResolvedValue({data: {items: [card(15, 1, 800), card(16, 1, 900)]}})
			refetch.resolve({data: {items: [{...board[0], count: 6}, board[1], board[2]]}})
			await flushPromises()
			expect(cachedLayout()).toEqual([[11, 12, 13, 14, 15, 16], [21, 22, 23], []])
			wrapper.unmount()
		})

		it('loads the rest of an emptied bucket only after the move is saved', async () => {
			const rest = [card(15, 1, 800), card(16, 1, 900)]
			loadBoard.mockResolvedValue({data: {items: [{...board[0], count: 6}, board[1], board[2]]}})
			const save = Promise.withResolvers<unknown>()
			sdk.tasksBulkUpdate.mockReturnValueOnce(save.promise)
			const {wrapper, drag} = await mountWithSelection([11, 12, 13, 14], false)
			loadBucketPage.mockClear()
			await (await drag(11, 0, 1, 1))()
			expect(sdk.tasksBulkUpdate).toHaveBeenCalledTimes(1)
			expect(loadBucketPage).not.toHaveBeenCalled()

			loadBucketPage.mockResolvedValue({data: {items: rest}})
			save.resolve(moved([[11, 2, 120], [12, 2, 140], [13, 2, 160], [14, 2, 180]]))
			await flushPromises()
			expect(loadBucketPage).toHaveBeenCalledTimes(1)
			expect(cachedLayout()).toEqual([[15, 16], [21, 11, 12, 13, 14, 22, 23], []])
			expect(cachedBoard()?.buckets.map(bucket => bucket.count)).toEqual([2, 7, 0])
			wrapper.unmount()
		})

		it('keeps loading an emptied bucket when a scrolled page arrives after the move is saved', async () => {
			const fifth = card(15, 1, 800)
			const sixth = card(16, 1, 900)
			loadBoard.mockResolvedValue({data: {items: [{...board[0], count: 6}, board[1], board[2]]}})
			const page = Promise.withResolvers<unknown>()
			sdk.tasksBulkUpdate.mockResolvedValue(moved([[11, 2, 120], [12, 2, 140], [13, 2, 160], [14, 2, 180]]))
			const {wrapper, drag} = await mountWithSelection([11, 12, 13, 14], false)
			const vm = wrapper.vm as unknown as {handleTaskContainerScroll: (id: number, el: HTMLElement) => void}
			loadBucketPage.mockClear()
			loadBucketPage.mockReturnValueOnce(page.promise)
			vm.handleTaskContainerScroll(1, document.createElement('div'))
			await (await drag(11, 0, 1, 1))()
			expect(loadBucketPage).toHaveBeenCalledTimes(1)
			expect(cachedLayout()).toEqual([[], [21, 11, 12, 13, 14, 22, 23], []])

			loadBucketPage.mockResolvedValue({data: {items: [fifth, sixth]}})
			page.resolve({data: {items: [...board[0].tasks, fifth]}})
			await flushPromises()
			expect(loadBucketPage).toHaveBeenCalledTimes(2)
			expect(cachedLayout()).toEqual([[15, 16], [21, 11, 12, 13, 14, 22, 23], []])
			wrapper.unmount()
		})
	})
})
