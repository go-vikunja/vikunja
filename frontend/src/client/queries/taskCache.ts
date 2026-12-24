import {hashKey, type QueryClient, type QueryKey} from '@tanstack/vue-query'
import type {Bucket, ProjectView, Task} from '@/client/generated'
import {getDefaultBucketId, mapTasksDeep, mergeTask, removeTasks} from '@/helpers/task'
import {
	normalizeTask,
	taskKeys,
	type PaginatedTaskResponse,
	type TaskFilterParams,
	type TaskResponse,
} from './tasks'
import {bucketKeys, kanbanKeys, type BoardData} from './kanban'
import {totalPagesFor} from './pagination'
import {getCachedProject} from './projects'
import {
	boardScope,
	isRealProject,
	listScope,
	scopeCovers,
	type CollectionScope,
} from './taskScopes'

// Applies `update` to every cached copy of task `id` (detail, lists, boards, nested relations),
// so a mutation response patches all mounted views without refetching them.
export function mapTaskEverywhere(
	client: QueryClient,
	id: number,
	update: (task: TaskResponse) => TaskResponse,
) {
	const map = (tasks: readonly TaskResponse[]) =>
		mapTasksDeep(tasks, id, task => update(normalizeTask(task))).map(normalizeTask)
	const holds = (tasks: readonly TaskResponse[]) => containsTask(tasks, id)
	client.setQueriesData<TaskResponse[]>({queryKey: taskKeys.allLists}, current =>
		current && holds(current) ? map(current) : undefined,
	)
	client.setQueriesData<TaskResponse>({queryKey: taskKeys.details}, current =>
		current && holds([current]) ? map([current])[0] : undefined,
	)
	client.setQueriesData<PaginatedTaskResponse>({queryKey: taskKeys.lists}, current =>
		current && holds(current.items) ? {...current, items: map(current.items)} : undefined,
	)
	client.setQueriesData<BoardData>({queryKey: kanbanKeys.all}, current => {
		if (!current) return undefined
		const buckets = current.buckets.map(bucket =>
			holds(bucket.tasks) ? {...bucket, tasks: map(bucket.tasks)} : bucket,
		)
		return buckets.some((bucket, index) => bucket !== current.buckets[index])
			? {...current, buckets}
			: undefined
	})
}

export type TaskMatch = (task: Task) => boolean

// undefined: task absent, entry stays untouched
type TaskRemoval = (tasks: readonly TaskResponse[]) => TaskResponse[] | undefined

// Relations cross projects, so a move only drops top-level membership.
const dropMembership = (id: number): TaskRemoval => tasks => tasks.some(task => task.id === id)
	? tasks.filter(task => task.id !== id)
	: undefined

// Lists that expand subtasks also hold tasks of other projects; those did not move.
const dropMoved = (id: number, destination: number): TaskRemoval => tasks =>
	tasks.some(task => task.id === id && task.project_id !== destination)
		? dropMembership(id)(tasks)
		: undefined

const dropEverywhere = (matches: TaskMatch): TaskRemoval => tasks => containsMatch(tasks, matches)
	? removeTasks(tasks, matches).map(normalizeTask)
	: undefined

export function containsMatch(tasks: readonly Task[], matches: TaskMatch): boolean {
	return tasks.some(task => matches(task)
		|| Object.values(task.related_tasks ?? {}).some(children => containsMatch(children ?? [], matches)))
}

export function containsTask(tasks: readonly Task[], id: number): boolean {
	return containsMatch(tasks, task => task.id === id)
}

export function taskQueryKeys(client: QueryClient, id: number): QueryKey[] {
	return [
		...client.getQueriesData<TaskResponse>({queryKey: taskKeys.details})
			.filter(([, task]) => task && containsTask([task], id)),
		...client.getQueriesData<TaskResponse[]>({queryKey: taskKeys.allLists})
			.filter(([, tasks]) => tasks && containsTask(tasks, id)),
		...client.getQueriesData<PaginatedTaskResponse>({queryKey: taskKeys.lists})
			.filter(([, list]) => list && containsTask(list.items, id)),
		...client.getQueriesData<BoardData>({queryKey: kanbanKeys.all})
			.filter(([, board]) => board?.buckets.some(bucket => containsTask(bucket.tasks, id))),
	].map(([key]) => key)
}

function removeFromCollections(
	client: QueryClient,
	remove: TaskRemoval,
	inScope: (scope: CollectionScope) => boolean = () => true,
) {
	for (const [key, tasks] of client.getQueriesData<TaskResponse[]>({queryKey: taskKeys.allLists})) {
		if (!tasks || !inScope(listScope(key))) continue
		const items = remove(tasks)
		if (items) client.setQueryData(key, items)
	}
	// Every cached page of a scope shares total and total_pages, not only the page holding the task.
	const removedPerScope = new Map<string, number>()
	const scopeOf = (key: QueryKey) => hashKey(key.slice(0, -1))
	for (const [key, list] of client.getQueriesData<PaginatedTaskResponse>({queryKey: taskKeys.lists})) {
		if (!list || !inScope(listScope(key))) continue
		const items = remove(list.items)
		if (!items) continue
		client.setQueryData(key, {...list, items})
		removedPerScope.set(scopeOf(key), (removedPerScope.get(scopeOf(key)) ?? 0) + list.items.length - items.length)
	}
	for (const [key, list] of client.getQueriesData<PaginatedTaskResponse>({queryKey: taskKeys.lists})) {
		const removed = removedPerScope.get(scopeOf(key))
		if (!list || !removed) continue
		const total = Math.max(0, list.total - removed)
		const total_pages = totalPagesFor(list, total)
		client.setQueryData(key, {...list, total, total_pages})
	}
	for (const [key, board] of client.getQueriesData<BoardData>({queryKey: kanbanKeys.all})) {
		if (!board || !inScope(boardScope(key))) continue
		const next = removeFromBoard(board, remove)
		if (next) client.setQueryData(key, next)
	}
}

function removeFromBoard(board: BoardData, remove: TaskRemoval): BoardData | undefined {
	const buckets = board.buckets.map(bucket => {
		const tasks = remove(bucket.tasks)
		if (!tasks) return bucket
		return {...bucket, tasks, count: Math.max(0, bucket.count - (bucket.tasks.length - tasks.length))}
	})
	return buckets.some((bucket, index) => bucket !== board.buckets[index]) ? {...board, buckets} : undefined
}

// A move keeps pseudo-project boards (membership is server-decided), so the drag source drops its own card.
export function removeTaskFromBoard(client: QueryClient, key: QueryKey, id: number) {
	client.setQueryData<BoardData>(key, board => board && removeFromBoard(board, dropMembership(id)))
}

export function replaceTaskEverywhere(client: QueryClient, updated: Task) {
	if (updated.id === undefined) return
	const destination = updated.project_id
	if (destination) {
		removeFromCollections(client, dropMoved(updated.id, destination), scope =>
			isRealProject(scope.project) && !scopeCovers(client, scope, destination))
	}
	mapTaskEverywhere(client, updated.id, current => normalizeTask(mergeTask(current, updated)))
}

// Leaves the detail queries of the matching tasks alone; their owner decides between removal and refetch.
export function removeTaskCopies(client: QueryClient, matches: TaskMatch) {
	removeFromCollections(client, dropEverywhere(matches))
	client.setQueriesData<TaskResponse>({queryKey: taskKeys.details}, current =>
		current && !matches(current) && containsMatch([current], matches)
			? normalizeTask(removeTasks([current], matches)[0])
			: undefined,
	)
}

export function findCachedTask(client: QueryClient, id: number): TaskResponse | undefined {
	const cards = client.getQueriesData<BoardData>({queryKey: kanbanKeys.all})
		.flatMap(([, board]) => board?.buckets.flatMap(bucket => bucket.tasks) ?? [])
	const items = [
		...client.getQueriesData<PaginatedTaskResponse>({queryKey: taskKeys.lists}).map(([, list]) => list?.items),
		...client.getQueriesData<TaskResponse[]>({queryKey: taskKeys.allLists}).map(([, list]) => list),
	].flatMap(list => list ?? [])
	const details = client.getQueriesData<TaskResponse>({queryKey: taskKeys.details})
		.flatMap(([, detail]) => detail ?? [])
	return [...cards, ...items, ...details].find(task => task.id === id)
}

// setQueryData would make patched queries look freshly fetched and clear their stale mark or error.
export function keepFetchState(client: QueryClient, patch: () => void) {
	const before = client.getQueryCache().getAll().map(query => ({
		query,
		state: query.state,
	}))
	patch()
	for (const {query, state} of before) {
		if (query.state.dataUpdateCount === state.dataUpdateCount) continue
		query.setState({
			dataUpdatedAt: state.dataUpdatedAt,
			isInvalidated: state.isInvalidated,
			status: state.status,
			error: state.error,
		})
	}
}

export function removeTaskEverywhere(client: QueryClient, id: number) {
	client.removeQueries({queryKey: [...taskKeys.details, id]})
	removeTaskCopies(client, task => task.id === id)
}

export function repositionInLists(client: QueryClient, id: number, view: number, position: number) {
	for (const [key, list] of client.getQueriesData<PaginatedTaskResponse>({queryKey: taskKeys.lists})) {
		const params = taskKeys.paramsOf(key)
		if (!list || !params || taskKeys.viewOf(key) !== view) continue
		if (!list.items.some(task => task.id === id && task.position !== position)) continue
		const direction = params.order_by?.[0] === 'desc' ? -1 : 1
		const items = list.items.map(task => task.id === id ? {...task, position} : task)
		client.setQueryData(key, {
			...list,
			items: params.sort_by?.[0] === 'position'
				? items.sort((a, b) => direction * (a.position - b.position))
				: items,
		})
	}
}

export function cachedTaskBucketId(client: QueryClient, task: number, view: number): number | undefined {
	for (const [, detail] of client.getQueriesData<TaskResponse>({queryKey: taskKeys.details})) {
		if (detail?.id !== task) continue
		const bucket = detail.buckets?.find(item => item.project_view_id === view)
		if (bucket?.id !== undefined) return bucket.id
	}
	return undefined
}

export function cachedViewBuckets(client: QueryClient, project: number, view: number) {
	const board = client.getQueriesData<BoardData>({queryKey: kanbanKeys.view(project, view)})
		.find(([, data]) => data)?.[1]
	return board?.buckets ?? client.getQueryData<Bucket[]>(bucketKeys.list(project, view))
}

// The detail's buckets array is the only source of the bucket label and nothing refetches it.
// Returns false if the bucket is not cached.
export function setTaskBucket(
	client: QueryClient,
	{project, view, bucket, task}: {project: number, view: number, bucket: number, task: number},
): boolean {
	const target = cachedViewBuckets(client, project, view)?.find(item => item.id === bucket)
	if (!target) return false
	const {tasks: _tasks, ...entry} = target
	mapTaskEverywhere(client, task, current => current.buckets
		? {
			...current,
			buckets: current.buckets.map(item => item.project_view_id === view
				? {...entry, project_view_id: view}
				: item),
		}
		: current)
	return true
}

// Mirrors the server, which places a task without a stored position above the view's lowest one.
function positionAboveBoard(board: BoardData, task: TaskResponse): number {
	const lowest = Math.min(...board.buckets.flatMap(bucket => bucket.tasks.map(item => item.position)))
	return Number.isFinite(lowest) && lowest > 0 ? lowest / 2 : task.index * 2 ** 16
}

// Filter buckets are server-decided and a filtered or searched board may not match the task.
function canPatchBoard(view: ProjectView | undefined, params: TaskFilterParams | undefined): view is ProjectView {
	return view !== undefined
		&& view.bucket_configuration_mode !== 'filter'
		&& !params?.filter
		&& !params?.q
}

// Like the server, a done task goes to the done bucket even when another bucket was requested.
function targetBucketId(view: ProjectView, board: BoardData, task: TaskResponse): number | undefined {
	if (task.done && view.done_bucket_id) return view.done_bucket_id
	// The response only echoes the requested bucket, which belongs to the one view it was requested for.
	if (board.buckets.some(bucket => bucket.id === task.bucket_id)) return task.bucket_id
	return getDefaultBucketId(view, board.buckets)
}

export function insertTaskIntoBoards(client: QueryClient, created: Task) {
	const task = normalizeTask(created)
	const unpatchable: QueryKey[] = []
	for (const [key, board] of client.getQueriesData<BoardData>({queryKey: kanbanKeys.all})) {
		const project = kanbanKeys.projectOf(key)
		const viewId = kanbanKeys.viewOf(key)
		if (!board || project === undefined || project !== task.project_id || viewId === undefined) continue
		const view = getCachedProject(project, client)?.views?.find(item => item.id === viewId)
		if (!canPatchBoard(view, kanbanKeys.paramsOf(key))) {
			unpatchable.push(key)
			continue
		}
		const target = targetBucketId(view, board, task)
		if (target === undefined) continue
		// A card left over from another tab would otherwise show twice.
		const deduped = removeFromBoard(board, dropMembership(task.id)) ?? board
		const position = task.positions?.find(item => item.project_view_id === viewId)?.position
			?? (task.position || positionAboveBoard(deduped, task))
		client.setQueryData(key, {
			...deduped,
			buckets: deduped.buckets.map(bucket => bucket.id === target
				? {...bucket, count: bucket.count + 1, tasks: [{...task, bucket_id: target, position}, ...bucket.tasks]}
				: bucket),
		})
	}
	for (const queryKey of unpatchable) {
		void client.invalidateQueries({
			queryKey,
			exact: true,
			refetchType: 'active',
		})
	}
}

export async function invalidateTaskMembership(
	client: QueryClient,
	id?: number,
	refetchType: 'none' | 'active' = 'none',
) {
	await Promise.all([
		client.invalidateQueries({queryKey: taskKeys.lists, refetchType}),
		client.invalidateQueries({queryKey: taskKeys.allLists, refetchType}),
		// Refetching a board returns only the first page per bucket, so mutations patch it instead of refetching.
		client.invalidateQueries({queryKey: kanbanKeys.all, refetchType: 'none'}),
		...(id === undefined ? [] : [client.invalidateQueries({queryKey: [...taskKeys.details, id], refetchType})]),
	])
}
