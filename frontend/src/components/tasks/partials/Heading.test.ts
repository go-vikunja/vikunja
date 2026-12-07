import {beforeEach, describe, expect, it, vi} from 'vitest'
import {flushPromises, shallowMount} from '@vue/test-utils'
import {createPinia, setActivePinia} from 'pinia'
import {createMemoryHistory, createRouter} from 'vue-router'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'

import type {Task as ITask} from '@/client/generated'

const sdk = vi.hoisted(() => ({
	patchTasksRead: vi.fn(),
}))

vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({error: vi.fn(), success: vi.fn()}))
vi.mock('vue-i18n', async importOriginal => ({
	...(await importOriginal<typeof import('vue-i18n')>()),
	useI18n: () => ({t: (key: string) => key}),
}))

import Heading from './Heading.vue'

describe('Heading', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
		sdk.patchTasksRead.mockReset()
	})

	it('patches only the title field when saving a title edit', async () => {
		const task = {
			id: 11,
			project_id: 1,
			title: 'Old title',
			description: '<p>Keep me</p>',
			done: false,
			priority: 2,
		} as ITask
		sdk.patchTasksRead.mockResolvedValue({data: {...task, title: 'New title'}})

		const router = createRouter({
			history: createMemoryHistory(),
			routes: [{path: '/tasks/:id', name: 'task.detail', component: {render: () => null}}],
		})
		const wrapper = shallowMount(Heading, {
			props: {task, canWrite: true, hasClose: false},
			global: {
				plugins: [createPinia(), router, [VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}]],
				mocks: {$t: (key: string) => key},
			},
		})

		const titleEl = wrapper.get('h1')
		titleEl.element.textContent = 'New title'
		await titleEl.trigger('blur')
		await flushPromises()

		expect(sdk.patchTasksRead).toHaveBeenCalledOnce()
		expect(sdk.patchTasksRead).toHaveBeenCalledWith({
			path: {task: 11},
			body: [{op: 'add', path: '/title', value: 'New title'}],
		})
	})
})
