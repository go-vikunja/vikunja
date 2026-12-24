export interface ProjectHistory {
	id: number;
}

export function getHistory(): ProjectHistory[] {
	const savedHistory = localStorage.getItem('projectHistory')
	if (savedHistory === null) {
		return []
	}

	return JSON.parse(savedHistory)
}

function saveHistory(history: ProjectHistory[]) {
	if (history.length === 0) {
		localStorage.removeItem('projectHistory')
		return
	}

	localStorage.setItem('projectHistory', JSON.stringify(history))
}

const MAX_SAVED_PROJECTS = 6

export function saveProjectToHistory(project: ProjectHistory) {
	const others = getHistory().filter(({id}) => id !== project.id)
	saveHistory([project, ...others].slice(0, MAX_SAVED_PROJECTS))
}

export function removeProjectFromHistory(project: ProjectHistory) {
	saveHistory(getHistory().filter(({id}) => id !== project.id))
}
