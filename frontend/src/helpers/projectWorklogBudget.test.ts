import {expect, it} from 'vitest'
import {parseProjectBudgetHours, projectBudgetHoursForInput} from './projectWorklogBudget'

it('clears only a blank budget and rejects out-of-range or invalid hours', () => {
	expect(parseProjectBudgetHours(' ')).toBe(0)
	for (const value of ['0', '-1', '0.001', '1000000.0001', 'Infinity', 'abc']) {
		expect(parseProjectBudgetHours(value)).toBeNull()
	}
	expect(parseProjectBudgetHours('1.26')).toBe(76)
	expect(parseProjectBudgetHours('1000000')).toBe(60_000_000)
})

it('round-trips minute-based budgets through a decimal hours input', () => {
	for (const minutes of [0, 1, 2, 15, 59, 60, 74, 999, 60_000_000]) {
		expect(parseProjectBudgetHours(projectBudgetHoursForInput(minutes))).toBe(minutes)
	}
})
