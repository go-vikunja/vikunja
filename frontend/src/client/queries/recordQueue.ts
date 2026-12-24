import {onScopeDispose, watch} from 'vue'
import {useQueryClient} from '@tanstack/vue-query'
import {captureClientRequestContext, isClientRequestContextCurrent} from '@/client/requestContext'
import {useTaskDragState} from '@/composables/useTaskDragState'
import {
	applyRecordsKey,
	mergeRecordMessages,
	parseRecordMessage,
	recordKey,
	useApplyRecordMessagesMutation,
	type RecordMessage,
} from './recordMessages'

export function useRecordMessages() {
	const client = useQueryClient()
	const {isDragging} = useTaskDragState()
	const applyMutation = useApplyRecordMessagesMutation()
	const held = new Map<string, RecordMessage>()
	let request = captureClientRequestContext()

	// Any mutation counts: a late response or a rollback of whole query snapshots would overwrite newer state.
	const hasPendingWrites = () => client.isMutating({
		// useMutation clones the key.
		predicate: ({options}) => options.mutationKey?.[0] !== applyRecordsKey[0],
	}) > 0
	const isApplying = () => client.isMutating({mutationKey: applyRecordsKey}) > 0

	function dropForeignMessages() {
		if (isClientRequestContextCurrent(request)) return
		held.clear()
		request = captureClientRequestContext()
	}

	function take(): RecordMessage[] {
		dropForeignMessages()
		if (isDragging.value || hasPendingWrites()) return []
		const messages = [...held.values()]
		held.clear()
		return messages
	}

	function flush() {
		if (held.size === 0 || isDragging.value || isApplying() || hasPendingWrites()) return
		applyMutation.mutate(take)
	}

	function receive(event: string, data: unknown) {
		const message = parseRecordMessage(event, data)
		if (!message) return
		dropForeignMessages()
		const key = recordKey(message)
		const previous = held.get(key)
		// Deleting first moves the record to the end, so messages apply in the order they arrived.
		held.delete(key)
		held.set(key, previous ? mergeRecordMessages(previous, message) : message)
		flush()
	}

	const unsubscribe = client.getMutationCache().subscribe(event => {
		if (event.type === 'updated' && ['success', 'error'].includes(event.action.type)) flush()
	})
	watch(isDragging, flush)
	onScopeDispose(() => {
		unsubscribe()
		held.clear()
	})

	return {receive}
}
