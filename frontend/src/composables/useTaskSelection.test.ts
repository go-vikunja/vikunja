import {effectScope, ref} from 'vue'
import {describe, expect, it} from 'vitest'

import {useTaskSelection} from './useTaskSelection'

function setup(initial: number[]) {
	const ids = ref(initial)
	const selection = effectScope().run(() => useTaskSelection(ids))!
	return {
		ids,
		...selection,
	}
}

function click(modifiers: Partial<MouseEventInit> = {}) {
	return new MouseEvent('click', modifiers)
}

describe('useTaskSelection', () => {
	it('toggles single ids', () => {
		const s = setup([1, 2, 3])
		s.toggle(2)
		expect(s.selectedIds.value).toEqual([2])
		expect(s.isSelected(2)).toBe(true)
		expect(s.hasSelection.value).toBe(true)
		s.toggle(2)
		expect(s.hasSelection.value).toBe(false)
		expect(s.selectedIds.value).toEqual([])
	})

	it('selects a range from the anchor in both directions and adds to the selection', () => {
		const s = setup([1, 2, 3, 4, 5])
		s.toggle(4)
		s.handleClick(2, click({shiftKey: true}))
		expect(new Set(s.selectedIds.value)).toEqual(new Set([2, 3, 4]))
		s.toggle(5)
		s.handleClick(1, click({shiftKey: true}))
		expect(new Set(s.selectedIds.value)).toEqual(new Set([1, 2, 3, 4, 5]))
	})

	it('keeps the anchor across range selects', () => {
		const s = setup([1, 2, 3, 4, 5])
		s.toggle(1)
		s.handleClick(3, click({shiftKey: true}))
		s.handleClick(2, click({shiftKey: true}))
		expect(s.selectedIds.value).toEqual([1, 2, 3])
	})

	it('selects just the id and anchors without an anchor', () => {
		const s = setup([1, 2, 3, 4])
		s.handleClick(2, click({shiftKey: true}))
		expect(s.selectedIds.value).toEqual([2])
		s.handleClick(4, click({shiftKey: true}))
		expect(s.selectedIds.value).toEqual([2, 3, 4])
	})

	it('treats an anchor that is no longer rendered as no anchor', () => {
		const s = setup([1, 2, 3])
		s.toggle(1)
		s.ids.value = [2, 3, 4]
		s.handleClick(4, click({shiftKey: true}))
		expect(s.selectedIds.value).toEqual([4])
	})

	it('selects all and clears', () => {
		const s = setup([1, 2, 3])
		s.selectAll()
		expect(s.selectedIds.value).toEqual([1, 2, 3])
		s.clear()
		expect(s.hasSelection.value).toBe(false)
		s.handleClick(3, click({shiftKey: true}))
		expect(s.selectedIds.value).toEqual([3])
	})

	it('drops ids that leave orderedIds and keeps the rest', () => {
		const s = setup([1, 2, 3])
		s.selectAll()
		s.ids.value = [2, 3, 4]
		expect(s.selectedIds.value).toEqual([2, 3])
		expect(s.isSelected(1)).toBe(false)
	})

	describe('handleClick', () => {
		it('toggles on ctrl and meta', () => {
			const s = setup([1, 2])
			expect(s.handleClick(1, click({ctrlKey: true}))).toBe(true)
			expect(s.handleClick(2, click({metaKey: true}))).toBe(true)
			expect(s.selectedIds.value).toEqual([1, 2])
			s.handleClick(1, click({ctrlKey: true}))
			expect(s.selectedIds.value).toEqual([2])
		})
	})
})
