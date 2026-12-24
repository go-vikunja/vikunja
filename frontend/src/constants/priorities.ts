export const PRIORITIES = {
	'UNSET': 0,
	'LOW': 1,
	'MEDIUM': 2,
	'HIGH': 3,
	'URGENT': 4,
	'DO_NOW': 5,
} as const

export type Priority = typeof PRIORITIES[keyof typeof PRIORITIES]

export const PRIORITY_LABELS: Record<Priority, string> = {
	[PRIORITIES.UNSET]: 'task.priority.unset',
	[PRIORITIES.LOW]: 'task.priority.low',
	[PRIORITIES.MEDIUM]: 'task.priority.medium',
	[PRIORITIES.HIGH]: 'task.priority.high',
	[PRIORITIES.URGENT]: 'task.priority.urgent',
	[PRIORITIES.DO_NOW]: 'task.priority.doNow',
}
