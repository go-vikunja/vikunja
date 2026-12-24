import {describe, it, expect, beforeEach, afterEach, vi, type MockInstance} from 'vitest'
import {mount, flushPromises} from '@vue/test-utils'
import {nextTick} from 'vue'
import Dropdown from './Dropdown.vue'
import Modal from './Modal.vue'

const globalMocks = {
	global: {
		mocks: {
			$t: (key: string) => key,
		},
	},
}

let showModalSpy: MockInstance<HTMLDialogElement['showModal']>

beforeEach(() => {
	showModalSpy = vi.spyOn(HTMLDialogElement.prototype, 'showModal')
})

afterEach(() => {
	showModalSpy.mockRestore()
	document.body.innerHTML = ''
})

describe('Modal.vue — open race condition (#2590)', () => {

	it('calls showModal synchronously with the render flush, not via a deferred nextTick (#2590)', async () => {
		// A showModal() deferred with nextTick can run before the <dialog> mounts.
		const wrapper = mount(Modal, {
			...globalMocks,
			attachTo: document.body,
			props: {enabled: false},
			slots: {default: '<p class="test-body">hi</p>'},
		})
		expect(document.querySelector('dialog.modal-dialog')).toBeNull()

		// Exactly one render flush, no flushPromises.
		wrapper.setProps({enabled: true})
		await nextTick()

		const dialog = document.querySelector('dialog.modal-dialog') as HTMLDialogElement | null
		expect(dialog).not.toBeNull()
		expect(showModalSpy).toHaveBeenCalledTimes(1)
		expect(showModalSpy.mock.instances[0]).toBe(dialog)
		expect(dialog!.hasAttribute('open')).toBe(true)

		wrapper.unmount()
	})

	it('calls showModal on the exact dialog element that is mounted (race regression)', async () => {
		const wrapper = mount(Modal, {
			...globalMocks,
			attachTo: document.body,
			props: {enabled: true},
			slots: {default: '<p class="test-body">hi</p>'},
		})
		await flushPromises()
		await nextTick()

		const dialog = document.querySelector('dialog.modal-dialog') as HTMLDialogElement | null
		expect(dialog).not.toBeNull()
		expect(dialog!.hasAttribute('open')).toBe(true)
		expect(showModalSpy).toHaveBeenCalled()
		expect(showModalSpy.mock.instances[0]).toBe(dialog)

		wrapper.unmount()
	})

	it('closes the dialog when enabled flips true → false', async () => {
		const wrapper = mount(Modal, {
			...globalMocks,
			attachTo: document.body,
			props: {enabled: true},
			slots: {default: '<p class="test-body">hi</p>'},
		})
		await flushPromises()
		await nextTick()

		// Sanity: open.
		expect(document.querySelector('dialog.modal-dialog')?.hasAttribute('open')).toBe(true)

		await wrapper.setProps({enabled: false})
		// Wait past the 150ms closeTimer (real timers — fake timers interact
		// badly with Vue's scheduler).
		await new Promise(resolve => setTimeout(resolve, 200))
		await flushPromises()
		await nextTick()

		expect(document.querySelector('dialog.modal-dialog')).toBeNull()

		wrapper.unmount()
	})

	it('does not open the dialog if enabled flips back to false before mount', async () => {
		// Regression guard: the dialogRef watcher fires once the <dialog>
		// element mounts. If props.enabled has flipped back to false by the
		// time the mount happens, the watcher must not call showModal().
		const wrapper = mount(Modal, {
			...globalMocks,
			attachTo: document.body,
			props: {enabled: false},
			slots: {default: '<p class="test-body">hi</p>'},
		})

		// Flip enabled true then false within the same tick, before the mount
		// flush can complete.
		wrapper.setProps({enabled: true})
		wrapper.setProps({enabled: false})
		await flushPromises()
		await nextTick()
		await new Promise(resolve => setTimeout(resolve, 200))
		await flushPromises()
		await nextTick()

		// showModal must not have been called — the final prop state is
		// disabled.
		expect(showModalSpy).not.toHaveBeenCalled()
		expect(document.querySelector('dialog.modal-dialog')).toBeNull()

		wrapper.unmount()
	})

	it('clears data-closing when re-opened mid-close transition', async () => {
		// Regression guard: if the user toggles enabled back to true while the
		// 150ms close transition is still in flight, the <dialog> is still
		// mounted and [open], so the dialogRef watcher does not re-fire. Make
		// sure openDialog() clears the leftover data-closing flag itself;
		// otherwise the dialog stays stuck at opacity 0.
		const wrapper = mount(Modal, {
			...globalMocks,
			attachTo: document.body,
			props: {enabled: true},
			slots: {default: '<p class="test-body">hi</p>'},
		})
		await flushPromises()
		await nextTick()

		const dialog = document.querySelector('dialog.modal-dialog') as HTMLDialogElement
		expect(dialog.hasAttribute('open')).toBe(true)

		// Start closing — this sets data-closing and schedules the unmount.
		await wrapper.setProps({enabled: false})
		await nextTick()
		expect(dialog.dataset.closing).toBe('')

		// Re-open well before the 150ms close timer fires.
		await wrapper.setProps({enabled: true})
		await nextTick()

		expect(dialog.dataset.closing).toBeUndefined()
		expect(dialog.hasAttribute('open')).toBe(true)

		wrapper.unmount()
	})
})

describe('Modal.vue — accessible name derivation', () => {
	it('labels the dialog via the rendered header slot when no default slot or aria-label is given', async () => {
		const wrapper = mount(Modal, {
			...globalMocks,
			attachTo: document.body,
			props: {enabled: true},
			slots: {header: '<span class="test-header">Delete this task</span>'},
		})
		await flushPromises()
		await nextTick()

		const dialog = document.querySelector('dialog.modal-dialog') as HTMLDialogElement
		const labelledBy = dialog.getAttribute('aria-labelledby')
		expect(labelledBy).toBeTruthy()

		const headerEl = document.getElementById(labelledBy!)
		expect(headerEl).not.toBeNull()
		expect(headerEl!.classList.contains('modal-header')).toBe(true)
		expect(headerEl!.textContent).toContain('Delete this task')

		wrapper.unmount()
	})

	it('omits aria-labelledby when an explicit aria-label attr is passed', async () => {
		const wrapper = mount(Modal, {
			...globalMocks,
			attachTo: document.body,
			attrs: {'aria-label': 'Confirm deletion'},
			props: {enabled: true},
			slots: {header: '<span class="test-header">Delete this task</span>'},
		})
		await flushPromises()
		await nextTick()

		const dialog = document.querySelector('dialog.modal-dialog') as HTMLDialogElement
		expect(dialog.hasAttribute('aria-labelledby')).toBe(false)

		wrapper.unmount()
	})

	it('omits aria-labelledby when default slot content is provided', async () => {
		const wrapper = mount(Modal, {
			...globalMocks,
			attachTo: document.body,
			props: {enabled: true},
			slots: {default: '<p class="test-body">hi</p>'},
		})
		await flushPromises()
		await nextTick()

		const dialog = document.querySelector('dialog.modal-dialog') as HTMLDialogElement
		expect(dialog.hasAttribute('aria-labelledby')).toBe(false)

		wrapper.unmount()
	})
})

describe('Modal.vue — focus restoration', () => {
	it('restores focus to the trigger when the modal is unmounted without a close transition', async () => {
		const trigger = document.createElement('button')
		document.body.append(trigger)
		trigger.focus()

		const wrapper = mount(Modal, {
			...globalMocks,
			attachTo: document.body,
			props: {enabled: true},
			slots: {default: '<p class="test-body">hi</p>'},
		})
		await flushPromises()
		await nextTick()

		const dialog = document.querySelector('dialog.modal-dialog') as HTMLDialogElement
		expect(dialog.hasAttribute('open')).toBe(true)

		// The browser moves focus into the top layer when the dialog opens and
		// makes everything outside it inert; happy-dom does neither, so emulate
		// both — without that, a focus() issued before dialog.close() would
		// wrongly appear to work here.
		const realFocus = HTMLElement.prototype.focus
		trigger.blur()
		const focusSpy = vi.spyOn(HTMLElement.prototype, 'focus')
			.mockImplementation(function (this: HTMLElement, options?: FocusOptions) {
				const topLayer = document.querySelector('dialog[open]')
				if (topLayer && !topLayer.contains(this)) return
				realFocus.call(this, options)
			})

		// v-if teardown (Popup's sheet): no closeDialog(), straight to unmount.
		wrapper.unmount()
		focusSpy.mockRestore()

		expect(document.activeElement).toBe(trigger)
	})

	it('restores focus to the button of the menu the modal was opened from', async () => {
		const menu = mount(Dropdown, {
			attachTo: document.body,
			slots: {default: '<button class="item">Delete</button>'},
			global: {stubs: {Icon: true}},
		})
		const trigger = menu.get('.dropdown-trigger')
		await trigger.trigger('click')
		menu.get<HTMLElement>('.item').element.focus()

		const wrapper = mount(Modal, {
			...globalMocks,
			attachTo: document.body,
			props: {enabled: true},
			slots: {default: '<p class="test-body">hi</p>'},
		})
		await flushPromises()

		// Browsers close the menu when the dialog opens, happy-dom does not.
		await trigger.trigger('click')
		expect(menu.find('.item').exists()).toBe(false)

		wrapper.unmount()
		expect(document.activeElement).toBe(trigger.element)

		menu.unmount()
	})
})

describe('Modal.vue — nested body scroll lock', () => {
	it('keeps the page locked while an outer modal is still open', async () => {
		const outer = mount(Modal, {
			...globalMocks,
			attachTo: document.body,
			props: {enabled: true},
			slots: {default: '<p class="outer-body">outer</p>'},
		})
		const inner = mount(Modal, {
			...globalMocks,
			attachTo: document.body,
			props: {enabled: true},
			slots: {default: '<p class="inner-body">inner</p>'},
		})
		await flushPromises()
		await nextTick()

		expect(document.body.style.overflow).toBe('hidden')

		await inner.setProps({enabled: false})
		await new Promise(resolve => setTimeout(resolve, 200))
		await flushPromises()

		expect(document.body.style.overflow).toBe('hidden')

		await outer.setProps({enabled: false})
		await new Promise(resolve => setTimeout(resolve, 200))
		await flushPromises()

		expect(document.body.style.overflow).toBe('')

		inner.unmount()
		outer.unmount()
		expect(document.body.style.overflow).toBe('')
	})

	it('keeps the page locked when an inner modal is unmounted instead of closed', async () => {
		const outer = mount(Modal, {
			...globalMocks,
			attachTo: document.body,
			props: {enabled: true},
			slots: {default: '<p class="outer-body">outer</p>'},
		})
		const inner = mount(Modal, {
			...globalMocks,
			attachTo: document.body,
			props: {enabled: true},
			slots: {default: '<p class="inner-body">inner</p>'},
		})
		await flushPromises()
		await nextTick()

		inner.unmount()
		expect(document.body.style.overflow).toBe('hidden')

		outer.unmount()
		expect(document.body.style.overflow).toBe('')
	})
})
