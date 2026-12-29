import {
	afterEach,
	beforeEach,
	describe,
	expect,
	it,
	vi,
} from 'vitest'
import {QueryClient, QueryObserver, type QueryKey} from '@tanstack/vue-query'
import {kanbanKeys, kanbanQuery, type BoardData} from './kanban'
import {scheduleRefresh} from './refreshScheduler'
import {tasksQuery, taskKeys, type PaginatedTaskResponse} from './tasks'

const sdk = vi.hoisted(() => ({
	projectTasksList: vi.fn(),
	projectViewTasksList: vi.fn(),
	projectViewBucketsTasksList: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)
const session = vi.hoisted(() => ({epoch: 0}))
vi.mock('@/helpers/auth', async importOriginal => ({
	...await importOriginal<typeof import('@/helpers/auth')>(),
	getAuthSessionEpoch: () => session.epoch,
}))

const PROJECT = 1
const VIEW = 4
const LONGEST_DELAY = 1000
const LONGEST_INTERVAL = 5000

let client: QueryClient
let unsubscribers: (() => void)[]

function observe(options: {queryKey: QueryKey, queryFn?: unknown}) {
	const observer = new QueryObserver(client, {
		...options as object,
		queryKey: options.queryKey,
		staleTime: Infinity,
	})
	unsubscribers.push(observer.subscribe(() => {}))
}

beforeEach(() => {
	vi.useFakeTimers()
	vi.resetAllMocks()
	session.epoch = 0
	unsubscribers = []
	client = new QueryClient({defaultOptions: {queries: {retry: false}}})
	sdk.projectTasksList.mockResolvedValue({data: {items: [{id: 1, title: 'server'}], total: 1}})
})

afterEach(() => {
	unsubscribers.forEach(unsubscribe => unsubscribe())
	client.clear()
	vi.useRealTimers()
})

describe('scheduleRefresh', () => {
	const list = tasksQuery({project: PROJECT})
	const stale = {items: [], total: 0}

	it('marks an unobserved query stale without fetching it', async () => {
		client.setQueryData(list.queryKey as QueryKey, stale)
		scheduleRefresh(client, list.queryKey)
		await vi.advanceTimersByTimeAsync(LONGEST_INTERVAL)
		expect(client.getQueryState(list.queryKey)?.isInvalidated).toBe(true)
		expect(sdk.projectTasksList).not.toHaveBeenCalled()
	})

	it('reads an open list once for many changes', async () => {
		client.setQueryData(list.queryKey as QueryKey, stale)
		observe(list)
		for (let change = 0; change < 20; change++) scheduleRefresh(client, list.queryKey)
		expect(sdk.projectTasksList).not.toHaveBeenCalled()
		await vi.advanceTimersByTimeAsync(LONGEST_DELAY)
		expect(sdk.projectTasksList).toHaveBeenCalledOnce()
		expect(client.getQueryData<PaginatedTaskResponse>(list.queryKey)?.items).toMatchObject([{title: 'server'}])
	})

	it('reads a bounded number of times during a long burst and once more after it', async () => {
		client.setQueryData(list.queryKey as QueryKey, stale)
		observe(list)
		for (let elapsed = 0; elapsed < 9000; elapsed += 100) {
			scheduleRefresh(client, list.queryKey)
			await vi.advanceTimersByTimeAsync(100)
		}
		const duringBurst = sdk.projectTasksList.mock.calls.length
		expect(duringBurst).toBeLessThanOrEqual(4)
		await vi.advanceTimersByTimeAsync(LONGEST_INTERVAL)
		expect(sdk.projectTasksList).toHaveBeenCalledTimes(duringBurst + 1)
	})

	it('keeps patched data when a request from before the change is still running', async () => {
		client.setQueryData(list.queryKey as QueryKey, stale)
		observe(list)
		const answers: ((value: unknown) => void)[] = []
		sdk.projectTasksList.mockImplementation(() => new Promise(resolve => answers.push(resolve)))
		void client.refetchQueries({queryKey: list.queryKey})
		client.setQueryData(list.queryKey as QueryKey, {items: [{id: 2, title: 'patched'}], total: 1})

		scheduleRefresh(client, list.queryKey)
		answers[0]({data: {items: [{id: 1, title: 'outdated'}]}})
		await vi.advanceTimersByTimeAsync(0)
		expect(client.getQueryData<PaginatedTaskResponse>(list.queryKey)?.items).toMatchObject([{title: 'patched'}])

		await vi.advanceTimersByTimeAsync(LONGEST_DELAY)
		expect(answers).toHaveLength(2)
		answers[1]({data: {items: [{id: 2, title: 'current'}]}})
		await vi.advanceTimersByTimeAsync(0)
		expect(client.getQueryData<PaginatedTaskResponse>(list.queryKey)?.items).toMatchObject([{title: 'current'}])
	})

	it('repeats a first load that started before the change', async () => {
		const answers: ((value: unknown) => void)[] = []
		sdk.projectTasksList.mockImplementation(() => new Promise(resolve => answers.push(resolve)))
		observe(list)
		scheduleRefresh(client, list.queryKey)
		await vi.advanceTimersByTimeAsync(LONGEST_DELAY)
		expect(answers).toHaveLength(1)
		answers[0]({data: {items: [{id: 1, title: 'outdated'}]}})
		await vi.advanceTimersByTimeAsync(LONGEST_DELAY)
		expect(answers).toHaveLength(2)
	})

	it('does not refetch for a session that ended meanwhile', async () => {
		client.setQueryData(list.queryKey as QueryKey, stale)
		observe(list)
		scheduleRefresh(client, list.queryKey)
		session.epoch++
		await vi.advanceTimersByTimeAsync(LONGEST_DELAY)
		expect(sdk.projectTasksList).not.toHaveBeenCalled()
	})

	it('refreshes every query below a key prefix, but only the one with an exact key', async () => {
		const [first, second] = [tasksQuery({project: PROJECT}, 1), tasksQuery({project: PROJECT}, 2)]
		client.setQueryData(first.queryKey as QueryKey, stale)
		client.setQueryData(second.queryKey as QueryKey, stale)
		scheduleRefresh(client, first.queryKey, {exact: true})
		expect(client.getQueryState(second.queryKey)?.isInvalidated).toBe(false)
		scheduleRefresh(client, taskKeys.lists)
		expect(client.getQueryState(second.queryKey)?.isInvalidated).toBe(true)
	})
})

describe('scheduleRefresh of a board', () => {
	const key = kanbanKeys.board(PROJECT, VIEW, {filter: 'done = false'})
	const tasks = (from: number, to: number) => Array.from(
		{length: to - from + 1},
		(_, index) => ({id: from + index, position: from + index}),
	)
	const loadedIds = () => client.getQueryData<BoardData>(key)!.buckets
		.map(bucket => bucket.tasks.map(task => task.id))

	beforeEach(() => {
		sdk.projectViewBucketsTasksList.mockResolvedValue({data: {items: [
			{id: 7, count: 60, tasks: tasks(1, 25)},
			{id: 8, count: 40, tasks: tasks(101, 125)},
		]}})
		sdk.projectViewTasksList.mockImplementation(async ({query}: {query: {page: number}}) => ({
			data: {items: tasks((query.page - 1) * 25 + 1, Math.min(60, query.page * 25))},
		}))
	})

	it('reloads as many pages per bucket as were loaded', async () => {
		client.setQueryData(key, {buckets: [
			{id: 7, count: 60, tasks: tasks(1, 50)},
			{id: 8, count: 40, tasks: tasks(101, 125)},
		]})
		observe(kanbanQuery(PROJECT, VIEW, {filter: 'done = false'}))
		scheduleRefresh(client, key)
		await vi.advanceTimersByTimeAsync(LONGEST_DELAY)

		expect(loadedIds()).toEqual([
			tasks(1, 50).map(task => task.id),
			tasks(101, 125).map(task => task.id),
		])
		expect(sdk.projectViewTasksList).toHaveBeenCalledOnce()
		expect(sdk.projectViewTasksList).toHaveBeenCalledWith(expect.objectContaining({
			path: {
				project: PROJECT,
				view: VIEW,
			},
			query: expect.objectContaining({
				page: 2,
				filter: '(done = false) && bucket_id = 7',
			}),
		}))
	})

	it('stops when a bucket got shorter than what was loaded', async () => {
		client.setQueryData(key, {buckets: [{id: 7, count: 60, tasks: tasks(1, 50)}]})
		observe(kanbanQuery(PROJECT, VIEW, {filter: 'done = false'}))
		sdk.projectViewBucketsTasksList.mockResolvedValue({data: {items: [{id: 7, count: 3, tasks: tasks(1, 3)}]}})
		scheduleRefresh(client, key)
		await vi.advanceTimersByTimeAsync(LONGEST_DELAY)
		expect(loadedIds()).toEqual([[1, 2, 3]])
		expect(sdk.projectViewTasksList).not.toHaveBeenCalled()
	})
})
