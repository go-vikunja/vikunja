import {
	computed,
	ref,
	shallowRef,
	toValue,
	watch,
	type MaybeRefOrGetter,
} from 'vue'

export function useTaskSelection(orderedIds: MaybeRefOrGetter<number[]>) {
	const selection = shallowRef(new Set<number>())
	const anchor = ref<number | null>(null)
	const selectionMode = ref(false)

	const selectedIds = computed(() => toValue(orderedIds).filter(id => selection.value.has(id)))
	const count = computed(() => selectedIds.value.length)
	const hasSelection = computed(() => count.value > 0)

	function isSelected(id: number) {
		return selection.value.has(id)
	}

	function toggle(id: number) {
		const next = new Set(selection.value)
		if (!next.delete(id)) {
			next.add(id)
		}
		selection.value = next
		anchor.value = id
	}

	function selectRange(id: number) {
		const ids = toValue(orderedIds)
		const from = anchor.value === null ? -1 : ids.indexOf(anchor.value)
		const to = ids.indexOf(id)
		if (to === -1) {
			return
		}
		if (from === -1) {
			selection.value = new Set(selection.value).add(id)
			anchor.value = id
			return
		}
		const next = new Set(selection.value)
		for (const rangeId of ids.slice(Math.min(from, to), Math.max(from, to) + 1)) {
			next.add(rangeId)
		}
		selection.value = next
	}

	function selectAll() {
		selection.value = new Set(toValue(orderedIds))
	}

	function clear() {
		selection.value = new Set()
		anchor.value = null
	}

	function handleClick(id: number, event: MouseEvent | KeyboardEvent): boolean {
		if (event.shiftKey) {
			selectRange(id)
			return true
		}
		if (event.ctrlKey || event.metaKey || selectionMode.value) {
			toggle(id)
			return true
		}
		return false
	}

	// Sync so a stale id is never observable between the change and the flush.
	watch(() => toValue(orderedIds), ids => {
		const present = new Set(ids)
		if (anchor.value !== null && !present.has(anchor.value)) {
			anchor.value = null
		}
		if ([...selection.value].some(id => !present.has(id))) {
			selection.value = new Set([...selection.value].filter(id => present.has(id)))
		}
	}, {flush: 'sync'})

	watch(selectionMode, enabled => {
		if (!enabled) {
			clear()
		}
	}, {flush: 'sync'})

	return {
		selectedIds,
		count,
		hasSelection,
		isSelected,
		toggle,
		selectRange,
		selectAll,
		clear,
		selectionMode,
		handleClick,
	}
}

export type TaskSelection = ReturnType<typeof useTaskSelection>
