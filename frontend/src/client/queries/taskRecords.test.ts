import {
	afterEach,
	beforeEach,
	describe,
	expect,
	it,
	vi,
} from 'vitest'
import {QueryClient, QueryObserver, type QueryKey} from '@tanstack/vue-query'
import {bucketKeys, kanbanKeys, normalizeBucket, type BoardData} from './kanban'
import {projectKeys} from './projects'
import {applyRecordMessage, parseRecordMessage} from './recordMessages'
import {savedFilterKeys} from './savedFilters'
import {
	normalizeTask,
	taskKeys,
	type PaginatedTaskResponse,
	type TaskFilterParams,
	type TaskResponse,
} from './tasks'

vi.mock('@/message', () => ({error: vi.fn(), success: vi.fn()}))
const sdk = vi.hoisted(() => ({
	projectViewBucketsTasksList: vi.fn(),
	projectViewTasksList: vi.fn(async () => ({data: {items: []}})),
}))
vi.mock('@/client/generated', () => sdk)

const PROJECT = 1
const SUBPROJECT = 2
const OTHER_PROJECT = 3
const FAVORITES = -1
const SAVED_FILTER = -5
const LIST_VIEW = 10
const BOARD_VIEW = 11
const FILTER_BOARD_VIEW = 12
const TODO = 100
const DOING = 101
const LONGEST_DELAY = 1000

let client: QueryClient
let unsubscribers: (() => void)[]

beforeEach(() => {
	vi.useFakeTimers()
	sdk.projectViewBucketsTasksList.mockReset()
	unsubscribers = []
	client = new QueryClient({defaultOptions: {queries: {retry: false}}})
	client.setQueryData(projectKeys.list(), {
		projects: [
			{
				id: PROJECT,
				parent_project_id: 0,
				views: [
					{id: LIST_VIEW},
					{
						id: BOARD_VIEW,
						bucket_configuration_mode: 'manual',
					},
					{
						id: FILTER_BOARD_VIEW,
						bucket_configuration_mode: 'filter',
						bucket_configuration: [{filter: {filter: 'priority > 3'}}],
					},
				],
			},
			{
				id: SUBPROJECT,
				parent_project_id: PROJECT,
				views: [],
			},
			{
				id: OTHER_PROJECT,
				parent_project_id: 0,
				views: [],
			},
		],
		favoriteProject: null,
		savedFilterProjects: [],
	})
})

afterEach(() => {
	unsubscribers.forEach(unsubscribe => unsubscribe())
	client.clear()
	vi.useRealTimers()
})

// Returns the read an open view would make. It answers with the seeded data.
function open(queryKey: QueryKey, data: unknown) {
	client.setQueryData(queryKey, data)
	const read = vi.fn(async () => data)
	unsubscribers.push(new QueryObserver(client, {
		queryKey,
		queryFn: read,
		staleTime: Infinity,
	}).subscribe(() => {}))
	return read
}

// Boards refresh through the generated client to keep their loaded pages.
function openBoard(queryKey: QueryKey, data: BoardData) {
	open(queryKey, data)
	sdk.projectViewBucketsTasksList.mockResolvedValue({data: {items: data.buckets}})
	return sdk.projectViewBucketsTasksList
}

function task(id: number, overrides: Record<string, unknown> = {}): TaskResponse {
	return normalizeTask({
		id,
		project_id: PROJECT,
		title: `Task ${id}`,
		position: id * 100,
		...overrides,
	})
}

function page(items: TaskResponse[], overrides: Partial<PaginatedTaskResponse> = {}): PaginatedTaskResponse {
	return {
		items,
		page: 1,
		per_page: 50,
		total: items.length,
		total_pages: 1,
		...overrides,
	}
}

function board(buckets: Record<number, TaskResponse[]>, counts: Record<number, number> = {}): BoardData {
	return {
		buckets: Object.entries(buckets).map(([id, tasks]) => normalizeBucket({
			id: Number(id),
			title: `Bucket ${id}`,
			count: counts[Number(id)] ?? tasks.length,
			tasks: tasks.map(item => ({...item, bucket_id: Number(id)})),
		})),
	}
}

type Change = {
	record?: Record<string, unknown>
	placements?: {project_view_id: number, bucket_id: number, position: number}[]
	changed_fields?: string[]
}

function receive(event: string, data: Record<string, unknown>) {
	const message = parseRecordMessage(event, data)
	if (!message) throw new Error('Message was rejected')
	applyRecordMessage(client, message)
}

function change(operation: 'created' | 'updated', id: number, {record, placements = [], changed_fields}: Change = {}) {
	const project_id = record?.project_id ?? PROJECT
	receive(`record.${operation}`, {
		resource: 'task',
		id,
		project_id,
		record: {
			id,
			project_id,
			title: `Task ${id}`,
			created: '2026-01-01T00:00:00Z',
			updated: operation === 'created' ? '2026-01-01T00:00:00Z' : '2026-02-01T00:00:00Z',
			reminders: [],
			labels: [],
			assignees: [],
			attachments: [],
			...record,
		},
		placements,
		changed_fields,
	})
}

const remove = (id: number, project_id = PROJECT) => receive('record.deleted', {
	resource: 'task',
	id,
	project_id,
})
const placedAt = (bucket_id: number, position: number, project_view_id = BOARD_VIEW) => ({
	project_view_id,
	bucket_id,
	position,
})
const settleRefreshes = () => vi.advanceTimersByTimeAsync(LONGEST_DELAY)
const listIds = (key: QueryKey) => client.getQueryData<PaginatedTaskResponse>(key)!.items.map(item => item.id)
const shape = (key: QueryKey) => client.getQueryData<BoardData>(key)!.buckets.map(bucket => ({
	id: bucket.id,
	count: bucket.count,
	tasks: bucket.tasks.map(item => item.id),
}))
const isStale = (key: QueryKey) => client.getQueryState(key)?.isInvalidated

function listKey(params: TaskFilterParams = {}, project: number | null = PROJECT, number = 1) {
	return taskKeys.list({
		project,
		view: project === PROJECT ? LIST_VIEW : 0,
		params: {
			sort_by: ['position'],
			order_by: ['asc'],
			...params,
		},
	}, number)
}

describe('an updated task', () => {
	it('reaches every cached copy and keeps what only the viewer knows', () => {
		const viewer = {
			is_favorite: true,
			is_unread: true,
			max_permission: 2,
			subscription: {id: 5},
			related_tasks: {subtask: [{id: 9, title: 'Child'}]},
			reactions: {heart: [{id: 3}]},
			comments: [{id: 1}],
			comment_count: 4,
			time_entries_count: 2,
			position: 300,
		}
		const copy = task(1, viewer)
		const detail = taskKeys.detail(1, ['buckets'])
		const list = listKey()
		const all = taskKeys.allList({project: PROJECT})
		const boardKey = kanbanKeys.board(PROJECT, BOARD_VIEW)
		const parent = taskKeys.detail(8)
		client.setQueryData(detail, copy)
		client.setQueryData(list, page([copy]))
		client.setQueryData(all, [copy])
		client.setQueryData(boardKey, board({[TODO]: [copy]}))
		client.setQueryData(parent, task(8, {related_tasks: {subtask: [copy]}}))

		change('updated', 1, {
			record: {title: 'Renamed', done: true},
			placements: [placedAt(TODO, 300)],
			changed_fields: ['title', 'done'],
		})

		const expected = expect.objectContaining({
			...viewer,
			title: 'Renamed',
			done: true,
			related_tasks: {subtask: [expect.objectContaining({id: 9, title: 'Child'})]},
		})
		expect(client.getQueryData(detail)).toEqual(expected)
		expect(client.getQueryData<PaginatedTaskResponse>(list)!.items).toEqual([expected])
		expect(client.getQueryData(all)).toEqual([expected])
		expect(client.getQueryData<BoardData>(boardKey)!.buckets[0].tasks[0]).toEqual(expect.objectContaining({
			...viewer,
			related_tasks: expect.anything(),
			title: 'Renamed',
			bucket_id: TODO,
		}))
		expect(client.getQueryData<TaskResponse>(parent)!.related_tasks.subtask)
			.toEqual([expect.objectContaining({title: 'Renamed', is_favorite: true})])
	})

	it('clears removed labels, assignees and dates', () => {
		const detail = taskKeys.detail(1)
		client.setQueryData(detail, task(1, {
			labels: [{id: 1}],
			assignees: [{id: 2}],
			due_date: '2026-03-01T00:00:00Z',
		}))
		change('updated', 1, {changed_fields: ['labels', 'assignees', 'due_date']})
		expect(client.getQueryData(detail)).toMatchObject({labels: [], assignees: [], due_date: undefined})
	})

	it('renames without a single read and creates no queries', async () => {
		const reads = [
			open(listKey({filter: 'done = false'}), page([task(1)])),
			open(taskKeys.allList({
				project: PROJECT,
				params: {
					filter: 'due_date > now',
					sort_by: ['start_date', 'done', 'id'],
				},
			}), [task(1)]),
			openBoard(kanbanKeys.board(PROJECT, BOARD_VIEW), board({[TODO]: [task(1)]}, {[TODO]: 90})),
			open(taskKeys.detail(1), task(1)),
		]
		const queries = client.getQueryCache().getAll().length
		change('updated', 1, {
			record: {title: 'Renamed'},
			placements: [placedAt(TODO, 100), placedAt(0, 100, LIST_VIEW)],
			changed_fields: ['title'],
		})
		await settleRefreshes()
		reads.forEach(read => expect(read).not.toHaveBeenCalled())
		expect(client.getQueryCache().getAll()).toHaveLength(queries)
	})

	it('does not make a stale or old query look freshly fetched', async () => {
		const key = listKey()
		client.setQueryData(key, page([task(1)]), {updatedAt: 1000})
		await client.invalidateQueries({queryKey: key})
		change('updated', 1, {
			record: {title: 'Renamed'},
			changed_fields: ['title'],
		})
		expect(client.getQueryData<PaginatedTaskResponse>(key)!.items[0].title).toBe('Renamed')
		expect(client.getQueryState(key)).toMatchObject({isInvalidated: true, dataUpdatedAt: 1000})
	})

	it('keeps a subtask from another project in the list that expands it', async () => {
		const key = listKey({expand: ['subtasks']})
		const read = open(key, page([task(1), task(2, {project_id: OTHER_PROJECT})]))
		change('updated', 2, {
			record: {
				project_id: OTHER_PROJECT,
				title: 'Renamed',
			},
			changed_fields: ['title'],
		})
		await settleRefreshes()
		expect(client.getQueryData<PaginatedTaskResponse>(key)!.items[1].title).toBe('Renamed')
		expect(read).not.toHaveBeenCalled()
	})
})

describe('lists whose membership or order may change', () => {
	const affected: [string, TaskFilterParams, string[]][] = [
		['a filter on the changed field', {filter: 'done = false'}, ['done']],
		['a filter on the project alias', {filter: 'project = 1'}, ['project_id']],
		['a sort by the changed field', {sort_by: ['due_date', 'id']}, ['due_date']],
		['a sort by the update time', {sort_by: ['updated']}, []],
		['a search', {q: 'milk'}, ['title']],
	]
	it.each(affected)('refreshes an open list with %s', async (_name, params, changed_fields) => {
		const read = open(listKey(params), page([task(1)]))
		change('updated', 1, {changed_fields})
		await settleRefreshes()
		expect(read).toHaveBeenCalledOnce()
	})

	it('refreshes a list the task newly matches, and only marks an unopened one stale', async () => {
		const opened = listKey({filter: 'priority > 3'})
		const cached = listKey({filter: 'priority > 4'})
		const read = open(opened, page([task(1)]))
		client.setQueryData(cached, page([task(1)]))
		change('updated', 7, {
			record: {priority: 5},
			changed_fields: ['priority'],
		})
		await settleRefreshes()
		expect(read).toHaveBeenCalledOnce()
		expect(isStale(cached)).toBe(true)
	})

	it('ignores a change in a project the list does not show', async () => {
		const read = open(listKey({filter: 'done = false'}), page([task(1)]))
		change('updated', 7, {
			record: {project_id: OTHER_PROJECT},
			changed_fields: ['done'],
		})
		await settleRefreshes()
		expect(read).not.toHaveBeenCalled()
	})

	it('refreshes the list of a parent project only if it includes subprojects', async () => {
		const including = open(
			listKey({filter: 'done = false', include_subprojects: true}),
			page([task(1)]),
		)
		const excluding = open(listKey({filter: 'done = false'}), page([task(1)]))
		change('updated', 7, {
			record: {project_id: SUBPROJECT},
			changed_fields: ['done'],
		})
		await settleRefreshes()
		expect(including).toHaveBeenCalledOnce()
		expect(excluding).not.toHaveBeenCalled()
	})

	it('judges a saved filter by its own filter, and refreshes it when that is unknown', async () => {
		const key = listKey({}, SAVED_FILTER)
		const read = open(key, page([task(1)]))
		change('updated', 1, {changed_fields: ['title']})
		await settleRefreshes()
		expect(read).toHaveBeenCalledOnce()

		client.setQueryData(savedFilterKeys.detail(4), {filters: {filter: 'done = false', sort_by: ['id'], s: ''}})
		change('updated', 1, {changed_fields: ['title']})
		await vi.advanceTimersByTimeAsync(5000)
		expect(read).toHaveBeenCalledOnce()
		change('updated', 1, {changed_fields: ['done']})
		await vi.advanceTimersByTimeAsync(5000)
		expect(read).toHaveBeenCalledTimes(2)
	})

	it('patches Favorites on an ordinary change and refreshes it for a task that appears', async () => {
		const key = listKey({}, FAVORITES)
		const read = open(key, page([task(1, {is_favorite: true})]))
		change('updated', 1, {
			record: {done: true},
			changed_fields: ['done'],
		})
		await settleRefreshes()
		expect(client.getQueryData<PaginatedTaskResponse>(key)!.items[0]).toMatchObject({done: true, is_favorite: true})
		expect(read).not.toHaveBeenCalled()
		change('created', 7)
		await settleRefreshes()
		expect(read).toHaveBeenCalledOnce()
	})

	it('sorts a fully loaded list itself but refreshes one with more pages', async () => {
		const whole = listKey()
		const paged = listKey({expand: ['comment_count']})
		const items = [task(1), task(2), task(4)]
		const readWhole = open(whole, page(items))
		const readPaged = open(paged, page(items, {
			total: 60,
			total_pages: 2,
		}))
		change('updated', 1, {
			placements: [placedAt(0, 310, LIST_VIEW)],
			changed_fields: ['position'],
		})
		expect(listIds(whole)).toEqual([2, 1, 4])
		await settleRefreshes()
		expect(readWhole).not.toHaveBeenCalled()
		expect(readPaged).toHaveBeenCalledOnce()
	})

	it('refreshes a list sorted by another field, where position breaks ties', async () => {
		const key = listKey({
			sort_by: ['priority'],
			order_by: ['desc'],
		})
		const read = open(key, page([task(1), task(2)]))
		change('updated', 1, {
			placements: [placedAt(0, 300, LIST_VIEW)],
			changed_fields: ['position'],
		})
		await settleRefreshes()
		expect(read).toHaveBeenCalledOnce()
	})

	it('ignores the echo of a position this client already shows', async () => {
		const read = open(listKey(), page([task(1), task(2)], {
			total: 60,
			total_pages: 2,
		}))
		change('updated', 1, {
			placements: [placedAt(0, 100, LIST_VIEW)],
			changed_fields: ['position'],
		})
		await settleRefreshes()
		expect(read).not.toHaveBeenCalled()
	})
})

describe('a board', () => {
	const key = kanbanKeys.board(PROJECT, BOARD_VIEW)

	it('moves a cached card to its new bucket and position', async () => {
		const read = openBoard(key, board({
			[TODO]: [task(1, {is_favorite: true}), task(2)],
			[DOING]: [task(3, {position: 50}), task(4)],
		}, {
			[TODO]: 40,
			[DOING]: 2,
		}))
		change('updated', 1, {
			placements: [placedAt(DOING, 120)],
			changed_fields: ['bucket_id', 'position'],
		})
		expect(shape(key)).toEqual([
			{id: TODO, count: 39, tasks: [2]},
			{id: DOING, count: 3, tasks: [3, 1, 4]},
		])
		expect(client.getQueryData<BoardData>(key)!.buckets[1].tasks[1])
			.toMatchObject({bucket_id: DOING, position: 120, is_favorite: true})
		await settleRefreshes()
		expect(read).not.toHaveBeenCalled()
	})

	it('hides a card that moved behind the loaded pages without losing count', () => {
		client.setQueryData(key, board({
			[TODO]: [task(1), task(2)],
			[DOING]: [],
		}, {[TODO]: 40}))
		change('updated', 1, {
			placements: [placedAt(TODO, 9000)],
			changed_fields: ['position'],
		})
		expect(shape(key)[0]).toEqual({id: TODO, count: 40, tasks: [2]})
	})

	it('refreshes when a card moves between pages that are not loaded', async () => {
		const read = openBoard(key, board({
			[TODO]: [task(1)],
			[DOING]: [task(2)],
		}, {[TODO]: 40}))
		change('updated', 7, {
			placements: [placedAt(DOING, 700)],
			changed_fields: ['bucket_id'],
		})
		await settleRefreshes()
		expect(read).toHaveBeenCalledOnce()
	})

	it('leaves a scrolled board alone when a card it has not loaded is only edited', async () => {
		const read = openBoard(key, board({[TODO]: [task(1)]}, {[TODO]: 40}))
		change('updated', 7, {
			placements: [placedAt(TODO, 700)],
			changed_fields: ['done', 'priority'],
		})
		await settleRefreshes()
		expect(read).not.toHaveBeenCalled()
		expect(shape(key)).toEqual([{id: TODO, count: 40, tasks: [1]}])
	})

	it('never shows tasks of subprojects', async () => {
		const key = kanbanKeys.board(PROJECT, BOARD_VIEW, {include_subprojects: true})
		const read = openBoard(key, board({[TODO]: []}))
		change('created', 1, {record: {project_id: SUBPROJECT}})
		await settleRefreshes()
		expect(read).not.toHaveBeenCalled()
	})

	it('inserts a created task once, however often the message arrives', async () => {
		const read = openBoard(key, board({
			[TODO]: [task(2)],
			[DOING]: [],
		}, {[TODO]: 40}))
		for (let delivery = 0; delivery < 2; delivery++) change('created', 1, {placements: [placedAt(TODO, 100)]})
		expect(shape(key)[0]).toEqual({id: TODO, count: 41, tasks: [1, 2]})
		await settleRefreshes()
		expect(read).not.toHaveBeenCalled()
	})

	it('also reads the board for a restored task, which may be a favorite or have comments', async () => {
		const read = openBoard(key, board({[TODO]: []}))
		change('created', 1, {
			record: {updated: '2026-02-01T00:00:00Z'},
			placements: [placedAt(TODO, 100)],
		})
		expect(shape(key)).toEqual([{id: TODO, count: 1, tasks: [1]}])
		await settleRefreshes()
		expect(read).toHaveBeenCalledOnce()
	})

	it('lets the server decide about a new task on a filtered board', async () => {
		const filtered = kanbanKeys.board(PROJECT, BOARD_VIEW, {filter: 'done = false'})
		const read = openBoard(filtered, board({[TODO]: []}))
		change('created', 1, {placements: [placedAt(TODO, 100)]})
		expect(shape(filtered)).toEqual([{id: TODO, count: 0, tasks: []}])
		await settleRefreshes()
		expect(read).toHaveBeenCalledOnce()
	})

	it.each([
		['updated', ['title']],
		['updated', ['priority']],
		['updated', undefined],
		['created', undefined],
	] as const)('asks the server for the buckets when the view has no placement: %s %s', async (operation, changed_fields) => {
		const key = kanbanKeys.board(PROJECT, FILTER_BOARD_VIEW)
		const cached = board({
			0: [],
			1: [task(1)],
		})
		const read = openBoard(key, cached)
		change(operation, 1, {
			placements: [placedAt(DOING, 50)],
			changed_fields: changed_fields && [...changed_fields],
		})
		expect(shape(key)).toEqual([
			{
				id: 0,
				count: 0,
				tasks: [],
			},
			{
				id: 1,
				count: 1,
				tasks: [1],
			},
		])
		await settleRefreshes()
		expect(read).toHaveBeenCalledOnce()
	})

	it('updates the bucket an open detail shows', async () => {
		const detail = taskKeys.detail(1, ['buckets'])
		const read = open(detail, task(1, {buckets: [{id: TODO, project_view_id: BOARD_VIEW, title: 'To-Do'}]}))
		client.setQueryData(bucketKeys.list(PROJECT, BOARD_VIEW), [{id: DOING, title: 'Doing'}])
		const move = (bucket: number) => change('updated', 1, {
			placements: [placedAt(bucket, 100)],
			changed_fields: ['bucket_id'],
		})
		move(DOING)
		expect(client.getQueryData<TaskResponse>(detail)!.buckets)
			.toEqual([{id: DOING, title: 'Doing', project_view_id: BOARD_VIEW}])
		await settleRefreshes()
		expect(read).not.toHaveBeenCalled()

		move(999)
		await settleRefreshes()
		expect(read).toHaveBeenCalledOnce()
	})
})

describe('a task moved to another project', () => {
	it('leaves the old project and enters the new one with its viewer state', async () => {
		const oldList = listKey()
		const newBoard = kanbanKeys.board(OTHER_PROJECT, 20)
		const relation = taskKeys.detail(8)
		client.setQueryData(projectKeys.detail(OTHER_PROJECT), {
			id: OTHER_PROJECT,
			views: [{
				id: 20,
				bucket_configuration_mode: 'manual',
			}],
		})
		const readOld = open(oldList, page([task(1, {is_favorite: true}), task(2)]))
		const readNew = open(listKey({}, OTHER_PROJECT), page([]))
		client.setQueryData(kanbanKeys.board(PROJECT, BOARD_VIEW), board({[TODO]: [task(1), task(2)]}))
		client.setQueryData(newBoard, board({[DOING]: []}))
		client.setQueryData(relation, task(8, {related_tasks: {subtask: [{id: 1}]}}))

		change('updated', 1, {
			record: {project_id: OTHER_PROJECT},
			placements: [placedAt(DOING, 100, 20)],
			changed_fields: ['project_id', 'bucket_id'],
		})

		expect(listIds(oldList)).toEqual([2])
		expect(shape(kanbanKeys.board(PROJECT, BOARD_VIEW))).toEqual([{id: TODO, count: 1, tasks: [2]}])
		expect(shape(newBoard)).toEqual([{id: DOING, count: 1, tasks: [1]}])
		expect(client.getQueryData<TaskResponse>(relation)!.related_tasks.subtask)
			.toMatchObject([{id: 1, project_id: OTHER_PROJECT}])
		await settleRefreshes()
		expect(readOld).not.toHaveBeenCalled()
		expect(readNew).toHaveBeenCalledOnce()
	})

	it('reads an open detail again, because permission and buckets belong to the project', async () => {
		const read = open(taskKeys.detail(1), task(1))
		change('updated', 1, {
			record: {project_id: OTHER_PROJECT},
			changed_fields: ['project_id'],
		})
		await settleRefreshes()
		expect(read).toHaveBeenCalledOnce()
	})
})

describe('a deleted task', () => {
	it('disappears from collections, relations and unused details', async () => {
		const list = listKey()
		const boardKey = kanbanKeys.board(PROJECT, BOARD_VIEW)
		const readList = open(list, page([task(1), task(2)]))
		const readBoard = openBoard(boardKey, board({[TODO]: [task(1), task(2)]}, {[TODO]: 40}))
		const readRelation = open(taskKeys.detail(8), task(8, {related_tasks: {subtask: [task(1), task(2)]}}))
		client.setQueryData(taskKeys.detail(1), task(1))

		remove(1)
		expect(listIds(list)).toEqual([2])
		expect(shape(boardKey)).toEqual([{id: TODO, count: 39, tasks: [2]}])
		expect(client.getQueryData(taskKeys.detail(1))).toBeUndefined()
		expect(client.getQueryData<TaskResponse>(taskKeys.detail(8))!.related_tasks.subtask).toMatchObject([{id: 2}])

		await settleRefreshes()
		expect(readList).not.toHaveBeenCalled()
		expect(readBoard).not.toHaveBeenCalled()
		expect(readRelation).toHaveBeenCalledOnce()
	})

	it('refreshes a board whose bucket counts may have included the task', async () => {
		const read = openBoard(kanbanKeys.board(PROJECT, BOARD_VIEW), board({[TODO]: [task(2)]}, {[TODO]: 40}))
		remove(1)
		await settleRefreshes()
		expect(read).toHaveBeenCalledOnce()
	})

	it('makes an open detail ask the server, so it can show the trash notice', async () => {
		const read = open(taskKeys.detail(1), task(1))
		read.mockRejectedValue(new Error('in trash'))
		remove(1)
		expect(client.getQueryData(taskKeys.detail(1))).toBeDefined()
		await settleRefreshes()
		expect(read).toHaveBeenCalledOnce()
		expect(client.getQueryState(taskKeys.detail(1))?.status).toBe('error')
	})

	it('refreshes the later pages of a list, which shift', async () => {
		const second = listKey({}, PROJECT, 2)
		const read = open(second, page([task(60)], {
			page: 2,
			total: 51,
			total_pages: 2,
		}))
		remove(1)
		await settleRefreshes()
		expect(read).toHaveBeenCalledOnce()
	})

	it('keeps copies this client already moved to another project', () => {
		const detail = taskKeys.detail(1)
		const parent = taskKeys.detail(8)
		const moved = task(1, {project_id: OTHER_PROJECT})
		client.setQueryData(detail, moved)
		client.setQueryData(parent, task(8, {related_tasks: {subtask: [moved]}}))
		remove(1, PROJECT)
		expect(client.getQueryData(detail)).toBeDefined()
		expect(client.getQueryData<TaskResponse>(parent)!.related_tasks.subtask).toHaveLength(1)
	})

	it('does not come back from a request that was already running', async () => {
		const key = listKey()
		const read = open(key, page([task(1), task(2)]))
		let answer = (_data: unknown) => {}
		read.mockImplementationOnce(() => new Promise(resolve => { answer = resolve as typeof answer }))
			.mockImplementation(async () => page([task(2)]))
		void client.refetchQueries({queryKey: key})
		remove(1)
		answer(page([task(1), task(2)]))
		await vi.advanceTimersByTimeAsync(0)
		expect(listIds(key)).toEqual([2])
		await settleRefreshes()
		expect(read).toHaveBeenCalledTimes(2)
		expect(listIds(key)).toEqual([2])
	})
})

describe('project access', () => {
	const project = (operation: 'deleted' | 'invalidated', id: number) => receive(`record.${operation}`, {
		resource: 'project',
		id,
	})

	it('evicts a lost project and its tasks from every collection', async () => {
		const upcoming = listKey({}, null)
		const favorites = listKey({}, FAVORITES)
		const detail = taskKeys.detail(8)
		const readIndex = open(projectKeys.list(), client.getQueryData(projectKeys.list()))
		client.setQueryData(upcoming, page([task(1), task(3, {project_id: OTHER_PROJECT})]))
		client.setQueryData(favorites, page([task(1)]))
		client.setQueryData(listKey(), page([task(1)]))
		client.setQueryData(kanbanKeys.board(PROJECT, BOARD_VIEW), board({[TODO]: [task(1)]}))
		client.setQueryData(bucketKeys.list(PROJECT, BOARD_VIEW), [{id: TODO}])
		client.setQueryData(projectKeys.detail(PROJECT), {id: PROJECT})
		client.setQueryData(taskKeys.detail(1), task(1))
		client.setQueryData(detail, task(8, {
			project_id: OTHER_PROJECT,
			related_tasks: {subtask: [task(1)]},
		}))

		project('deleted', PROJECT)

		expect(listIds(upcoming)).toEqual([3])
		expect(listIds(favorites)).toEqual([])
		expect(client.getQueryData<TaskResponse>(detail)!.related_tasks.subtask).toEqual([])
		for (const key of [
			listKey(),
			kanbanKeys.board(PROJECT, BOARD_VIEW),
			bucketKeys.list(PROJECT, BOARD_VIEW),
			projectKeys.detail(PROJECT),
			taskKeys.detail(1),
		]) expect(client.getQueryState(key)).toBeUndefined()
		expect(client.getQueryData<{projects: {id: number}[]}>(projectKeys.list())!.projects.map(item => item.id))
			.toEqual([SUBPROJECT, OTHER_PROJECT])
		await settleRefreshes()
		expect(readIndex).toHaveBeenCalledOnce()
	})

	it('empties an open project, so its view can show why it is gone', async () => {
		const read = open(projectKeys.detail(PROJECT), {id: PROJECT})
		read.mockRejectedValue(new Error('in trash'))
		project('deleted', PROJECT)
		expect(client.getQueryData(projectKeys.detail(PROJECT))).toBeUndefined()
		await settleRefreshes()
		expect(read).toHaveBeenCalledOnce()
		expect(client.getQueryState(projectKeys.detail(PROJECT))?.status).toBe('error')
	})

	it('refreshes a project and everything showing its tasks when access changed', async () => {
		const reads = [
			open(projectKeys.detail(PROJECT), {id: PROJECT}),
			open(listKey({}, null), page([])),
			open(taskKeys.detail(1), task(1)),
		]
		const unrelated = open(taskKeys.detail(3), task(3, {project_id: OTHER_PROJECT}))
		project('invalidated', PROJECT)
		await settleRefreshes()
		reads.forEach(read => expect(read).toHaveBeenCalledOnce())
		expect(unrelated).not.toHaveBeenCalled()
	})
})
