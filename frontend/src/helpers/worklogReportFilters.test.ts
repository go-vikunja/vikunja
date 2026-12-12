import {describe, expect, it} from 'vitest'
import {
	readWorklogReportFilters, validWorklogDateRange, worklogCalendarDays, worklogDatePeriod, worklogRollingWeek, writeWorklogReportFilters,
} from './worklogReportFilters'

describe('worklog report filters', () => {
	it('computes Monday-based periods across a year boundary', () => {
		const sunday = new Date(2026, 0, 4, 12)
		expect(worklogDatePeriod('thisWeek', sunday)).toEqual({fromDate: '2025-12-29', toDate: '2026-01-04'})
		expect(worklogDatePeriod('lastWeek', sunday)).toEqual({fromDate: '2025-12-22', toDate: '2025-12-28'})
		expect(worklogDatePeriod('thisMonth', sunday)).toEqual({fromDate: '2026-01-01', toDate: '2026-01-04'})
	})

	it('defaults the weekly export to seven local calendar days including today', () => {
		expect(worklogRollingWeek(new Date(2026, 11, 11, 12))).toEqual({fromDate: '2026-12-05', toDate: '2026-12-11'})
		expect(worklogRollingWeek(new Date(2026, 0, 2, 12))).toEqual({fromDate: '2025-12-27', toDate: '2026-01-02'})
	})

	it('sums multiple projects per personal work day, without treating an empty day as zero reported hours', () => {
		expect(worklogCalendarDays('2025-12-29', '2026-01-01', [
			{work_date: '2025-12-30', minutes: 45},
			{work_date: '2025-12-30', minutes: 30},
			{work_date: '2026-01-01', minutes: 15},
			{work_date: '2026-01-04', minutes: 500},
		])).toEqual([
			{date: '2025-12-29', minutes: null},
			{date: '2025-12-30', minutes: 75},
			{date: '2025-12-31', minutes: null},
			{date: '2026-01-01', minutes: 15},
		])
	})

	it('preserves explicit task, project, person and date scope on a shared link', () => {
		const query = {
			project_id: '7',
			task_id: '11',
			user_id: '42',
			from_date: '2026-09-01',
			to_date: '2026-09-23',
		}
		const filters = readWorklogReportFilters(query, new Date(2026, 11, 7))
		expect(writeWorklogReportFilters(filters)).toEqual(query)
	})

	it('does not turn an invalid date into a valid default for export', () => {
		const filters = readWorklogReportFilters({from_date: '2026-02-29', to_date: '2026-03-02'})
		expect(validWorklogDateRange(filters.fromDate, filters.toDate)).toBe(false)
		expect(validWorklogDateRange('2026-03-02', '2026-03-01')).toBe(false)
		expect(validWorklogDateRange('2028-02-29', '2028-02-29')).toBe(true)
	})
})
