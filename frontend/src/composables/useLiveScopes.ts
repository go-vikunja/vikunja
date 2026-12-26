import {
	onScopeDispose,
	watch,
} from 'vue'
import {
	useQueryClient,
	type Query,
	type QueryClient,
	type QueryKey,
} from '@tanstack/vue-query'
import {useWebSocket} from './useWebSocket'
import type {
	LiveScope,
	LiveScopeSource,
} from '@/client/queries/liveScopes'
import {
	descendantIds,
	getCachedProject,
	projectKeys,
	type ProjectListResult,
} from '@/client/queries/projects'
import {
	taskKeys,
	type TaskResponse,
} from '@/client/queries/tasks'

const MAX_PROJECT_SCOPES = 20
// The server allows 50 subscriptions, four of them events, and old and new scopes overlap on a change.
const MAX_SCOPES = 22
const MAX_HELD_SCOPES = 46
// A navigation closes the previous page before the next one has loaded far enough to need its scopes.
const RELEASE_DELAY_MS = 1000

interface HeldScope {
	release: () => void
	isAcknowledged: boolean
}

function projectScopes(
	client: QueryClient,
	{project, view: viewId, includeSubprojects}: Extract<LiveScopeSource, {project: unknown}>,
): LiveScope[] {
	// Favorites, saved filters and lists across projects.
	if (project === null || project <= 0) return ['tasks']

	const view = getCachedProject(project, client)?.views.find(({id}) => id === viewId)
	const withSubprojects = view?.view_kind !== 'kanban' &&
		(includeSubprojects || view?.filter?.include_subprojects)
	if (!withSubprojects) return [`project:${project}`]

	// Kept next to all tasks, which leaves out projects only readable as an instance admin.
	const fallback: LiveScope[] = [`project:${project}`, 'tasks']
	const projects = client.getQueryData<ProjectListResult>(projectKeys.list())?.projects
	if (!projects) return fallback
	const archived = new Set(projects.filter(({is_archived}) => is_archived).map(({id}) => id))
	const ids = descendantIds(projects, project).filter(id => id === project || !archived.has(id))
	return ids.length > MAX_PROJECT_SCOPES ? fallback : ids.map((id): LiveScope => `project:${id}`)
}

function resolveScopes(client: QueryClient, source: LiveScopeSource | undefined): LiveScope[] {
	if (source === undefined) return []
	if (source === 'projects') return [source]
	if ('task' in source) return source.task > 0 ? [`task:${source.task}`] : []
	return projectScopes(client, source)
}

function projectIdOf(client: QueryClient, scope: LiveScope): number | undefined {
	const [resource, id] = scope.split(':')
	if (resource === 'project') return Number(id)
	return client.getQueriesData<TaskResponse>({queryKey: [...taskKeys.details, Number(id)]})
		.find(([, task]) => task)?.[1]?.project_id
}

// The scopes that each deliver every change `scope` stands for.
function scopesCovering(client: QueryClient, scope: LiveScope): LiveScope[] {
	if (scope === 'projects' || scope === 'tasks') return [scope]
	const projectId = projectIdOf(client, scope)
	if (!projectId) return [scope]
	// The project index leaves out projects only readable as an instance admin, as all tasks does.
	const isInIndex = client.getQueryData<ProjectListResult>(projectKeys.list())
		?.projects.some(({id}) => id === projectId)
	return [scope, `project:${projectId}`, ...(isInIndex ? ['tasks' as const] : [])]
}

// Over the limit, all tasks stands in for subprojects, then for open tasks and projects that do not fit.
function limitScopes(scopesByQuery: LiveScope[][]): Set<LiveScope> {
	const all = new Set(scopesByQuery.flat())
	if (all.size <= MAX_SCOPES) return all
	const open = new Set(scopesByQuery.flatMap(scopes => scopes.slice(0, 1)))
	const ofKind = (prefix: string) => [...open].filter(scope => scope.startsWith(prefix))
	return new Set([
		...ofKind('projects'),
		'tasks' as const,
		...ofKind('project:'),
		...ofKind('task:'),
	].slice(0, MAX_SCOPES))
}

export function useLiveScopes(refresh: (client: QueryClient, queryKey: QueryKey) => void) {
	const client = useQueryClient()
	const cache = client.getQueryCache()
	const socket = useWebSocket()
	const held = new Map<LiveScope, HeldScope>()
	// Queries whose changes have reached this connection without a gap.
	const covered = new WeakSet<Query>()
	let isReconcileQueued = false
	let releaseTimer: ReturnType<typeof setTimeout> | undefined

	const scopesOf = (query: Query) => resolveScopes(client, query.meta?.liveScopes)

	function isFollowed(query: Query, counts: (scope: HeldScope) => boolean = () => true): boolean {
		const scopes = scopesOf(query)
		return scopes.length > 0 && scopes.every(scope => scopesCovering(client, scope).some(candidate => {
			const entry = held.get(candidate)
			return entry !== undefined && counts(entry)
		}))
	}
	const isAcknowledged = (query: Query) => isFollowed(query, entry => entry.isAcknowledged)

	function hold(scope: LiveScope) {
		if (held.has(scope) || held.size >= MAX_HELD_SCOPES) return
		// A project that joined a list brings tasks nothing covered so far.
		coveredQueries().filter(query => !isFollowed(query)).forEach(query => covered.delete(query))
		held.set(scope, {
			release: socket.subscribeScope(scope),
			isAcknowledged: false,
		})
	}

	function endCoverage(queries: Query[]) {
		if (queries.length === 0) return
		const uncovered = new Set(queries)
		uncovered.forEach(query => covered.delete(query))
		void client.invalidateQueries({
			predicate: query => uncovered.has(query),
			refetchType: 'none',
		})
	}

	const coveredQueries = () => cache.getAll().filter(query => covered.has(query))

	// The server handles frames in order, so scopes held before this take over without a gap.
	function release(scopes: LiveScope[]) {
		if (scopes.length === 0) return
		for (const scope of scopes) {
			held.get(scope)?.release()
			held.delete(scope)
		}
		endCoverage(coveredQueries().filter(query => !isFollowed(query)))
	}

	const wantedScopes = () => limitScopes(cache.findAll({type: 'active'}).map(scopesOf))

	function releaseUnwanted() {
		const wanted = wantedScopes()
		release([...held.keys()].filter(scope => !wanted.has(scope)))
		// Those that did not fit before the release.
		wanted.forEach(hold)
	}

	function reconcile() {
		isReconcileQueued = false
		clearTimeout(releaseTimer)
		const wanted = wantedScopes()
		wanted.forEach(hold)
		const hasRoom = [...wanted].every(scope => held.has(scope))
		if (hasRoom) releaseTimer = setTimeout(releaseUnwanted, RELEASE_DELAY_MS)
		else releaseUnwanted()
	}

	function queueReconcile() {
		if (isReconcileQueued) return
		isReconcileQueued = true
		queueMicrotask(() => {
			if (isReconcileQueued) reconcile()
		})
	}

	const stopObserving = cache.subscribe(event => {
		const {query} = event
		if (event.type === 'updated') {
			// Subprojects and view settings decide the scopes of task lists.
			if (event.action.type === 'success' && query.queryKey[0] === projectKeys.all[0]) queueReconcile()
			return
		}
		if (query.meta?.liveScopes === undefined) return
		if (event.type === 'observerAdded' || event.type === 'observerOptionsUpdated') {
			// TanStack Query notifies before it fetches, so this subscribes first.
			if (query.isActive()) {
				scopesOf(query).forEach(scope => hold(held.size < 2 * MAX_SCOPES ? scope : 'tasks'))
			}
			if (isAcknowledged(query)) covered.add(query)
			queueReconcile()
		}
		if (event.type === 'observerRemoved') queueReconcile()
	})

	const stopAcknowledging = socket.onScopeAcknowledged((scope, acknowledgedAt) => {
		const entry = held.get(scope)
		if (!entry) return
		entry.isAcknowledged = true
		for (const query of cache.getAll()) {
			if (covered.has(query) || !isAcknowledged(query)) continue
			covered.add(query)
			const {dataUpdatedAt, fetchStatus} = query.state
			if (dataUpdatedAt === 0 || dataUpdatedAt >= acknowledgedAt || fetchStatus !== 'idle') continue
			refresh(client, query.queryKey)
		}
	})

	watch(socket.authenticated, authenticated => {
		if (authenticated) return
		held.forEach(entry => {
			entry.isAcknowledged = false
		})
		endCoverage(coveredQueries())
	}, {flush: 'sync'})

	reconcile()

	onScopeDispose(() => {
		stopObserving()
		stopAcknowledging()
		isReconcileQueued = false
		clearTimeout(releaseTimer)
		release([...held.keys()])
	})

	return {isCovered: (query: Query) => covered.has(query)}
}
