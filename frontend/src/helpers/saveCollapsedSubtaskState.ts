const key = 'collapsedSubtasks'

export type CollapsedSubtasks = {[id: number]: boolean}

function getAllState() {
	const saved = localStorage.getItem(key)
	return saved === null
		? {}
		: JSON.parse(saved)
}

export const saveCollapsedSubtaskState = (
	projectId: number,
	collapsedSubtasks: CollapsedSubtasks,
) => {
	const state = getAllState()
	state[projectId] = {...collapsedSubtasks}
	for (const taskId of Object.keys(state[projectId] ?? {})) {
		if (!state[projectId][taskId]) {
			delete state[projectId][taskId]
		}
	}
	localStorage.setItem(key, JSON.stringify(state))
}

export function getCollapsedSubtaskState(projectId: number) {
	const state = getAllState()
	return typeof state[projectId] !== 'undefined'
		? state[projectId]
		: {}
}
