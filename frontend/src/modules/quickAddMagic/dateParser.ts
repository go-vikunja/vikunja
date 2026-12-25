import {calculateDayInterval} from '@/helpers/time/calculateDayInterval'
import {getDateWithTime, getUserDefaultTimeParts} from '@/helpers/time/getDateWithTime'
import {replaceAll} from '@/helpers/replaceAll'
import {numberWordsRegexGroup, parseAmount} from './numberWords'

export interface dateParseResult {
	newText: string,
	date: Date | null,
}

interface dateFoundResult {
	foundText: string | null,
	date: Date | null,
}

const monthsRegexGroup = '(january|february|march|april|june|july|august|september|october|november|december|jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)'

/**
 * Matches a date regex against text, rejecting matches that appear in the middle
 * of text with non-date content on both sides. This prevents false positives like
 * "The 9/11 Report" while still allowing "meeting 9/11 at 10:00".
 *
 * Matches at the start or end of text are always accepted. Middle matches are
 * only accepted when followed by a time expression (at/@ prefix).
 */
function matchDateAtBoundary(text: string, pattern: string): RegExpExecArray | null {
	const regex = new RegExp(`(^| )${pattern}($| )`, 'gi')
	let result: RegExpExecArray | null
	while ((result = regex.exec(text)) !== null) {
		const matchEnd = result.index + result[0].length
		const isAtStart = result.index === 0
		const isAtEnd = matchEnd >= text.length

		// A range like "31.12.2026 - 01.01.2027" describes the task, it is not a due date
		const isRangeStart = /^[-–—] ?[0-9]+[./-][0-9]/.test(text.substring(matchEnd))
		const isRangeEnd = /[0-9][./-][0-9]+\.? [-–—]$/.test(text.substring(0, result.index))
		if (isRangeStart || isRangeEnd) continue

		if (isAtStart || isAtEnd) return result

		// Allow middle-of-text matches when followed by a time expression
		const afterMatch = text.substring(matchEnd)
		if (/^(at |@ )/i.test(afterMatch)) return result
	}

	return null
}

function matchesDateExpr(text: string, dateExpr: string): boolean {
	// The expression must end the word: "next weekend", "todays" or "next months"
	// would otherwise match and leave "end" or "s" behind in the title.
	return text.match(new RegExp('(^| )' + dateExpr + '(?![a-z0-9_])', 'gi')) !== null
}

export const parseDate = (text: string, now: Date = new Date()): dateParseResult => {
	if (matchesDateExpr(text, 'today')) {
		return addTimeToDate(text, getDateFromInterval(calculateDayInterval('today')), 'today')
	}
	if (matchesDateExpr(text, 'tonight')) {
		const taskDate = getDateFromInterval(calculateDayInterval('today'))
		taskDate.setHours(21)
		return addTimeToDate(text, taskDate, 'tonight')
	}
	if (matchesDateExpr(text, 'tomorrow')) {
		return addTimeToDate(text, getDateFromInterval(calculateDayInterval('tomorrow')), 'tomorrow')
	}
	if (matchesDateExpr(text, 'next monday')) {
		return addTimeToDate(text, getDateFromInterval(calculateDayInterval('nextMonday')), 'next monday')
	}
	if (matchesDateExpr(text, 'this weekend')) {
		return addTimeToDate(text, getDateFromInterval(calculateDayInterval('thisWeekend')), 'this weekend')
	}
	if (matchesDateExpr(text, 'later this week')) {
		return addTimeToDate(text, getDateFromInterval(calculateDayInterval('laterThisWeek')), 'later this week')
	}
	if (matchesDateExpr(text, 'later next week')) {
		return addTimeToDate(text, getDateFromInterval(calculateDayInterval('laterNextWeek')), 'later next week')
	}
	if (matchesDateExpr(text, 'next week')) {
		return addTimeToDate(text, getDateFromInterval(calculateDayInterval('nextWeek')), 'next week')
	}
	if (matchesDateExpr(text, 'next month')) {
		const date: Date = new Date()
		date.setDate(1)
		date.setMonth(date.getMonth() + 1)

		return addTimeToDate(text, getDateWithTime(date), 'next month')
	}
	if (matchesDateExpr(text, 'end of month')) {
		const curDate: Date = new Date()
		const date: Date = new Date(curDate.getFullYear(), curDate.getMonth() + 1, 0)

		return addTimeToDate(text, getDateWithTime(date), 'end of month')
	}

	let parsed = getDateFromWeekday(text, now)
	if (parsed.date !== null) {
		return addTimeToDate(text, parsed.date, parsed.foundText, true)
	}

	parsed = getDayFromText(text.trimEnd(), now)
	if (parsed.date !== null) {
		const month = getMonthFromText(text, parsed.date)
		return addTimeToDate(month.newText, month.date, parsed.foundText, true)
	}

	parsed = getDateFromTextIn(text, now)
	if (parsed.date !== null) {
		return addTimeToDate(text, parsed.date, parsed.foundText)
	}

	parsed = getDateFromText(text, now)

	if (parsed.date === null) {
		const time = addTimeToDate(text, new Date(now), parsed.foundText)

		if (time.date !== null && +now !== +time.date) {
			return time
		}

		return {
			newText: parsed.foundText ? replaceAll(text, parsed.foundText, '') : text,
			date: parsed.date,
		}
	}

	return addTimeToDate(text, parsed.date, parsed.foundText, true)
}

/**
 * Hours and minutes of a matched "at" time, or null when it is not a time of day
 * ("at 25", "at 9:75" or "at 13pm"), so the text stays in the title.
 */
function parseTimeOfDay(time: string): {hours: number, minutes: number} | null {
	const [hourPart, minutePart = '0'] = time.split(':')
	let hours = parseInt(hourPart)
	const minutes = parseInt(minutePart)
	const meridiem = time.toLowerCase().match(/([ap])m$/)?.[1]
	if (meridiem !== undefined) {
		if (hours < 1 || hours > 12) {
			return null
		}
		if (meridiem === 'p' && hours !== 12) {
			hours += 12
		} else if (meridiem === 'a' && hours === 12) {
			hours = 0
		}
	}
	if (hours > 23 || minutes > 59) {
		return null
	}
	return {hours, minutes}
}

const addTimeToDate = (text: string, date: Date, previousMatch: string | null, useDefaultTime = false): dateParseResult => {
	previousMatch = previousMatch?.trim() || ''
	text = replaceAll(text, previousMatch, '')
	if (previousMatch === null) {
		return {
			newText: text,
			date: null,
		}
	}

	// The time must end the number: "at 1230" is not "at 12" followed by "30".
	const timeRegex = ' (at|@) ([0-9][0-9]?(:[0-9][0-9])?( ?(a|p)m)?)(?![0-9:])'
	const matcher = new RegExp(timeRegex, 'ig')
	const results = matcher.exec(text)
	const time = results !== null ? parseTimeOfDay(results[2]) : null

	if (time !== null) {
		date.setHours(time.hours)
		date.setMinutes(time.minutes)
		date.setSeconds(0)
		date.setMilliseconds(0)
	} else if (useDefaultTime) {
		// Only a configured default applies, otherwise the time stays as parsed
		const defaultTime = getUserDefaultTimeParts()
		if (defaultTime !== null) {
			date.setHours(defaultTime.hours, defaultTime.minutes, 0, 0)
		}
	}

	const replace = results !== null && time !== null ? results[0] : previousMatch
	return {
		newText: replaceAll(text, replace, '').trim(),
		date,
	}
}

export const getDateFromText = (text: string, now: Date = new Date()) => {
	const datePatterns: string[] = [
		'(?<found>(?<month>[0-9][0-9]?)\\/(?<day>[0-9][0-9]?)(\\/(?<year>[0-9][0-9]([0-9][0-9])?))?)',
		'(?<found>(?<year>[0-9][0-9][0-9][0-9]?)\\/(?<month>[0-9][0-9]?)\\/(?<day>[0-9][0-9]))',
		'(?<found>(?<year>[0-9][0-9][0-9][0-9]?)-(?<month>[0-9][0-9]?)-(?<day>[0-9][0-9]))',
		'(?<found>(?<day>[0-9][0-9]?)\\.(?<month>[0-9][0-9]?)(\\.(?<year>[0-9][0-9]([0-9][0-9])?))?)',
	]

	let result: string | null = null
	let results: RegExpExecArray | null
	let foundText: string | null = ''
	let containsYear = true

	// 1. Try parsing the text as a "usual" date, like 2021-06-24 or "06/24/2021" or "27/01" or "01/27"
	for (const datePattern of datePatterns) {
		results = matchDateAtBoundary(text, datePattern)
		if (results !== null) {
			const {day, month, year, found} = {...results.groups}
			let tmp_year = year

			if (tmp_year === undefined) {
				tmp_year = year ?? now.getFullYear()
				containsYear = false
			}

			result = `${month}/${day}/${tmp_year}`
			result = !isNaN(new Date(result).getTime()) ? result : `${day}/${month}/${tmp_year}`
			result = !isNaN(new Date(result).getTime()) ? result : null

			if(result !== null){
				foundText = found
				break
			}
		}
	}

	// 2. Try parsing the date as something like "jan 21" or "21 jan"
	if (result === null) {
		const monthRegex = new RegExp(`(^| )(${monthsRegexGroup} [0-9][0-9]?|[0-9][0-9]? ${monthsRegexGroup})`, 'ig')
		results = monthRegex.exec(text)
		result = results === null ? null : `${results[0]} ${now.getFullYear()}`.trim()
		foundText = results === null ? '' : results[0].trim()
		containsYear = false
	}

	if (result === null) {
		return {
			foundText,
			date: null,
		}
	}

	const date = new Date(result)
	if (isNaN(date.getTime())) {
		return {
			foundText,
			date: null,
		}
	}

	if (!containsYear && date < now) {
		date.setFullYear(date.getFullYear() + 1)
	}

	return {
		foundText,
		date,
	}
}

export const getDateFromTextIn = (text: string, now: Date = new Date()) => {
	const regex = new RegExp(`(?:^| )(?<found>in (?<amount>[0-9]+|an?|${numberWordsRegexGroup}) (?<unit>minutes?|hours?|days?|weeks?|months?|years?))(?=$| )`, 'i')
	const results = regex.exec(text)
	if (results === null) {
		return {
			foundText: '',
			date: null,
		}
	}

	const {found, amount: amountText, unit} = results.groups!
	const amount = /^an?$/i.test(amountText) ? 1 : parseAmount(amountText)
	const date = new Date(now)
	switch (unit.toLowerCase().replace(/s$/, '')) {
		case 'minute':
			date.setMinutes(date.getMinutes() + amount)
			break
		case 'hour':
			date.setHours(date.getHours() + amount)
			break
		case 'day':
			date.setDate(date.getDate() + amount)
			break
		case 'week':
			date.setDate(date.getDate() + amount * 7)
			break
		case 'month':
			date.setMonth(date.getMonth() + amount)
			break
		case 'year':
			date.setFullYear(date.getFullYear() + amount)
			break
	}

	return {
		foundText: found,
		date,
	}
}

const getDateFromWeekday = (text: string, date: Date = new Date()): dateFoundResult => {
	const matcher = /(^| )(next )?(monday|mon|tuesday|tue|wednesday|wed|thursday|thu|friday|fri|saturday|sat|sunday|sun)($| )/g
	const results: string[] | null = matcher.exec(text.toLowerCase()) // The i modifier does not seem to work.
	if (results === null) {
		return {
			foundText: null,
			date: null,
		}
	}

	const currentDay: number = date.getDay()
	let day: number

	switch (results[3]) {
		case 'mon':
		case 'monday':
			day = 1
			break
		case 'tue':
		case 'tuesday':
			day = 2
			break
		case 'wed':
		case 'wednesday':
			day = 3
			break
		case 'thu':
		case 'thursday':
			day = 4
			break
		case 'fri':
		case 'friday':
			day = 5
			break
		case 'sat':
		case 'saturday':
			day = 6
			break
		case 'sun':
		case 'sunday':
			day = 0
			break
		default:
			return {
				foundText: null,
				date: null,
			}
	}

	const distance: number = (day + 7 - currentDay) % 7
	date.setDate(date.getDate() + distance)

	// This a space at the end of the found text to not break parsing suffix strings like "at 14:00" in cases where the
	// matched string comes with a space at the end (last part of the regex).
	let foundText = results[0]
	if (foundText.endsWith(' ')) {
		foundText = foundText.slice(0, foundText.length - 1)
	}

	return {
		foundText: foundText,
		date: date,
	}
}

const getDayFromText = (text: string, now: Date = new Date()) => {
	// Only match ordinals when followed by end-of-string, time expressions, or month names
	// This prevents matching "2nd Floor" or "13th floor" as dates
	const matcher = new RegExp('(^| )(([1-2][0-9])|(3[01])|(0?[1-9]))(st|nd|rd|th|\\.)(?=$| at | @ | ' + monthsRegexGroup + ')', 'ig')
	const results = matcher.exec(text)
	if (results === null) {
		return {
			foundText: null,
			date: null,
		}
	}

	const date = new Date(now)
	const day = parseInt(results[0])
	date.setDate(day)

	// If the parsed day is the 31st (or 29+ and the next month is february) but the next month only has 30 days,
	// setting the day to 31 will "overflow" the date to the next month, but the first.
	// This would look like a very weired bug. Now, to prevent that, we check if the day is the same as parsed after
	// setting it for the first time and set it again if it isn't - that would mean the month overflowed.
	while (date < now) {
		date.setMonth(date.getMonth() + 1)
	}

	if (date.getDate() !== day) {
		date.setDate(day)
	}

	return {
		foundText: results[0],
		date: date,
	}
}

const getMonthFromText = (text: string, date: Date) => {
	const matcher = new RegExp('\\b' + monthsRegexGroup + '\\b', 'ig')
	const results = matcher.exec(text)

	if (results === null) {
		return {
			newText: text,
			date,
		}
	}

	const fullDate = new Date(`${results[0]} 1 ${(new Date()).getFullYear()}`)
	date.setMonth(fullDate.getMonth())
	return {
		newText: replaceAll(text, results[0], ''),
		date,
	}
}

const getDateFromInterval = (interval: number): Date => {
	const newDate = new Date()
	newDate.setDate(newDate.getDate() + interval)

	return getDateWithTime(newDate)
}
