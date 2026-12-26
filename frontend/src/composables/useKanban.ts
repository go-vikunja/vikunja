import {computed, onScopeDispose, ref, toValue, watch, type MaybeRefOrGetter} from 'vue'
import {useQuery} from '@tanstack/vue-query'
import {klona} from 'klona/lite'
import {kanbanQuery, type BucketResponse} from '@/client/queries/kanban'
import type {TaskFilterParams} from '@/client/queries/tasks'
import {useTaskDragState} from '@/composables/useTaskDragState'

export function useKanban(
	project: MaybeRefOrGetter<number>,
	view: MaybeRefOrGetter<number>,
	params: MaybeRefOrGetter<TaskFilterParams>,
) {
	const query = useQuery(computed(() => kanbanQuery(toValue(project), toValue(view), toValue(params))))
	const dragBuckets = ref<BucketResponse[] | null>(null)
	const buckets = computed(() => dragBuckets.value ?? query.data.value?.buckets ?? [])

	const {setBoardDragging} = useTaskDragState()
	const board = Symbol()
	watch(() => dragBuckets.value !== null, isDragging => setBoardDragging(board, isDragging), {flush: 'sync'})
	onScopeDispose(() => setBoardDragging(board, false))

	function startDrag() {
		// A previous drop may still be saving the order shown on screen.
		dragBuckets.value = klona(buckets.value)
	}

	function endDrag(snapshot: BucketResponse[] | null) {
		if (dragBuckets.value === snapshot) dragBuckets.value = null
	}

	watch([() => toValue(project), () => toValue(view), () => toValue(params)], () => {
		dragBuckets.value = null
	})
	return {...query, buckets, dragBuckets, startDrag, endDrag}
}
