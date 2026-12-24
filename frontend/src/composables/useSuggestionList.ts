import {ref, watch, type Ref} from 'vue'

export function useSuggestionList<T>(
	props: {items: T[], command: (item: T) => void, loading?: boolean},
	list: Readonly<Ref<HTMLElement | null>>,
	acceptKeys = ['Enter'],
) {
	const selectedIndex = ref(0)

	watch(selectedIndex, () => {
		list.value?.querySelector('.is-selected')?.scrollIntoView({block: 'nearest'})
	}, {flush: 'post'})

	function selectItem(index: number) {
		const item = props.items[index]
		if (item) {
			props.command(item)
		}
	}

	function onKeyDown({event}: {event: KeyboardEvent}): boolean {
		const count = props.items.length
		if (count === 0) {
			return false
		}

		if (event.key === 'ArrowUp') {
			selectedIndex.value = (selectedIndex.value + count - 1) % count
			return true
		}

		if (event.key === 'ArrowDown') {
			selectedIndex.value = (selectedIndex.value + 1) % count
			return true
		}

		if (acceptKeys.includes(event.key) && !event.isComposing) {
			// Enter is meant for the text just typed, not for a row of the previous query.
			if (!props.loading) {
				selectItem(selectedIndex.value)
			}
			return true
		}

		return false
	}

	return {selectedIndex, selectItem, onKeyDown}
}
