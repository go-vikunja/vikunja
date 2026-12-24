import {
	beforeEach,
	describe,
	expect,
	it,
	vi,
} from 'vitest'
import {
	QueryClient,
	QueryObserver,
} from '@tanstack/vue-query'
import {
	commentKeys,
	commentsQuery,
	createCommentMutationOptions,
	deleteCommentMutationOptions,
	insertComment,
	normalizeComment,
	removeComment,
	setCommentCount,
	updateComment,
	type CommentOrder,
	type CommentPage,
} from './comments'
import {serverCacheEventMutationOptions} from './serverEvents'
import {
	normalizeTask,
	taskKeys,
	type TaskResponse,
} from './tasks'

const sdk = vi.hoisted(() => ({
	taskCommentsList: vi.fn(),
	taskCommentsCreate: vi.fn(),
	taskCommentsDelete: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({
	error: vi.fn(),
	success: vi.fn(),
}))

const TASK = 1
const PER_PAGE = 2

let client: QueryClient
beforeEach(() => {
	vi.clearAllMocks()
	client = new QueryClient({defaultOptions: {queries: {retry: false}}})
})

function seedPage(order: CommentOrder, page: number, ids: number[], total: number) {
	const key = commentKeys.page(TASK, order, page)
	client.setQueryData<CommentPage>(key, {
		items: ids.map(id => normalizeComment({
			id,
			comment: `comment ${id}`,
		})),
		page,
		per_page: PER_PAGE,
		total,
		total_pages: Math.ceil(total / PER_PAGE),
	})
	return key
}

function pageState(order: CommentOrder, page: number) {
	const data = client.getQueryData<CommentPage>(commentKeys.page(TASK, order, page))
	return data && {
		ids: data.items.map(({id}) => id),
		total: data.total,
		total_pages: data.total_pages,
	}
}

const seedTask = (comment_count?: number) =>
	client.setQueryData(taskKeys.detail(TASK), normalizeTask({
		id: TASK,
		comment_count,
	}))
const taskCount = () => client.getQueryData<TaskResponse>(taskKeys.detail(TASK))?.comment_count

describe('insertComment', () => {
	it.each<{
		name: string,
		order: CommentOrder,
		page: number,
		before: number[],
		total: number,
		id: number,
		count: number,
		after: number[],
		incomplete: boolean,
	}>([
		{
			name: 'appends to the last asc page',
			order: 'asc',
			page: 2,
			before: [3],
			total: 3,
			id: 4,
			count: 4,
			after: [3, 4],
			incomplete: false,
		},
		{
			name: 'starts the first asc page',
			order: 'asc',
			page: 1,
			before: [],
			total: 0,
			id: 1,
			count: 1,
			after: [1],
			incomplete: false,
		},
		{
			name: 'leaves a full last asc page alone when the comment opens a new page',
			order: 'asc',
			page: 1,
			before: [1, 2],
			total: 2,
			id: 3,
			count: 3,
			after: [1, 2],
			incomplete: false,
		},
		{
			name: 'fills an empty asc page the comment belongs to',
			order: 'asc',
			page: 2,
			before: [],
			total: 2,
			id: 3,
			count: 3,
			after: [3],
			incomplete: false,
		},
		{
			name: 'leaves an asc page before the last one alone',
			order: 'asc',
			page: 1,
			before: [1, 2],
			total: 5,
			id: 6,
			count: 6,
			after: [1, 2],
			incomplete: false,
		},
		{
			name: 'sorts a late asc comment before a newer one',
			order: 'asc',
			page: 1,
			before: [2],
			total: 2,
			id: 1,
			count: 2,
			after: [1, 2],
			incomplete: false,
		},
		{
			name: 'does not guess the page of a comment older than an asc page',
			order: 'asc',
			page: 2,
			before: [4],
			total: 3,
			id: 3,
			count: 4,
			after: [4],
			incomplete: true,
		},
		{
			name: 'reports an asc page that misses more than this comment',
			order: 'asc',
			page: 1,
			before: [1],
			total: 1,
			id: 2,
			count: 3,
			after: [1],
			incomplete: true,
		},
		{
			name: 'prepends to the first desc page and drops the overflow',
			order: 'desc',
			page: 1,
			before: [2, 1],
			total: 2,
			id: 3,
			count: 3,
			after: [3, 2],
			incomplete: false,
		},
		{
			name: 'sorts a late desc comment after a newer one',
			order: 'desc',
			page: 1,
			before: [4, 2],
			total: 3,
			id: 3,
			count: 4,
			after: [4, 3],
			incomplete: false,
		},
		{
			name: 'reports a later desc page whose items shift',
			order: 'desc',
			page: 2,
			before: [2, 1],
			total: 4,
			id: 5,
			count: 5,
			after: [2, 1],
			incomplete: true,
		},
	])('$name', ({order, page, before, total, id, count, after, incomplete}) => {
		const key = seedPage(order, page, before, total)
		const stale = insertComment(client, TASK, normalizeComment({id}), count)
		expect(pageState(order, page)).toEqual({
			ids: after,
			total: count,
			total_pages: Math.ceil(count / PER_PAGE),
		})
		expect(stale).toEqual(incomplete ? [key] : [])
	})

	it('changes nothing when the same comment arrives twice', () => {
		seedTask(1)
		seedPage('asc', 1, [1], 1)
		seedPage('desc', 1, [1], 1)
		const comment = normalizeComment({id: 2})
		insertComment(client, TASK, comment, 2)
		insertComment(client, TASK, comment, 2)
		expect(pageState('asc', 1)?.ids).toEqual([1, 2])
		expect(pageState('desc', 1)?.ids).toEqual([2, 1])
		expect(pageState('asc', 1)?.total).toBe(2)
		expect(taskCount()).toBe(2)
	})

	it('does not create pages or touch other tasks', () => {
		const other = commentKeys.page(2, 'asc', 1)
		client.setQueryData<CommentPage>(other, {
			items: [],
			page: 1,
			per_page: PER_PAGE,
			total: 0,
			total_pages: 0,
		})
		insertComment(client, TASK, normalizeComment({id: 1}), 1)
		expect(client.getQueriesData({queryKey: commentKeys.task(TASK)})).toEqual([])
		expect(client.getQueryData<CommentPage>(other)?.items).toEqual([])
	})
})

describe('removeComment', () => {
	it.each<{
		name: string,
		order: CommentOrder,
		page: number,
		before: number[],
		total: number,
		id: number,
		after: number[],
		incomplete: boolean,
	}>([
		{
			name: 'removes from the last page',
			order: 'asc',
			page: 2,
			before: [3],
			total: 3,
			id: 3,
			after: [],
			incomplete: false,
		},
		{
			name: 'reports a page a later item has to move up to',
			order: 'asc',
			page: 1,
			before: [1, 2],
			total: 3,
			id: 1,
			after: [2],
			incomplete: true,
		},
		{
			name: 'reports a later asc page whose items shift',
			order: 'asc',
			page: 2,
			before: [3, 4],
			total: 5,
			id: 1,
			after: [3, 4],
			incomplete: true,
		},
		{
			name: 'leaves an asc page before the comment alone',
			order: 'asc',
			page: 1,
			before: [1, 2],
			total: 4,
			id: 4,
			after: [1, 2],
			incomplete: false,
		},
		{
			name: 'reports a later desc page whose items shift',
			order: 'desc',
			page: 2,
			before: [3, 2],
			total: 5,
			id: 5,
			after: [3, 2],
			incomplete: true,
		},
		{
			name: 'leaves a desc page before the comment alone',
			order: 'desc',
			page: 1,
			before: [4, 3],
			total: 4,
			id: 1,
			after: [4, 3],
			incomplete: false,
		},
	])('$name', ({order, page, before, total, id, after, incomplete}) => {
		const key = seedPage(order, page, before, total)
		const stale = removeComment(client, TASK, id, total - 1)
		expect(pageState(order, page)).toEqual({
			ids: after,
			total: total - 1,
			total_pages: Math.ceil((total - 1) / PER_PAGE),
		})
		expect(stale).toEqual(incomplete ? [key] : [])
	})

	it('changes nothing when the same deletion arrives twice', () => {
		seedTask(2)
		seedPage('asc', 1, [1, 2], 2)
		removeComment(client, TASK, 2, 1)
		removeComment(client, TASK, 2, 1)
		expect(pageState('asc', 1)).toEqual({
			ids: [1],
			total: 1,
			total_pages: 1,
		})
		expect(taskCount()).toBe(1)
	})
})

describe('updateComment', () => {
	it('keeps the reactions an update does not carry', () => {
		const key = seedPage('asc', 1, [1], 1)
		const reactions = {'👍': [{
			id: 1,
			username: 'user1',
		}]}
		client.setQueryData<CommentPage>(key, page => page && ({
			...page,
			items: page.items.map(item => ({
				...item,
				reactions,
			})),
		}))
		updateComment(client, TASK, {
			id: 1,
			comment: 'edited',
			updated: '2024-01-02T10:00:00Z',
		})
		expect(client.getQueryData<CommentPage>(key)?.items).toEqual([{
			id: 1,
			comment: 'edited',
			updated: '2024-01-02T10:00:00Z',
			reactions,
		}])
	})

	it('does not insert a comment no page holds', () => {
		const key = seedPage('asc', 1, [1], 1)
		const before = client.getQueryData(key)
		updateComment(client, TASK, {
			id: 2,
			comment: 'edited',
		})
		expect(client.getQueryData(key)).toBe(before)
	})
})

describe('setCommentCount', () => {
	it('sets the total of every page and only expanded task counts', () => {
		seedPage('asc', 1, [1, 2], 3)
		seedPage('desc', 1, [3, 2], 3)
		seedTask(3)
		client.setQueryData(taskKeys.detail(TASK, ['reactions']), normalizeTask({id: TASK}))
		setCommentCount(client, TASK, 5)
		for (const order of ['asc', 'desc'] as const) {
			expect(pageState(order, 1)).toMatchObject({
				total: 5,
				total_pages: 3,
			})
		}
		expect(taskCount()).toBe(5)
		expect(client.getQueryData<TaskResponse>(taskKeys.detail(TASK, ['reactions']))?.comment_count)
			.toBeUndefined()
	})
})

it('keeps a stale page stale when patching it', async () => {
	const key = seedPage('asc', 1, [1], 1)
	await client.invalidateQueries({queryKey: key})
	insertComment(client, TASK, normalizeComment({id: 2}), 2)
	expect(client.getQueryState(key)?.isInvalidated).toBe(true)
	updateComment(client, TASK, {
		id: 2,
		comment: 'edited',
	})
	expect(client.getQueryState(key)?.isInvalidated).toBe(true)
})

describe('the socket is faster than the HTTP response', () => {
	const createLocally = (id: number, beforeResponse: () => void) => {
		sdk.taskCommentsCreate.mockImplementation(async () => {
			beforeResponse()
			return {data: {
				id,
				comment: 'mine',
			}}
		})
		return client.getMutationCache().build(client, createCommentMutationOptions()).execute({
			taskId: TASK,
			comment: 'mine',
		})
	}

	it.each<{
		name: string,
		order: CommentOrder,
		ids: number[],
		total: number,
		after: number[],
	}>([
		{
			name: 'on the last asc page',
			order: 'asc',
			ids: [1],
			total: 1,
			after: [1, 6],
		},
		{
			name: 'on the first desc page',
			order: 'desc',
			ids: [5, 4],
			total: 5,
			after: [6, 5],
		},
		{
			name: 'on a page that is not loaded',
			order: 'asc',
			ids: [1, 2],
			total: 5,
			after: [1, 2],
		},
	])('counts a created comment once $name', async ({order, ids, total, after}) => {
		seedTask(total)
		seedPage(order, 1, ids, total)
		await createLocally(6, () => insertComment(client, TASK, normalizeComment({id: 6}), total + 1))
		expect(pageState(order, 1)).toMatchObject({
			ids: after,
			total: total + 1,
		})
		expect(taskCount()).toBe(total + 1)
	})

	it('counts a created comment when only an older one arrived', async () => {
		seedTask(5)
		seedPage('asc', 1, [1, 2], 5)
		await createLocally(7, () => insertComment(client, TASK, normalizeComment({id: 6}), 6))
		expect(pageState('asc', 1)?.total).toBe(7)
		expect(taskCount()).toBe(7)
	})

	it('takes the count of a page refetched during the request', async () => {
		seedTask(1)
		seedPage('asc', 1, [1], 1)
		seedPage('desc', 1, [1], 1)
		await createLocally(2, () => seedPage('desc', 1, [2, 1], 2))
		expect(pageState('asc', 1)).toMatchObject({
			ids: [1, 2],
			total: 2,
		})
		expect(pageState('desc', 1)).toMatchObject({
			ids: [2, 1],
			total: 2,
		})
		expect(taskCount()).toBe(2)
	})

	it('counts a deleted comment once', async () => {
		seedTask(2)
		seedPage('asc', 1, [1, 2], 2)
		sdk.taskCommentsDelete.mockImplementation(async () => {
			removeComment(client, TASK, 2, 1)
			return {data: undefined}
		})
		await client.getMutationCache().build(client, deleteCommentMutationOptions()).execute({
			taskId: TASK,
			id: 2,
		})
		expect(pageState('asc', 1)).toMatchObject({
			ids: [1],
			total: 1,
		})
		expect(taskCount()).toBe(1)
	})
})

it.each(['before', 'after'])('shows a comment once when its notification arrives %s it', async order => {
	const insert = () => insertComment(client, TASK, normalizeComment({id: 2}), 2)
	const notify = () => client.getMutationCache().build(client, serverCacheEventMutationOptions()).execute({
		kind: 'notifications',
		taskId: TASK,
	})
	seedPage('desc', 1, [1], 1)
	seedTask(1)
	sdk.taskCommentsList.mockResolvedValue({data: {
		items: [{id: 2}, {id: 1}],
		page: 1,
		per_page: PER_PAGE,
		total: 2,
		total_pages: 1,
	}})
	const {queryKey, queryFn} = commentsQuery(TASK, 'desc', 1)
	const unsubscribe = new QueryObserver(client, {
		queryKey,
		queryFn,
		staleTime: Infinity,
	}).subscribe(() => {})

	if (order === 'after') insert()
	await notify()
	if (order === 'before') insert()

	expect(sdk.taskCommentsList).toHaveBeenCalledTimes(1)
	expect(pageState('desc', 1)).toEqual({
		ids: [2, 1],
		total: 2,
		total_pages: 1,
	})
	expect(taskCount()).toBe(2)
	unsubscribe()
})
