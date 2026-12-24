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

const MAX_PROJECT_SCOPES = 20
// The server allows 50 subscriptions, four of them events, and old and new scopes overlap on a change.
const MAX_SCOPES = 22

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

	const projects = client.getQueryData<ProjectListResult>(projectKeys.list())?.projects
	if (!projects) return ['tasks']
	const archived = new Set(projects.filter(({is_archived}) => is_archived).map(({id}) => id))
	const ids = descendantIds(projects, project).filter(id => id === project || !archived.has(id))
	return ids.length > MAX_PROJECT_SCOPES ? ['tasks'] : ids.map((id): LiveScope => `project:${id}`)
}

function resolveScopes(client: QueryClient, source: LiveScopeSource | undefined): LiveScope[] {
	if (source === undefined) return []
	if (source === 'projects') return [source]
	if ('task' in source) return source.task > 0 ? [`task:${source.task}`] : []
	return projectScopes(client, source)
}

export function useLiveScopes(refresh: (client: QueryClient, queryKey: QueryKey) => void) {
	const client = useQueryClient()
	const cache = client.getQueryCache()
	const socket = useWebSocket()
	const held = new Map<LiveScope, HeldScope>()
	let reconcileQueued = false

	const scopesOf = (query: Query) => resolveScopes(client, query.meta?.liveScopes)

	function hold(scope: LiveScope) {
		if (held.has(scope)) return
		// Everything but the project index is already covered by all tasks, without a gap when narrowing.
		const since = scope === 'projects' ? undefined : held.get('tasks')?.since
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
			const candidates = [held.get(scope)?.since, scope === 'projects' ? undefined : held.get('tasks')?.since]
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
		let wanted = new Set(cache.findAll({type: 'active'}).flatMap(scopesOf))
		if (wanted.size > MAX_SCOPES) {
			wanted = new Set(wanted.has('projects') ? ['projects', 'tasks'] : ['tasks'])
		}
		wanted.forEach(hold)
		release([...held.keys()].filter(scope => !wanted.has(scope)))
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
