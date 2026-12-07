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
vi.mock('vue-i18n', async importOriginal => ({
	...(await importOriginal<typeof import('vue-i18n')>()),
	useI18n: () => ({t: (key: string) => key}),
}))

import Editor from '@/components/input/AsyncEditor'
import Description from './Description.vue'

describe('Description', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
		sdk.patchTasksRead.mockReset()
	})

	it('patches only the description field when saving', async () => {
		const task = {
			id: 12,
			project_id: 1,
			title: 'Keep title',
			description: '<p>Old body</p>',
			done: false,
			priority: 2,
		} as ITask
		sdk.patchTasksRead.mockResolvedValue({data: {...task, description: '<p>New body</p>'}})

		const router = createRouter({
			history: createMemoryHistory(),
			routes: [{path: '/', component: {render: () => null}}],
		})
		const wrapper = shallowMount(Description, {
			props: {modelValue: task, canWrite: true},
			global: {
				plugins: [createPinia(), router, [VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}]],
				mocks: {$t: (key: string) => key},
				stubs: {Icon: true},
			},
		})

		const editor = wrapper.getComponent(Editor)
		editor.vm.$emit('update:modelValue', '<p>New body</p>')
		editor.vm.$emit('save')
		await flushPromises()

		expect(sdk.patchTasksRead).toHaveBeenCalledOnce()
		expect(sdk.patchTasksRead).toHaveBeenCalledWith({
			path: {task: 12},
			body: [{op: 'add', path: '/description', value: '<p>New body</p>'}],
		})
	})
})
