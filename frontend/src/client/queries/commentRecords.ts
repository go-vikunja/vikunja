import {hashKey, type QueryClient, type QueryKey} from '@tanstack/vue-query'
import type {TaskComment} from '@/client/generated'
import {
	commentKeys,
	insertComment,
	normalizeComment,
	removeComment,
	setCommentCount,
	updateComment,
} from './comments'
import {kanbanKeys} from './kanban'
import {isId, isObject, type RecordHandler, type RecordOperation} from './recordHandler'
import {scheduleRefresh} from './refreshScheduler'
import {findCachedTask, keepFetchState, taskQueryKeys} from './taskCache'
import {isFetching, listQueries, queriesUsingUpdatedTime} from './taskChangeImpact'

type CommentRecord = Pick<TaskComment, 'comment' | 'author' | 'created' | 'updated'> & {id: number}

type CommentMessage = {
	resource: 'comment'
	id: number
	task_id: number
	comment_count: number
}

export type CommentRecordMessage = CommentMessage & (
	| {operation: 'created' | 'updated', record: CommentRecord}
	| {operation: 'deleted'}
)

function parseCommentMessage(operation: RecordOperation, data: Record<string, unknown>): CommentRecordMessage | null {
	const {id, task_id, comment_count, record} = data
	if (!isId(id) || !isId(task_id) || (comment_count !== 0 && !isId(comment_count))) return null
	const message = {
		resource: 'comment' as const,
		id,
		task_id,
		comment_count,
	}
	if (operation === 'deleted') return {
		...message,
		operation,
	}
	if (operation === 'invalidated') return null
	if (!isObject(record) || record.id !== id || typeof record.comment !== 'string') return null
	const {comment, author, created, updated} = record as CommentRecord
	return {
		...message,
		operation,
		// Picking leaves out reactions, which would overwrite the cached ones.
		record: {
			id,
			comment,
			author,
			created,
			updated,
		},
	}
}

// Queries whose running request may return the state from before the message.
function outdatedFetches(client: QueryClient, {task_id, operation}: CommentRecordMessage): QueryKey[] {
	const cache = client.getQueryCache()
	const holding = new Set(taskQueryKeys(client, task_id).map(key => hashKey(key)))
	const counts = operation === 'updated' ? [] : [
		...listQueries(client),
		...cache.findAll({queryKey: kanbanKeys.all}),
	].filter(({queryHash, state}) => state.data === undefined || holding.has(queryHash))
	return [...cache.findAll({queryKey: commentKeys.task(task_id)}), ...counts]
		.filter(isFetching)
		.map(({queryKey}) => queryKey)
}

// Returns the pages that need a refetch.
function patchPages(client: QueryClient, message: CommentRecordMessage): QueryKey[] {
	const {id, task_id, comment_count} = message
	if (message.operation === 'deleted') return removeComment(client, task_id, id, comment_count)
	const incomplete = message.operation === 'created'
		? insertComment(client, task_id, normalizeComment(message.record), comment_count)
		: setCommentCount(client, task_id, comment_count)
	// A held creation can carry a later edit than the copy a local create already cached.
	updateComment(client, task_id, message.record)
	return incomplete
}

export const commentRecordHandler: RecordHandler<CommentRecordMessage> = {
	parse: parseCommentMessage,
	merge: (held, next) => next.operation === 'updated' && held.operation !== 'updated'
		? {
			...next,
			operation: 'created',
		}
		: next,
	apply: (client, message) => {
		const project = findCachedTask(client, message.task_id)?.project_id || null
		const affected = [...outdatedFetches(client, message), ...queriesUsingUpdatedTime(client, project)]
		keepFetchState(client, () => affected.push(...patchPages(client, message)))
		affected.forEach(queryKey => scheduleRefresh(client, queryKey, {exact: true}))
	},
}
