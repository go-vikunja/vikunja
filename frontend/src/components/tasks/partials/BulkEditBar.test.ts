import {describe, it, expect, vi, beforeEach} from 'vitest'
import {mount, flushPromises} from '@vue/test-utils'
import {createPinia, setActivePinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import {defineComponent, h} from 'vue'

const sdk = vi.hoisted(() => ({
	tasksBulkUpdate: vi.fn(),
}))
const message = vi.hoisted(() => ({
	error: vi.fn(),
	success: vi.fn(),
}))

vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => message)
vi.mock('vue-i18n', async importOriginal => ({
	...(await importOriginal<typeof import('vue-i18n')>()),
	useI18n: () => ({t: (key: string) => key}),
}))

import BulkEditBar from './BulkEditBar.vue'
import XButton from '@/components/input/Button.vue'

function emitterStub(name: string) {
	return defineComponent({
		name,
		emits: ['update:modelValue', 'confirm'],
		setup: () => () => h('div', {class: name}),
	})
}

function mountBar(taskIds = [1, 2]) {
	return mount(BulkEditBar, {
		props: {
			taskIds,
			allSelected: false,
			projectId: 3,
		},
		attachTo: document.body,
		global: {
			plugins: [
				createPinia(),
				[VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}],
			] as never[],
			components: {XButton},
			directives: {tooltip: {}},
			mocks: {$t: (key: string) => key},
			stubs: {
				Icon: true,
				DatepickerPanel: emitterStub('DatepickerPanel'),
				EditAssignees: emitterStub('EditAssignees'),
				ProjectSearch: emitterStub('ProjectSearch'),
			},
		},
	})
}

async function openPopup(wrapper: ReturnType<typeof mountBar>, label: string) {
	const trigger = wrapper.findAll('button').find(button => button.text() === label)
	await trigger!.trigger('click')
}

function sentBody() {
	return sdk.tasksBulkUpdate.mock.calls[0][0].body
}

describe('BulkEditBar', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
		sdk.tasksBulkUpdate.mockReset()
		sdk.tasksBulkUpdate.mockResolvedValue({data: {tasks: []}})
		message.error.mockReset()
		message.success.mockReset()
		document.body.innerHTML = ''
	})

	it('marks the selected tasks done and keeps the selection', async () => {
		const wrapper = mountBar()

		await wrapper.findAll('button').find(button => button.text() === 'task.bulkEdit.markDone')!.trigger('click')
		await flushPromises()

		expect(sentBody()).toEqual({
			task_ids: [1, 2],
			fields: ['done'],
			values: {done: true},
		})
		expect(wrapper.emitted('clear')).toBeUndefined()
	})

	it('clears due dates when the picker is confirmed without a date', async () => {
		const wrapper = mountBar()

		await openPopup(wrapper, 'task.detail.properties.dueDate')
		wrapper.getComponent({name: 'DatepickerPanel'}).vm.$emit('confirm')
		await flushPromises()

		expect(sentBody()).toEqual({
			task_ids: [1, 2],
			fields: ['due_date'],
			values: {due_date: '0001-01-01T00:00:00Z'},
		})
	})

	it('sets the picked due date', async () => {
		const wrapper = mountBar()
		const date = new Date('2026-12-24T12:00:00Z')

		await openPopup(wrapper, 'task.detail.properties.dueDate')
		const panel = wrapper.getComponent({name: 'DatepickerPanel'})
		panel.vm.$emit('update:modelValue', date)
		await flushPromises()
		panel.vm.$emit('confirm')
		await flushPromises()

		expect(sentBody().values).toEqual({due_date: date.toISOString()})
	})

	it('replaces the assignees with the picked list', async () => {
		const wrapper = mountBar()
		const user = {id: 9, username: 'jane'}

		await openPopup(wrapper, 'task.bulkEdit.replaceAssignees')
		wrapper.getComponent({name: 'EditAssignees'}).vm.$emit('update:modelValue', [user])
		await flushPromises()
		await wrapper.get('form').trigger('submit')
		await flushPromises()

		expect(sentBody()).toEqual({
			task_ids: [1, 2],
			fields: ['assignees'],
			values: {assignees: [user]},
		})
	})

	it('moves the tasks and clears the selection', async () => {
		const wrapper = mountBar()

		await openPopup(wrapper, 'task.detail.actions.moveProject')
		wrapper.getComponent({name: 'ProjectSearch'}).vm.$emit('update:modelValue', {id: 5, title: 'Elsewhere'})
		await flushPromises()

		expect(sentBody()).toEqual({
			task_ids: [1, 2],
			fields: ['project_id'],
			values: {project_id: 5},
		})
		expect(wrapper.emitted('clear')).toHaveLength(1)
	})

	it('keeps tasks selected after the move started when the move succeeds', async () => {
		let resolve!: (value: unknown) => void
		sdk.tasksBulkUpdate.mockReturnValue(new Promise(done => resolve = done))
		const wrapper = mountBar()

		await openPopup(wrapper, 'task.detail.actions.moveProject')
		wrapper.getComponent({name: 'ProjectSearch'}).vm.$emit('update:modelValue', {id: 5, title: 'Elsewhere'})
		await flushPromises()
		await wrapper.setProps({taskIds: [1, 2, 4]})
		resolve({data: {tasks: []}})
		await flushPromises()

		expect(wrapper.emitted('clear')).toBeUndefined()
	})

	it('keeps the selection and reports the error when the update is rejected', async () => {
		sdk.tasksBulkUpdate.mockRejectedValue({status: 403, detail: 'Forbidden'})
		const wrapper = mountBar()

		await openPopup(wrapper, 'task.detail.actions.moveProject')
		wrapper.getComponent({name: 'ProjectSearch'}).vm.$emit('update:modelValue', {id: 5, title: 'Elsewhere'})
		await flushPromises()

		expect(message.error).toHaveBeenCalled()
		expect(message.success).not.toHaveBeenCalledWith(expect.objectContaining({message: 'task.bulkEdit.success'}))
		expect(wrapper.emitted('clear')).toBeUndefined()
	})

	it('clears the selection on Escape unless a popup is open', async () => {
		const wrapper = mountBar()

		await openPopup(wrapper, 'task.attributes.priority')
		document.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape'}))
		expect(wrapper.emitted('clear')).toBeUndefined()

		await openPopup(wrapper, 'task.attributes.priority')
		document.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape'}))
		expect(wrapper.emitted('clear')).toHaveLength(1)
	})
})
