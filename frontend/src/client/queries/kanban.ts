import {queryOptions, type QueryKey} from '@tanstack/vue-query'
import {bucketsList, projectViewBucketsTasksList, projectViewTasksList, type Bucket} from '@/client/generated'
import {normalizeTask, type TaskFilterParams, type TaskResponse} from './tasks'

export const TASKS_PER_BUCKET = 25
export const BUCKET_TASK_PARAMS = {
	per_page: TASKS_PER_BUCKET,
	expand: ['comment_count', 'is_unread'],
} satisfies TaskFilterParams

export type BucketResponse = Omit<Bucket,
	'id' |
	'title' |
	'count' |
	'limit' |
	'position' |
	'tasks'
> & {
	id: number
	title: string
	count: number
	limit: number
	position: number
	tasks: TaskResponse[]
}

export type BoardData = {buckets: BucketResponse[]}

export function normalizeBucket(bucket: Bucket): BucketResponse {
	if (typeof bucket.id !== 'number') {
		throw new Error('Bucket response is missing an id')
	}

	return {
		...bucket,
		id: bucket.id,
		title: bucket.title ?? '',
		count: bucket.count ?? 0,
		limit: bucket.limit ?? 0,
		position: bucket.position ?? 0,
		tasks: (bucket.tasks ?? []).map(normalizeTask),
	}
}

export function bucketHasMore(bucket: BucketResponse): boolean {
	return bucket.tasks.length < bucket.count
}

// Derived from the loaded tasks: moving tasks out of a bucket shifts the server's page offsets.
export function nextBucketPage(bucket: BucketResponse): number {
	return Math.floor(bucket.tasks.length / TASKS_PER_BUCKET) + 1
}

export const kanbanKeys = {
	all: ['kanban'] as const,
	view: (project: number, view: number) => [...kanbanKeys.all, project, view] as const,
	board: (project: number, view: number, params: TaskFilterParams = {}) =>
		[...kanbanKeys.view(project, view), params] as const,
	projectOf: (key: QueryKey): number | undefined => key[1] as number | undefined,
	viewOf: (key: QueryKey): number | undefined => key[2] as number | undefined,
	paramsOf: (key: QueryKey): TaskFilterParams | undefined => key[3] as TaskFilterParams | undefined,
}

// Own key root: everything under kanbanKeys holds BoardData.
export const bucketKeys = {
	all: ['buckets'] as const,
	list: (project: number, view: number) => [...bucketKeys.all, project, view] as const,
}

export function bucketsQuery(project: number, view: number) {
	return queryOptions({
		queryKey: bucketKeys.list(project, view),
		queryFn: async ({signal}): Promise<Bucket[]> =>
			(await bucketsList({path: {project, view}, signal})).data.items ?? [],
		enabled: project !== 0 && view !== 0,
	})
}

async function fetchBoard(
	project: number,
	view: number,
	params: TaskFilterParams,
	signal: AbortSignal,
): Promise<BoardData> {
	const {data} = await projectViewBucketsTasksList({
		path: {project, view},
		query: {...params, ...BUCKET_TASK_PARAMS},
		signal,
	})
	return {buckets: (data.items ?? []).map(normalizeBucket)}
}

export type BucketPage = {
	project: number
	view: number
	params: TaskFilterParams
	bucket: number
	page: number
}

export async function fetchBucketPage(
	{project, view, params, bucket, page}: BucketPage,
	signal?: AbortSignal,
): Promise<TaskResponse[]> {
	const {data} = await projectViewTasksList({
		path: {project, view},
		query: {
			...params,
			...BUCKET_TASK_PARAMS,
			page,
			sort_by: ['position'],
			order_by: ['asc'],
			filter: `${params.filter ? `(${params.filter}) && ` : ''}bucket_id = ${bucket}`,
		},
		signal,
	})
	return (data.items ?? []).map(normalizeTask)
}

// Pages overlap with loaded tasks after moves.
export function unseenTasks(loaded: readonly TaskResponse[], page: readonly TaskResponse[]): TaskResponse[] {
	return page.filter(task => !loaded.some(old => old.id === task.id))
}

export function kanbanQuery(project: number, view: number, params: TaskFilterParams = {}) {
	return queryOptions({
		queryKey: kanbanKeys.board(project, view, params),
		queryFn: ({signal}): Promise<BoardData> => fetchBoard(project, view, params, signal),
		enabled: project !== 0 && view !== 0,
		meta: {
			liveScopes: {
				project,
				view,
				includeSubprojects: false,
			},
		},
	})
}

// kanbanQuery reads only the first page per bucket, which would collapse scrolled buckets.
export function kanbanQueryAtLoadedDepth(project: number, view: number, params: TaskFilterParams = {}) {
	const query = kanbanQuery(project, view, params)
	return queryOptions({
		...query,
		queryFn: async ({client, signal}): Promise<BoardData> => {
			const board = await fetchBoard(project, view, params, signal)
			// Read again for every page: the user may scroll further meanwhile.
			const loadedCount = (bucket: number) => client.getQueryData<BoardData>(query.queryKey)
				?.buckets.find(item => item.id === bucket)?.tasks.length ?? 0
			return {
				buckets: await Promise.all(board.buckets.map(async bucket => {
					let tasks = bucket.tasks
					for (let page = 2; tasks.length < Math.min(bucket.count, loadedCount(bucket.id)); page++) {
						const next = await fetchBucketPage({
							project,
							view,
							params,
							bucket: bucket.id,
							page,
						}, signal)
						if (next.length === 0) break
						tasks = [...tasks, ...unseenTasks(tasks, next)]
					}
					return {...bucket, tasks}
				})),
			}
		},
	})
}
