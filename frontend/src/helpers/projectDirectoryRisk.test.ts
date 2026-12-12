import {describe, expect, it} from 'vitest'
import {compareProjectDirectoryRisk, projectDirectoryRisk} from './projectDirectoryRisk'

const asOf = '2026-12-11T00:00:00Z'
const dueBefore = '2026-12-18T00:00:00Z'
const stats = {total: 2, done: 1, overdue: 0, dueSoon: 0}
const risk = (date?: string, counts = stats, archived = false) =>
	projectDirectoryRisk({is_archived: archived, due_date: date}, counts, asOf, dueBefore)

describe('project directory risk', () => {
	it('flags schedule risk and groups the seven-day boundary consistently', () => {
		expect(risk('2026-12-10T23:59:59Z').level).toBe(2)
		expect(risk(asOf).level).toBe(1)
		expect(risk(dueBefore).level).toBe(0)
		expect(risk(undefined, {...stats, dueSoon: 1}).level).toBe(1)
		expect(risk(undefined, {...stats, overdue: 1}).level).toBe(2)
	})

	it('does not flag fully done or archived projects as risky', () => {
		expect(risk('2026-12-10T00:00:00Z', {...stats, done: 2}).level).toBe(0)
		expect(risk('2026-12-10T00:00:00Z', {...stats, overdue: 1}, true).level).toBe(0)
	})

	it('puts overdue projects ahead of upcoming ones and tolerates missing deadlines', () => {
		expect(compareProjectDirectoryRisk(risk(undefined, {...stats, overdue: 1}), risk(asOf))).toBeLessThan(0)
		expect(compareProjectDirectoryRisk(risk(), risk())).toBe(0)
	})
})
