import {beforeEach, expect, it, vi} from 'vitest'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import {flushPromises, shallowMount} from '@vue/test-utils'

const sdk = vi.hoisted(() => ({patchTasksRead: vi.fn()}))
vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({error: vi.fn(), success: vi.fn()}))
vi.mock('vue-router', async importOriginal => ({
	...await importOriginal<typeof import('vue-router')>(),
	useRouter: () => ({}),
}))
vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

import Heading from './Heading.vue'

const task = (title: string, id = 1) => ({
	id,
	title,
	hex_color: '',
})

function mountHeading() {
	const wrapper = shallowMount(Heading, {
		props: {
			task: task('Original'),
			canWrite: true,
			hasClose: false,
		},
		global: {
			plugins: [[VueQueryPlugin, {queryClient: new QueryClient()}]],
			mocks: {$t: (key: string) => key},
			stubs: {Icon: true},
		},
	})
	const title = wrapper.get('h1')
	return {
		wrapper,
		title,
		type: async (text: string) => {
			title.element.textContent = text
			await title.trigger('input')
		},
	}
}

beforeEach(() => vi.resetAllMocks())

it('follows a title changed elsewhere', async () => {
	const {wrapper, title} = mountHeading()
	await wrapper.setProps({task: task('Remote')})
	expect(title.text()).toBe('Remote')
	await title.trigger('blur')
	expect(sdk.patchTasksRead).not.toHaveBeenCalled()
})

it('keeps the title being typed when it changes elsewhere, and saves it', async () => {
	sdk.patchTasksRead.mockResolvedValue({data: task('Mine')})
	const {wrapper, title, type} = mountHeading()
	await type('Mine')
	await wrapper.setProps({task: task('Remote')})
	expect(title.text()).toBe('Mine')
	await title.trigger('blur')
	await flushPromises()
	expect(sdk.patchTasksRead).toHaveBeenCalledWith(expect.objectContaining({
		body: [{
			op: 'add',
			path: '/title',
			value: 'Mine',
		}],
	}))
})

it('shows the remote title once the edit is cancelled or undone', async () => {
	const {wrapper, title, type} = mountHeading()
	await type('Mine')
	await wrapper.setProps({task: task('Remote')})
	await title.trigger('keydown', {key: 'Escape'})
	expect(title.text()).toBe('Remote')

	await type('Mine again')
	await wrapper.setProps({task: task('Remote again')})
	await type('Remote')
	expect(title.text()).toBe('Remote again')
	await title.trigger('blur')
	expect(sdk.patchTasksRead).not.toHaveBeenCalled()
})

it('drops an unsaved title when another task opens', async () => {
	const {wrapper, title, type} = mountHeading()
	await type('Mine')
	await wrapper.setProps({task: task('Other', 2)})
	expect(title.text()).toBe('Other')
})
