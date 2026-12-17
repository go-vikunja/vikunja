import {describe, expect, it} from 'vitest'

import {isStorableRepeat, type PeriodUnit} from './period'

describe('isStorableRepeat', () => {
	const cases: [number, PeriodUnit, boolean][] = [
		[30, 'minutes', true],
		[1, 'hours', true],
		[3, 'days', true],
		[2, 'weeks', true],
		[1, 'months', true],
		// Months and years have no fixed length and only "every month" has a repeat mode.
		[2, 'months', false],
		[6, 'months', false],
		[1, 'years', false],
		[2, 'years', false],
		[0, 'days', false],
		[1.5, 'days', false],
	]
	it.each(cases)('every %s %s: %s', (amount, type, expected) => {
		expect(isStorableRepeat({amount, type})).toBe(expected)
	})
})
