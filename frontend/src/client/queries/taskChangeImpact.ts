import type {Query, QueryClient, QueryKey} from '@tanstack/vue-query'
import {bucketHasMore, kanbanKeys, type BoardData} from './kanban'
import {containsTask} from './taskCache'
import type {TaskChange} from './taskRecords'
import {
	boardScope,
	isRealProject,
	listScope,
	scopeCovers,
	scopeRules,
	type CollectionScope,
	type ScopeRules,
} from './taskScopes'
import {taskKeys, type PaginatedTaskResponse, type TaskResponse} from './tasks'

type TaskList = PaginatedTaskResponse | TaskResponse[]

export function isFetching(query: Query): boolean {
	return query.state.fetchStatus !== 'idle'
}

export function itemsOf(data: TaskList | undefined): TaskResponse[] {
	return Array.isArray(data) ? data : data?.items ?? []
}

export function isWholeList(data: TaskList): boolean {
	return Array.isArray(data) || data.total_pages <= 1
}

export function listQueries(client: QueryClient) {
	const cache = client.getQueryCache()
	return [
		...cache.findAll({queryKey: taskKeys.lists}),
		...cache.findAll({queryKey: taskKeys.allLists}),
	]
}

function dependsOn({filterFields, sortFields}: ScopeRules, fields: readonly string[]): boolean {
	return fields.some(field => filterFields.has(field) || sortFields.includes(field))
}

// Position and bucket are per view, so they are compared with the placements instead.
function contentFields({changed_fields}: TaskChange): string[] {
	return ['updated', ...changed_fields.filter(field => field !== 'position' && field !== 'bucket_id')]
}

function membershipMayChange(
	scope: CollectionScope,
	change: TaskChange,
	{isHeld, covers, isWhole}: {isHeld: boolean, covers: boolean, isWhole: boolean},
): boolean {
	const hasMoved = change.changed_fields.includes('project_id')
	if (!covers) return (isHeld || hasMoved) && !isWhole
	if (!isHeld) return change.operation === 'created' || (hasMoved && isRealProject(scope.project))
	// The project index may be too old to tell where the new project belongs.
	return hasMoved && isRealProject(scope.project) && scope.project !== change.record.project_id
}

function isOrderAffected({changed_fields, placements}: TaskChange, {held, data, scope, rules}: {
	held: TaskResponse | undefined
	data: TaskList
	scope: CollectionScope
	rules: ScopeRules
}): boolean {
	if (!changed_fields.includes('position') || !rules.sortFields.includes('position')) return false
	const isWhole = isWholeList(data)
	if (!held) return !isWhole
	const placement = placements.find(item => item.project_view_id === scope.view)
	if (!placement) return true
	const isSortedLocally = isWhole && !Array.isArray(data) && rules.sortFields[0] === 'position'
	return held.position !== placement.position && !isSortedLocally
}

function isListAffected(client: QueryClient, query: Query, change: TaskChange): boolean {
	const data = query.state.data as TaskList | undefined
	const scope = listScope(query.queryKey)
	const items = itemsOf(data)
	const held = items.find(task => task.id === change.id)
	const covers = scopeCovers(client, scope, change.record.project_id)
		// A subtask from another project
		|| held?.project_id === change.record.project_id
	if (isFetching(query) && (covers || containsTask(items, change.id))) return true
	if (!data) return false

	if (membershipMayChange(scope, change, {
		isHeld: held !== undefined,
		covers,
		isWhole: isWholeList(data),
	})) return true
	if (!covers) return held !== undefined && Boolean(scope.params.expand?.includes('subtasks'))

	const rules = scopeRules(client, scope)
	if (!rules) return change.changed_fields.length > 0
	if (dependsOn(rules, contentFields(change))) return true
	if (change.changed_fields.includes('bucket_id') && rules.filterFields.has('bucket_id')) return true
	return isOrderAffected(change, {
		held,
		data,
		scope,
		rules,
	})
}

// Unfiltered boards of the task's project follow its placement instead.
function isUnplacedChange({operation, changed_fields, placements}: TaskChange, {scope, rules, isHeld, isWhole}: {
	scope: CollectionScope
	rules: ScopeRules
	isHeld: boolean
	isWhole: boolean
}): boolean {
	const placement = placements.find(item => item.project_view_id === scope.view)
	if (placement?.bucket_id && rules.filterFields.size === 0) return false
	const hasMoved = changed_fields.includes('project_id') && isRealProject(scope.project)
	if (!isHeld && (operation === 'created' || hasMoved)) return true
	const isMovedInView = changed_fields.some(field => field === 'position' || field === 'bucket_id')
	return isMovedInView && (isHeld ? !placement : !isWhole)
}

function isBoardAffected(client: QueryClient, query: Query, change: TaskChange): boolean {
	const board = query.state.data as BoardData | undefined
	const scope = boardScope(query.queryKey)
	const covers = scopeCovers(client, scope, change.record.project_id)
	const isNested = board?.buckets.some(bucket => containsTask(bucket.tasks, change.id)) ?? false
	if (isFetching(query) && (covers || isNested)) return true
	if (!board) return false

	const isHeld = board.buckets.some(bucket => bucket.tasks.some(task => task.id === change.id))
	const isWhole = !board.buckets.some(bucketHasMore)
	if (!covers) return !isHeld && membershipMayChange(scope, change, {
		isHeld,
		covers,
		isWhole,
	})

	// Filter buckets have no placement; only the server knows which one holds the task.
	const isPlaced = change.placements.some(item => item.project_view_id === scope.view)
	if (scope.project === change.record.project_id && !isPlaced) return true

	const rules = scopeRules(client, scope)
	if (!rules) return change.operation === 'created' || change.changed_fields.length > 0
	if (dependsOn({...rules, sortFields: []}, contentFields(change))) return true
	return isUnplacedChange(change, {
		scope,
		rules,
		isHeld,
		isWhole,
	})
}

function isDetailAffected(query: Query, change: TaskChange): boolean {
	const detail = query.state.data as TaskResponse | undefined
	if (query.queryKey[2] !== change.id) return isFetching(query) && detail !== undefined && containsTask([detail], change.id)
	return isFetching(query)
		// Permission, subscription and buckets differ in another project.
		|| change.operation === 'created'
		|| change.changed_fields.includes('project_id')
}

// Call it before patching: it compares the change with the cached copies.
export function queriesAffectedBy(client: QueryClient, change: TaskChange): QueryKey[] {
	const cache = client.getQueryCache()
	return [
		...listQueries(client).filter(query => isListAffected(client, query, change)),
		...cache.findAll({queryKey: kanbanKeys.all}).filter(query => isBoardAffected(client, query, change)),
		...cache.findAll({queryKey: taskKeys.details}).filter(query => isDetailAffected(query, change)),
	].map(({queryKey}) => queryKey)
}

// For changes that only bump the task's `updated` time. null: its project is unknown.
export function queriesUsingUpdatedTime(client: QueryClient, project: number | null): QueryKey[] {
	const isAffected = (scope: CollectionScope) => {
		if (!scopeCovers(client, scope, project)) return false
		const rules = scopeRules(client, scope)
		return !rules || dependsOn(scope.isBoard ? {
			...rules,
			sortFields: [],
		} : rules, ['updated'])
	}
	return [
		...listQueries(client).filter(({queryKey}) => isAffected(listScope(queryKey))),
		...client.getQueryCache().findAll({queryKey: kanbanKeys.all})
			.filter(({queryKey}) => isAffected(boardScope(queryKey))),
	].filter(({state}) => state.data !== undefined).map(({queryKey}) => queryKey)
}
