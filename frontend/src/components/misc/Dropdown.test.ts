import {afterEach, describe, expect, it} from 'vitest'
import {enableAutoUnmount, flushPromises, mount, type VueWrapper} from '@vue/test-utils'
import {h} from 'vue'

import Dropdown from './Dropdown.vue'

enableAutoUnmount(afterEach)

function mountDropdown() {
	return mount(Dropdown, {
		props: {triggerLabel: 'Options'},
		slots: {
			default: ({close}: {close: () => void}) => h('button', {class: 'item', onClick: close}, 'Item'),
		},
		attachTo: document.body,
		global: {stubs: {Icon: true, RouterLink: true}},
	})
}

function isOpen(wrapper: VueWrapper) {
	const item = wrapper.find('.dropdown-menu .item')
	expect(wrapper.get('.dropdown-trigger').attributes('aria-expanded')).toBe(String(item.exists() && item.isVisible()))
	return item.exists() && item.isVisible()
}

describe('Dropdown', () => {
	it('opens and closes with its trigger', async () => {
		const wrapper = mountDropdown()
		const trigger = wrapper.get('.dropdown-trigger')
		expect(trigger.attributes('aria-label')).toBe('Options')
		expect(isOpen(wrapper)).toBe(false)

		await trigger.trigger('click')
		expect(isOpen(wrapper)).toBe(true)

		await trigger.trigger('click')
		expect(isOpen(wrapper)).toBe(false)
	})

	it('closes when its content asks for it', async () => {
		const wrapper = mountDropdown()
		await wrapper.get('.dropdown-trigger').trigger('click')

		await wrapper.get('.item').trigger('click')
		expect(isOpen(wrapper)).toBe(false)
	})

	it('closes on an outside click and tells its parent', async () => {
		const wrapper = mountDropdown()
		await wrapper.get('.dropdown-trigger').trigger('click')

		// onClickOutside skips clicks in the same tick as the one before.
		await new Promise(resolve => setTimeout(resolve))
		document.body.dispatchEvent(new Event('click', {bubbles: true}))
		await flushPromises()
		expect(isOpen(wrapper)).toBe(false)
		expect(wrapper.emitted('close')).toHaveLength(1)
	})

	it('closes on Escape', async () => {
		const wrapper = mountDropdown()
		await wrapper.get('.dropdown-trigger').trigger('click')

		await wrapper.get('.item').trigger('keydown', {key: 'Escape'})
		await flushPromises()
		expect(isOpen(wrapper)).toBe(false)
	})
})
