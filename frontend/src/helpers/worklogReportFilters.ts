import type {LocationQuery} from 'vue-router'

export const worklogPeriods = ['thisWeek', 'lastWeek', 'thisMonth'] as const
export type WorklogPeriod = typeof worklogPeriods[number]

export interface WorklogReportFilters {
	projectId: number
	taskId: number
	userId: number
	fromDate: string
	toDate: string
}

function localDate(date: Date): string {
	return [
		String(date.getFullYear()).padStart(4, '0'),
		String(date.getMonth() + 1).padStart(2, '0'),
		String(date.getDate()).padStart(2, '0'),
	].join('-')
}

export function worklogDatePeriod(period: WorklogPeriod, today = new Date()): Pick<WorklogReportFilters, 'fromDate' | 'toDate'> {
	const start = new Date(today)
	const end = new Date(today)
	if (period === 'thisMonth') {
		start.setDate(1)
	} else {
		const offsetFromMonday = (today.getDay() + 6) % 7
		start.setDate(today.getDate() - offsetFromMonday)
		if (period === 'lastWeek') {
			start.setDate(start.getDate() - 7)
			end.setDate(today.getDate() - offsetFromMonday - 1)
		}
	}
	return {fromDate: localDate(start), toDate: localDate(end)}
}

export function worklogRollingWeek(today = new Date()): Pick<WorklogReportFilters, 'fromDate' | 'toDate'> {
	const start = new Date(today)
	start.setDate(start.getDate() - 6)
	return {fromDate: localDate(start), toDate: localDate(today)}
}

// Work dates are calendar labels, not instants; advance in UTC to avoid DST gaps.
export function worklogCalendarDays(
	fromDate: string,
	toDate: string,
	totals: ReadonlyArray<{work_date: string, minutes: number}>,
) {
	if (!validWorklogDateRange(fromDate, toDate)) return []
	const minutesByDay = new Map<string, number>()
	for (const {work_date, minutes} of totals) {
		minutesByDay.set(work_date, (minutesByDay.get(work_date) ?? 0) + minutes)
	}
	const rows: {date: string, minutes: number | null}[] = []
	const day = new Date(fromDate + 'T00:00:00Z')
	const end = new Date(toDate + 'T00:00:00Z')
	for (; day <= end; day.setUTCDate(day.getUTCDate() + 1)) {
		const date = day.toISOString().slice(0, 10)
		rows.push({date, minutes: minutesByDay.get(date) ?? null})
	}
	return rows
}

function worklogDate(value: unknown): string {
	if (typeof value !== 'string' || !/^\d{4}-\d{2}-\d{2}$/.test(value) || value.startsWith('0000')) return ''
	const date = new Date(value + 'T00:00:00Z')
	return Number.isNaN(date.getTime()) || date.toISOString().slice(0, 10) !== value ? '' : value
}

export function validWorklogDateRange(fromDate: string, toDate: string): boolean {
	return !!worklogDate(fromDate) && !!worklogDate(toDate) && fromDate <= toDate
}

export function worklogReportId(value: unknown): number {
	if (typeof value === 'string' && /^\d+$/.test(value)) value = Number(value)
	return typeof value === 'number' && Number.isSafeInteger(value) && value > 0 ? value : 0
}

export function readWorklogReportFilters(query: LocationQuery, today = new Date()): WorklogReportFilters {
	const defaults = worklogDatePeriod('thisMonth', today)
	return {
		projectId: worklogReportId(query.project_id),
		taskId: worklogReportId(query.task_id),
		userId: worklogReportId(query.user_id),
		fromDate: query.from_date === undefined ? defaults.fromDate : worklogDate(query.from_date),
		toDate: query.to_date === undefined ? defaults.toDate : worklogDate(query.to_date),
	}
}

export function writeWorklogReportFilters(filters: WorklogReportFilters) {
	return {
		project_id: filters.projectId ? String(filters.projectId) : undefined,
		task_id: filters.taskId ? String(filters.taskId) : undefined,
		user_id: filters.userId ? String(filters.userId) : undefined,
		from_date: filters.fromDate,
		to_date: filters.toDate,
	}
}
