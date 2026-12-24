import {
	queryOptions,
	useMutation,
	type Query,
	type QueryClient,
	type QueryKey,
} from '@tanstack/vue-query'
import {
	taskCommentsCreate,
	taskCommentsDelete,
	taskCommentsList,
	taskCommentsUpdate,
} from '@/client/generated'
import type {
	TaskComment,
	TaskCommentsListData,
} from '@/client/generated'
import {contextMutationOptions} from './contextMutation'
import {
	invalidateTaskMembership,
	mapTaskEverywhere,
} from './taskCache'
import {
	toPaginated,
	totalPagesFor,
	type Paginated,
} from './pagination'
import {i18n} from '@/i18n'

export type CommentOrder = NonNullable<NonNullable<TaskCommentsListData['query']>['order_by']>
export type CommentResponse = Omit<TaskComment, 'id' | 'comment' | 'reactions'> & {
	id: number,
	comment: string,
	reactions: Record<string, NonNullable<NonNullable<TaskComment['reactions']>[string]>>,
}
export type CommentPage = Paginated<CommentResponse>
export const commentKeys = {
	all: ['comments'] as const,
	task: (taskId: number) => ['comments', taskId] as const,
	page: (taskId: number, order: CommentOrder, page: number) => ['comments', taskId, order, page] as const,
	// Highest comment ID the cached counts are known to include, for comments on pages that are not cached.
	counted: (taskId: number) => ['comment-counted', taskId] as const,
	orderOf: (key: QueryKey): CommentOrder | undefined => key[0] === 'comments'
		? key[2] as CommentOrder
		: undefined,
}

export function normalizeComment(comment: TaskComment): CommentResponse {
	return {
		...comment,
		id: comment.id ?? 0,
		comment: comment.comment ?? '',
		reactions: Object.fromEntries(Object.entries(comment.reactions ?? {}).map(([value, users]) => [value, users ?? []])),
	}
}

export function commentsQuery(taskId: number, order: CommentOrder, page: number) {
	return queryOptions<CommentPage, Error, CommentPage, ReturnType<typeof commentKeys.page>>({
		queryKey: commentKeys.page(taskId, order, page),
		enabled: taskId > 0,
		meta: {liveScopes: {task: taskId}},
		queryFn: async ({signal}): Promise<CommentPage> => {
			const {data} = await taskCommentsList({
				path: {task: taskId},
				query: {
					order_by: order,
					page,
				},
				signal,
			})
			return toPaginated({
				...data,
				items: data.items?.map(normalizeComment),
			}, page)
		},
		// Not keepPreviousData: it would show the previous task's comments.
		placeholderData: (
			previousData: CommentPage | undefined,
			previousQuery: Query<CommentPage, Error, CommentPage, ReturnType<typeof commentKeys.page>> | undefined,
		) => {
			if (!previousQuery) return undefined
			const [, previousTaskId] = previousQuery.queryKey
			return previousTaskId === taskId ? previousData : undefined
		},
	})
}

function cachedPages(client: QueryClient, taskId: number) {
	return client.getQueriesData<CommentPage>({queryKey: commentKeys.task(taskId)}).flatMap(([key, page]) => {
		const order = commentKeys.orderOf(key)
		return page && order ? [{
			key,
			page,
			order,
		}] : []
	})
}

function writePage(client: QueryClient, key: QueryKey, page: CommentPage) {
	const wasStale = client.getQueryState(key)?.isInvalidated
	client.setQueryData(key, page)
	// setQueryData also clears the invalidation of a page that still needs a refetch.
	if (wasStale) void client.invalidateQueries({
		queryKey: key,
		exact: true,
		refetchType: 'none',
	})
}

export function mapCommentEverywhere(
	client: QueryClient,
	taskId: number,
	id: number,
	update: (comment: CommentResponse) => CommentResponse,
) {
	for (const {key, page} of cachedPages(client, taskId)) {
		if (!page.items.some(comment => comment.id === id)) continue
		writePage(client, key, {
			...page,
			items: page.items.map(comment => comment.id === id ? update(comment) : comment),
		})
	}
}

type CommentCount = number | ((current: number) => number)
type PatchedItems = {
	items: CommentResponse[],
	complete: boolean,
}

function expectedLength({page, per_page, total, items}: CommentPage) {
	return per_page > 0
		? Math.min(per_page, Math.max(0, total - (page - 1) * per_page))
		: items.length
}

function patchComments(
	client: QueryClient,
	taskId: number,
	count: CommentCount,
	patch: (page: CommentPage, order: CommentOrder) => PatchedItems,
): QueryKey[] {
	const resolve = typeof count === 'number' ? () => count : count
	const incomplete: QueryKey[] = []
	for (const {key, page, order} of cachedPages(client, taskId)) {
		const total = resolve(page.total)
		const resized = {
			...page,
			total,
			total_pages: totalPagesFor(page, total),
		}
		const {items, complete} = patch(resized, order)
		if (total !== page.total || items !== page.items) {
			writePage(client, key, {
				...resized,
				items,
			})
		}
		if (!complete || items.length !== expectedLength(resized)) incomplete.push(key)
	}
	mapTaskEverywhere(client, taskId, task => task.comment_count === undefined ? task : {
		...task,
		comment_count: resolve(task.comment_count),
	})
	return incomplete
}

// IDs follow creation order, so they place a comment even when messages arrive out of order.
function withComment(
	{items, page, per_page, total_pages}: CommentPage,
	order: CommentOrder,
	comment: CommentResponse,
): PatchedItems {
	const unchanged = {
		items,
		complete: true,
	}
	if (items.some(({id}) => id === comment.id)) return unchanged
	const next = items.findIndex(({id}) => order === 'asc' ? id > comment.id : id < comment.id)
	if (page > 1 && (order === 'desc' || next === 0)) return {
		items,
		complete: false,
	}
	if (next === -1 && page !== total_pages) return unchanged
	const at = next === -1 ? items.length : next
	const inserted = [...items.slice(0, at), comment, ...items.slice(at)]
	return {
		items: per_page > 0 ? inserted.slice(0, per_page) : inserted,
		complete: true,
	}
}

function withoutComment({items, page}: CommentPage, order: CommentOrder, id: number): PatchedItems {
	const remaining = items.filter(comment => comment.id !== id)
	if (remaining.length < items.length) return {
		items: remaining,
		complete: true,
	}
	const [first] = items
	const shifted = page > 1 && first !== undefined && (order === 'asc' ? first.id > id : first.id < id)
	return {
		items,
		complete: !shifted,
	}
}

// These return the keys of pages only a refetch can complete, such as those whose items shifted.
export function insertComment(client: QueryClient, taskId: number, comment: CommentResponse, count: CommentCount) {
	if (typeof count === 'number') {
		client.setQueryData<number>(commentKeys.counted(taskId), (previous = 0) => Math.max(previous, comment.id))
	}
	return patchComments(client, taskId, count, (page, order) => withComment(page, order, comment))
}

export function updateComment(client: QueryClient, taskId: number, updated: TaskComment & {id: number}) {
	mapCommentEverywhere(client, taskId, updated.id, current => ({
		...current,
		...updated,
		comment: updated.comment ?? current.comment,
		reactions: updated.reactions ? normalizeComment(updated).reactions : current.reactions,
	}))
}

export function removeComment(client: QueryClient, taskId: number, id: number, count: CommentCount) {
	return patchComments(client, taskId, count, (page, order) => withoutComment(page, order, id))
}

export function setCommentCount(client: QueryClient, taskId: number, count: number) {
	return patchComments(client, taskId, count, ({items}) => ({
		items,
		complete: true,
	}))
}

// A message or a refetch can deliver the comment before the response does.
function insertCreatedComment(client: QueryClient, taskId: number, comment: CommentResponse) {
	const holding = cachedPages(client, taskId).find(({page}) => page.items.some(({id}) => id === comment.id))
	const alreadyCounted = (client.getQueryData<number>(commentKeys.counted(taskId)) ?? 0) >= comment.id
	insertComment(client, taskId, comment, holding?.page.total ?? (total => alreadyCounted ? total : total + 1))
}

function removeDeletedComment(client: QueryClient, taskId: number, id: number) {
	const isHeld = cachedPages(client, taskId).some(({page}) => page.items.some(comment => comment.id === id))
	removeComment(client, taskId, id, total => isHeld ? Math.max(0, total - 1) : total)
}

function settle(client: QueryClient, taskId: number) {
	return Promise.all([
		client.invalidateQueries({queryKey: commentKeys.task(taskId)}),
		invalidateTaskMembership(client, taskId),
	])
}

export function createCommentMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({taskId, comment}: {
			taskId: number,
			comment: string,
		}) =>
			(await taskCommentsCreate({
				path: {task: taskId},
				body: {comment},
			})).data,
		onSuccess: (comment, {taskId}, client) => insertCreatedComment(client, taskId, normalizeComment(comment)),
		onSettled: ({taskId}, client) => Promise.all([
			client.invalidateQueries({
				queryKey: commentKeys.task(taskId),
				refetchType: 'none',
			}),
			invalidateTaskMembership(client, taskId),
		]),
		successMessage: () => i18n.global.t('task.comment.addedSuccess'),
	})
}

export function updateCommentMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({taskId, id, comment}: {
			taskId: number,
			id: number,
			comment: string,
		}) =>
			(await taskCommentsUpdate({
				path: {
					task: taskId,
					commentid: id,
				},
				body: {comment},
			})).data,
		onSuccess: (updated, {taskId, id}, client) => {
			// The v2 update handler echoes the request body: only the text is real.
			updateComment(client, taskId, {
				id,
				comment: updated.comment,
			})
		},
		onSettled: ({taskId}, client) => client.invalidateQueries({queryKey: commentKeys.task(taskId)}),
	})
}

export function deleteCommentMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({taskId, id}: {
			taskId: number,
			id: number,
		}) =>
			(await taskCommentsDelete({path: {
				task: taskId,
				commentid: id,
			}})).data,
		onSuccess: (_data, {taskId, id}, client) => removeDeletedComment(client, taskId, id),
		onSettled: ({taskId}, client) => settle(client, taskId),
		successMessage: () => i18n.global.t('task.comment.deleteSuccess'),
	})
}

export function useCreateCommentMutation() {
	return useMutation(createCommentMutationOptions())
}

export function useUpdateCommentMutation() {
	return useMutation(updateCommentMutationOptions())
}

export function useDeleteCommentMutation() {
	return useMutation(deleteCommentMutationOptions())
}
