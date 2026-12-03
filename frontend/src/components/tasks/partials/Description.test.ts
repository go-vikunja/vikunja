import {afterEach, describe, expect, it, vi} from 'vitest'
import {mount} from '@vue/test-utils'
import {createMemoryHistory, createRouter} from 'vue-router'
import type {Task} from '@/client/generated'

const updateTask = vi.hoisted(() => ({mutateAsync: vi.fn()}))
vi.mock('@/client/queries/taskMutations', () => ({
	useUpdateTaskMutation: () => updateTask,
}))
vi.mock('@/client/queries/attachments', () => ({
	useUploadAttachmentsMutation: () => ({mutateAsync: vi.fn()}),
}))
vi.mock('@/components/input/AsyncEditor', () => ({
	default: {
		name: 'Editor',
		props: {modelValue: {type: String, default: ''}},
		emits: ['update:modelValue', 'save'],
		template: '<div />',
	},
}))
vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

import Description from './Description.vue'

function exposed(wrapper: {vm: object}) {
	return wrapper.vm as {save: () => Promise<void>}
}

async function mountDescription(description = '<p>Old</p>') {
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [{path: '/', component: {template: '<div />'}}],
	})
	await router.push('/')
	await router.isReady()
	return mount(Description, {
		props: {
			modelValue: {id: 1, project_id: 1, title: 'Task', description} as Task,
			canWrite: true,
		},
		global: {
			plugins: [router],
			stubs: {Icon: true},
			mocks: {$t: (key: string) => key},
		},
	})
}

describe('Description save', () => {
	afterEach(() => {
		vi.useRealTimers()
		updateTask.mutateAsync.mockReset()
	})

	it('saves immediately and cancels the debounce', async () => {
		updateTask.mutateAsync.mockResolvedValue({id: 1, description: '<p>New</p>'})
		const wrapper = await mountDescription()
		vi.useFakeTimers()
		await wrapper.findComponent({name: 'Editor'}).vm.$emit('update:modelValue', '<p>New</p>')

		await exposed(wrapper).save()
		expect(updateTask.mutateAsync).toHaveBeenCalledWith(expect.objectContaining({
			description: '<p>New</p>',
		}))

		updateTask.mutateAsync.mockClear()
		await vi.advanceTimersByTimeAsync(5000)
		expect(updateTask.mutateAsync).not.toHaveBeenCalled()
		wrapper.unmount()
	})
})
