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
		expect(s.count.value).toBe(0)
	})

	it('returns selected ids in rendered order', () => {
		const s = setup([1, 2, 3])
		s.toggle(3)
		s.toggle(1)
		expect(s.selectedIds.value).toEqual([1, 3])
	})

	it('selects a range from the anchor in both directions and adds to the selection', () => {
		const s = setup([1, 2, 3, 4, 5])
		s.toggle(4)
		s.selectRange(2)
		expect(s.selectedIds.value).toEqual([2, 3, 4])
		s.toggle(5)
		s.selectRange(1)
		expect(s.selectedIds.value).toEqual([1, 2, 3, 4, 5])
	})

	it('keeps the anchor across range selects', () => {
		const s = setup([1, 2, 3, 4, 5])
		s.toggle(1)
		s.selectRange(3)
		s.selectRange(2)
		expect(s.selectedIds.value).toEqual([1, 2, 3])
	})

	it('selects just the id and anchors without an anchor', () => {
		const s = setup([1, 2, 3, 4])
		s.selectRange(2)
		expect(s.selectedIds.value).toEqual([2])
		s.selectRange(4)
		expect(s.selectedIds.value).toEqual([2, 3, 4])
	})

	it('treats an anchor that is no longer rendered as no anchor', () => {
		const s = setup([1, 2, 3])
		s.toggle(1)
		s.ids.value = [2, 3, 4]
		s.selectRange(4)
		expect(s.selectedIds.value).toEqual([4])
	})

	it('selects all and clears', () => {
		const s = setup([1, 2, 3])
		s.selectAll()
		expect(s.selectedIds.value).toEqual([1, 2, 3])
		s.clear()
		expect(s.count.value).toBe(0)
		s.selectRange(3)
		expect(s.selectedIds.value).toEqual([3])
	})

	it('drops ids that leave orderedIds and keeps the rest', () => {
		const s = setup([1, 2, 3])
		s.selectAll()
		s.ids.value = [2, 3, 4]
		expect(s.selectedIds.value).toEqual([2, 3])
		expect(s.isSelected(1)).toBe(false)
	})

	it('accepts a getter source', () => {
		const ids = ref([1, 2])
		const s = effectScope().run(() => useTaskSelection(() => ids.value))!
		s.selectAll()
		ids.value = [2]
		expect(s.selectedIds.value).toEqual([2])
	})

	it('clears the selection when selection mode is turned off', () => {
		const s = setup([1, 2])
		s.selectionMode.value = true
		s.toggle(1)
		s.selectionMode.value = false
		expect(s.hasSelection.value).toBe(false)
	})

	describe('handleClick', () => {
		it('ignores plain clicks', () => {
			const s = setup([1, 2])
			expect(s.handleClick(1, click())).toBe(false)
			expect(s.hasSelection.value).toBe(false)
		})

		it('toggles on ctrl and meta', () => {
			const s = setup([1, 2])
			expect(s.handleClick(1, click({ctrlKey: true}))).toBe(true)
			expect(s.handleClick(2, click({metaKey: true}))).toBe(true)
			expect(s.selectedIds.value).toEqual([1, 2])
			s.handleClick(1, click({ctrlKey: true}))
			expect(s.selectedIds.value).toEqual([2])
		})

		it('selects a range on shift', () => {
			const s = setup([1, 2, 3])
			s.handleClick(1, click({ctrlKey: true}))
			expect(s.handleClick(3, click({shiftKey: true}))).toBe(true)
			expect(s.selectedIds.value).toEqual([1, 2, 3])
		})

		it('toggles on plain click in selection mode', () => {
			const s = setup([1, 2])
			s.selectionMode.value = true
			expect(s.handleClick(2, click())).toBe(true)
			expect(s.selectedIds.value).toEqual([2])
		})

		it('works with keyboard events', () => {
			const s = setup([1, 2])
			expect(s.handleClick(1, new KeyboardEvent('keydown', {ctrlKey: true}))).toBe(true)
			expect(s.selectedIds.value).toEqual([1])
		})
	})
})
