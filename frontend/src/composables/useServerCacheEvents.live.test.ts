import {
	afterEach,
	beforeEach,
	expect,
	it,
	vi,
} from 'vitest'
import {defineComponent} from 'vue'
import {mount} from '@vue/test-utils'
import {
	QueryClient,
	QueryObserver,
	VueQueryPlugin,
	type QueryKey,
	type QueryObserverOptions,
} from '@tanstack/vue-query'
import {useServerCacheEvents} from './useServerCacheEvents'
import {useWebSocket} from './useWebSocket'
import {commentsQuery} from '@/client/queries/comments'
import {kanbanQuery} from '@/client/queries/kanban'
import {notificationKeys} from '@/client/queries/notifications'
import {
	normalizeProject,
	projectKeys,
} from '@/client/queries/projects'
import {
	taskQuery,
	tasksQuery,
	type TaskResponse,
} from '@/client/queries/tasks'

const sdk = vi.hoisted(() => ({
	projectViewTasksList: vi.fn(),
	projectViewBucketsTasksList: vi.fn(),
	taskCommentsList: vi.fn(),
	tasksRead: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({
	error: vi.fn(),
	success: vi.fn(),
}))
vi.mock('@/stores/auth', () => ({
	useAuthStore: () => ({info: {id: 7}}),
}))
vi.mock('@/helpers/auth', () => ({
	getToken: () => 'token',
	getTokenType: () => 1,
	getTokenIdentity: () => 'user',
	getAuthSessionEpoch: () => 0,
	isTokenExpired: () => false,
	refreshToken: vi.fn(),
	RefreshTokenError: class extends Error {},
	onTokenRefreshed: vi.fn(),
}))

const LATENCY = 50
// Longer than any delay and interval of the refresh scheduler.
const ALL_REFRESHES = 10_000

let sockets: FakeSocket[] = []

class FakeSocket {
	static OPEN = 1
	static CONNECTING = 0
	readyState = 1
	onopen: (() => void) | null = null
	onmessage: ((event: {data: string}) => void) | null = null
	onclose: (() => void) | null = null
	scopes: string[] = []
	constructor() {
		sockets.push(this)
	}
	send(data: string) {
		const {action, event} = JSON.parse(data)
		if (action === 'subscribe' && !event.includes('.')) this.scopes.push(event)
	}
	close() {
		this.readyState = 3
	}
	receive(message: object) {
		this.onmessage?.({data: JSON.stringify(message)})
	}
	acknowledgeAll() {
		this.scopes.forEach(event => this.receive({
			action: 'subscribed',
			event,
		}))
	}
	rejectAll() {
		this.scopes.forEach(event => this.receive({
			error: 'invalid_event',
			event,
		}))
	}
}

const list = tasksQuery({
	project: 12,
	view: 3,
})
const board = kanbanQuery(12, 4)
const detail = taskQuery(42)
const comments = commentsQuery(42, 'asc', 1)
const reads = () => ({
	list: sdk.projectViewTasksList.mock.calls.length,
	board: sdk.projectViewBucketsTasksList.mock.calls.length,
	detail: sdk.tasksRead.mock.calls.length,
	comments: sdk.taskCommentsList.mock.calls.length,
})
const forgetReads = () => Object.values(sdk).forEach(read => read.mockClear())
const socket = () => sockets[sockets.length - 1]
const tick = (ms = 0) => vi.advanceTimersByTimeAsync(ms)

let client: QueryClient
let leave: (() => void)[]

function observe(options: {queryKey: QueryKey}) {
	const stop = new QueryObserver(client, options as QueryObserverOptions).subscribe(() => {})
	leave.push(stop)
	return stop
}

function connect() {
	useWebSocket().connect()
	socket().onopen?.()
	socket().receive({
		action: 'auth.success',
		success: true,
	})
}

const respond = (data: object) => () =>
	new Promise(resolve => setTimeout(() => resolve({data}), LATENCY))

const record = (title: string) => ({
	resource: 'task',
	id: 42,
	project_id: 12,
	record: {
		id: 42,
		project_id: 12,
		title,
		labels: [],
		assignees: [],
		reminders: [],
		attachments: [],
	},
	placements: [
		{
			project_view_id: 3,
			bucket_id: 0,
			position: 100,
		},
		{
			project_view_id: 4,
			bucket_id: 1,
			position: 100,
		},
	],
	changed_fields: ['title'],
})

beforeEach(() => {
	vi.useFakeTimers()
	vi.stubGlobal('WebSocket', FakeSocket)
	const task = {
		id: 42,
		project_id: 12,
		title: 'Before',
		position: 100,
		bucket_id: 1,
	}
	sdk.projectViewTasksList.mockImplementation(respond({
		items: [task],
		total: 1,
	}))
	sdk.projectViewBucketsTasksList.mockImplementation(respond({items: [{
		id: 1,
		count: 1,
		tasks: [task],
	}]}))
	sdk.tasksRead.mockImplementation(respond(task))
	sdk.taskCommentsList.mockImplementation(respond({items: []}))
	forgetReads()
	sockets = []
	leave = []
	client = new QueryClient({defaultOptions: {queries: {
		staleTime: 60_000,
		retry: false,
	}}})
	client.setQueryData(projectKeys.list(), {
		projects: [normalizeProject({
			id: 12,
			views: [
				{
					id: 3,
					view_kind: 'list',
				},
				{
					id: 4,
					view_kind: 'kanban',
					bucket_configuration_mode: 'manual',
				},
			],
		})],
		favoriteProject: null,
		savedFilterProjects: [],
	})
})

afterEach(() => {
	leave.reverse().forEach(stop => stop())
	useWebSocket().disconnect()
	client.clear()
	vi.useRealTimers()
	vi.unstubAllGlobals()
})

function mountEvents() {
	const wrapper = mount(defineComponent({
		setup() {
			useServerCacheEvents()
			return () => null
		},
	}), {global: {plugins: [[VueQueryPlugin, {queryClient: client}]]}})
	const unmount = () => wrapper.unmount()
	leave.push(unmount)
	return unmount
}

async function openEverything() {
	const queries = [list, board, detail, comments]
	queries.forEach(observe)
	await tick(LATENCY / 2)
}

const titleOf = ({queryKey}: {queryKey: QueryKey}) => client.getQueryData<TaskResponse>(queryKey)?.title
const isStale = ({queryKey}: {queryKey: QueryKey}) => client.getQueryState(queryKey)?.isInvalidated

it('applies a record message to the cache without reading anything', async () => {
	mountEvents()
	connect()
	await openEverything()
	socket().acknowledgeAll()
	await tick(ALL_REFRESHES)
	forgetReads()

	socket().receive({
		event: 'record.updated',
		data: record('After'),
	})
	await tick(ALL_REFRESHES)
	expect(titleOf(detail)).toBe('After')
	expect(client.getQueryData(list.queryKey)).toMatchObject({items: [{title: 'After'}]})
	expect(client.getQueryData(board.queryKey)).toMatchObject({buckets: [{tasks: [{title: 'After'}]}]})
	expect(reads()).toEqual({
		list: 0,
		board: 0,
		detail: 0,
		comments: 0,
	})
})

it('stops applying record messages once unmounted', async () => {
	const unmount = mountEvents()
	connect()
	await openEverything()
	socket().acknowledgeAll()
	await tick(LATENCY)
	unmount()
	socket().receive({
		event: 'record.updated',
		data: record('After'),
	})
	await tick(ALL_REFRESHES)
	expect(titleOf(detail)).toBe('Before')
})

it('reads every open query once when its data arrived before the first acknowledgement', async () => {
	mountEvents()
	await openEverything()
	await tick(LATENCY)
	forgetReads()
	await tick(1)
	connect()
	await tick(LATENCY)
	socket().acknowledgeAll()
	await tick(ALL_REFRESHES)
	expect(reads()).toEqual({
		list: 1,
		board: 1,
		detail: 1,
		comments: 1,
	})
})

it('reads every open query once after a reconnect and marks the others stale', async () => {
	mountEvents()
	const closedPage = tasksQuery({
		project: 12,
		view: 3,
	}, 2)
	connect()
	await openEverything()
	const leavePage = observe(closedPage)
	socket().acknowledgeAll()
	await tick(ALL_REFRESHES)
	leavePage()
	await tick()
	forgetReads()

	socket().onclose?.()
	await tick(1)
	connect()
	await tick(LATENCY)
	expect(reads().detail).toBe(0)
	socket().acknowledgeAll()
	await tick(ALL_REFRESHES)
	expect(reads()).toEqual({
		list: 1,
		board: 1,
		detail: 1,
		comments: 1,
	})
	expect(isStale(closedPage)).toBe(true)
	expect(isStale(list)).toBe(false)
})

it('keeps the sweeps from before scopes when the server rejects them', async () => {
	mountEvents()
	await openEverything()
	await tick(LATENCY)
	forgetReads()
	await tick(1)
	connect()
	socket().rejectAll()
	await tick(ALL_REFRESHES)
	expect(reads()).toEqual({
		list: 0,
		board: 0,
		detail: 1,
		comments: 1,
	})
	expect(isStale(list)).toBe(false)

	forgetReads()
	socket().onclose?.()
	await tick(1)
	expect(isStale(detail)).toBe(false)
	connect()
	socket().rejectAll()
	await tick(ALL_REFRESHES)
	expect(reads()).toEqual({
		list: 0,
		board: 0,
		detail: 1,
		comments: 1,
	})
	expect([list, board].map(isStale)).toEqual([true, true])
	expect([detail, comments].map(isStale)).toEqual([false, false])
})

it('does not reread what opens after the server rejected the first scope', async () => {
	mountEvents()
	connect()
	await openEverything()
	socket().rejectAll()
	await tick(ALL_REFRESHES)
	expect(reads()).toEqual({
		list: 1,
		board: 1,
		detail: 1,
		comments: 1,
	})
})

function notifyAboutComment() {
	socket().receive({
		event: 'notification.created',
		data: {
			name: 'task.comment',
			notification: {task: {id: 42}},
		},
	})
}

it('refreshes only the inbox when live scopes already deliver the comment', async () => {
	client.setQueryData(notificationKeys.all, [])
	mountEvents()
	await openEverything()
	connect()
	socket().acknowledgeAll()
	await tick(ALL_REFRESHES)
	forgetReads()

	notifyAboutComment()
	await tick(ALL_REFRESHES)
	expect(reads()).toEqual({
		list: 0,
		board: 0,
		detail: 0,
		comments: 0,
	})
	expect([comments, detail].map(isStale)).toEqual([false, false])
	expect(isStale({queryKey: notificationKeys.all})).toBe(true)
})

it('marks comments stale that no live scope covers', async () => {
	mountEvents()
	const close = observe(comments)
	connect()
	socket().acknowledgeAll()
	await tick(ALL_REFRESHES)
	close()
	await tick(ALL_REFRESHES)
	client.setQueryData(comments.queryKey, page => page && {...page})
	expect(isStale(comments)).toBe(false)

	notifyAboutComment()
	await tick()
	expect(isStale(comments)).toBe(true)
})

it('rereads the comments after a notification when the server rejects scopes', async () => {
	mountEvents()
	await openEverything()
	connect()
	socket().rejectAll()
	await tick(ALL_REFRESHES)
	forgetReads()

	notifyAboutComment()
	await tick(ALL_REFRESHES)
	expect(reads()).toMatchObject({
		detail: 1,
		comments: 1,
	})
})
