import {
	onScopeDispose,
	watch,
} from 'vue'
import {useLiveScopes} from './useLiveScopes'
import {useWebSocket} from './useWebSocket'
import {useAuthStore} from '@/stores/auth'
import {
	CACHE_EVENTS,
	parseServerCacheEvent,
	useServerCacheEventMutation,
} from '@/client/queries/serverEvents'
import {useRecordMessages} from '@/client/queries/recordQueue'
import {scheduleRefresh} from '@/client/queries/refreshScheduler'

export function useServerCacheEvents() {
	const socket = useWebSocket()
	const auth = useAuthStore()
	const mutation = useServerCacheEventMutation()
	const {receive} = useRecordMessages()
	const {isCovered} = useLiveScopes((client, queryKey) => scheduleRefresh(client, queryKey, {exact: true}))
	const unsubscribers = CACHE_EVENTS.map(event =>
		socket.subscribe(event, message => {
			const update = parseServerCacheEvent(event, message.data, auth.info?.id)
			if (update) mutation.mutate(update.kind === 'notifications' ? {
				...update,
				isCovered,
			} : update)
		}),
	)
	unsubscribers.push(socket.onRecordMessage(receive))
	let hasAuthenticated = socket.authenticated.value
	watch(socket.authenticated, authenticated => {
		if (!authenticated) return
		if (hasAuthenticated || socket.mayHaveMissedEvents.value) mutation.mutate({kind: 'reconnect'})
		else mutation.mutate({
			kind: 'subscribed',
			since: socket.subscribedAt.value,
		})
		hasAuthenticated = true
	})
	watch(socket.scopesUnsupported, unsupported => {
		if (unsupported) mutation.mutate({kind: 'scopesUnsupported'})
	})
	onScopeDispose(() => unsubscribers.forEach(unsubscribe => unsubscribe()))
}
