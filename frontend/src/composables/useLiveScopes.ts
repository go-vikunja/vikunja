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

interface HeldScope {
	release: () => void
	since?: number
	inherited: boolean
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

// The project index leaves out projects only readable as an instance admin, as all tasks does.
function isCoveredByAllTasks(client: QueryClient, scope: LiveScope): boolean {
	if (scope === 'projects') return false
	if (scope === 'tasks') return true
	const projectId = projectIdOf(client, scope)
	return client.getQueryData<ProjectListResult>(projectKeys.list())
		?.projects.some(({id}) => id === projectId) ?? false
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
	let reconcileQueued = false

	const scopesOf = (query: Query) => resolveScopes(client, query.meta?.liveScopes)

	function allTasksSince(scope: LiveScope): number | undefined {
		const since = held.get('tasks')?.since
		return since !== undefined && isCoveredByAllTasks(client, scope) ? since : undefined
	}

	function hold(scope: LiveScope) {
		if (held.has(scope) || held.size >= MAX_HELD_SCOPES) return
		const since = allTasksSince(scope)
		held.set(scope, {
			release: socket.subscribeScope(scope),
			since,
			inherited: since !== undefined,
		})
	}

	function coveredSince(scopes: LiveScope[]): number | undefined {
		if (scopes.length === 0) return undefined
		let latest = 0
		for (const scope of scopes) {
			const candidates = [held.get(scope)?.since, allTasksSince(scope)]
			const since = Math.min(...candidates.filter(value => value !== undefined))
			if (since === Infinity) return undefined
			latest = Math.max(latest, since)
		}
		return latest
	}

	const isCovered = (query: Query) => coveredSince(scopesOf(query)) !== undefined

	function endCoverage(end: () => void) {
		const covered = cache.getAll().filter(isCovered)
		end()
		const uncovered = new Set(covered.filter(query => !isCovered(query)))
		if (uncovered.size === 0) return
		void client.invalidateQueries({
			predicate: query => uncovered.has(query),
			refetchType: 'none',
		})
	}

	function release(scopes: LiveScope[]) {
		if (scopes.length === 0) return
		endCoverage(() => {
			for (const scope of scopes) {
				held.get(scope)?.release()
				held.delete(scope)
			}
		})
	}

	function reconcile() {
		reconcileQueued = false
		const wanted = limitScopes(cache.findAll({type: 'active'}).map(scopesOf))
		wanted.forEach(hold)
		release([...held.keys()].filter(scope => !wanted.has(scope)))
		// Those that did not fit before the release.
		wanted.forEach(hold)
	}

	// Deferred, so a navigation adds the next page's scopes before this drops the previous page's.
	function queueReconcile() {
		if (reconcileQueued) return
		reconcileQueued = true
		queueMicrotask(() => {
			if (reconcileQueued) reconcile()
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
			queueReconcile()
		}
		if (event.type === 'observerRemoved') queueReconcile()
	})

	const stopAcknowledging = socket.onScopeAcknowledged((scope, acknowledgedAt) => {
		const entry = held.get(scope)
		if (!entry || entry.inherited) return
		entry.since = acknowledgedAt
		for (const query of cache.getAll()) {
			const scopes = scopesOf(query)
			if (!scopes.includes(scope) && scope !== 'tasks') continue
			const since = coveredSince(scopes)
			const {dataUpdatedAt, fetchStatus} = query.state
			if (since === undefined || dataUpdatedAt === 0 || dataUpdatedAt >= since) continue
			if (fetchStatus === 'idle') refresh(client, query.queryKey)
		}
	})

	watch(socket.authenticated, authenticated => {
		if (authenticated) return
		endCoverage(() => held.forEach(entry => {
			entry.since = undefined
			entry.inherited = false
		}))
	}, {flush: 'sync'})

	reconcile()

	onScopeDispose(() => {
		stopObserving()
		stopAcknowledging()
		reconcileQueued = false
		release([...held.keys()])
	})
}
