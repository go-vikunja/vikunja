import {
	afterEach,
	beforeEach,
	expect,
	it,
	vi,
} from 'vitest'
import {
	defineComponent,
	ref,
} from 'vue'
import {mount} from '@vue/test-utils'
import {
	QueryClient,
	QueryObserver,
	VueQueryPlugin,
	type QueryKey,
	type QueryObserverOptions,
} from '@tanstack/vue-query'
import {useLiveScopes} from './useLiveScopes'
import {useTask} from './useTask'
import {useWebSocket} from './useWebSocket'
import {
	allTasksQuery,
	taskQuery,
	tasksQuery,
} from '@/client/queries/tasks'
import {kanbanQuery} from '@/client/queries/kanban'
import {commentsQuery} from '@/client/queries/comments'
import {
	normalizeProject,
	projectKeys,
	projectQuery,
	projectsQuery,
	type ProjectListResult,
} from '@/client/queries/projects'
import type {Project} from '@/client/generated'

const sdk = vi.hoisted(() => ({
	projectTasksList: vi.fn(),
	projectViewTasksList: vi.fn(),
	projectViewBucketsTasksList: vi.fn(),
	projectsList: vi.fn(),
	projectsRead: vi.fn(),
	taskCommentsList: vi.fn(),
	tasksList: vi.fn(),
	tasksRead: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)
vi.mock('@/message', () => ({
	error: vi.fn(),
	success: vi.fn(),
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

// Outgoing subscription frames and requests, in the order they left the client.
let log: string[] = []
let sockets: FakeSocket[] = []

class FakeSocket {
	static OPEN = 1
	static CONNECTING = 0
	readyState = 1
	onopen: (() => void) | null = null
	onmessage: ((event: {data: string}) => void) | null = null
	onclose: (() => void) | null = null
	constructor() {
		sockets.push(this)
	}
	send(data: string) {
		const {action, event} = JSON.parse(data)
		if (action === 'subscribe') log.push(`+${event}`)
		if (action === 'unsubscribe') log.push(`-${event}`)
	}
	close() {
		this.readyState = 3
	}
	receive(message: object) {
		this.onmessage?.({data: JSON.stringify(message)})
	}
}

const LATENCY = 50
const RELEASE_DELAY = 1000
let client: QueryClient
let refresh: ReturnType<typeof vi.fn<(client: QueryClient, queryKey: QueryKey) => void>>
let unmounts: (() => void)[] = []

const socket = () => sockets[sockets.length - 1]
const frames = () => log.filter(entry => entry !== 'GET')
const requests = () => log.filter(entry => entry === 'GET').length
const tick = (ms = 0) => vi.advanceTimersByTimeAsync(ms)

function respond(data: object) {
	return () => {
		log.push('GET')
		return new Promise(resolve => setTimeout(() => resolve({data}), LATENCY))
	}
}

function connect() {
	useWebSocket().connect()
	socket().onopen?.()
	socket().receive({
		action: 'auth.success',
		success: true,
	})
}

function acknowledge(...scopes: string[]) {
	scopes.forEach(event => socket().receive({
		action: 'subscribed',
		event,
	}))
}

function mountWithClient(setup: () => void) {
	const wrapper = mount(defineComponent({
		setup() {
			setup()
			return () => null
		},
	}), {global: {plugins: [[VueQueryPlugin, {queryClient: client}]]}})
	const unmount = () => wrapper.unmount()
	unmounts.push(unmount)
	return unmount
}

// eslint-disable-next-line @typescript-eslint/no-explicit-any
type AnyOptions = QueryObserverOptions<any, any, any, any, any>

function observe(options: unknown) {
	const observer = new QueryObserver(client, options as AnyOptions)
	const leave = observer.subscribe(() => {})
	unmounts.push(leave)
	return {
		leave,
		setOptions: (next: unknown) => observer.setOptions(next as AnyOptions),
	}
}

function seedProjects(...projects: Project[]) {
	client.setQueryData<ProjectListResult>(projectKeys.list(), {
		projects: projects.map(normalizeProject),
		favoriteProject: null,
		savedFilterProjects: [],
	})
}

function isStale(options: {queryKey: QueryKey}) {
	return client.getQueryState(options.queryKey)?.isInvalidated
}

const list = (project: number, page = 1) => tasksQuery({
	project,
	view: 3,
}, page)
const listWithSubprojects = (project: number) => tasksQuery({
	project,
	view: 3,
	params: {include_subprojects: true},
})

beforeEach(() => {
	vi.useFakeTimers()
	vi.stubGlobal('WebSocket', FakeSocket)
	for (const read of [sdk.projectTasksList, sdk.projectViewTasksList, sdk.projectViewBucketsTasksList,
		sdk.taskCommentsList, sdk.tasksList]) {
		read.mockImplementation(respond({items: []}))
	}
	sdk.tasksRead.mockImplementation(respond({id: 42}))
	sdk.projectsRead.mockImplementation(respond({id: 12}))
	sdk.projectsList.mockImplementation(respond({items: []}))
	log = []
	sockets = []
	client = new QueryClient({defaultOptions: {queries: {
		staleTime: 60_000,
		retry: false,
	}}})
	refresh = vi.fn((target, queryKey) => {
		void target.invalidateQueries({queryKey})
	})
})

afterEach(() => {
	unmounts.reverse().forEach(unmount => unmount())
	unmounts = []
	useWebSocket().disconnect()
	client.clear()
	vi.useRealTimers()
	vi.unstubAllGlobals()
})

function start() {
	const stop = mountWithClient(() => useLiveScopes(refresh))
	connect()
	return stop
}

it.each([
	['project list', list(12), 'project:12'],
	['project list without a view', tasksQuery({project: 12}), 'project:12'],
	['Gantt', allTasksQuery({
		project: 12,
		view: 3,
	}), 'project:12'],
	['board', kanbanQuery(12, 3), 'project:12'],
	['task detail', taskQuery(42), 'task:42'],
	['comments', commentsQuery(42, 'asc', 1), 'task:42'],
	['project index', projectsQuery(), 'projects'],
	['project', projectQuery(12), 'projects'],
	['Upcoming', tasksQuery(), 'tasks'],
	['Favorites', list(-1), 'tasks'],
	['saved filter list', list(-2), 'tasks'],
	['saved filter board', kanbanQuery(-2, 3), 'tasks'],
])('subscribes %s to its scope before fetching', async (_name, options, scope) => {
	start()
	observe(options)
	expect(log).toEqual([`+${scope}`, 'GET'])
	await tick(LATENCY)
	expect(log).toEqual([`+${scope}`, 'GET'])
})

it('keeps the scope of a query whose options override other meta', () => {
	start()
	mountWithClient(() => useTask(ref(42)))
	expect(log).toEqual(['+task:42', 'GET'])
})

it('seeds scopes from queries that were active before it started', () => {
	observe(list(12))
	log = []
	start()
	expect(log).toEqual(['+project:12'])
})

it('ignores disabled and unobserved queries until they are enabled', async () => {
	start()
	void client.prefetchQuery(list(13))
	const observer = observe({
		...list(12),
		enabled: false,
	})
	await tick(RELEASE_DELAY)
	expect(frames()).toEqual([])

	log = []
	observer.setOptions({
		...list(12),
		enabled: true,
	})
	expect(log).toEqual(['+project:12', 'GET'])

	observer.setOptions({
		...list(12),
		enabled: false,
	})
	await tick(RELEASE_DELAY)
	expect(frames()).toEqual(['+project:12', '-project:12'])
})

it('keeps a scope until the last observer of any query using it leaves', async () => {
	start()
	const first = observe(list(12))
	const second = observe(list(12))
	const board = observe(kanbanQuery(12, 4))
	first.leave()
	await tick(RELEASE_DELAY)
	second.leave()
	await tick(RELEASE_DELAY)
	expect(frames()).toEqual(['+project:12'])
	board.leave()
	await tick(RELEASE_DELAY)
	expect(frames()).toEqual(['+project:12', '-project:12'])
})

it('subscribes to the next project before unsubscribing from the previous one', async () => {
	start()
	const observer = observe(list(12))
	await tick(LATENCY)
	log = []
	observer.setOptions(list(13))
	expect(log).toEqual(['+project:13', 'GET'])
	await tick(RELEASE_DELAY)
	expect(log).toEqual(['+project:13', 'GET', '-project:12'])
})

it('keeps the scope while paging within a project', async () => {
	start()
	const observer = observe(list(12))
	acknowledge('project:12')
	await tick(LATENCY)
	observer.setOptions(list(12, 2))
	await tick(LATENCY)
	expect(frames()).toEqual(['+project:12'])
	expect(isStale(list(12))).toBe(false)
})

it('fetches once on ordinary navigation', async () => {
	start()
	const observer = observe(list(12))
	await tick(LATENCY / 2)
	acknowledge('project:12')
	await tick(1000)
	observer.setOptions(list(13))
	await tick(LATENCY / 2)
	acknowledge('project:13')
	await tick(1000)
	expect(refresh).not.toHaveBeenCalled()
	expect(requests()).toBe(2)
})

it('refreshes only covered queries whose data arrived before the acknowledgement', async () => {
	start()
	observe(list(12))
	observe(list(13))
	await tick(LATENCY)
	observe(list(12, 2))
	await tick(1)
	acknowledge('project:12')
	expect(refresh.mock.calls).toEqual([[client, list(12).queryKey]])
})

it('does not refresh a query again when an unrelated scope is acknowledged', async () => {
	refresh.mockImplementation(() => {})
	start()
	observe(list(12))
	observe(taskQuery(42))
	await tick(LATENCY + 1)
	acknowledge('project:12')
	acknowledge('task:42')
	expect(refresh.mock.calls.map(([, key]) => key)).toEqual([
		list(12).queryKey,
		taskQuery(42).queryKey,
	])
})

it('does not refresh a query that all tasks already covered when its own scope is acknowledged', async () => {
	seedProjects({id: 12})
	start()
	observe(list(12))
	observe(tasksQuery())
	acknowledge('tasks')
	await tick(LATENCY + 1)
	acknowledge('project:12')
	expect(refresh).not.toHaveBeenCalled()
})

it('does not rely on all tasks for a project only readable as an instance admin', async () => {
	seedProjects({id: 12})
	start()
	observe(tasksQuery())
	acknowledge('tasks')
	const own = observe(list(12))
	const foreign = observe(list(99))
	await tick(LATENCY + 1)
	acknowledge('project:12', 'project:99')
	expect(refresh.mock.calls.map(([, key]) => key)).toEqual([list(99).queryKey])

	await tick(LATENCY)
	own.leave()
	foreign.leave()
	await tick(RELEASE_DELAY)
	expect(isStale(list(12))).toBe(false)
	expect(isStale(list(99))).toBe(true)
})

it.each([
	['readable', 12, false],
	['admin-only', 99, true],
])('all tasks keeps covering a closed task detail only in a readable project: %s', async (_name, project, stale) => {
	sdk.tasksRead.mockImplementation(respond({
		id: 42,
		project_id: project,
	}))
	seedProjects({id: 12})
	start()
	observe(tasksQuery())
	const detail = observe(taskQuery(42))
	acknowledge('tasks', 'task:42')
	await tick(LATENCY)
	detail.leave()
	await tick(RELEASE_DELAY)
	expect(isStale(taskQuery(42))).toBe(stale)
})

it('keeps a closed task detail fresh while its project is followed', async () => {
	sdk.tasksRead.mockImplementation(respond({
		id: 42,
		project_id: 12,
	}))
	start()
	observe(list(12))
	const detail = observe(taskQuery(42))
	acknowledge('project:12', 'task:42')
	await tick(LATENCY)
	detail.leave()
	await tick(RELEASE_DELAY)
	expect(frames()).toEqual(['+project:12', '+task:42', '-task:42'])
	expect(isStale(taskQuery(42))).toBe(false)
})

it('keeps a closed task detail covered when its project opens shortly after', async () => {
	sdk.tasksRead.mockImplementation(respond({
		id: 42,
		project_id: 12,
	}))
	start()
	const detail = observe(taskQuery(42))
	acknowledge('task:42')
	await tick(LATENCY)
	detail.leave()
	await tick(RELEASE_DELAY / 2)
	observe(list(12))
	acknowledge('project:12')
	await tick(RELEASE_DELAY)
	expect(frames()).toEqual(['+task:42', '+project:12', '-task:42'])
	expect(isStale(taskQuery(42))).toBe(false)
	expect(refresh).not.toHaveBeenCalled()
})

it('refreshes a closed task detail once its project is followed after a gap', async () => {
	sdk.tasksRead.mockImplementation(respond({
		id: 42,
		project_id: 12,
	}))
	start()
	const detail = observe(taskQuery(42))
	acknowledge('task:42')
	await tick(LATENCY)
	detail.leave()
	await tick(RELEASE_DELAY)
	expect(isStale(taskQuery(42))).toBe(true)
	observe(list(12))
	acknowledge('project:12')
	expect(refresh.mock.calls.map(([, key]) => key)).toEqual([taskQuery(42).queryKey])
})

it('does not refresh queries covered throughout when too many scopes collapse into all tasks', async () => {
	seedProjects(...Array.from({length: 30}, (_, index) => ({id: index + 1})))
	start()
	for (let id = 1; id <= 20; id++) observe(list(id))
	await tick()
	acknowledge(...frames().map(frame => frame.slice(1)))
	await tick(LATENCY + 1)
	for (let id = 21; id <= 30; id++) observe(list(id))
	await tick(LATENCY + 1)
	const late = Array.from({length: 10}, (_, index) => list(index + 21).queryKey)
	acknowledge('tasks')
	expect(refresh.mock.calls.map(([, key]) => key)).toEqual(late)
})

it('keeps everything as it is when a query is only briefly unobserved', async () => {
	start()
	const observer = observe(list(12))
	acknowledge('project:12')
	await tick(LATENCY)
	log = []
	observer.leave()
	await tick(RELEASE_DELAY - 1)
	observe(list(12))
	await tick(RELEASE_DELAY * 2)
	expect(log).toEqual([])
	expect(isStale(list(12))).toBe(false)
})

it('marks covered queries stale without fetching when the last observer leaves, and reconciles once on return', async () => {
	start()
	const observer = observe(list(12))
	acknowledge('project:12')
	await tick(LATENCY)
	log = []

	observer.leave()
	await tick(1000)
	expect(log).toEqual(['-project:12'])
	expect(isStale(list(12))).toBe(true)

	observe(list(12))
	expect(log).toEqual(['-project:12', '+project:12', 'GET'])
	await tick(LATENCY / 2)
	acknowledge('project:12')
	await tick(1000)
	expect(requests()).toBe(1)
	expect(refresh).not.toHaveBeenCalled()
})

it('leaves queries of scopes that are still held fresh when another scope ends', async () => {
	start()
	observe(list(12))
	const detail = observe(taskQuery(42))
	acknowledge('project:12', 'task:42')
	await tick(LATENCY)
	detail.leave()
	await tick(RELEASE_DELAY)
	expect(isStale(taskQuery(42))).toBe(true)
	expect(isStale(list(12))).toBe(false)
})

it('follows descendant projects, without archived ones', () => {
	seedProjects(
		{id: 12},
		{
			id: 13,
			parent_project_id: 12,
		},
		{
			id: 14,
			parent_project_id: 13,
		},
		{
			id: 15,
			parent_project_id: 12,
			is_archived: true,
		},
		{id: 16},
	)
	start()
	observe(listWithSubprojects(12))
	expect(frames()).toEqual(['+project:12', '+project:13', '+project:14'])
})

it('follows descendant projects when the view itself includes them, except on boards', () => {
	seedProjects(
		{
			id: 12,
			views: [
				{
					id: 3,
					view_kind: 'list',
					filter: {include_subprojects: true},
				},
				{
					id: 4,
					view_kind: 'kanban',
					filter: {include_subprojects: true},
				},
			],
		},
		{
			id: 13,
			parent_project_id: 12,
		},
	)
	start()
	observe(kanbanQuery(12, 4))
	expect(frames()).toEqual(['+project:12'])
	observe(list(12))
	expect(frames()).toEqual(['+project:12', '+project:13'])
})

it('refreshes once all subproject scopes are acknowledged', async () => {
	seedProjects({id: 12}, {
		id: 13,
		parent_project_id: 12,
	})
	start()
	observe(listWithSubprojects(12))
	await tick(LATENCY + 1)
	acknowledge('project:12')
	expect(refresh).not.toHaveBeenCalled()
	acknowledge('project:13')
	expect(refresh).toHaveBeenCalledTimes(1)
})

it('follows a subproject that is added while its parent is open', async () => {
	seedProjects({id: 12})
	start()
	observe(listWithSubprojects(12))
	acknowledge('project:12')
	await tick(LATENCY)
	seedProjects({id: 12}, {
		id: 13,
		parent_project_id: 12,
	})
	await tick(1)
	expect(frames()).toEqual(['+project:12', '+project:13'])
	acknowledge('project:13')
	expect(refresh).toHaveBeenCalledTimes(1)
})

it('follows all tasks until the subprojects are known, then narrows without another fetch', async () => {
	start()
	observe(listWithSubprojects(12))
	acknowledge('project:12', 'tasks')
	await tick(LATENCY)
	seedProjects({id: 12}, {
		id: 13,
		parent_project_id: 12,
	})
	await tick(RELEASE_DELAY)
	expect(frames()).toEqual(['+project:12', '+tasks', '+project:13', '-tasks'])
	acknowledge('project:13')
	expect(refresh).not.toHaveBeenCalled()
	expect(isStale(listWithSubprojects(12))).toBe(false)
})

const parentWithChildren = (count: number): Project[] => [
	{id: 100},
	...Array.from({length: count}, (_, index) => ({
		id: 101 + index,
		parent_project_id: 100,
	})),
]

it('follows up to 20 projects one by one', () => {
	seedProjects(...parentWithChildren(19))
	start()
	observe(listWithSubprojects(100))
	expect(frames()).toHaveLength(20)
	expect(frames()).not.toContain('+tasks')
})

// Instance admins get projects they can only read as admin through the project scope, never through all tasks.
it('follows all tasks and the open project itself beyond 20 projects', () => {
	seedProjects(...parentWithChildren(20))
	start()
	observe(listWithSubprojects(100))
	expect(frames()).toEqual(['+project:100', '+tasks'])
})

it('never holds more scopes than the server allows, falling back to all tasks', async () => {
	start()
	observe(projectsQuery())
	for (let id = 1; id <= 60; id++) observe(taskQuery(id))
	observe(list(12))
	const held = new Set<string>()
	let most = 0
	const replay = () => {
		for (const frame of frames()) {
			if (frame[0] === '+') held.add(frame.slice(1))
			else held.delete(frame.slice(1))
			most = Math.max(most, held.size)
		}
	}
	await tick(LATENCY + RELEASE_DELAY)
	replay()
	expect(held.size).toBe(22)
	expect([...held]).toEqual(expect.arrayContaining(['projects', 'tasks', 'project:12', 'task:1']))
	expect(most).toBeLessThanOrEqual(46)
})

it('gives up scopes early when the next page needs their room', async () => {
	start()
	for (let page = 0; page < 3; page++) {
		const observers = Array.from({length: 20}, (_, index) => observe(taskQuery(page * 20 + index + 1)))
		await tick(1)
		if (page < 2) observers.forEach(observer => observer.leave())
	}
	for (let id = 41; id <= 60; id++) expect(frames()).toContain(`+task:${id}`)
	expect(frames()).toContain('-task:1')
})

it('behaves as before when the server does not know scopes', async () => {
	start()
	const observer = observe(list(12))
	socket().receive({
		error: 'invalid_event',
		event: 'project:12',
	})
	await tick(LATENCY)
	observer.leave()
	await tick(1000)
	expect(isStale(list(12))).toBe(false)
	observe(list(12))
	await tick(1000)
	expect(log).toEqual(['+project:12', 'GET'])
	expect(refresh).not.toHaveBeenCalled()
})

it('marks covered queries stale when the connection drops and refreshes them after the reconnect', async () => {
	start()
	const observer = observe(list(12))
	acknowledge('project:12')
	await tick(LATENCY)
	observer.setOptions(list(12, 2))
	await tick(LATENCY)
	log = []

	socket().onclose?.()
	expect(isStale(list(12))).toBe(true)
	expect(isStale(list(12, 2))).toBe(true)
	expect(requests()).toBe(0)
	connect()
	expect(frames()).toEqual(['+project:12'])
	await tick(1)
	acknowledge('project:12')
	await tick(LATENCY)
	expect(refresh.mock.calls.map(([, key]) => key)).toEqual([
		list(12).queryKey,
		list(12, 2).queryKey,
	])
	expect(requests()).toBe(1)
})

it('waits for every scope to be acknowledged again after a reconnect', async () => {
	seedProjects({id: 12}, {
		id: 13,
		parent_project_id: 12,
	})
	start()
	observe(listWithSubprojects(12))
	acknowledge('project:12', 'project:13')
	await tick(LATENCY)
	socket().onclose?.()
	await tick(1)
	connect()
	acknowledge('project:12')
	expect(refresh).not.toHaveBeenCalled()
	acknowledge('project:13')
	expect(refresh).toHaveBeenCalledTimes(1)
})

it('releases its scopes and marks what they covered stale when it stops', async () => {
	const stop = start()
	observe(list(12))
	acknowledge('project:12')
	await tick(LATENCY)
	stop()
	expect(frames()).toEqual(['+project:12', '-project:12'])
	expect(isStale(list(12))).toBe(true)
	observe(list(13))
	await tick(RELEASE_DELAY)
	expect(frames()).toEqual(['+project:12', '-project:12'])
})
