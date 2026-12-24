import type {TimeEntry as ITimeEntry} from '@/client/generated'
import {parseDateOrNull} from '@/helpers/parseDateOrNull'
import {parseUserDefaultTime} from '@/helpers/time/getDateWithTime'

// The smart-clock start time: continue from the most recent entry's end so
// consecutive entries don't overlap or leave gaps; with no completed entry to
// continue from, fall back to the user's configured default start (HH:MM) on
// the given day.
export function smartFillStart(recentEntries: ITimeEntry[], defaultStart: string, now: Date): Date {
	// The filled range ends at now, so a start after now would be inverted (and
	// rejected on save). Cap at now — e.g. the 09:00 fallback before 9am.
	const cap = (start: Date) => (start.getTime() > now.getTime() ? new Date(now) : start)

	const lastEnd = recentEntries
		.map(entry => parseDateOrNull(entry.end_time))
		.filter((end): end is Date => end !== null)
		.sort((a, b) => b.getTime() - a.getTime())[0]
	if (lastEnd !== undefined) {
		return cap(new Date(lastEnd))
	}

	const {hours, minutes} = parseUserDefaultTime(defaultStart) ?? {hours: 9, minutes: 0}
	const start = new Date(now)
	start.setHours(hours, minutes, 0, 0)
	return cap(start)
}
