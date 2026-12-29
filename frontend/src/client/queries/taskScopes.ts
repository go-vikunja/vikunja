import type {QueryClient, QueryKey} from '@tanstack/vue-query'
import type {TaskCollection} from '@/client/generated'
import {kanbanKeys} from './kanban'
import {
	getCachedProject,
	getSavedFilterIdFromProjectId,
	projectKeys,
	type ProjectListResult,
} from './projects'
import {savedFilterKeys, type SavedFilterResponse} from './savedFilters'
import {taskKeys, type TaskFilterParams} from './tasks'

export type CollectionScope = {
	project: number | null | undefined
	view: number
	params: TaskFilterParams
	isBoard: boolean
}

export function listScope(key: QueryKey): CollectionScope {
	return {
		project: taskKeys.projectOf(key),
		view: taskKeys.viewOf(key) ?? 0,
		params: taskKeys.paramsOf(key) ?? {},
		isBoard: false,
	}
}

export function boardScope(key: QueryKey): CollectionScope {
	return {
		project: kanbanKeys.projectOf(key),
		view: kanbanKeys.viewOf(key) ?? 0,
		params: kanbanKeys.paramsOf(key) ?? {},
		isBoard: true,
	}
}

// Favorites and saved filters span projects.
export function isRealProject(project: number | null | undefined): project is number {
	return typeof project === 'number' && project > 0
}

function scopeView(client: QueryClient, {project, view}: CollectionScope) {
	return project ? getCachedProject(project, client)?.views?.find(item => item.id === view) : undefined
}

// A project missing from the index counts as a descendant, because its parents are unknown.
function isDescendant(client: QueryClient, project: number, ancestor: number): boolean {
	const projects = client.getQueryData<ProjectListResult>(projectKeys.list())?.projects ?? []
	let current = projects.find(item => item.id === project)
	if (!current) return true
	while (current) {
		const parent: number = current.parent_project_id
		if (parent === ancestor) return true
		current = projects.find(item => item.id === parent)
	}
	return false
}

// Whether tasks of `project` can be part of the scope. null: the project is unknown.
export function scopeCovers(client: QueryClient, scope: CollectionScope, project: number | null): boolean {
	if (project === null || !isRealProject(scope.project) || scope.project === project) return true
	// Boards never include subprojects.
	if (scope.isBoard) return false
	const includesSubprojects = scope.params.include_subprojects
		|| scopeView(client, scope)?.filter?.include_subprojects
	return Boolean(includesSubprojects) && isDescendant(client, project, scope.project)
}

export type ScopeRules = {
	// Task fields the filters and the search look at
	filterFields: ReadonlySet<string>
	sortFields: readonly string[]
}

const SEARCHED_FIELDS = ['title', 'description', 'index', 'project_id']
const UNIQUE_SORT_FIELDS = ['id', 'index']

function wordsOf(filter: string | undefined): string[] {
	return filter?.match(/\w+/g) ?? []
}

// undefined: the view or the saved filter is not cached, so any change could matter.
export function scopeRules(client: QueryClient, scope: CollectionScope): ScopeRules | undefined {
	const view = scope.view ? scopeView(client, scope) : undefined
	if (scope.view && !view) return undefined
	const savedFilterId = getSavedFilterIdFromProjectId(scope.project ?? 0)
	const saved = savedFilterId > 0
		? client.getQueryData<SavedFilterResponse>(savedFilterKeys.detail(savedFilterId))?.filters
		: undefined
	if (savedFilterId > 0 && !saved) return undefined

	const collections: (Partial<TaskCollection> | undefined)[] = [
		{
			filter: scope.params.filter,
			s: scope.params.q,
		},
		view?.filter,
		saved,
		...(view?.bucket_configuration_mode === 'filter' ? view.bucket_configuration ?? [] : []).map(item => item.filter),
	]
	const filterFields = new Set(collections.flatMap(collection => wordsOf(collection?.filter)))
	if (filterFields.has('project')) filterFields.add('project_id')
	if (collections.some(collection => collection?.s)) SEARCHED_FIELDS.forEach(field => filterFields.add(field))

	const sortFields = [...(scope.params.sort_by ?? []), ...(saved?.sort_by ?? [])]
	// The server breaks ties by position in a view.
	if (view && !sortFields.some(field => UNIQUE_SORT_FIELDS.includes(field))) sortFields.push('position')

	return {
		filterFields,
		sortFields,
	}
}
