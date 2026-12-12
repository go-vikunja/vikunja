import type {ProjectProgressCounts} from '@/client/queries/tasks'

export type ProjectRisk = {
	level: 0 | 1 | 2
	overdueTasks: number
	dueSoonTasks: number
	deadline: number
}

export function projectDirectoryRisk(
	project: {is_archived: boolean, due_date?: string | null},
	counts: ProjectProgressCounts,
	asOf: string,
	dueBefore: string,
): ProjectRisk {
	const deadline = Date.parse(project.due_date ?? '')
	const hasDeadline = Number.isFinite(deadline)
	const active = !project.is_archived && (counts.total === 0 || counts.done < counts.total)
	const projectOverdue = active && hasDeadline && deadline < Date.parse(asOf)
	const projectDueSoon = active && hasDeadline && !projectOverdue && deadline < Date.parse(dueBefore)
	return {
		level: !active ? 0 : counts.overdue > 0 || projectOverdue ? 2 : counts.dueSoon > 0 || projectDueSoon ? 1 : 0,
		overdueTasks: counts.overdue,
		dueSoonTasks: counts.dueSoon,
		deadline: hasDeadline ? deadline : Infinity,
	}
}

export function compareProjectDirectoryRisk(a: ProjectRisk, b: ProjectRisk): number {
	return b.level - a.level
		|| (a.level ? b.overdueTasks - a.overdueTasks || b.dueSoonTasks - a.dueSoonTasks : 0)
		|| (a.deadline === b.deadline ? 0 : a.deadline - b.deadline)
}
