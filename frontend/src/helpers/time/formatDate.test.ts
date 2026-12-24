import {afterEach, beforeEach, describe, expect, it} from 'vitest'
import {createPinia, setActivePinia} from 'pinia'

import {dateIsValid, formatDate, formatDateSince, formatDisplayDateFormat, formatISO} from './formatDate'
import {useGlobalNow} from '@/composables/useGlobalNow'
import {i18n, setLanguage} from '@/i18n'
import {DATE_DISPLAY} from '@/constants/dateDisplay'
import {TIME_FORMAT} from '@/constants/timeFormat'

describe('dateIsValid', () => {
	it.each([
		['a valid date', new Date('2021-02-06T12:00:00Z'), true],
		['a valid date string', '2021-02-06 12:00', true],
		['an invalid date', new Date('not a date'), false],
		['an unparseable string', 'not a date', false],
		['null', null, false],
		['undefined', undefined, false],
		['the api zero time', '0001-01-01T00:00:00Z', false],
	])('returns %s', (_name, date, expected) => {
		expect(dateIsValid(date)).toBe(expected)
	})
})

describe('formatISO', () => {
	it('formats a valid date', () => {
		expect(formatISO(new Date('2021-02-06T12:00:00Z'))).toBe('2021-02-06T12:00:00.000Z')
	})

	it.each([
		['an invalid date', new Date('not a date')],
		['null', null],
		['undefined', undefined],
		['the api zero time', '0001-01-01T00:00:00Z'],
	])('returns an empty string for %s', (_name, date) => {
		expect(formatISO(date)).toBe('')
	})
})

describe('formatDate', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
	})

	it('formats a valid date', () => {
		expect(formatDate(new Date(2021, 1, 6, 12, 0), 'YYYY-MM-DD')).toBe('2021-02-06')
	})

	it.each([
		['an invalid date', new Date('not a date')],
		['null', null],
		['undefined', undefined],
		['the api zero time', '0001-01-01T00:00:00Z'],
	])('returns an empty string for %s', (_name, date) => {
		expect(formatDate(date, 'YYYY-MM-DD')).toBe('')
	})
})

describe('formatDate in another language', () => {
	const initialLanguage = i18n.global.locale.value

	afterEach(() => {
		i18n.global.locale.value = initialLanguage
	})

	it.each([
		['de-swiss', 'März 2026'],
		['no-NO', 'mars 2026'],
		['pt-BR', 'março 2026'],
	] as const)('uses the month names of %s', async (language, expected) => {
		await setLanguage(language)
		expect(formatDate(new Date(2026, 2, 6), 'MMMM YYYY')).toBe(expected)
	})
})

describe('formatDateSince', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
	})

	it.each([
		['a few seconds ago', -10_000],
		['slightly ahead of the lagging now', 30_000],
	])('returns "just now" for a date %s', (_name, offset) => {
		const {now} = useGlobalNow()
		expect(formatDateSince(new Date(now.value.getTime() + offset))).toBe('just now')
	})

	it('returns a relative time for older dates', () => {
		const {now} = useGlobalNow()
		expect(formatDateSince(new Date(now.value.getTime() - 5 * 60_000))).toBe('5 minutes ago')
	})
})

describe('formatDisplayDateFormat', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
	})

	it.each([
		['MM_DD_YYYY', '07-25-2022 05:00 PM', '07-25-2022 17:00'],
		['DD_MM_YYYY', '25-07-2022 05:00 PM', '25-07-2022 17:00'],
		['YYYY_MM_DD', '2022-07-25 05:00 PM', '2022-07-25 17:00'],
		['MM_SLASH_DD_YYYY', '07/25/2022 05:00 PM', '07/25/2022 17:00'],
		['DD_SLASH_MM_YYYY', '25/07/2022 05:00 PM', '25/07/2022 17:00'],
		['YYYY_SLASH_MM_DD', '2022/07/25 05:00 PM', '2022/07/25 17:00'],
		['DAY_MONTH_YEAR', 'July 25, 2022 at 5:00 PM', 'July 25, 2022 at 17:00'],
		['WEEKDAY_DAY_MONTH_YEAR', 'Monday, July 25, 2022 at 5:00 PM', 'Monday, July 25, 2022 at 17:00'],
	] as const)('formats %s with a 12h and a 24h clock', (format, with12h, with24h) => {
		const date = new Date(2022, 6, 25, 17, 0)

		expect(formatDisplayDateFormat(date, DATE_DISPLAY[format], TIME_FORMAT.HOURS_12)).toBe(with12h)
		expect(formatDisplayDateFormat(date, DATE_DISPLAY[format], TIME_FORMAT.HOURS_24)).toBe(with24h)
	})

	it('formats a relative date', () => {
		const {now} = useGlobalNow()
		const date = new Date(now.value.getTime() - 5 * 86_400_000)

		expect(formatDisplayDateFormat(date, DATE_DISPLAY.RELATIVE, TIME_FORMAT.HOURS_24)).toBe('5 days ago')
	})
})
