import {computed, toValue, type MaybeRefOrGetter} from 'vue'
import {useQuery} from '@tanstack/vue-query'
import {tasksQuery, type TaskScope} from '@/client/queries/tasks'
import type {BulkTaskSelector} from '@/client/generated'
import type {MatchingTasks} from '@/composables/useTaskSelection'

export type UseTasksOptions = {
	enabled?: MaybeRefOrGetter<boolean>
	page?: MaybeRefOrGetter<number>
}

export function useTasks(
	scope: MaybeRefOrGetter<TaskScope>,
	{enabled = true, page = 1}: UseTasksOptions = {},
) {
	const query = useQuery(computed(() => ({
		...tasksQuery(toValue(scope), toValue(page)),
		enabled: toValue(enabled),
	})))
	const tasks = computed(() => query.data.value?.items ?? [])
	const total = computed(() => query.data.value?.total ?? 0)
	const totalPages = computed(() => query.data.value?.total_pages ?? 0)
	return {...query, tasks, total, totalPages}
}

// Not the list total: that counts top-level tasks of one page.
export function useMatchingTasks(
	selector: MaybeRefOrGetter<BulkTaskSelector>,
	enabled: MaybeRefOrGetter<boolean>,
) {
	const query = useTasks(() => {
		const {project_id, project_view_id, s, ...params} = toValue(selector)
		return {
			project: project_id,
			view: project_view_id,
			params: {...params, q: s, per_page: 1},
		}
	}, {enabled})
	return computed<MatchingTasks>(() => ({
		selector: toValue(selector),
		total: query.isSuccess.value ? query.total.value : undefined,
	}))
}
