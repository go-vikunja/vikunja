import {describe, it, expect, vi, beforeEach} from 'vitest'
import {ref} from 'vue'
import {mount, shallowMount, flushPromises} from '@vue/test-utils'
import {createPinia, setActivePinia} from 'pinia'
import {createRouter, createMemoryHistory} from 'vue-router'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

import type {Task as ITask} from '@/client/generated'
import type {TaskResponse} from '@/client/queries/tasks'

const sdk = vi.hoisted(() => ({
	patchTasksRead: vi.fn(),
}))

vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({error: vi.fn(), success: vi.fn()}))
vi.mock('@/helpers/playPop', () => ({playPopSound: vi.fn()}))
vi.mock('@/composables/useProjects', () => ({useProjects: () => ({projects: {}})}))
vi.mock('@/composables/useCurrentProject', () => ({useCurrentProject: () => ({currentProject: {value: null}})}))
vi.mock('vue-i18n', async importOriginal => ({
	...(await importOriginal<typeof import('vue-i18n')>()),
	useI18n: () => ({t: (key: string) => key}),
}))

import SingleTaskInProject from './SingleTaskInProject.vue'
import {useTaskSelection} from '@/composables/useTaskSelection'

const theTask = {id: 7, project_id: 1, title: 'Water the plants', done: true, is_favorite: false} as ITask

function deferred() {
	let resolve!: (value: unknown) => void
	const promise = new Promise(done => resolve = done)
	return {promise, resolve}
}

function createTestRouter() {
	return createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/tasks/:id', name: 'task.detail', component: {render: () => null}},
			{path: '/projects/:projectId', name: 'project.index', component: {render: () => null}},
		],
	})
}

function globalOptions(router = createTestRouter()) {
	return {
		plugins: [
			createPinia(),
			router,
			[VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}],
		] as never[],
		directives: {tooltip: {}},
		mocks: {$t: (key: string) => key},
		stubs: {TaskGlanceTooltip: true, CommentCount: true, ChecklistSummary: true, FancyCheckbox: true},
	}
}

function mountRow() {
	return shallowMount(SingleTaskInProject, {
		props: {theTask},
		global: globalOptions(),
	})
}

describe('SingleTaskInProject', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
		sdk.patchTasksRead.mockReset()
	})

	it('shows the row as loading while marking it undone is in flight', async () => {
		const update = deferred()
		sdk.patchTasksRead.mockReturnValue(update.promise)
		const wrapper = mountRow()

		wrapper.getComponent({name: 'FancyCheckbox'}).vm.$emit('update:modelValue', false)
		await flushPromises()

		await vi.waitFor(() => expect(wrapper.get('.task').classes()).toContain('is-loading'))

		update.resolve({data: {...theTask, done: false}})
		await flushPromises()

		expect(wrapper.get('.task').classes()).not.toContain('is-loading')
	})

	it('shows the row as loading while favouring it is in flight', async () => {
		const favorite = deferred()
		sdk.patchTasksRead.mockReturnValue(favorite.promise)
		const wrapper = mountRow()

		await wrapper.get('.favorite').trigger('click')
		await flushPromises()

		expect(sdk.patchTasksRead).toHaveBeenCalledWith(expect.objectContaining({
			path: {task: 7},
			body: [expect.objectContaining({path: '/is_favorite', value: true})],
		}))
		await vi.waitFor(() => expect(wrapper.get('.task').classes()).toContain('is-loading'))

		favorite.resolve({data: {...theTask, is_favorite: true}})
		await flushPromises()

		expect(wrapper.get('.task').classes()).not.toContain('is-loading')
	})

	describe('selection clicks', () => {
		async function mountSelectable(selection?: ReturnType<typeof useTaskSelection>) {
			const router = createTestRouter()
			await router.push('/projects/1')
			const global = globalOptions(router)
			const wrapper = mount(SingleTaskInProject, {
				props: {theTask, selection},
				global: {
					...global,
					stubs: {
						...global.stubs,
						TaskGlanceTooltip: {template: '<slot />'},
					},
				},
			})
			return {wrapper, router}
		}

		it('opens the task on a plain click', async () => {
			const selection = useTaskSelection(ref([7]))
			const {wrapper, router} = await mountSelectable(selection)

			await wrapper.get('.task').trigger('click')
			await flushPromises()

			expect(selection.selectedIds.value).toEqual([])
			expect(router.currentRoute.value.name).toBe('task.detail')
		})

		it('leaves a ctrl-click on the title link to the link', async () => {
			const selection = useTaskSelection(ref([7]))
			const {wrapper} = await mountSelectable(selection)

			await wrapper.get('a.task-link').trigger('click', {ctrlKey: true})

			expect(selection.selectedIds.value).toEqual([])
		})

		it('opens the task on ctrl-click when the row does not take part in selection', async () => {
			const {wrapper, router} = await mountSelectable()

			await wrapper.get('.task').trigger('click', {ctrlKey: true})
			await flushPromises()

			expect(router.currentRoute.value.name).toBe('task.detail')
		})
	})

	it('renders the nested subtasks it is given', () => {
		const task = (id: number) => ({
			id,
			project_id: 1,
			title: `Task ${id}`,
			done: false,
			is_favorite: false,
		}) as TaskResponse
		const wrapper = mount(SingleTaskInProject, {
			props: {
				theTask: task(1),
				subtasks: [
					{task: task(2), subtasks: [{task: task(3), subtasks: []}]},
					{task: task(4), subtasks: []},
				],
			},
			global: globalOptions(),
		})

		const idsOf = (selector: string) => wrapper.findAll(selector).map(el => Number(el.attributes('data-task-id')))
		expect(idsOf('[data-task-id]')).toEqual([1, 2, 3, 4])
		expect(idsOf('.subtask-nested .subtask-nested')).toEqual([3])
	})
})
