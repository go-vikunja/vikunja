import type {Query, QueryClient, QueryKey} from '@tanstack/vue-query'
import {captureClientRequestContext, isClientRequestContextCurrent} from '@/client/requestContext'
import {kanbanKeys, kanbanQueryAtLoadedDepth} from './kanban'

const MAX_DELAY_MS = 800
// During a burst such as an import, a watcher refetches at most this often.
const MIN_INTERVAL_MS = 3000

const waiting = new WeakSet<Query>()
const refreshedAt = new WeakMap<Query, number>()

async function refetch(client: QueryClient, query: Query) {
	const {queryKey} = query
	if (queryKey[0] === kanbanKeys.all[0]) {
		const project = kanbanKeys.projectOf(queryKey) ?? 0
		const view = kanbanKeys.viewOf(queryKey) ?? 0
		const {queryFn} = kanbanQueryAtLoadedDepth(project, view, kanbanKeys.paramsOf(queryKey))
		// The query cache reports failures.
		await query.fetch({...query.options, queryFn: queryFn as Query['options']['queryFn']}, {cancelRefetch: true})
			.catch(() => undefined)
		return
	}
	await client.refetchQueries({
		queryKey,
		exact: true,
	})
}

function enqueue(client: QueryClient, query: Query) {
	if (waiting.has(query)) return
	waiting.add(query)
	const request = captureClientRequestContext()
	const earliest = (refreshedAt.get(query) ?? 0) + MIN_INTERVAL_MS
	const delay = Math.max(0, earliest - Date.now()) + Math.random() * MAX_DELAY_MS
	setTimeout(async () => {
		// Without data there is nothing to cancel in favor of a new fetch, so TanStack would reuse the old one.
		if (query.state.data === undefined && query.state.fetchStatus !== 'idle') {
			await query.promise?.catch(() => undefined)
		}
		waiting.delete(query)
		const isCached = client.getQueryCache().get(query.queryHash) === query
		if (!isCached || !query.isActive() || !isClientRequestContextCurrent(request)) return
		refreshedAt.set(query, Date.now())
		await refetch(client, query)
	}, delay)
}

// A running request may return state from before the change that caused this refresh.
function dropRunningFetch(query: Query) {
	if (query.state.fetchStatus === 'idle') return
	if (query.state.data === undefined || !query.isActive()) {
		void query.promise?.catch(() => undefined).then(() => query.invalidate())
		return
	}
	// Cancelling restores the data from before the fetch, which would lose patches made since.
	const {state} = query
	void query.cancel({revert: true})
	query.setState({
		...state,
		fetchStatus: 'idle',
	})
}

// Marks the matching queries stale and refetches the active ones shortly after, once for many calls.
export function scheduleRefresh(client: QueryClient, queryKey: QueryKey, {exact = false} = {}) {
	for (const query of client.getQueryCache().findAll({queryKey, exact})) {
		dropRunningFetch(query)
		query.invalidate()
		if (query.isActive()) enqueue(client, query)
	}
}
