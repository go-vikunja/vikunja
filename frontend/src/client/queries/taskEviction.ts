import type {Query, QueryClient} from '@tanstack/vue-query'
import {bucketHasMore, kanbanKeys, type BoardData} from './kanban'
import {scheduleRefresh} from './refreshScheduler'
import {containsMatch, keepFetchState, removeTaskCopies, type TaskMatch} from './taskCache'
import {
	isFetching,
	isWholeList,
	itemsOf,
	listQueries,
} from './taskChangeImpact'
import {boardScope, listScope, scopeCovers} from './taskScopes'
import {taskKeys, type PaginatedTaskResponse, type TaskResponse} from './tasks'

type Eviction = {
	matches: TaskMatch
	// The project the tasks are gone from. null: unknown
	project: number | null
	// Set if only this task is gone
	task?: number
}

// Loaded data proves the outcome of removing only top-level tasks from a completely loaded collection.
function needsRefresh(
	tasks: readonly TaskResponse[],
	{matches}: Eviction,
	{covers, isWhole}: {covers: boolean, isWhole: boolean},
): boolean {
	if (!containsMatch(tasks, matches)) return covers && !isWhole
	return !isWhole || containsMatch(tasks.filter(task => !matches(task)), matches)
}

function isListAffected(client: QueryClient, query: Query, eviction: Eviction): boolean {
	const data = query.state.data as PaginatedTaskResponse | TaskResponse[] | undefined
	const scope = listScope(query.queryKey)
	const covers = scopeCovers(client, scope, eviction.project)
	const items = itemsOf(data)
	if (isFetching(query) && covers) return true
	if (!data) return false
	// Subtasks of a removed task may become part of the list on their own, or leave it.
	if (scope.params.expand?.includes('subtasks') && containsMatch(items, eviction.matches)) return true
	return needsRefresh(items, eviction, {
		covers,
		isWhole: isWholeList(data),
	})
}

function isBoardAffected(client: QueryClient, query: Query, eviction: Eviction): boolean {
	const board = query.state.data as BoardData | undefined
	const covers = scopeCovers(client, boardScope(query.queryKey), eviction.project)
	if (isFetching(query) && covers) return true
	if (!board) return false
	const cards = board.buckets.flatMap(bucket => bucket.tasks)
	// Boards have no page boundaries that shift, so dropping one loaded card is exact.
	const isLoaded = eviction.task !== undefined && cards.some(eviction.matches)
	return needsRefresh(cards, eviction, {
		covers,
		isWhole: isLoaded || !board.buckets.some(bucketHasMore),
	})
}

function isGoneDetail(query: Query, {matches, task}: Eviction): boolean {
	const detail = query.state.data as TaskResponse | undefined
	return detail ? matches(detail) : query.queryKey[2] === task
}

function isDetailAffected(query: Query, eviction: Eviction): boolean {
	const detail = query.state.data as TaskResponse | undefined
	return detail ? containsMatch([detail], eviction.matches) : isFetching(query)
}

// Drops tasks the user can no longer see. An open detail refetches and then shows why the task is gone.
export function evictTasks(client: QueryClient, eviction: Eviction) {
	const cache = client.getQueryCache()
	const details = cache.findAll({queryKey: taskKeys.details})
	const unused = details.filter(query => isGoneDetail(query, eviction) && !query.isActive() && !isFetching(query))
	const affected = [
		...listQueries(client).filter(query => isListAffected(client, query, eviction)),
		...cache.findAll({queryKey: kanbanKeys.all}).filter(query => isBoardAffected(client, query, eviction)),
		...details.filter(query => !unused.includes(query) && isDetailAffected(query, eviction)),
	].map(({queryKey}) => queryKey)

	unused.forEach(({queryKey}) => client.removeQueries({
		queryKey,
		exact: true,
	}))
	keepFetchState(client, () => removeTaskCopies(client, eviction.matches))
	affected.forEach(queryKey => scheduleRefresh(client, queryKey, {exact: true}))
}
