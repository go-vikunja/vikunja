import {
	computed,
	ref,
	shallowRef,
	watch,
	type Ref,
} from 'vue'

export function isInteractiveTarget(event: Event) {
	return event.target instanceof Element
		&& event.target.closest('a, button, label, input, select, textarea, .favorite, [role="button"]') !== null
}

export function useTaskSelection(orderedIds: Ref<number[]>) {
	const selection = shallowRef(new Set<number>())
	const anchor = ref<number | null>(null)
	const selectionMode = ref(false)

	const selectedIds = computed(() => [...selection.value])
	const count = computed(() => selectedIds.value.length)
	const hasSelection = computed(() => count.value > 0)
	const allSelected = computed(() => count.value === orderedIds.value.length)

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
		const ids = orderedIds.value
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
		selection.value = new Set(orderedIds.value)
	}

	function clear() {
		selection.value = new Set()
		anchor.value = null
	}

	function toggleSelectionMode() {
		selectionMode.value = !selectionMode.value
	}

	function preventShiftTextSelection(event: MouseEvent) {
		if (orderedIds.value.length > 0 && event.shiftKey && !isInteractiveTarget(event)) {
			event.preventDefault()
		}
	}

	function handleClick(id: number, event: MouseEvent | KeyboardEvent): boolean {
		if (!orderedIds.value.includes(id) || isInteractiveTarget(event)) {
			return false
		}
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
	watch(orderedIds, ids => {
		const present = new Set(ids)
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
		allSelected,
		isSelected,
		toggle,
		selectRange,
		selectAll,
		clear,
		selectionMode,
		toggleSelectionMode,
		preventShiftTextSelection,
		handleClick,
	}
}

export type TaskSelection = ReturnType<typeof useTaskSelection>
