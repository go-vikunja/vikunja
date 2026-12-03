import {computed} from 'vue'
import {useAuthStore} from '@/stores/auth'
import {getCapabilities} from '@/helpers/capabilities'

export function useCapabilities() {
	const authStore = useAuthStore()
	return computed(() => getCapabilities(authStore.info))
}
