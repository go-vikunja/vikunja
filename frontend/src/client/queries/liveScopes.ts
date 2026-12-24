export type LiveScope = 'projects' | 'tasks' | `project:${number}` | `task:${number}`

export function isLiveScope(value: string): value is LiveScope {
	return /^(projects|tasks|(project|task):\d+)$/.test(value)
}

// Plain data, not the resolved scopes: subprojects can change while a query keeps its meta.
export type LiveScopeSource =
	| 'projects'
	| {task: number}
	| {
		project: number | null,
		view: number,
		includeSubprojects: boolean,
	}
