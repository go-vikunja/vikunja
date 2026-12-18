import {describe, it, expect, beforeEach} from 'vitest'

import {getCollapsedSubtaskState, saveCollapsedSubtaskState} from './saveCollapsedSubtaskState'

describe('saveCollapsedSubtaskState', () => {
	beforeEach(() => {
		localStorage.clear()
	})

	it('returns an empty state for a project without saved entries', () => {
		expect(getCollapsedSubtaskState(1)).toEqual({})
	})

	it('remembers collapsed tasks per project', () => {
		saveCollapsedSubtaskState(1, {2: true, 3: true})
		saveCollapsedSubtaskState(2, {4: true})

		expect(getCollapsedSubtaskState(1)).toEqual({2: true, 3: true})
		expect(getCollapsedSubtaskState(2)).toEqual({4: true})
		expect(getCollapsedSubtaskState(3)).toEqual({})
	})

	it('drops tasks that are no longer collapsed', () => {
		saveCollapsedSubtaskState(1, {2: true, 3: true})
		saveCollapsedSubtaskState(1, {2: true, 3: false})

		expect(getCollapsedSubtaskState(1)).toEqual({2: true})
	})
})
