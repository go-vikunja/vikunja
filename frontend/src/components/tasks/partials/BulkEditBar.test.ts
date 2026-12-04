import {describe, it, expect, vi, beforeEach} from 'vitest'
import {mount, flushPromises} from '@vue/test-utils'
import {createPinia, setActivePinia} from 'pinia'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import {defineComponent, h, nextTick} from 'vue'

const sdk = vi.hoisted(() => ({
	tasksBulkUpdate: vi.fn(),
}))

vi.mock('@/client/generated', () => sdk)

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
				ProjectSearch: emitterStub('ProjectSearch'),
			},
		},
	})
}

async function openPopup(label: string) {
	const trigger = [...document.querySelectorAll('button')].find(button => button.textContent?.trim() === label)
	trigger!.click()
	await nextTick()
}

describe('BulkEditBar', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
		sdk.tasksBulkUpdate.mockReset()
		sdk.tasksBulkUpdate.mockResolvedValue({data: {tasks: []}})
		document.body.innerHTML = '<div id="bottom-banners-actions"></div>'
	})

	it('keeps the selection when a move fails', async () => {
		sdk.tasksBulkUpdate.mockRejectedValue({status: 403, detail: 'Forbidden'})
		const wrapper = mountBar()

		await openPopup('task.detail.actions.moveProject')
		wrapper.getComponent({name: 'ProjectSearch'}).vm.$emit('update:modelValue', {id: 5, title: 'Elsewhere'})
		await flushPromises()

		expect(wrapper.emitted('clear')).toBeUndefined()
	})

	it('keeps the selection on Escape while a popup is open', async () => {
		const wrapper = mountBar()

		await openPopup('task.attributes.priority')
		document.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true}))
		expect(wrapper.emitted('clear')).toBeUndefined()
	})
})
