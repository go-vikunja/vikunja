import {
	computed,
	ref,
	shallowRef,
	watch,
	type Ref,
} from 'vue'

import type {TaskResponse} from '@/client/queries/tasks'
import type {TaskSelectionTarget} from '@/client/queries/taskMutations'

export type {TaskSelectionTarget}

export function useTaskSelection(orderedTasks: Ref<TaskResponse[]>) {
	const selection = shallowRef(new Set<number>())
	const anchor = ref<number | null>(null)
	const rangeEnd = ref<number | null>(null)

	const orderedIds = computed(() => orderedTasks.value.map(({id}) => id))
	const selectedTasks = computed(() => orderedTasks.value.filter(({id}) => selection.value.has(id)))
	const count = computed(() => selectedTasks.value.length)
	const hasSelection = computed(() => count.value > 0)
	const allSelected = computed(() => count.value === orderedIds.value.length)

	const target = computed<TaskSelectionTarget>(() => ({
		kind: 'ids',
		taskIds: selectedTasks.value.map(({id}) => id),
	}))

	function isSelected(id: number) {
		return selection.value.has(id)
	}

	function toggle(id: number) {
		if (!orderedIds.value.includes(id)) {
			return
		}
		const next = new Set(selection.value)
		if (!next.delete(id)) {
			next.add(id)
		}
		selection.value = next
		anchor.value = id
		rangeEnd.value = null
	}

	function selectRange(id: number) {
		const ids = orderedIds.value
		const from = anchor.value === null ? -1 : ids.indexOf(anchor.value)
		const to = ids.indexOf(id)
		if (from === -1) {
			selection.value = new Set(selection.value).add(id)
			anchor.value = id
			rangeEnd.value = null
			return
		}
		const between = (end: number) => ids.slice(Math.min(from, end), Math.max(from, end) + 1)
		const next = new Set(selection.value)
		// Like a file manager: a new shift-click replaces the previous range from the same anchor.
		const previousEnd = rangeEnd.value === null ? -1 : ids.indexOf(rangeEnd.value)
		if (previousEnd !== -1) {
			between(previousEnd).forEach(rangeId => next.delete(rangeId))
		}
		between(to).forEach(rangeId => next.add(rangeId))
		selection.value = next
		rangeEnd.value = id
	}

	function selectAll() {
		selection.value = new Set(orderedIds.value)
	}

	function clear() {
		selection.value = new Set()
		anchor.value = null
		rangeEnd.value = null
	}

	function isSelectableRowEvent(id: number, event: MouseEvent) {
		// A popup that is not teleported sits inside the row but is not part of it.
		return orderedIds.value.includes(id) && (event.target as Element).closest('[popover]') === null
	}

	function rowListeners(id: number) {
		return {
			onMousedownCapture(event: MouseEvent) {
				// Shift would select text, ctrl/cmd selects table cells in Firefox.
				if (isSelectableRowEvent(id, event) && (event.shiftKey || event.ctrlKey || event.metaKey)) {
					event.preventDefault()
					// preventDefault also blocks the focus move to the clicked row.
					const row = event.currentTarget as HTMLElement
					row.focus({focusVisible: false})
				}
			},
			onClickCapture(event: MouseEvent) {
				if (!isSelectableRowEvent(id, event)) {
					return
				}
				if (event.shiftKey) {
					selectRange(id)
				} else if (event.ctrlKey || event.metaKey) {
					toggle(id)
				} else {
					return
				}
				event.preventDefault()
				// Immediate: a click on the row itself would still reach the row's own bubble listener.
				event.stopImmediatePropagation()
			},
		}
	}

	// Sync so a stale id is never observable between the change and the flush.
	watch(orderedIds, ids => {
		const present = new Set(ids)
		if ([...selection.value].some(id => !present.has(id))) {
			selection.value = new Set([...selection.value].filter(id => present.has(id)))
		}
	}, {flush: 'sync'})

	return {
		target,
		selectedTasks,
		hasSelection,
		allSelected,
		isSelected,
		toggle,
		selectAll,
		clear,
		rowListeners,
	}
}

export type TaskSelection = ReturnType<typeof useTaskSelection>
