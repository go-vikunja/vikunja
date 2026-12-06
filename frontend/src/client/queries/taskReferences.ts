import {queryOptions} from '@tanstack/vue-query'
import {taskReferencesList} from '@/client/generated'
import type {TaskReference} from '@/client/generated'
import {fetchAllPages} from './fetchAllPages'

export type TaskReferenceResponse = Omit<TaskReference, 'id' | 'task_id' | 'provider' | 'kind' | 'mime_type'> & {
	id: number,
	task_id: number,
	provider: string,
	kind: string,
	mime_type: string,
}

export const taskReferenceKeys = {
	list: (taskId: number) => ['task-references', taskId] as const,
}

export function normalizeTaskReference(ref: TaskReference): TaskReferenceResponse {
	return {
		...ref,
		id: ref.id ?? 0,
		task_id: ref.task_id ?? 0,
		provider: ref.provider ?? '',
		kind: ref.kind ?? '',
		mime_type: ref.mime_type ?? '',
	}
}

export function taskReferencesQuery(taskId: number) {
	return queryOptions({
		queryKey: taskReferenceKeys.list(taskId),
		enabled: taskId > 0,
		queryFn: async ({signal}) => (await fetchAllPages(async page =>
			(await taskReferencesList({path: {task: taskId}, query: {page}, signal})).data,
		)).map(normalizeTaskReference),
	})
}
