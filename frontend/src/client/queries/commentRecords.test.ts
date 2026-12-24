import {
	afterEach,
	beforeEach,
	describe,
	expect,
	it,
	vi,
} from 'vitest'
import {defineComponent} from 'vue'
import {enableAutoUnmount, mount} from '@vue/test-utils'
import {
	QueryClient,
	QueryObserver,
	VueQueryPlugin,
	type MutationOptions,
	type QueryKey,
} from '@tanstack/vue-query'
import {
	commentKeys,
	commentsQuery,
	createCommentMutationOptions,
	deleteCommentMutationOptions,
	normalizeComment,
	updateCommentMutationOptions,
	type CommentOrder,
	type CommentPage,
} from './comments'
import {kanbanKeys, normalizeBucket, type BoardData} from './kanban'
import {notificationKeys} from './notifications'
import {mergeRecordMessages, parseRecordMessage, type RecordMessage} from './recordMessages'
import {useRecordMessages} from './recordQueue'
import {serverCacheEventMutationOptions} from './serverEvents'
import {normalizeTask, taskKeys, type PaginatedTaskResponse, type TaskFilterParams} from './tasks'

const sdk = vi.hoisted(() => ({
	taskCommentsCreate: vi.fn(),
	taskCommentsDelete: vi.fn(),
	taskCommentsList: vi.fn(),
	taskCommentsUpdate: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({
	error: vi.fn(),
	success: vi.fn(),
}))

enableAutoUnmount(afterEach)

const TASK = 42
const PROJECT = 12
const PER_PAGE = 2
// Longer than any delay and interval of the refresh scheduler.
const ALL_REFRESHES = 10_000
const LIST = taskKeys.list({project: PROJECT, view: 1}, 1)
const BOARD = kanbanKeys.board(PROJECT, 2)
const DETAIL = taskKeys.detail(TASK)

let client: QueryClient
let receive: ReturnType<typeof useRecordMessages>['receive']
let unsubscribers: (() => void)[]

beforeEach(() => {
	vi.useFakeTimers()
	vi.resetAllMocks()
	unsubscribers = []
	client = new QueryClient({defaultOptions: {queries: {
		retry: false,
		staleTime: Infinity,
	}}})
	mount(defineComponent({
		setup() {
			receive = useRecordMessages().receive
			return () => null
		},
	}), {global: {plugins: [[VueQueryPlugin, {queryClient: client}]]}})
})

afterEach(() => {
	unsubscribers.forEach(unsubscribe => unsubscribe())
	client.clear()
	vi.useRealTimers()
})

function record(id: number, comment = `comment ${id}`) {
	return {
		id,
		comment,
		author: {
			id: 3,
			username: 'user3',
		},
		created: '2026-01-01T00:00:00Z',
		updated: '2026-01-01T00:00:00Z',
	}
}

function data(id: number, comment_count: number, comment?: string) {
	return {
		resource: 'comment',
		id,
		task_id: TASK,
		comment_count,
		record: record(id, comment),
	}
}

const settle = () => vi.advanceTimersByTimeAsync(0)

async function send(operation: 'created' | 'updated' | 'deleted', id: number, count: number, comment?: string) {
	receive(`record.${operation}`, data(id, count, comment))
	await settle()
}

const pageOf = (page: number, ids: number[], total: number) => ({
	items: ids.map(id => normalizeComment(record(id))),
	page,
	per_page: PER_PAGE,
	total,
	total_pages: Math.ceil(total / PER_PAGE),
})

function seedPage(order: CommentOrder, page: number, ids: number[], total: number) {
	const key = commentKeys.page(TASK, order, page)
	client.setQueryData<CommentPage>(key, pageOf(page, ids, total))
	return key
}

function seedTasks(comment_count?: number) {
	const task = normalizeTask({
		id: TASK,
		project_id: PROJECT,
		comment_count,
	})
	client.setQueryData<PaginatedTaskResponse>(LIST, {
		items: [task],
		page: 1,
		per_page: 50,
		total: 1,
		total_pages: 1,
	})
	client.setQueryData<BoardData>(BOARD, {buckets: [{
		...normalizeBucket({id: 5}),
		tasks: [task],
		count: 1,
	}]})
	client.setQueryData(DETAIL, normalizeTask({
		id: TASK,
		project_id: PROJECT,
	}))
}

// Mounts a cached page.
function watchPage(order: CommentOrder, page: number) {
	const {queryKey, queryFn} = commentsQuery(TASK, order, page)
	unsubscribers.push(new QueryObserver(client, {
		queryKey,
		queryFn,
		staleTime: Infinity,
	}).subscribe(() => {}))
}

function idsOf(order: CommentOrder, page: number) {
	return client.getQueryData<CommentPage>(commentKeys.page(TASK, order, page))?.items.map(({id}) => id)
}

const totalOf = (order: CommentOrder, page: number) =>
	client.getQueryData<CommentPage>(commentKeys.page(TASK, order, page))?.total
const listCount = () => client.getQueryData<PaginatedTaskResponse>(LIST)?.items[0].comment_count
const boardCount = () => client.getQueryData<BoardData>(BOARD)?.buckets[0].tasks[0].comment_count
const isStale = (key: QueryKey) => client.getQueryState(key)?.isInvalidated

function run<TData, TInput, TContext>(options: MutationOptions<TData, Error, TInput, TContext>, input: TInput) {
	return client.getMutationCache().build(client, options).execute(input)
}

function deferred() {
	let resolve = (_value: unknown) => {}
	const promise = new Promise(onResolve => {
		resolve = onResolve
	})
	return {
		promise,
		resolve,
	}
}

function parse(operation: string, message: object): RecordMessage {
	const parsed = parseRecordMessage(`record.${operation}`, message)
	if (!parsed) throw new Error('Message was rejected')
	return parsed
}

describe('parsing', () => {
	it('reads every comment message of the contract', () => {
		for (const operation of ['created', 'updated']) {
			expect(parse(operation, data(17, 3))).toEqual({
				...data(17, 3),
				operation,
			})
		}
		expect(parse('deleted', {
			resource: 'comment',
			id: 17,
			task_id: TASK,
			comment_count: 0,
		})).toEqual({
			resource: 'comment',
			operation: 'deleted',
			id: 17,
			task_id: TASK,
			comment_count: 0,
		})
	})

	it('accepts a comment whose author was deleted', () => {
		expect(parse('created', {
			...data(17, 3),
			record: {
				...record(17),
				author: null,
			},
		})).toMatchObject({record: {author: null}})
	})

	it('drops reactions a server should not have sent', () => {
		const message = parse('updated', {
			...data(17, 3),
			record: {
				...record(17),
				reactions: {},
			},
		})
		expect((message as {record: object}).record).not.toHaveProperty('reactions')
	})

	it.each([
		['an invalidation', 'invalidated', data(17, 3)],
		['an invalid id', 'updated', {
			...data(17, 3),
			id: '17',
		}],
		['no task', 'deleted', {
			...data(17, 3),
			task_id: undefined,
		}],
		['no count', 'deleted', {
			...data(17, 3),
			comment_count: undefined,
		}],
		['a negative count', 'deleted', data(17, -1)],
		['no record', 'created', {
			...data(17, 3),
			record: undefined,
		}],
		['the record of another comment', 'updated', {
			...data(17, 3),
			record: record(18),
		}],
		['a record without text', 'updated', {
			...data(17, 3),
			record: {
				...record(17),
				comment: null,
			},
		}],
	])('ignores %s', (_reason, operation, message) => {
		expect(parseRecordMessage(`record.${operation}`, message)).toBeNull()
	})
})

describe('merging held messages', () => {
	it.each([
		['created', 'updated', 'created'],
		['updated', 'updated', 'updated'],
		['created', 'deleted', 'deleted'],
		['updated', 'deleted', 'deleted'],
	])('%s then %s is %s with the newest data', (held, next, expected) => {
		const merged = mergeRecordMessages(parse(held, data(17, 3, 'old')), parse(next, data(17, 4, 'new')))
		expect(merged).toMatchObject({
			operation: expected,
			comment_count: 4,
			...(expected === 'deleted' ? {} : {record: {comment: 'new'}}),
		})
	})
})

describe('applying', () => {
	it('shows a comment nobody was mentioned in without reading anything', async () => {
		seedTasks(1)
		seedPage('asc', 1, [1], 1)
		seedPage('desc', 1, [1], 1)
		watchPage('asc', 1)
		await send('created', 2, 2)
		expect(idsOf('asc', 1)).toEqual([1, 2])
		expect(idsOf('desc', 1)).toEqual([2, 1])
		expect(client.getQueryData<CommentPage>(commentKeys.page(TASK, 'asc', 1))?.items[1].author?.username)
			.toBe('user3')
		expect([listCount(), boardCount()]).toEqual([2, 2])

		await vi.advanceTimersByTimeAsync(ALL_REFRESHES)
		expect(sdk.taskCommentsList).not.toHaveBeenCalled()
	})

	it.each(['created', 'updated', 'deleted'] as const)('has no further effect when %s arrives twice', async operation => {
		seedTasks(2)
		seedPage('asc', 1, [1, 2], 2)
		seedPage('desc', 1, [2, 1], 2)
		const [id, count] = operation === 'created' ? [3, 3] : operation === 'updated' ? [2, 2] : [2, 1]
		const snapshot = () => client.getQueriesData({queryKey: commentKeys.all})
		await send(operation, id, count)
		const once = snapshot()
		await send(operation, id, count)
		expect(snapshot()).toEqual(once)
		expect([listCount(), boardCount()]).toEqual([count, count])
	})

	it('changes the text and keeps the reactions', async () => {
		const reactions = {'👍': [{id: 1}]}
		client.setQueryData<CommentPage>(commentKeys.page(TASK, 'asc', 1), {
			...pageOf(1, [1], 1),
			items: [normalizeComment({
				...record(1),
				reactions,
			})],
		})
		await send('updated', 1, 1, 'edited')
		expect(client.getQueryData<CommentPage>(commentKeys.page(TASK, 'asc', 1))?.items).toMatchObject([{
			comment: 'edited',
			reactions,
		}])
	})

	it('does not insert an edited comment from a page that is not loaded', async () => {
		seedTasks(4)
		seedPage('desc', 1, [4, 3], 4)
		await send('updated', 1, 4, 'edited')
		expect(idsOf('desc', 1)).toEqual([4, 3])
		expect(isStale(commentKeys.page(TASK, 'desc', 1))).toBe(false)
	})

	it('removes a comment and its count', async () => {
		seedTasks(2)
		seedPage('asc', 1, [1, 2], 2)
		await send('deleted', 1, 1)
		expect(idsOf('asc', 1)).toEqual([2])
		expect(totalOf('asc', 1)).toBe(1)
		expect([listCount(), boardCount()]).toEqual([1, 1])
	})

	it('does not add a count to tasks that did not ask for it', async () => {
		seedTasks()
		await send('created', 1, 1)
		expect(listCount()).toBeUndefined()
		expect(boardCount()).toBeUndefined()
	})

	it('refetches only the mounted page whose comments shifted', async () => {
		const first = seedPage('desc', 1, [4, 3], 4)
		const second = seedPage('desc', 2, [2, 1], 4)
		watchPage('desc', 2)
		sdk.taskCommentsList.mockResolvedValue({data: pageOf(2, [3, 2], 5)})
		await send('created', 5, 5)
		expect(idsOf('desc', 1)).toEqual([5, 4])
		expect(isStale(first)).toBe(false)
		expect(isStale(second)).toBe(true)

		await vi.advanceTimersByTimeAsync(ALL_REFRESHES)
		expect(sdk.taskCommentsList).toHaveBeenCalledTimes(1)
		expect(idsOf('desc', 2)).toEqual([3, 2])
	})

	it('fills up a page after a deletion on it', async () => {
		seedPage('asc', 1, [1, 2], 3)
		watchPage('asc', 1)
		sdk.taskCommentsList.mockResolvedValue({data: pageOf(1, [2, 3], 2)})
		await send('deleted', 1, 2)
		expect(idsOf('asc', 1)).toEqual([2])
		await vi.advanceTimersByTimeAsync(ALL_REFRESHES)
		expect(idsOf('asc', 1)).toEqual([2, 3])
	})

	it.each(['created', 'updated', 'deleted'] as const)('keeps fetch times and stale marks when %s', async operation => {
		seedTasks(2)
		const keys = [LIST, BOARD, seedPage('asc', 1, [1, 2], 2), seedPage('desc', 1, [2, 1], 2)]
		await client.invalidateQueries({refetchType: 'none'})
		const fetchedAt = keys.map(key => client.getQueryState(key)?.dataUpdatedAt)
		await vi.advanceTimersByTimeAsync(1000)
		await send(operation, operation === 'created' ? 3 : 2, 5, 'new')
		expect(listCount()).toBe(5)
		expect(keys.map(key => client.getQueryState(key)?.dataUpdatedAt)).toEqual(fetchedAt)
		expect(keys.map(isStale)).toEqual(keys.map(() => true))
	})

	it.each(['created', 'updated', 'deleted'] as const)(
		'marks lists stale that depend on when the task was updated (%s)',
		async operation => {
			seedTasks(1)
			const list = (project: number, params: TaskFilterParams) => {
				const key = taskKeys.list({
					project,
					params,
				}, 1)
				client.setQueryData(key, client.getQueryData(LIST))
				return key
			}
			const sorted = list(PROJECT, {sort_by: ['updated']})
			const filtered = list(PROJECT, {filter: 'updated > now-1d'})
			const byTitle = list(PROJECT, {sort_by: ['title']})
			const elsewhere = list(PROJECT + 1, {sort_by: ['updated']})
			await send(operation, 1, 1)
			expect([sorted, filtered, byTitle, elsewhere].map(isStale)).toEqual([true, true, false, false])
		},
	)

	it('repeats a fetch that was running when the comment arrived', async () => {
		const running = deferred()
		sdk.taskCommentsList
			.mockReturnValueOnce(running.promise)
			.mockResolvedValue({data: pageOf(1, [1, 2], 2)})
		watchPage('asc', 1)
		await settle()
		await send('created', 2, 2)
		running.resolve({data: pageOf(1, [1], 1)})
		await vi.advanceTimersByTimeAsync(ALL_REFRESHES)
		expect(sdk.taskCommentsList).toHaveBeenCalledTimes(2)
		expect(idsOf('asc', 1)).toEqual([1, 2])
	})

	it('repeats a list fetch that may still return the previous count', async () => {
		seedTasks(1)
		const list = (comment_count: number): PaginatedTaskResponse => ({
			items: [normalizeTask({
				id: TASK,
				comment_count,
			})],
			page: 1,
			per_page: 50,
			total: 1,
			total_pages: 1,
		})
		const running = deferred()
		const queryFn = vi.fn()
			.mockReturnValueOnce(running.promise)
			.mockResolvedValue(list(2))
		const observer = new QueryObserver(client, {
			queryKey: LIST,
			queryFn,
			staleTime: Infinity,
		})
		unsubscribers.push(observer.subscribe(() => {}))
		void observer.refetch()
		await settle()
		await send('created', 2, 2)
		running.resolve(list(1))
		await vi.advanceTimersByTimeAsync(ALL_REFRESHES)
		expect(queryFn).toHaveBeenCalledTimes(2)
		expect(listCount()).toBe(2)
	})
})

describe('next to local writes', () => {
	const create = () => run(createCommentMutationOptions(), {
		taskId: TASK,
		comment: 'mine',
	})
	const ONE_PAGE = {
		order: 'asc' as const,
		before: [1],
		total: 1,
		after: [1, 9],
	}
	// The new comment is on a page that is not cached.
	const FIRST_OF_MANY = {
		order: 'asc' as const,
		before: [1, 2],
		total: 5,
		after: [1, 2],
	}
	const NEWEST_FIRST = {
		order: 'desc' as const,
		before: [5, 4],
		total: 5,
		after: [9, 5],
	}

	it.each([ONE_PAGE, FIRST_OF_MANY, NEWEST_FIRST])(
		'counts a comment once when the socket is faster than the response ($order $before)',
		async ({order, before, total, after}) => {
			seedTasks(total)
			seedPage(order, 1, before, total)
			const response = deferred()
			sdk.taskCommentsCreate.mockReturnValue(response.promise)
			const created = create()
			await settle()
			await send('created', 9, total + 1, 'mine')
			expect(totalOf(order, 1)).toBe(total)

			response.resolve({data: record(9, 'mine')})
			await created
			await settle()
			expect(idsOf(order, 1)).toEqual(after)
			expect([totalOf(order, 1), listCount(), boardCount()]).toEqual([total + 1, total + 1, total + 1])
		},
	)

	it.each([ONE_PAGE, FIRST_OF_MANY, NEWEST_FIRST])(
		'counts a comment once when the response is faster than the socket ($order $before)',
		async ({order, before, total, after}) => {
			seedTasks(total)
			seedPage(order, 1, before, total)
			sdk.taskCommentsCreate.mockResolvedValue({data: record(9, 'mine')})
			await create()
			await send('created', 9, total + 1, 'mine')
			expect(idsOf(order, 1)).toEqual(after)
			expect([totalOf(order, 1), listCount(), boardCount()]).toEqual([total + 1, total + 1, total + 1])
		},
	)

	it('shows the newest text when another tab edits the comment before its response', async () => {
		seedPage('asc', 1, [], 0)
		const response = deferred()
		sdk.taskCommentsCreate.mockReturnValue(response.promise)
		const created = create()
		await settle()
		await send('created', 9, 1, 'mine')
		await send('updated', 9, 1, 'edited')
		response.resolve({data: record(9, 'mine')})
		await created
		await settle()
		expect(client.getQueryData<CommentPage>(commentKeys.page(TASK, 'asc', 1))?.items)
			.toMatchObject([{comment: 'edited'}])
	})

	it('ends with the newest count when several comments of the task were held', async () => {
		seedTasks(1)
		seedPage('asc', 1, [1], 1)
		const response = deferred()
		const pending = run({mutationFn: () => response.promise}, undefined)
		await settle()
		await send('created', 2, 2)
		await send('created', 3, 3)
		await send('created', 4, 4)
		await send('deleted', 3, 3)
		await send('updated', 2, 3, 'edited')
		response.resolve(undefined)
		await pending
		await settle()
		expect([totalOf('asc', 1), listCount(), boardCount()]).toEqual([3, 3, 3])
	})

	it('applies a remote edit over the response of an older local one', async () => {
		seedPage('asc', 1, [1], 1)
		const response = deferred()
		sdk.taskCommentsUpdate.mockReturnValue(response.promise)
		const updated = run(updateCommentMutationOptions(), {
			taskId: TASK,
			id: 1,
			comment: 'mine',
		})
		await settle()
		await send('updated', 1, 1, 'theirs')
		response.resolve({data: record(1, 'mine')})
		await updated
		await settle()
		expect(client.getQueryData<CommentPage>(commentKeys.page(TASK, 'asc', 1))?.items)
			.toMatchObject([{comment: 'theirs'}])
	})

	it('counts a comment deleted here once', async () => {
		seedTasks(2)
		seedPage('asc', 1, [1, 2], 2)
		const response = deferred()
		sdk.taskCommentsDelete.mockReturnValue(response.promise)
		const deleted = run(deleteCommentMutationOptions(), {
			taskId: TASK,
			id: 2,
		})
		await settle()
		await send('deleted', 2, 1)
		response.resolve({data: undefined})
		await deleted
		await settle()
		expect(idsOf('asc', 1)).toEqual([1])
		expect([totalOf('asc', 1), listCount(), boardCount()]).toEqual([1, 1, 1])
	})
})

it.each(['before', 'after'])('shows a comment once when its notification arrives %s it', async order => {
	const notify = async () => {
		void run(serverCacheEventMutationOptions(), {
			kind: 'notifications',
			taskId: TASK,
		})
		await Promise.resolve()
	}
	client.setQueryData(notificationKeys.all, [])
	seedTasks(1)
	seedPage('desc', 1, [1], 1)
	watchPage('desc', 1)
	sdk.taskCommentsList.mockResolvedValue({data: pageOf(1, [2, 1], 2)})

	if (order === 'before') await notify()
	receive('record.created', data(2, 2))
	if (order === 'after') await notify()
	await vi.advanceTimersByTimeAsync(ALL_REFRESHES)

	expect(idsOf('desc', 1)).toEqual([2, 1])
	expect([totalOf('desc', 1), listCount(), boardCount()]).toEqual([2, 2, 2])
	expect(isStale(notificationKeys.all)).toBe(true)
})
