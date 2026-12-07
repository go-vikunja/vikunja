import {describe, it, expect, vi, beforeEach} from 'vitest'
import {mount, shallowMount, flushPromises} from '@vue/test-utils'
import {createPinia, setActivePinia} from 'pinia'
import {createRouter, createMemoryHistory} from 'vue-router'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

import type {Task as ITask} from '@/client/generated'

const sdk = vi.hoisted(() => ({
	patchTasksRead: vi.fn(),
}))

vi.mock('@/client/generated', () => sdk)
const message = vi.hoisted(() => ({error: vi.fn(), success: vi.fn()}))
vi.mock('@/message', () => message)
vi.mock('@/helpers/playPop', () => ({playPopSound: vi.fn()}))
vi.mock('@/composables/useProjects', () => ({useProjects: () => ({projects: {}})}))
vi.mock('@/composables/useCurrentProject', () => ({useCurrentProject: () => ({currentProject: {value: null}})}))
vi.mock('vue-i18n', async importOriginal => ({
	...(await importOriginal<typeof import('vue-i18n')>()),
	useI18n: () => ({t: (key: string) => key}),
}))

import SingleTaskInProject from './SingleTaskInProject.vue'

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

function globalOptions() {
	return {
		plugins: [createPinia(), createTestRouter(), [VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}]] as never[],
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
		message.success.mockReset()
		vi.useRealTimers()
	})

	it('shows the row as loading while marking it undone is in flight', async () => {
		const update = deferred()
		sdk.patchTasksRead.mockReturnValue(update.promise)
		const wrapper = mountRow()

		wrapper.getComponent({name: 'FancyCheckbox'}).vm.$emit('update:modelValue', false)
		await flushPromises()

		expect(sdk.patchTasksRead).toHaveBeenCalledWith({
			path: {task: 7},
			body: [{op: 'add', path: '/done', value: false}],
		})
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

	it('restores repeating task dates, reminders, and description on undo without sending title', async () => {
		vi.useFakeTimers()
		const repeatingTask = {
			id: 8,
			project_id: 1,
			title: 'Weekly review',
			done: false,
			repeat_after: 86400,
			due_date: '2026-01-01T10:00:00Z',
			start_date: '2026-01-01T09:00:00Z',
			end_date: '2026-01-01T11:00:00Z',
			reminders: [{reminder: '2026-01-01T09:30:00Z', relative_period: 0, relative_to: ''}],
			description: '<p>Checklist</p>',
		} as ITask
		sdk.patchTasksRead.mockResolvedValue({data: {...repeatingTask, due_date: '2026-01-02T10:00:00Z'}})

		const wrapper = shallowMount(SingleTaskInProject, {
			props: {theTask: repeatingTask},
			global: globalOptions(),
		})

		wrapper.getComponent({name: 'FancyCheckbox'}).vm.$emit('update:modelValue', true)
		await flushPromises()

		expect(sdk.patchTasksRead).toHaveBeenCalledWith({
			path: {task: 8},
			body: [{op: 'add', path: '/done', value: true}],
		})

		vi.advanceTimersByTime(300)
		await flushPromises()

		const undoAction = message.success.mock.calls[0]?.[1]?.[0] as {callback: () => void}
		expect(undoAction).toBeDefined()
		undoAction.callback()
		await flushPromises()

		const revertBody = sdk.patchTasksRead.mock.calls[1]![0].body as Array<{path: string, value: unknown}>
		expect(revertBody).toEqual([
			{op: 'add', path: '/description', value: '<p>Checklist</p>'},
			{op: 'add', path: '/done', value: false},
			{op: 'add', path: '/due_date', value: '2026-01-01T10:00:00Z'},
			{op: 'add', path: '/start_date', value: '2026-01-01T09:00:00Z'},
			{op: 'add', path: '/end_date', value: '2026-01-01T11:00:00Z'},
			{op: 'add', path: '/reminders', value: [{reminder: '2026-01-01T09:30:00Z', relative_period: 0, relative_to: ''}]},
		])
		vi.useRealTimers()
	})

	describe('subtask rendering', () => {
		function task(id: number, subtaskIds: number[] = []): ITask {
			return {
				id,
				project_id: 1,
				title: `Task ${id}`,
				done: false,
				is_favorite: false,
				related_tasks: {subtask: subtaskIds.map(subId => ({id: subId}))},
			} as ITask
		}

		function mountTree(tasks: ITask[]) {
			return mount(SingleTaskInProject, {
				props: {theTask: tasks[0], allTasks: tasks},
				global: globalOptions(),
			})
		}

		function renderedTaskIds(wrapper: ReturnType<typeof mountTree>) {
			return wrapper.findAll('[data-task-id]').map(el => Number(el.attributes('data-task-id')))
		}

		it('renders each task of a diamond graph a bounded number of times', () => {
			// Every task of a level is a subtask of every task of the level above.
			const levels = 4
			const width = 4
			const ids = Array.from({length: levels}, (_, level) =>
				Array.from({length: width}, (_, i) => 2 + level * width + i))
			const tasks = [
				task(1, ids[0]),
				...ids.flatMap((levelIds, level) => levelIds.map(id => task(id, ids[level + 1] ?? []))),
			]

			const rendered = renderedTaskIds(mountTree(tasks))

			expect(new Set(rendered)).toEqual(new Set(tasks.map(t => t.id)))
			const edgeCount = tasks.reduce((sum, t) => sum + (t.related_tasks?.subtask?.length ?? 0), 0)
			expect(rendered.length).toBeLessThanOrEqual(edgeCount + 1)
		})

		it('renders a plain tree completely', () => {
			const tasks = [
				task(1, [2, 3]),
				task(2, [4, 5]),
				task(3, [6]),
				task(4),
				task(5),
				task(6),
			]

			expect(renderedTaskIds(mountTree(tasks))).toEqual([1, 2, 4, 5, 3, 6])
		})

		it('stops nesting subtasks after five levels', () => {
			const tasks = Array.from({length: 10}, (_, i) => task(i + 1, i < 9 ? [i + 2] : []))

			expect(renderedTaskIds(mountTree(tasks))).toEqual([1, 2, 3, 4, 5, 6])
		})
	})
})
