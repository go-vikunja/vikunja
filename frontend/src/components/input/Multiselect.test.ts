import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {mount, type VueWrapper} from '@vue/test-utils'
import {nextTick} from 'vue'
import Multiselect from './Multiselect.vue'

const searchResults = [
	{title: 'Alpha'},
	{title: 'Beta'},
]

function mountMultiselect(props: Record<string, unknown> = {}) {
	return mount(Multiselect, {
		attachTo: document.body,
		props: {
			modelValue: [],
			searchResults,
			multiple: true,
			label: 'title',
			placeholder: 'Type to search',
			createPlaceholder: 'create',
			selectPlaceholder: 'select',
			...props,
		},
		global: {
			mocks: {$t: (key: string) => key},
		},
	})
}

// Types into the input and advances past the search debounce + focus timeouts so the result list renders.
async function openResults(wrapper: VueWrapper) {
	const input = wrapper.find('input[role="combobox"]')
	await input.setValue('a')
	await input.trigger('keyup')
	vi.advanceTimersByTime(300)
	await nextTick()
	return input
}

function dispatchEscape(el: Element) {
	const event = new KeyboardEvent('keydown', {key: 'Escape', bubbles: true, cancelable: true})
	const preventDefault = vi.spyOn(event, 'preventDefault')
	const stopPropagation = vi.spyOn(event, 'stopPropagation')
	el.dispatchEvent(event)
	return {event, preventDefault, stopPropagation}
}

describe('Multiselect.vue — combobox Escape semantics', () => {
	beforeEach(() => {
		vi.useFakeTimers()
	})

	afterEach(() => {
		vi.useRealTimers()
		document.body.innerHTML = ''
	})

	it('Escape on the input closes the open list and stops the event, and it stays closed', async () => {
		const wrapper = mountMultiselect()
		const input = await openResults(wrapper)
		expect(wrapper.find('[role="listbox"]').exists()).toBe(true)

		const {preventDefault, stopPropagation} = dispatchEscape(input.element)
		await nextTick()

		expect(wrapper.find('[role="listbox"]').exists()).toBe(false)
		expect(input.attributes('aria-expanded')).toBe('false')
		expect(preventDefault).toHaveBeenCalled()
		expect(stopPropagation).toHaveBeenCalled()

		// The keyup of the same Escape must not re-trigger a search, and the focus
		// timeout must not reopen the list.
		await input.trigger('keyup', {key: 'Escape'})
		vi.advanceTimersByTime(300)
		await nextTick()
		expect(wrapper.find('[role="listbox"]').exists()).toBe(false)

		wrapper.unmount()
	})

	it('Escape on a focused result option closes the list, refocuses the input, and it stays closed', async () => {
		const wrapper = mountMultiselect()
		const input = await openResults(wrapper)

		const option = wrapper.find('[role="option"]').element as HTMLElement
		option.focus()
		expect(document.activeElement).toBe(option)

		dispatchEscape(option)
		await nextTick()

		expect(wrapper.find('[role="listbox"]').exists()).toBe(false)
		expect(document.activeElement).toBe(input.element)

		// Regression: refocusing the input fires @focus, whose 10ms timeout would
		// otherwise reopen the just-closed list. suppressFocusOpen must prevent it.
		vi.advanceTimersByTime(300)
		await nextTick()
		expect(wrapper.find('[role="listbox"]').exists()).toBe(false)

		wrapper.unmount()
	})

	it('Escape on the input with the list closed lets the event through to ancestors', async () => {
		const wrapper = mountMultiselect()
		const input = wrapper.find('input[role="combobox"]')
		expect(wrapper.find('[role="listbox"]').exists()).toBe(false)

		const ancestorListener = vi.fn()
		document.addEventListener('keydown', ancestorListener)

		const {event, preventDefault, stopPropagation} = dispatchEscape(input.element)
		await nextTick()

		expect(preventDefault).not.toHaveBeenCalled()
		expect(stopPropagation).not.toHaveBeenCalled()
		expect(event.defaultPrevented).toBe(false)
		expect(ancestorListener).toHaveBeenCalledTimes(1)

		document.removeEventListener('keydown', ancestorListener)
		wrapper.unmount()
	})
})

describe('Multiselect.vue — focus after selecting', () => {
	beforeEach(() => {
		vi.useFakeTimers()
	})

	afterEach(() => {
		vi.useRealTimers()
		document.body.innerHTML = ''
	})

	// Browsers fire a click when Enter is pressed on a focused button.
	function activate(el: Element) {
		el.dispatchEvent(new MouseEvent('click', {bubbles: true, cancelable: true}))
	}

	it('keeps focus in the input after selecting an option with Enter', async () => {
		const wrapper = mountMultiselect()
		const input = await openResults(wrapper)

		const option = wrapper.find('[role="option"]').element as HTMLElement
		option.focus()

		activate(option)
		await nextTick()

		expect(wrapper.emitted('select')).toHaveLength(1)
		expect(document.activeElement).toBe(input.element)

		// The refocus must not reopen the list either.
		vi.advanceTimersByTime(300)
		await nextTick()
		expect(wrapper.find('[role="listbox"]').exists()).toBe(false)

		wrapper.unmount()
	})

	it('does not select twice from the keyup of the Enter that selected an option', async () => {
		const wrapper = mountMultiselect({searchResults: [{title: 'Alpha'}]})
		const input = await openResults(wrapper)

		const option = wrapper.find('[role="option"]').element as HTMLElement
		option.focus()
		activate(option)
		await nextTick()

		// Enter was pressed while the option had focus, so its keyup arrives at the input.
		await input.trigger('keyup', {key: 'Enter'})
		vi.advanceTimersByTime(300)
		await nextTick()

		expect(wrapper.emitted('select')).toHaveLength(1)
		// Only the search from typing, none from the trailing keyup.
		expect(wrapper.emitted('search')).toHaveLength(1)

		wrapper.unmount()
	})

	it('searches again on the next keystroke after a selection', async () => {
		const wrapper = mountMultiselect()
		const input = await openResults(wrapper)

		const option = wrapper.find('[role="option"]').element as HTMLElement
		option.focus()
		activate(option)
		await nextTick()
		await input.trigger('keyup', {key: 'Enter'})

		await input.setValue('b')
		await input.trigger('keydown', {key: 'b'})
		await input.trigger('keyup', {key: 'b'})
		vi.advanceTimersByTime(300)
		await nextTick()

		const searchEvents = wrapper.emitted('search') ?? []
		expect(searchEvents[searchEvents.length - 1]).toEqual(['b'])

		wrapper.unmount()
	})
})

describe('Multiselect.vue — multiple value stays an array', () => {
	beforeEach(() => {
		vi.useFakeTimers()
	})

	afterEach(() => {
		vi.useRealTimers()
		document.body.innerHTML = ''
	})

	function lastModelValue(wrapper: VueWrapper) {
		const events = wrapper.emitted('update:modelValue') ?? []
		return events[events.length - 1]?.[0]
	}

	// FRONTEND-OSS-2KA: the parent creates the item asynchronously, so a result can be clicked before modelValue syncs back.
	it('selects an option while a created item is still pending in the parent', async () => {
		const wrapper = mountMultiselect({creatable: true, searchResults: [{title: 'Alpha'}]})
		const input = wrapper.find('input[role="combobox"]')
		await input.setValue('New')
		await input.trigger('keyup')
		vi.advanceTimersByTime(300)
		await nextTick()

		await wrapper.find('.is-create-option').trigger('click')
		expect(wrapper.emitted('create')).toEqual([['New']])

		// A real keystroke's keydown clears the keyup guard set by refocusing after create.
		await input.setValue('a')
		await input.trigger('keydown', {key: 'a'})
		await input.trigger('keyup', {key: 'a'})
		vi.advanceTimersByTime(300)
		await nextTick()
		await wrapper.find('[role="option"]').trigger('click')

		expect(wrapper.emitted('select')).toEqual([[{title: 'Alpha'}]])
		expect(lastModelValue(wrapper)).toEqual([{title: 'Alpha'}])

		wrapper.unmount()
	})

	it('selects two options in a row before modelValue syncs back', async () => {
		const wrapper = mountMultiselect()
		await openResults(wrapper)

		const [alpha, beta] = wrapper.findAll('[role="option"]').map(o => o.element)
		alpha.dispatchEvent(new MouseEvent('click', {bubbles: true, cancelable: true}))
		beta.dispatchEvent(new MouseEvent('click', {bubbles: true, cancelable: true}))
		await nextTick()

		expect(wrapper.emitted('select')).toHaveLength(2)
		expect(lastModelValue(wrapper)).toEqual([{title: 'Alpha'}, {title: 'Beta'}])

		wrapper.unmount()
	})

	it('emits new arrays and leaves the one of the parent alone', async () => {
		const modelValue = [{title: 'Gamma'}]
		const wrapper = mountMultiselect({modelValue})
		await openResults(wrapper)

		await wrapper.find('[role="option"]').trigger('click')
		expect(lastModelValue(wrapper)).toEqual([{title: 'Gamma'}, {title: 'Alpha'}])

		await wrapper.find('.tag .delete').trigger('click')
		expect(lastModelValue(wrapper)).toEqual([{title: 'Alpha'}])

		expect(modelValue).toEqual([{title: 'Gamma'}])

		wrapper.unmount()
	})

	it('treats a null modelValue as no selection', async () => {
		const wrapper = mountMultiselect({modelValue: null})
		await openResults(wrapper)
		await wrapper.find('[role="option"]').trigger('click')

		expect(lastModelValue(wrapper)).toEqual([{title: 'Alpha'}])

		wrapper.unmount()
	})
})

describe('Multiselect.vue — creation-disabled hint', () => {
	beforeEach(() => {
		vi.useFakeTimers()
	})

	afterEach(() => {
		vi.useRealTimers()
		document.body.innerHTML = ''
	})

	function mountWithHint(props: Record<string, unknown>) {
		return mount(Multiselect, {
			attachTo: document.body,
			props: {
				modelValue: [],
				searchResults: [],
				multiple: true,
				label: 'title',
				creatable: false,
				createPlaceholder: 'create',
				selectPlaceholder: 'select',
				...props,
			},
			global: {mocks: {$t: (key: string) => key}},
		})
	}

	it('shows a non-interactive hint row when creation is disabled and nothing matches', async () => {
		const wrapper = mountWithHint({creationDisabledMessage: 'cannot create here'})
		await openResults(wrapper)

		const hint = wrapper.find('.search-result-hint')
		expect(hint.exists()).toBe(true)
		expect(hint.text()).toBe('cannot create here')
		// Must not be keyboard-selectable: a plain div, not a focusable option button, and no tabindex.
		expect(hint.element.tagName).toBe('DIV')
		expect(hint.attributes('aria-disabled')).toBe('true')
		expect(hint.element.hasAttribute('tabindex')).toBe(false)

		wrapper.unmount()
	})

	it('does not show the hint row without a creationDisabledMessage', async () => {
		const wrapper = mountWithHint({})
		await openResults(wrapper)

		expect(wrapper.find('.search-result-hint').exists()).toBe(false)
		expect(wrapper.find('[role="listbox"]').exists()).toBe(false)

		wrapper.unmount()
	})

	it('hides the hint row when the query exactly matches an existing option', async () => {
		const wrapper = mountWithHint({
			searchResults: [{title: 'Alpha'}],
			creationDisabledMessage: 'cannot create here',
		})
		const input = wrapper.find('input[role="combobox"]')
		await input.setValue('Alpha')
		await input.trigger('keyup')
		vi.advanceTimersByTime(300)
		await nextTick()

		expect(wrapper.find('.search-result-hint').exists()).toBe(false)

		wrapper.unmount()
	})
})

describe('Multiselect.vue — capped results hint', () => {
	beforeEach(() => {
		vi.useFakeTimers()
	})

	afterEach(() => {
		vi.useRealTimers()
		document.body.innerHTML = ''
	})

	function mountWithTotal(totalResults?: number, props: Record<string, unknown> = {}) {
		return mount(Multiselect, {
			attachTo: document.body,
			props: {
				modelValue: null,
				searchResults,
				label: 'title',
				createPlaceholder: 'create',
				selectPlaceholder: 'select',
				totalResults,
				...props,
			},
			global: {
				mocks: {$t: (key: string, params?: Record<string, unknown>) => `${key} ${JSON.stringify(params)}`},
			},
		})
	}

	it('shows a non-selectable hint with the counts when the total exceeds the results', async () => {
		const wrapper = mountWithTotal(57)
		await openResults(wrapper)

		const hint = wrapper.find('[role="listbox"] .search-result-hint')
		expect(hint.text()).toBe('input.multiselect.moreResultsHint {"shown":2,"total":57}')
		expect(hint.attributes('aria-disabled')).toBe('true')
		expect(hint.element.hasAttribute('tabindex')).toBe(false)

		wrapper.unmount()
	})

	it('does not show the hint when every match is listed', async () => {
		const wrapper = mountWithTotal(2)
		await openResults(wrapper)

		expect(wrapper.find('[role="listbox"]').exists()).toBe(true)
		expect(wrapper.find('.search-result-hint').exists()).toBe(false)

		wrapper.unmount()
	})

	it('does not show the hint without results', async () => {
		const wrapper = mountWithTotal(57, {
			searchResults: [],
			creationDisabledMessage: 'cannot create here',
		})
		await openResults(wrapper)

		expect(wrapper.find('[role="listbox"]').text()).toBe('cannot create here')

		wrapper.unmount()
	})
})

describe('Multiselect.vue — createPinned', () => {
	beforeEach(() => {
		vi.useFakeTimers()
	})

	afterEach(() => {
		vi.useRealTimers()
		document.body.innerHTML = ''
	})

	const duplicates = [{title: 'Alpha'}, {title: 'Alpha'}]

	async function typeQuery(wrapper: VueWrapper, value: string) {
		const input = wrapper.find('input[role="combobox"]')
		await input.setValue(value)
		await input.trigger('keyup')
		vi.advanceTimersByTime(300)
		await nextTick()
		return input
	}

	it('shows the pinned create option last even when the query matches an existing option exactly', async () => {
		const wrapper = mountMultiselect({creatable: true, createPinned: true, searchResults: duplicates})
		await typeQuery(wrapper, 'Alpha')

		const options = wrapper.findAll('[role="option"]')
		expect(options).toHaveLength(3)
		expect(options[2].classes()).toContain('is-create-option')
		expect(options[2].classes()).toContain('is-pinned')
		expect(wrapper.find('[role="listbox"]').classes()).toContain('has-pinned-create')

		wrapper.unmount()
	})

	it('hides the create option on an exact match without createPinned', async () => {
		const wrapper = mountMultiselect({creatable: true, searchResults: duplicates})
		await typeQuery(wrapper, 'Alpha')

		expect(wrapper.find('.is-create-option').exists()).toBe(false)

		wrapper.unmount()
	})

	it('does not pin the create option without createPinned', async () => {
		const wrapper = mountMultiselect({creatable: true, searchResults: duplicates})
		await typeQuery(wrapper, 'Alp')

		const options = wrapper.findAll('[role="option"]')
		expect(options[options.length - 1].classes()).toContain('is-create-option')
		expect(options[options.length - 1].classes()).not.toContain('is-pinned')
		expect(wrapper.find('[role="listbox"]').classes()).not.toContain('has-pinned-create')

		wrapper.unmount()
	})

	it('creates on Enter even when the query matches an existing option exactly', async () => {
		const wrapper = mountMultiselect({creatable: true, createPinned: true, searchResults: [{title: 'Alpha'}]})
		const input = await typeQuery(wrapper, 'Alpha')

		await input.trigger('keyup', {key: 'Enter'})

		expect(wrapper.emitted('create')).toEqual([['Alpha']])
		expect(wrapper.emitted('select')).toBeUndefined()

		wrapper.unmount()
	})

	it('ArrowDown moves from the input through the results to the create option', async () => {
		const wrapper = mountMultiselect({creatable: true, createPinned: true, searchResults: duplicates})
		const input = await typeQuery(wrapper, 'Alpha')
		const options = wrapper.findAll('[role="option"]')

		await input.trigger('keydown', {key: 'ArrowDown'})
		expect(document.activeElement).toBe(options[0].element)

		await options[0].trigger('keydown', {key: 'ArrowDown'})
		expect(document.activeElement).toBe(options[1].element)

		await options[1].trigger('keydown', {key: 'ArrowDown'})
		expect(document.activeElement).toBe(options[2].element)

		wrapper.unmount()
	})

	it('ArrowUp from the input jumps to the pinned create option', async () => {
		const wrapper = mountMultiselect({creatable: true, createPinned: true, searchResults: duplicates})
		const input = await typeQuery(wrapper, 'Alpha')

		await input.trigger('keydown', {key: 'ArrowUp'})
		expect(document.activeElement).toBe(wrapper.find('.is-create-option').element)

		await wrapper.find('.is-create-option').trigger('keydown', {key: 'ArrowUp'})
		expect(document.activeElement).toBe(wrapper.findAll('[role="option"]')[1].element)

		wrapper.unmount()
	})

	it('ArrowUp from the input keeps its default behavior without createPinned', async () => {
		const wrapper = mountMultiselect({creatable: true, searchResults: duplicates})
		const input = await typeQuery(wrapper, 'Alp')
		;(input.element as HTMLInputElement).focus()

		const event = new KeyboardEvent('keydown', {key: 'ArrowUp', bubbles: true, cancelable: true})
		input.element.dispatchEvent(event)

		expect(event.defaultPrevented).toBe(false)
		expect(document.activeElement).toBe(input.element)

		wrapper.unmount()
	})

	it('closes the list after selecting an existing option', async () => {
		const wrapper = mountMultiselect({creatable: true, createPinned: true, multiple: false, modelValue: null, searchResults: duplicates})
		await typeQuery(wrapper, 'Alpha')

		await wrapper.findAll('[role="option"]')[0].trigger('click')
		vi.advanceTimersByTime(300)
		await nextTick()

		expect(wrapper.emitted('select')).toEqual([[{title: 'Alpha'}]])
		expect(wrapper.find('[role="listbox"]').exists()).toBe(false)

		wrapper.unmount()
	})
})
