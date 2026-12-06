import {computed, toValue, type MaybeRefOrGetter} from 'vue'
import {useQuery} from '@tanstack/vue-query'

import {taskReferencesQuery} from '@/client/queries/taskReferences'

export function useTaskReferences(taskId: MaybeRefOrGetter<number>) {
	const query = useQuery(computed(() => taskReferencesQuery(Number(toValue(taskId)))))

	return {
		references: computed(() => query.data.value ?? []),
		isPending: query.isPending,
	}
}
