import {
	useMutation,
	type Query,
	type QueryClient,
	type QueryKey,
} from '@tanstack/vue-query'
import type {TimeEntry} from '@/client/generated'
import {contextMutationOptions} from './contextMutation'
import {
	cachedTaskIdOf,
	normalizeTimeEntry,
	patchTimeEntry,
	removeTimeEntry,
	timeEntryKeys,
	type TimeEntryResponse,
} from './timeEntries'
import {notificationKeys} from './notifications'
import {commentKeys} from './comments'
import {kanbanKeys} from './kanban'
import {taskKeys} from './tasks'
import {
	invalidateTaskMembership,
	taskQueryKeys,
} from './taskCache'

export const CACHE_EVENTS = [
	'timer.created',
	'timer.updated',
	'timer.deleted',
	'notification.created',
] as const

export type ServerCacheEventName = typeof CACHE_EVENTS[number]

type TimerEvent = 'timer.created' | 'timer.updated' | 'timer.deleted'
export type ServerCacheEvent =
	| {
		kind: TimerEvent,
		entry: TimeEntryResponse,
	}
	| {
		kind: 'notifications',
		taskId?: number,
		// Whether record messages keep the query up to date.
		isCovered?: (query: Query) => boolean,
	}
	| {
		kind: 'subscribed',
		since: number,
	}
	| {kind: 'reconnect'}
	| {kind: 'scopesUnsupported'}

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null
}

export function parseServerCacheEvent(
	event: ServerCacheEventName,
	data: unknown,
	currentUserId: number | undefined,
): ServerCacheEvent | null {
	if (!isRecord(data)) return null
	if (event === 'timer.created' || event === 'timer.updated' || event === 'timer.deleted') {
		if (currentUserId === undefined || !isRecord(data.user) || data.user.id !== currentUserId) return null
		if (typeof data.id !== 'number' || data.id <= 0) return null
		if (data.task_id !== undefined && data.task_id !== null && typeof data.task_id !== 'number') return null
		return {
			kind: event,
			entry: normalizeTimeEntry(data as TimeEntry),
		}
	}
	if (event === 'notification.created') {
		const task = data.name === 'task.comment' && isRecord(data.notification) ? data.notification.task : undefined
		const taskId = isRecord(task) && typeof task.id === 'number' && task.id > 0 ? task.id : undefined
		if (taskId === undefined && !(typeof data.id === 'number' && data.id > 0)) return null
		return {
			kind: 'notifications',
			taskId,
		}
	}
	return null
}

const startsWith = (key: QueryKey, prefix: readonly unknown[]) => prefix.every((part, index) => key[index] === part)
const isTaskDetailKey = (key: QueryKey) => startsWith(key, taskKeys.details)

const SUBSCRIBE_SWEEP_KEYS = [
	notificationKeys.all,
	timeEntryKeys.all,
	commentKeys.all,
	taskKeys.details,
]

const RECONNECT_SWEEP_KEYS = [
	...SUBSCRIBE_SWEEP_KEYS,
	taskKeys.lists,
	taskKeys.allLists,
	kanbanKeys.all,
]

const REJECTED_SCOPES_SWEEP_KEYS = [
	commentKeys.all,
	taskKeys.details,
]

const hasLiveScopes = (query: Query) => query.meta?.liveScopes !== undefined
const isUnder = (query: Query, prefixes: readonly QueryKey[]) =>
	prefixes.some(prefix => startsWith(query.queryKey, prefix))

// Queries with scopes are only marked stale: they refetch once the server acknowledges or rejects their scopes.
function sweep(client: QueryClient, mayBeOutdated: (query: Query) => boolean) {
	return Promise.all([
		client.invalidateQueries({predicate: query => mayBeOutdated(query) && !hasLiveScopes(query)}),
		client.invalidateQueries({
			predicate: query => mayBeOutdated(query) && hasLiveScopes(query),
			refetchType: 'none',
		}),
	])
}

// Only collections that already hold the task can have gone stale; its own detail key is invalidated anyway.
async function invalidateCachedTask(
	client: QueryClient,
	taskId: number | undefined,
	isCovered: (query: Query) => boolean = () => false,
): Promise<void> {
	if (!taskId) return
	const heldByCollection = taskQueryKeys(client, taskId).some(key => !isTaskDetailKey(key))
	await Promise.all([
		client.invalidateQueries({
			queryKey: taskKeys.detail(taskId),
			predicate: query => !isCovered(query),
		}),
		...(heldByCollection ? [invalidateTaskMembership(client)] : []),
	])
}

export function serverCacheEventMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (event: ServerCacheEvent) => event,
		onSettled: (event, client) => {
			if ('entry' in event) {
				// The payload carries only the new task, so a reassignment would leave the old one's count stale.
				const previousTaskId = event.kind === 'timer.updated' ? cachedTaskIdOf(client, event.entry.id) : undefined
				if (event.kind === 'timer.deleted') removeTimeEntry(client, event.entry.id)
				else patchTimeEntry(client, event.entry)
				return Promise.all([
					// Whether a new entry belongs to a server-filtered list cannot be decided from the payload.
					...(event.kind === 'timer.created' ? [client.invalidateQueries({queryKey: timeEntryKeys.lists})] : []),
					invalidateCachedTask(client, event.entry.task_id),
					...(previousTaskId === event.entry.task_id ? [] : [invalidateCachedTask(client, previousTaskId)]),
				])
			}
			if (event.kind === 'notifications') {
				const {taskId, isCovered = () => false} = event
				return Promise.all([
					client.invalidateQueries({queryKey: notificationKeys.all}),
					...(taskId === undefined ? [] : [
						client.invalidateQueries({
							queryKey: commentKeys.task(taskId),
							predicate: query => !isCovered(query),
						}),
						invalidateCachedTask(client, taskId, isCovered),
					]),
				])
			}
			if (event.kind === 'subscribed') {
				// Data that arrived before the subscribe frames went out may have missed an event nobody saw.
				return sweep(client, query => query.state.dataUpdatedAt > 0
					&& query.state.dataUpdatedAt < event.since
					&& isUnder(query, SUBSCRIBE_SWEEP_KEYS))
			}
			if (event.kind === 'scopesUnsupported') {
				return client.refetchQueries({
					type: 'active',
					predicate: query => query.state.isInvalidated && isUnder(query, REJECTED_SCOPES_SWEEP_KEYS),
				}, {cancelRefetch: false})
			}
			return sweep(client, query => isUnder(query, RECONNECT_SWEEP_KEYS))
		},
		toastError: () => false,
	})
}

export function useServerCacheEventMutation() {
	return useMutation(serverCacheEventMutationOptions())
}
