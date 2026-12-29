import {
	afterEach,
	beforeEach,
	expect,
	it,
	vi,
} from 'vitest'
import {defineComponent, h} from 'vue'
import {enableAutoUnmount, flushPromises, mount} from '@vue/test-utils'
import {QueryClient, VueQueryPlugin, type MutationOptions} from '@tanstack/vue-query'
import {useKanban} from '@/composables/useKanban'
import {useTaskDragState} from '@/composables/useTaskDragState'
import {createCommentMutationOptions} from './comments'
import {kanbanKeys, normalizeBucket, type BoardData} from './kanban'
import {projectKeys} from './projects'
import {useRecordMessages} from './recordQueue'
import {createTaskMutationOptions, updateTaskMutationOptions} from './taskMutations'
import {normalizeTask, taskKeys, type TaskResponse} from './tasks'

const sdk = vi.hoisted(() => ({
	patchTasksRead: vi.fn(),
	projectViewBucketsTasksList: vi.fn(),
	taskCommentsCreate: vi.fn(),
	tasksCreate: vi.fn(),
}))
vi.mock('@/client/generated', () => sdk)
const message = vi.hoisted(() => ({error: vi.fn(), success: vi.fn()}))
vi.mock('@/message', () => message)
const session = vi.hoisted(() => ({epoch: 0}))
vi.mock('@/helpers/auth', async importOriginal => ({
	...await importOriginal<typeof import('@/helpers/auth')>(),
	getAuthSessionEpoch: () => session.epoch,
}))

enableAutoUnmount(afterEach)

const PROJECT = 1
const VIEW = 2
const BUCKET = 5
const DETAIL = taskKeys.detail(1)
const BOARD = kanbanKeys.board(PROJECT, VIEW)

let client: QueryClient
let receive: ReturnType<typeof useRecordMessages>['receive']
let drag: ReturnType<typeof useTaskDragState>
let kanban: ReturnType<typeof useKanban>

beforeEach(() => {
	vi.resetAllMocks()
	session.epoch = 0
	sdk.projectViewBucketsTasksList.mockImplementation(async () => ({data: {items: [{id: BUCKET}]}}))
	client = new QueryClient({defaultOptions: {queries: {
		retry: false,
		staleTime: Infinity,
	}}})
	client.setQueryData(DETAIL, normalizeTask({
		id: 1,
		project_id: PROJECT,
		title: 'Original',
	}))
	client.setQueryData(projectKeys.detail(PROJECT), {
		id: PROJECT,
		views: [{
			id: VIEW,
			bucket_configuration_mode: 'manual',
		}],
	})
	client.setQueryData(BOARD, {buckets: [normalizeBucket({id: BUCKET})]})
	const Board = defineComponent({
		setup() {
			kanban = useKanban(PROJECT, VIEW, {})
			return () => null
		},
	})
	mount(defineComponent({
		setup() {
			receive = useRecordMessages().receive
			drag = useTaskDragState()
			return () => h(Board)
		},
	}), {global: {plugins: [[VueQueryPlugin, {queryClient: client}]]}})
})

afterEach(() => client.clear())

function task(title: string, id = 1) {
	return {
		id,
		project_id: PROJECT,
		title,
		created: '2026-01-01T00:00:00Z',
		updated: '2026-01-01T00:00:00Z',
		reminders: [],
		labels: [],
		assignees: [],
		attachments: [],
	}
}

function send(operation: 'created' | 'updated', title: string, id = 1, changed_fields = ['title']) {
	receive(`record.${operation}`, {
		resource: 'task',
		id,
		project_id: PROJECT,
		record: task(title, id),
		placements: id === 1 ? [] : [{
			project_view_id: VIEW,
			bucket_id: BUCKET,
			position: 100,
		}],
		changed_fields,
	})
}

function run<TData, TInput, TContext>(options: MutationOptions<TData, Error, TInput, TContext>, input: TInput) {
	return client.getMutationCache()
		.build(client, options)
		.execute(input)
		.catch(() => undefined)
}

function deferred() {
	let resolve = (_value: unknown) => {}
	let reject = (_cause: Error) => {}
	const promise = new Promise((onResolve, onReject) => {
		resolve = onResolve
		reject = onReject
	})
	return {promise, resolve, reject}
}

const title = () => client.getQueryData<TaskResponse>(DETAIL)?.title
const bucket = () => client.getQueryData<BoardData>(BOARD)!.buckets[0]

it('applies a message silently', async () => {
	send('updated', 'Remote')
	await flushPromises()
	expect(title()).toBe('Remote')
	expect(message.success).not.toHaveBeenCalled()
	expect(message.error).not.toHaveBeenCalled()
	Object.values(sdk).forEach(request => expect(request).not.toHaveBeenCalled())
})

it('shows a task created here once when the socket is faster than the response', async () => {
	const response = deferred()
	sdk.tasksCreate.mockReturnValue(response.promise)
	void run(createTaskMutationOptions(), {project_id: PROJECT, title: 'New'})
	await flushPromises()
	send('created', 'New', 9)
	await flushPromises()
	expect(bucket().tasks).toEqual([])

	response.resolve({data: {...task('New', 9), positions: [{project_view_id: VIEW, position: 100}]}})
	await flushPromises()
	expect(bucket()).toMatchObject({count: 1, tasks: [{id: 9}]})
})

it('remembers what every held message changed', async () => {
	const openTasks = taskKeys.list({
		project: PROJECT,
		view: 0,
		params: {filter: 'done = false'},
	}, 1)
	client.setQueryData(openTasks, {
		items: [],
		page: 1,
		total: 0,
		total_pages: 1,
	})
	const response = deferred()
	void run({mutationFn: () => response.promise}, undefined)
	await flushPromises()
	send('updated', 'Original', 1, ['done'])
	send('updated', 'Renamed')

	response.resolve(undefined)
	await flushPromises()
	expect(title()).toBe('Renamed')
	expect(client.getQueryState(openTasks)?.isInvalidated).toBe(true)
})

it('shows a task created here once when the response is faster than the socket', async () => {
	sdk.tasksCreate.mockResolvedValue({data: {...task('New', 9), positions: [{project_view_id: VIEW, position: 100}]}})
	await run(createTaskMutationOptions(), {project_id: PROJECT, title: 'New'})
	send('created', 'New', 9)
	await flushPromises()
	expect(bucket()).toMatchObject({count: 1, tasks: [{id: 9}]})
})

it('applies a held message after a failed edit rolled back', async () => {
	const response = deferred()
	sdk.patchTasksRead.mockReturnValue(response.promise)
	void run(updateTaskMutationOptions(true), {id: 1, title: 'Mine'})
	await flushPromises()
	send('updated', 'Remote')
	await flushPromises()
	expect(title()).toBe('Mine')
	response.reject(new Error('offline'))
	await flushPromises()
	expect(title()).toBe('Remote')
})

it('does not overwrite an edit that starts right after a message arrived', async () => {
	const response = deferred()
	sdk.patchTasksRead.mockReturnValue(response.promise)
	send('updated', 'Remote')
	void run(updateTaskMutationOptions(true), {id: 1, title: 'Mine'})
	await flushPromises()
	expect(title()).toBe('Mine')
	response.resolve({data: task('Mine')})
	await flushPromises()
	expect(title()).toBe('Remote')
})

it('holds messages while a comment is being saved', async () => {
	const response = deferred()
	sdk.taskCommentsCreate.mockReturnValue(response.promise)
	void run(createCommentMutationOptions(), {taskId: 1, comment: 'Hi'})
	await flushPromises()
	send('updated', 'Remote')
	await flushPromises()
	expect(title()).toBe('Original')
	response.resolve({data: {id: 3, comment: 'Hi'}})
	await flushPromises()
	expect(title()).toBe('Remote')
})

it('holds messages while a task is dragged and applies the latest of each record', async () => {
	drag.setDraggedTask(normalizeTask({id: 1}))
	send('created', 'First', 9)
	send('updated', 'Second', 9)
	send('updated', 'Remote')
	await flushPromises()
	expect(title()).toBe('Original')
	expect(bucket().tasks).toEqual([])

	drag.setDraggedTask(null)
	await flushPromises()
	expect(title()).toBe('Remote')
	expect(bucket()).toMatchObject({count: 1, tasks: [{id: 9, title: 'Second'}]})
})

it('holds messages until a dropped card or bucket is saved', async () => {
	kanban.startDrag()
	send('updated', 'Remote')
	await flushPromises()
	expect(title()).toBe('Original')
	kanban.endDrag(kanban.dragBuckets.value)
	await flushPromises()
	expect(title()).toBe('Remote')
})

it('drops held messages when the session changes', async () => {
	drag.setDraggedTask(normalizeTask({id: 1}))
	send('updated', 'Remote')
	session.epoch++
	drag.setDraggedTask(null)
	await flushPromises()
	expect(title()).toBe('Original')

	send('created', 'Of the new session', 9)
	await flushPromises()
	expect(title()).toBe('Original')
	expect(bucket().tasks).toMatchObject([{id: 9}])
})

it('ignores what it does not understand', async () => {
	receive('record.updated', {resource: 'label', id: 1})
	receive('timer.created', {id: 1})
	await flushPromises()
	expect(client.getMutationCache().getAll()).toHaveLength(0)
})
