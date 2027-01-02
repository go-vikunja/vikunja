import {
	computed,
	ref,
	shallowRef,
	watch,
	type Ref,
} from 'vue'

import type {BulkTaskSelector} from '@/client/generated'
import type {TaskResponse} from '@/client/queries/tasks'
import type {TaskSelectionTarget} from '@/client/queries/taskMutations'

export type {TaskSelectionTarget}

// The server rejects a larger selector with 4043.
const MAX_SELECTOR_TASKS = 1000

export type MatchingTasks = {
	selector: BulkTaskSelector
	total: number | undefined
}

export function useTaskSelection(
	orderedTasks: Ref<TaskResponse[]>,
	matching?: Ref<MatchingTasks>,
	{limit = Infinity}: {limit?: number} = {},
) {
	const selection = shallowRef(new Set<number>())
	const query = shallowRef<{selector: BulkTaskSelector, total: number} | null>(null)
	const anchor = ref<number | null>(null)
	const rangeEnd = ref<number | null>(null)

	const orderedIds = computed(() => orderedTasks.value.map(({id}) => id))
	const selectedTasks = computed(() => query.value
		? orderedTasks.value
		: orderedTasks.value.filter(({id}) => selection.value.has(id)))
	const total = computed(() => query.value ? matching?.value.total ?? query.value.total : undefined)
	const count = computed(() => total.value ?? selectedTasks.value.length)
	const hasSelection = computed(() => count.value > 0)
	const allSelected = computed(() => selectedTasks.value.length === orderedIds.value.length)
	const limitReached = computed(() => selectedTasks.value.length >= limit)

	const matchingTotal = computed(() => {
		const known = matching?.value.total
		if (query.value || !hasSelection.value || !allSelected.value || known === undefined) {
			return undefined
		}
		return known > orderedIds.value.length && known <= MAX_SELECTOR_TASKS ? known : undefined
	})

	const target = computed<TaskSelectionTarget>(() => query.value
		? {kind: 'query', selector: query.value.selector, total: total.value ?? query.value.total}
		: {kind: 'ids', taskIds: selectedTasks.value.map(({id}) => id)})

	function isSelected(id: number) {
		return query.value ? orderedIds.value.includes(id) : selection.value.has(id)
	}

	function selectAllMatching() {
		if (matching?.value.total === undefined || matchingTotal.value === undefined) {
			return
		}
		query.value = {selector: matching.value.selector, total: matching.value.total}
	}

	function leaveQuery() {
		if (query.value) {
			selection.value = new Set(orderedIds.value)
			query.value = null
		}
	}

	function addUpToLimit(selected: Set<number>, ids: number[]) {
		for (const id of ids) {
			if (selected.size >= limit) {
				break
			}
			selected.add(id)
		}
		return selected
	}

	function toggle(id: number) {
		if (!orderedIds.value.includes(id)) {
			return
		}
		leaveQuery()
		const next = new Set(selection.value)
		if (!next.delete(id)) {
			if (limitReached.value) {
				return
			}
			next.add(id)
		}
		selection.value = next
		anchor.value = id
		rangeEnd.value = null
	}

	function selectRange(id: number) {
		leaveQuery()
		const ids = orderedIds.value
		const from = anchor.value === null ? -1 : ids.indexOf(anchor.value)
		const to = ids.indexOf(id)
		if (from === -1) {
			selection.value = addUpToLimit(new Set(selection.value), [id])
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
		const range = between(to)
		// From the anchor outwards, so the limit cuts off the far end.
		selection.value = addUpToLimit(next, to < from ? range.reverse() : range)
		rangeEnd.value = id
	}

	function selectAll() {
		selection.value = addUpToLimit(new Set(selection.value), orderedIds.value)
	}

	function clear() {
		query.value = null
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

	// Sync so a stale selector is never observable between the change and the flush.
	watch(() => JSON.stringify(matching?.value.selector), key => {
		if (query.value && key !== JSON.stringify(query.value.selector)) {
			clear()
		}
	}, {flush: 'sync'})

	return {
		target,
		selectedTasks,
		count,
		hasSelection,
		allSelected,
		limitReached,
		matchingTotal,
		selectAllMatching,
		isSelected,
		toggle,
		selectAll,
		clear,
		rowListeners,
	}
}

export type TaskSelection = ReturnType<typeof useTaskSelection>
