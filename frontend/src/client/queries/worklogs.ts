import {queryOptions, useMutation, useQuery} from '@tanstack/vue-query'
import {toValue, type MaybeRefOrGetter} from 'vue'

import {
	projectsReadWorklogBudget,
	projectsUpdateWorklogBudget,
	worklogsCreate,
	worklogsDelete,
	worklogsExport,
	worklogsExportXlsx,
	worklogsExportWeekly,
	worklogsExportSummary,
	worklogsHistory,
	worklogsList,
	worklogsPeople,
	worklogsSummary,
	worklogsUpdate,
	type Worklog as WorklogBody,
	type WorklogWritable,
	type WorklogsSummaryData,
} from '@/client/generated'
import {contextMutationOptions} from './contextMutation'
import {expectBlob} from './blobResponse'
import {toPaginated} from './pagination'

export type Worklog = ReturnType<typeof normalizeWorklog>
export type WorklogWrite = Required<WorklogWritable>
export type WorklogFilter = WorklogsSummaryData['query']

function normalizeWorklog(entry: WorklogBody) {
	return {
		...entry,
		id: entry.id ?? 0,
		user_id: entry.user_id ?? 0,
		project_id: entry.project_id ?? 0,
		project_title: entry.project_title ?? '',
		task_id: entry.task_id ?? 0,
		work_date: entry.work_date ?? '',
		minutes: entry.minutes ?? 0,
		comment: entry.comment ?? '',
	}
}

const keys = {
	all: ['daily-worklogs'] as const,
	list: (filter: WorklogFilter, page: number) => ['daily-worklogs', 'list', filter, page] as const,
	summary: (filter: WorklogFilter) => ['daily-worklogs', 'summary', filter] as const,
	people: (filter: WorklogFilter) => ['daily-worklogs', 'people', filter] as const,
	history: (id: number, page: number) => ['daily-worklogs', 'history', id, page] as const,
	projectBudget: (id: number) => ['daily-worklogs', 'project-budget', id] as const,
}

export function worklogListQuery(filter: WorklogFilter, page: number) {
	return queryOptions({
		queryKey: keys.list(filter, page),
		enabled: filter.project_id >= 0,
		queryFn: async ({signal}) => {
			const {data} = await worklogsList({query: {...filter, page}, signal})
			return toPaginated({...data, items: data.items?.map(normalizeWorklog)}, page)
		},
	})
}

export function worklogSummaryQuery(filter: WorklogFilter) {
	return queryOptions({
		queryKey: keys.summary(filter),
		enabled: filter.project_id >= 0,
		queryFn: async ({signal}) => {
			const {data} = await worklogsSummary({query: filter, signal})
			return {
				...data,
				days: (data.days ?? []).map(day => ({
					...day,
					work_date: day.work_date ?? '',
					minutes: day.minutes ?? 0,
					project_id: day.project_id ?? 0,
					project_title: day.project_title ?? '',
					user_id: day.user_id ?? 0,
				})),
			}
		},
	})
}

export function useWorklogs(filter: MaybeRefOrGetter<WorklogFilter>, page: MaybeRefOrGetter<number>) {
	return useQuery(() => worklogListQuery(toValue(filter), toValue(page)))
}

export function useWorklogSummary(filter: MaybeRefOrGetter<WorklogFilter>) {
	return useQuery(() => worklogSummaryQuery(toValue(filter)))
}

export function useWorklogPeople(filter: MaybeRefOrGetter<WorklogFilter>) {
	return useQuery(() => {
		const query = toValue(filter)
		return queryOptions({
			queryKey: keys.people(query),
			enabled: query.project_id >= 0,
			queryFn: async ({signal}) => {
				const {data} = await worklogsPeople({query, signal})
				return (data.items ?? []).flatMap(({user_id, name, username}) => user_id
					? [{userId: user_id, name, username}]
					: [],
				)
			},
		})
	})
}

export function useProjectWorklogBudget(projectId: MaybeRefOrGetter<number>) {
	return useQuery(() => {
		const id = toValue(projectId)
		return queryOptions({
			queryKey: keys.projectBudget(id),
			enabled: id > 0,
			queryFn: async ({signal}) => {
				const {data} = await projectsReadWorklogBudget({path: {id}, signal})
				return {budgetMinutes: data.budget_minutes ?? 0, loggedMinutes: data.logged_minutes ?? 0}
			},
		})
	})
}

export function useUpdateProjectWorklogBudget() {
	return useMutation(contextMutationOptions({
		mutationFn: async ({id, minutes}: {id: number, minutes: number}) => {
			await projectsUpdateWorklogBudget({path: {id}, body: {budget_minutes: minutes}})
		},
		onSettled: ({id}, queryClient) => queryClient.invalidateQueries({queryKey: keys.projectBudget(id)}),
	}))
}

export function useWorklogHistory(id: MaybeRefOrGetter<number>, page: MaybeRefOrGetter<number>) {
	return useQuery(() => {
		const entryId = toValue(id)
		const currentPage = toValue(page)
		return queryOptions({
			queryKey: keys.history(entryId, currentPage),
			enabled: entryId > 0,
			queryFn: async ({signal}) => {
				const {data} = await worklogsHistory({path: {id: entryId}, query: {page: currentPage}, signal})
				return toPaginated(data, currentPage)
			},
		})
	})
}

export function useCreateWorklog() {
	return useMutation(contextMutationOptions({
		mutationFn: async (body: WorklogWrite) => (await worklogsCreate({body})).data,
		onSettled: (_input, queryClient) => queryClient.invalidateQueries({queryKey: keys.all}),
	}))
}

export function useUpdateWorklog() {
	return useMutation(contextMutationOptions({
		mutationFn: async ({id, ...body}: WorklogWrite & {id: number}) =>
			(await worklogsUpdate({path: {id}, body})).data,
		onSettled: (_input, queryClient) => queryClient.invalidateQueries({queryKey: keys.all}),
	}))
}

export function useDeleteWorklog() {
	return useMutation(contextMutationOptions({
		mutationFn: async (id: number) => {
			await worklogsDelete({path: {id}})
		},
		onSettled: (_input, queryClient) => queryClient.invalidateQueries({queryKey: keys.all}),
	}))
}

export async function downloadWorklogWorkbook(filter: WorklogFilter): Promise<Blob> {
	const {data} = await worklogsExportXlsx({query: filter, parseAs: 'blob'})
	return expectBlob(data, 'worklog Excel workbook')
}

export async function downloadWeeklyWorklogReport(filter: WorklogFilter): Promise<Blob> {
	const {data} = await worklogsExportWeekly({query: filter, parseAs: 'blob'})
	return expectBlob(data, 'weekly work report')
}

export async function downloadWorklogs(filter: WorklogFilter): Promise<Blob> {
	const {data} = await worklogsExport({query: filter, parseAs: 'blob'})
	return expectBlob(data, 'daily worklogs CSV')
}

export async function downloadWorklogSummary(filter: WorklogFilter): Promise<Blob> {
	const {data} = await worklogsExportSummary({query: filter, parseAs: 'blob'})
	return expectBlob(data, 'daily worklogs summary CSV')
}
