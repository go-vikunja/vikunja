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
	tasksCreate: vi.fn(),
	tasksPositionUpdate: vi.fn(),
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

const auth = vi.hoisted(() => ({authLinkShare: false}))
vi.mock('@/stores/auth', () => ({
	useAuthStore: () => ({
		...auth,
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
import type {ProjectView} from '@/client/generated'
import {projectKeys} from '@/client/queries/projects'

const draggable = draggableFor()

let queryClient: QueryClient

const MANUAL_VIEW: ProjectView = {id: 10, view_kind: 'kanban', bucket_configuration_mode: 'manual'}

async function mountKanban(stubs: Record<string, unknown> = {}, projectId = 1, view = MANUAL_VIEW) {
	queryClient = new QueryClient()
	// ProjectView only mounts a board once the project with its views is cached.
	queryClient.setQueryData(projectKeys.detail(project.id), project)
	const wrapper = shallowMount(ProjectKanban, {
		props: {
			isLoadingProject: false,
			projectId,
			viewId: 10,
			view,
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
		auth.authLinkShare = false
	})

	describe('filter buckets', () => {
		async function acceptsDrop(from: string, to: string, targetTasks: {id: number}[] = []) {
			const columns = [from, to].map((filter, id) => ({
				id,
				title: `Column ${id}`,
				filter: {filter},
				tasks: id === 0 ? [{id: 11}] : targetTasks,
			}))
			loadBoard.mockResolvedValue({data: {items: columns}})
			const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TaskDraggable: DRAGGABLE_STUB}, 1, {
				...MANUAL_VIEW,
				bucket_configuration_mode: 'filter',
				bucket_configuration: columns.map(({title, filter}) => ({title, filter})),
			})
			taskDraggable(wrapper).vm.$emit('start', taskDragEndEvent(11))
			await nextTick()
			const [, source, target] = wrapper.findAllComponents(draggable)
			const accepts = !source.vm.$attrs.disabled && Boolean((target.vm.$attrs.group as {put: unknown}).put)
			wrapper.unmount()
			return accepts
		}

		it.each([
			['assignees in alice', 'assignees in bob', true],
			['priority > 3', 'assignees in bob', true],
			['', 'labels in 5', true],
			['assignees in alice', 'priority > 3', false],
			['assignees in alice', '', false],
			['done = false && assignees in alice', 'assignees in bob', false],
			['assignees in alice, carol', 'assignees in bob', false],
		])('from "%s" to "%s": %s', async (from, to, expected) => {
			expect(await acceptsDrop(from, to)).toBe(expected)
		})

		it('refuses a bucket which already shows the task', async () => {
			expect(await acceptsDrop('assignees in alice', 'assignees in bob', [{id: 11}])).toBe(false)
		})

		it('refuses link shares, which cannot look up users', async () => {
			auth.authLinkShare = true
			expect(await acceptsDrop('assignees in alice', 'assignees in bob')).toBe(false)
		})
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

	it.each(['filling a short column', 'scrolling'])('loads the cards again which a refetch dropped while %s loaded a page', async trigger => {
		const scrolls = trigger === 'scrolling'
		const loaded = (count: number) => ({data: {items: [
			{id: 1, title: 'Todo', count: 75, tasks: Array.from({length: count}, (_, id) => ({id: id + 100}))},
		]}})
		const refetch = async (count: number) => {
			loadBoard.mockResolvedValue(loaded(count))
			await queryClient.refetchQueries({queryKey: ['kanban']})
			await flushPromises()
		}
		const pages = () => loadBucketPage.mock.calls.map(([{query}]) => query.page)
		const wrapper = await mountKanban()
		const vm = wrapper.vm as unknown as {
			setTaskContainerRef: (id: number, el: HTMLElement) => void,
			handleTaskContainerScroll: (id: number, el: HTMLElement) => void,
		}
		const column = document.createElement('div')
		let finishPage = (_page: unknown) => {}
		loadBucketPage.mockReturnValueOnce(new Promise(resolve => finishPage = resolve))

		if (!scrolls) vm.setTaskContainerRef(1, column)
		await refetch(50)
		vm.setTaskContainerRef(1, column)
		if (scrolls) vm.handleTaskContainerScroll(1, column)
		await flushPromises()
		expect(pages()).toEqual([3])
		await refetch(25)
		finishPage({data: {items: [{id: 160}]}})
		await flushPromises()

		expect(pages()).toEqual([3, 2])
		expect(cachedBoard()?.buckets[0].tasks).toHaveLength(25)
		wrapper.unmount()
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

	it('keeps the displayed card order when another drag starts before a position save finishes', async () => {
		const tasks = [{id: 11, position: 100}, {id: 12, position: 200}]
		loadBoard.mockResolvedValue({data: {items: [{...buckets[0], count: 2, tasks}, buckets[1]]}})
		const save = Promise.withResolvers<unknown>()
		sdk.tasksPositionUpdate.mockReturnValueOnce(save.promise)
		const wrapper = await mountKanban({BucketDraggable: false, TaskDraggable: false})
		const list = taskDraggable(wrapper)
		const first = taskDragEndEvent(12)
		list.vm.$emit('start', first)
		list.vm.$emit('update:modelValue', [tasks[1], tasks[0]])
		list.vm.$emit('end', first)
		await flushPromises()
		expect(sdk.tasksPositionUpdate).toHaveBeenCalledWith(expect.objectContaining({path: {task: 12}}))

		list.vm.$emit('start', taskDragEndEvent(11))
		await nextTick()
		const order = wrapper.findAll('[data-task-id]').map(card => card.attributes('data-task-id'))

		// Sortable moves the dragged node before it emits the model update.
		const card = wrapper.get('[data-task-id="11"]').element
		wrapper.findAll('ul.tasks')[1].element.append(card)
		save.resolve({data: {position: 50}})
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

		taskDraggable(wrapper).vm.$emit('end', taskDragEndEvent(11))
		await flushPromises()

		expect(loadBoard).not.toHaveBeenCalled()
	})

	it('drops the card from a saved filter board when the task moved to another project', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TaskDraggable: DRAGGABLE_STUB}, -2)
		drop.result = {moved: true, targetProjectId: 2}

		taskDraggable(wrapper).vm.$emit('end', taskDragEndEvent(11))
		await flushPromises()

		expect(cachedBoard()?.buckets[0].tasks).toEqual([])
		expect(cachedBoard()?.buckets[0].count).toBe(0)
	})

	it('leaves a real project board to the mutation when the task moved to another project', async () => {
		const wrapper = await mountKanban({BucketDraggable: DRAGGABLE_STUB, TaskDraggable: DRAGGABLE_STUB})
		drop.result = {moved: true, targetProjectId: 2}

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
})
