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
		click(s, 4, {shiftKey: true})
		expect(s.selectedIds()).toEqual([4])
	})

	it('selects all and clears', () => {
		const s = setup([1, 2, 3])
		s.selectAll()
		expect(s.selectedIds()).toEqual([1, 2, 3])
		s.clear()
		expect(s.hasSelection.value).toBe(false)
		click(s, 3, {shiftKey: true})
		expect(s.selectedIds()).toEqual([3])
	})

	it('ignores toggling an id outside orderedIds', () => {
		const s = setup([1, 2])
		s.toggle(3)
		expect(s.selectedIds()).toEqual([])
	})

	it('drops ids that leave orderedIds and keeps the rest', () => {
		const s = setup([1, 2, 3])
		s.selectAll()
		s.tasks.value = tasksWithIds([2, 3, 4])
		expect(s.selectedIds()).toEqual([2, 3])
		expect(s.isSelected(1)).toBe(false)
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
