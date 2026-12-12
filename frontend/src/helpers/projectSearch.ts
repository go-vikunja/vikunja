import type {ProjectResponse} from '@/client/queries/projects'

export function rankProjectsForSearch(projects: readonly ProjectResponse[], value: string): ProjectResponse[] {
	const normalized = value.trim().toLowerCase()
	if (!normalized) {
		return [...projects]
	}
	const terms = normalized.split(/\s+/u)
	return projects.flatMap(project => {
		const title = project.title.toLowerCase()
		const identifier = project.identifier.toLowerCase()
		const description = project.description.toLowerCase()
		const fields = [title, identifier]
		if (fields.includes(normalized)) {
			return [{project, rank: 0}]
		}
		if (fields.some(field => field.startsWith(normalized))) {
			return [{project, rank: 1}]
		}
		if (terms.every(term => fields.some(field => field.includes(term)))) {
			return [{project, rank: 2}]
		}
		if (terms.every(term => [...fields, description].some(field => field.includes(term)))) {
			return [{project, rank: 3}]
		}
		return []
	}).sort((a, b) => a.rank - b.rank).map(({project}) => project)
}
