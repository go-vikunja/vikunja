import {computed, toValue, type MaybeRefOrGetter} from 'vue'
import {keepPreviousData, useQuery} from '@tanstack/vue-query'
import {keepPreviousDataWithin} from '@/client/queries/pagination'
import {projectUserSearchQuery, userSearchKeys, userSearchQuery} from '@/client/queries/userSearch'

export function useUserSearch(search: MaybeRefOrGetter<string>) {
	const enabled = computed(() => toValue(search) !== '')
	const query = useQuery(computed(() => ({
		...userSearchQuery(toValue(search)),
		enabled: enabled.value,
		placeholderData: keepPreviousData,
	})))
	return {...query, users: computed(() => enabled.value ? query.data.value ?? [] : [])}
}

export function useProjectUserSearch(projectId: MaybeRefOrGetter<number>, search: MaybeRefOrGetter<string>, enabled: MaybeRefOrGetter<boolean>) {
	const isEnabled = computed(() => toValue(enabled) && toValue(projectId) > 0)
	const query = useQuery(computed(() => ({
		...projectUserSearchQuery(toValue(projectId), toValue(search)),
		enabled: isEnabled.value,
		placeholderData: keepPreviousDataWithin(userSearchKeys.project(toValue(projectId))),
	})))
	return {...query, users: computed(() => isEnabled.value ? query.data.value ?? [] : [])}
}
