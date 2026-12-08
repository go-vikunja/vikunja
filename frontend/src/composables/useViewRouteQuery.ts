import {computed} from 'vue'
import {useRoute, useRouter} from 'vue-router'
import {useRouteQuery} from '@vueuse/router'

// Behind the task modal the current route is the task, so read the view's query from the backdrop route.
// Writes are dropped there: they would land on the task route.
export function useViewRouteQuery<T extends string | string[] = string>(name: string) {
	const route = useRoute()
	const router = useRouter()
	const query = useRouteQuery<T | undefined>(name)

	const backdropQuery = computed(() => {
		const backdropView = route.fullPath ? window.history.state?.backdropView : undefined
		return typeof backdropView === 'string' ? router.resolve(backdropView).query : undefined
	})

	return computed<T | undefined>({
		get: () => backdropQuery.value
			? (backdropQuery.value[name] ?? undefined) as T | undefined
			: query.value,
		set: value => {
			if (!backdropQuery.value) {
				query.value = value
			}
		},
	})
}
