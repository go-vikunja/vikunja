export const MAX_PROJECT_BUDGET_HOURS = 1_000_000

// Return zero only for an explicit clear; minute precision avoids cumulative rounding.
export function parseProjectBudgetHours(value: string): number | null {
	const input = value.trim()
	if (input === '') return 0
	const hours = Number(input)
	const minutes = Math.round(hours * 60)
	if (!Number.isFinite(hours) || minutes < 1 || hours > MAX_PROJECT_BUDGET_HOURS) return null
	return minutes
}

export function projectBudgetHoursForInput(minutes: number): string {
	return minutes > 0 ? String(Number((minutes / 60).toFixed(2))) : ''
}
