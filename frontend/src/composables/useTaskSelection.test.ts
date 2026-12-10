import {effectScope, ref} from 'vue'
import {describe, expect, it} from 'vitest'

import type {TaskResponse} from '@/client/queries/tasks'
import {useTaskSelection} from './useTaskSelection'

const tasksWithIds = (ids: number[]) => ids.map(id => ({id}) as TaskResponse)

function setup(initial: number[]) {
	const tasks = ref(tasksWithIds(initial))
	const selection = effectScope().run(() => useTaskSelection(tasks))!
	return {
		tasks,
		...selection,
		selectedIds: () => selection.selectedTasks.value.map(({id}) => id),
	}
}

function click(s: ReturnType<typeof setup>, id: number, modifiers: MouseEventInit) {
	const row = document.createElement('div')
	row.addEventListener('click', s.rowListeners(id).onClickCapture, {capture: true})
	row.dispatchEvent(new MouseEvent('click', {bubbles: true, ...modifiers}))
}

describe('useTaskSelection', () => {
	it('selects a range from the anchor in both directions and adds to the selection', () => {
		const s = setup([1, 2, 3, 4, 5])
		s.toggle(4)
		click(s, 2, {shiftKey: true})
		expect(new Set(s.selectedIds())).toEqual(new Set([2, 3, 4]))
		s.toggle(5)
		click(s, 1, {shiftKey: true})
		expect(new Set(s.selectedIds())).toEqual(new Set([1, 2, 3, 4, 5]))
	})

	it('replaces the previous range when shift-clicking again from the same anchor', () => {
		const s = setup([1, 2, 3, 4, 5, 6, 7, 8, 9, 10])
		s.toggle(5)
		click(s, 8, {shiftKey: true})
		click(s, 7, {shiftKey: true})
		expect(s.selectedIds()).toEqual([5, 6, 7])
		click(s, 3, {shiftKey: true})
		expect(s.selectedIds()).toEqual([3, 4, 5])
	})

	it('keeps rows selected outside the range when the range shrinks', () => {
		const s = setup([1, 2, 3, 4, 5, 6, 7, 8, 9, 10])
		s.toggle(9)
		s.toggle(2)
		click(s, 5, {shiftKey: true})
		click(s, 4, {shiftKey: true})
		expect(s.selectedIds()).toEqual([2, 3, 4, 9])
	})

	it('selects just the id and anchors without an anchor', () => {
		const s = setup([1, 2, 3, 4])
		click(s, 2, {shiftKey: true})
		expect(s.selectedIds()).toEqual([2])
		click(s, 4, {shiftKey: true})
		expect(s.selectedIds()).toEqual([2, 3, 4])
	})

	it('treats an anchor that is no longer rendered as no anchor', () => {
		const s = setup([1, 2, 3])
		s.toggle(1)
		s.tasks.value = tasksWithIds([2, 3, 4])
		click(s, 3, {shiftKey: true})
		expect(s.selectedIds()).toEqual([3])
	})

	it('drops the anchor on clear, so the next shift-click selects a single row', () => {
		const s = setup([1, 2, 3])
		s.toggle(1)
		s.clear()
		click(s, 3, {shiftKey: true})
		expect(s.selectedIds()).toEqual([3])
	})

	it('ignores toggling an id outside orderedIds', () => {
		const s = setup([1, 2])
		s.toggle(3)
		expect(s.isSelected(3)).toBe(false)
	})

	it('exposes the selected rows as an ids target', () => {
		const s = setup([1, 2, 3])
		s.toggle(3)
		s.toggle(1)
		expect(s.target.value).toEqual({kind: 'ids', taskIds: [1, 3]})
	})

	describe('rowListeners', () => {
		it('toggles on ctrl and meta', () => {
			const s = setup([1, 2])
			click(s, 1, {ctrlKey: true})
			click(s, 2, {metaKey: true})
			expect(s.selectedIds()).toEqual([1, 2])
			click(s, 1, {ctrlKey: true})
			expect(s.selectedIds()).toEqual([2])
		})
	})
})
