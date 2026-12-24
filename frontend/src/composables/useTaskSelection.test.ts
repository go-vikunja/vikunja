import {effectScope, ref} from 'vue'
import {describe, expect, it} from 'vitest'

import type {TaskResponse} from '@/client/queries/tasks'
import {useTaskSelection, type MatchingTasks} from './useTaskSelection'

const SELECTOR = {project_id: 1, project_view_id: 2, filter: 'done = false'}

const tasksWithIds = (ids: number[]) => ids.map(id => ({id}) as TaskResponse)

function setup(
	initial: number[],
	initialMatching: MatchingTasks = {selector: SELECTOR, total: undefined},
	options?: {limit: number},
) {
	const tasks = ref(tasksWithIds(initial))
	const matching = ref(initialMatching)
	const selection = effectScope().run(() => useTaskSelection(tasks, matching, options))!
	return {
		tasks,
		matching,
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

	describe('query mode', () => {
		function selectedAllMatching(total = 412) {
			const s = setup([1, 2, 3], {selector: SELECTOR, total})
			s.selectAll()
			s.selectAllMatching()
			return s
		}

		it('offers the matching total only once the whole loaded page is selected and more match', () => {
			const s = setup([1, 2, 3], {selector: SELECTOR, total: 412})
			expect(s.matchingTotal.value).toBeUndefined()
			s.toggle(1)
			expect(s.matchingTotal.value).toBeUndefined()
			s.selectAll()
			expect(s.matchingTotal.value).toBe(412)
			s.matching.value = {selector: SELECTOR, total: 3}
			expect(s.matchingTotal.value).toBeUndefined()
			s.matching.value = {selector: SELECTOR, total: undefined}
			expect(s.matchingTotal.value).toBeUndefined()
		})

		it.each([
			{total: 1000, matchingTotal: 1000, kind: 'query'},
			{total: 1001, matchingTotal: undefined, kind: 'ids'},
		])('offers selecting $total matching tasks only up to the server cap', ({
			total,
			matchingTotal,
			kind,
		}) => {
			const s = setup([1, 2, 3], {selector: SELECTOR, total})
			s.selectAll()
			expect(s.matchingTotal.value).toBe(matchingTotal)
			s.selectAllMatching()
			expect(s.target.value.kind).toBe(kind)
		})

		it('targets the selector with the total and counts the total', () => {
			const s = selectedAllMatching()
			expect(s.target.value).toEqual({kind: 'query', selector: SELECTOR, total: 412})
			expect(s.count.value).toBe(412)
			expect(s.isSelected(2)).toBe(true)
			expect(s.matchingTotal.value).toBeUndefined()
			s.matching.value = {selector: SELECTOR, total: 410}
			expect(s.target.value).toMatchObject({kind: 'query', total: 410})
		})

		it('ignores selecting all matching without an offer', () => {
			const s = setup([1, 2, 3], {selector: SELECTOR, total: 412})
			s.toggle(1)
			s.selectAllMatching()
			expect(s.target.value).toEqual({kind: 'ids', taskIds: [1]})
		})

		it('falls back to the loaded page minus the toggled row', () => {
			const s = selectedAllMatching()
			s.toggle(2)
			expect(s.target.value).toEqual({kind: 'ids', taskIds: [1, 3]})
			expect(s.count.value).toBe(2)
		})

		it('falls back to the loaded page on a shift-click', () => {
			const s = selectedAllMatching()
			click(s, 2, {shiftKey: true})
			expect(s.target.value).toEqual({kind: 'ids', taskIds: [1, 2, 3]})
		})

		it('keeps the selection when the selector is rebuilt unchanged', () => {
			const s = selectedAllMatching()
			s.matching.value = {selector: {...SELECTOR}, total: 412}
			expect(s.target.value.kind).toBe('query')
		})

		it('leaves and selects nothing when a selector input changes', () => {
			const s = selectedAllMatching()
			s.matching.value = {selector: {...SELECTOR, s: 'invoice'}, total: 40}
			expect(s.target.value).toEqual({kind: 'ids', taskIds: []})
			expect(s.hasSelection.value).toBe(false)
		})
	})

	describe('with a limit', () => {
		const setupLimited = (limit = 3) => setup([1, 2, 3, 4, 5, 6], undefined, {limit})

		it('ignores further tasks once the limit is reached and accepts them again below it', () => {
			const s = setupLimited()
			s.toggle(1)
			s.toggle(2)
			expect(s.limitReached.value).toBe(false)
			s.toggle(3)
			expect(s.limitReached.value).toBe(true)
			s.toggle(4)
			expect(s.selectedIds()).toEqual([1, 2, 3])
			s.toggle(1)
			s.toggle(4)
			expect(s.selectedIds()).toEqual([2, 3, 4])
		})

		it('keeps the anchor when a toggle is refused', () => {
			const s = setupLimited()
			s.toggle(1)
			s.toggle(3)
			s.toggle(2)
			s.toggle(6)
			s.tasks.value = tasksWithIds([2, 3, 4, 5, 6])
			click(s, 4, {shiftKey: true})
			expect(s.selectedIds()).toEqual([2, 3, 4])
		})

		it.each([
			{anchor: 2, end: 6, expected: [2, 3, 4]},
			{anchor: 5, end: 1, expected: [3, 4, 5]},
		])('cuts a range from $anchor to $end at the far end', ({anchor, end, expected}) => {
			const s = setupLimited()
			s.toggle(anchor)
			click(s, end, {shiftKey: true})
			expect(s.selectedIds()).toEqual(expected)
		})

		it('counts tasks selected outside the range', () => {
			const s = setupLimited()
			s.toggle(6)
			s.toggle(1)
			click(s, 4, {shiftKey: true})
			expect(s.selectedIds()).toEqual([1, 2, 6])
		})

		it('fills up to the limit on select all without dropping selected tasks', () => {
			const s = setupLimited()
			s.toggle(6)
			s.selectAll()
			expect(s.selectedIds()).toEqual([1, 2, 6])
			expect(s.allSelected.value).toBe(false)
		})

		it('frees room when a selected task disappears', () => {
			const s = setupLimited()
			s.selectAll()
			s.tasks.value = tasksWithIds([2, 3, 4, 5, 6])
			expect(s.limitReached.value).toBe(false)
			s.toggle(5)
			expect(s.selectedIds()).toEqual([2, 3, 5])
		})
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
