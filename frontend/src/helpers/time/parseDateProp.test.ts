import {expect, it} from 'vitest'

import {parseDateProp} from './parseDateProp'
import type {DateKebab} from '@/types/DateKebab'

it.each([
	['2026-03-05', new Date(2026, 2, 5)],
	['2026-3-5', new Date(2026, 2, 5)],
	['2026-12-31', new Date(2026, 11, 31)],
])('parses %s as local midnight', (value, expected) => {
	expect(parseDateProp(value as DateKebab)).toBe(expected.toISOString())
})

it.each([
	undefined,
	'',
	'2026',
	'2026-05',
	'2026-13-01',
	'2026-05-32',
	'2026-00-10',
	'2026-05-00',
	'2026-may-01',
	'2026-05-12T10:00:00Z',
	['2026-05-12', '2026-05-13'],
])('ignores the nonsense value %j', value => {
	expect(parseDateProp(value as DateKebab)).toBeUndefined()
})
