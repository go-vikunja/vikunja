import {afterEach, describe, expect, it, vi} from 'vitest'
import {flushPromises, mount} from '@vue/test-utils'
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

import Description, {type TaskDescriptionEditor} from './Description.vue'

function exposed(wrapper: {vm: object}) {
	return wrapper.vm as TaskDescriptionEditor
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

describe('Description parent save', () => {
	afterEach(() => {
		vi.useRealTimers()
		updateTask.mutateAsync.mockReset()
	})

	it('drops the debounced save once the parent has persisted the same HTML', async () => {
		const wrapper = await mountDescription()
		vi.useFakeTimers()
		await wrapper.findComponent({name: 'Editor'}).vm.$emit('update:modelValue', '<p>New</p>')

		expect(exposed(wrapper).descriptionForSave()).toBe('<p>New</p>')
		await vi.advanceTimersByTimeAsync(5000)
		expect(updateTask.mutateAsync).not.toHaveBeenCalled()

		exposed(wrapper).markDescriptionSaved('<p>New</p>')
		await vi.advanceTimersByTimeAsync(5000)
		expect(updateTask.mutateAsync).not.toHaveBeenCalled()
		wrapper.unmount()
	})

	it('schedules another save when the parent save fails or the editor moved on', async () => {
		updateTask.mutateAsync.mockResolvedValue({id: 1, description: '<p>Newer</p>'})
		const wrapper = await mountDescription()
		vi.useFakeTimers()
		const editor = wrapper.findComponent({name: 'Editor'})
		await editor.vm.$emit('update:modelValue', '<p>New</p>')
		exposed(wrapper).descriptionForSave()

		exposed(wrapper).markDescriptionSaveFailed()
		await vi.advanceTimersByTimeAsync(4999)
		expect(updateTask.mutateAsync).not.toHaveBeenCalled()
		await vi.advanceTimersByTimeAsync(1)
		await flushPromises()
		expect(updateTask.mutateAsync).toHaveBeenCalledWith(expect.objectContaining({
			description: '<p>New</p>',
		}))

		updateTask.mutateAsync.mockClear()
		await editor.vm.$emit('update:modelValue', '<p>Newer</p>')
		exposed(wrapper).descriptionForSave()
		exposed(wrapper).markDescriptionSaved('<p>New</p>')
		await vi.advanceTimersByTimeAsync(5000)
		await flushPromises()
		expect(updateTask.mutateAsync).toHaveBeenCalledWith(expect.objectContaining({
			description: '<p>Newer</p>',
		}))
		wrapper.unmount()
	})
})
