<template>
	<div
		ref="multiselectRoot"
		class="multiselect"
		:class="{'has-search-results': searchResultsVisible, 'is-disabled': disabled, 'opens-upwards': resultsAbove}"
		tabindex="-1"
		:aria-disabled="disabled"
		@focus="focus"
		@focusout="handleFocusOut"
	>
		<div
			class="control"
			:class="{'is-loading': showLoading || localLoading}"
		>
			<div
				ref="inputWrapper"
				class="input-wrapper input"
				:class="{'has-multiple': hasMultiple, 'has-removal-button': removalAvailable && !disabled}"
			>
				<slot
					v-if="multiple"
					name="items"
					:items="selectedItems"
					:remove="remove"
				>
					<template v-for="(item, key) in selectedItems">
						<slot
							name="tag"
							:item="item"
						>
							<span
								:key="`item${key}`"
								class="tag mis-2 mbs-2"
							>
								{{ label !== '' ? item[label] : item }}
								<BaseButton
									v-if="!disabled"
									class="delete is-small"
									:aria-label="$t('input.multiselect.removeItem')"
									@click="() => remove(item)"
								/>
							</span>
						</slot>
					</template>
				</slot>
				
				<input
					v-if="!disabled"
					:id="id"
					ref="searchInput"
					v-model="query"
					type="text"
					class="input"
					role="combobox"
					:name="name"
					:placeholder="placeholder"
					:aria-label="accessibleName"
					:aria-expanded="searchResultsVisible"
					:aria-controls="searchResultsVisible ? listboxId : undefined"
					aria-autocomplete="list"
					aria-haspopup="listbox"
					:autocomplete="autocompleteEnabled ? undefined : 'off'"
					:spellcheck="autocompleteEnabled ? undefined : 'false'"
					@keyup="search"
					@keyup.enter.exact.prevent="() => createOrSelectOnEnter()"
					@keydown="clearKeyupGuard"
					@keydown.enter.exact="preventFormSubmitWhileOpen"
					@keydown.down.exact.prevent="() => preSelect(0)"
					@keydown.up.exact="preSelectPinnedCreate"
					@keydown.esc="handleEscape"
					@focus="handleFocus"
				>
				<BaseButton 
					v-if="removalAvailable && !disabled"
					class="removal-button"
					:aria-label="$t('input.multiselect.clear')"
					@click="resetSelectedValue"
				>
					<Icon icon="times" />
				</BaseButton>
			</div>
		</div>

		<CustomTransition name="fade">
			<div
				v-if="searchResultsVisible"
				:id="listboxId"
				ref="resultsEl"
				class="search-results"
				:class="{'search-results-inline': inline, 'has-pinned-create': createPinned && creatableAvailable}"
				:style="inline ? undefined : resultsStyle"
				role="listbox"
				:aria-label="accessibleName"
				tabindex="-1"
			>
				<BaseButton
					v-for="(data, index) in filteredSearchResults"
					:key="index"
					:ref="(el) => setResult(el, index)"
					class="search-result-button is-fullwidth"
					role="option"
					tabindex="-1"
					@keydown.up.prevent="() => preSelect(index - 1)"
					@keydown.down.prevent="() => preSelect(index + 1)"
					@keydown.esc="closeAndRefocus"
					@click.prevent.stop="() => select(data)"
				>
					<span>
						<slot
							name="searchResult"
							:option="data"
						>
							<span class="search-result">{{ label !== '' ? data[label] : data }}</span>
						</slot>
					</span>
					<span
						v-if="selectPlaceholder.trim()"
						class="hint-text"
					>
						{{ selectPlaceholder }}
					</span>
				</BaseButton>

				<BaseButton
					v-if="creatableAvailable"
					:ref="(el) => setResult(el, filteredSearchResults.length)"
					class="search-result-button is-fullwidth is-create-option"
					:class="{'is-pinned': createPinned}"
					role="option"
					tabindex="-1"
					@keydown.up.prevent="() => preSelect(filteredSearchResults.length - 1)"
					@keydown.down.prevent="() => preSelect(filteredSearchResults.length + 1)"
					@keydown.esc="closeAndRefocus"
					@keyup.enter.prevent="create"
					@click.prevent.stop="create"
				>
					<span>
						<Icon
							icon="plus"
							class="create-icon"
						/>
						<slot
							name="createOption"
							:query="query"
						>
							<span class="search-result">
								{{ query }}
							</span>
						</slot>
					</span>
					<span class="hint-text is-always-visible">
						{{ createPlaceholder }}
					</span>
				</BaseButton>

				<div
					v-if="moreResultsHintVisible"
					class="search-result-hint"
					role="option"
					aria-disabled="true"
				>
					{{ $t('input.multiselect.moreResultsHint', {shown: searchResults.length, total: totalResults}) }}
				</div>

				<div
					v-if="creationHintVisible"
					class="search-result-hint"
					role="option"
					aria-disabled="true"
				>
					{{ creationDisabledMessage }}
				</div>
			</div>
		</CustomTransition>
	</div>
</template>

<script setup lang="ts" generic="T extends Record<string, unknown>">
import {
	computed,
	nextTick,
	onBeforeUnmount,
	onMounted,
	ref,
	toRefs,
	useId,
	watch,
	type ComponentPublicInstance,
	type Ref,
} from 'vue'
import {autoUpdate, computePosition, flip, size} from '@floating-ui/dom'
import {useI18n} from 'vue-i18n'

import {closeWhenClickedOutside} from '@/helpers/closeWhenClickedOutside'
import {useDelayedLoading} from '@/composables/useDelayedLoading'

import BaseButton from '@/components/base/BaseButton.vue'
import CustomTransition from '@/components/misc/CustomTransition.vue'
import Icon from '@/components/misc/Icon'

const props = withDefaults(defineProps<{
	/** The object with the value, updated every time an entry is selected */
	modelValue: T | T[] | null,
	/** When true, shows a loading spinner */
	loading?: boolean
	/** The placeholder of the search input */
	placeholder?: string
	/** The search results where the @search listener needs to put the results into */
	searchResults?: T[]
	/** The name of the property of the searched object to show the user. If empty the component will show all raw data of an entry */
	label?: string
	/** The id attribute of the input element */
	id?: string
	/** The name attribute of the input element */
	name?: string
	/** If true, will provide an 'add this as a new value' entry which  fires an @create event when clicking on it. */
	creatable?: boolean
	/** If true (and `creatable` is true), the create option stays visible at the bottom of the list, is reachable with ArrowUp from the input and is offered even if a result matches the query exactly. Useful where duplicate names are legitimate (e.g. tasks). */
	createPinned?: boolean
	/**
	 * Enter selects a matching result or focuses the create option for confirmation.
	 * Requires a synchronous search listener, such as local label filtering.
	 */
	confirmCreateOnEnter?: boolean
	/** When set and `creatable` is false, shows a non-interactive hint row explaining why a non-matching query can't be added. */
	creationDisabledMessage?: string
	/** The text shown next to the new value option. */
	createPlaceholder?: string
	/** The text shown next to an option. */
	selectPlaceholder?: string
	/** If true, allows for selecting multiple items. v-model will be an array with all selected values in that case. */
	multiple?: boolean
	/** If true, displays the search results inline instead of using a dropdown. */
	inline?: boolean
	/** The side of the input the results dropdown opens on. Flips when there is no room. */
	resultsPlacement?: 'bottom' | 'top'
	/** If true, shows search results when no query is specified. */
	showEmpty?: boolean
	/** The delay in ms after which the search event will be fired. Used to avoid hitting the network on every keystroke. */
	searchDelay?: number
	/** If true, closes the dropdown after an entry is selected */
	closeAfterSelect?: boolean
	/** If false, the search input will get the autocomplete="off" attributes attached to it. */
	autocompleteEnabled?: boolean
	/** If true, disables the multiselect input */
	disabled?: boolean
	/** Accessible name for the search input and result list. Falls back to the placeholder. */
	ariaLabel?: string
	/** Total number of matches when `searchResults` holds only the first of them; shows a hint to refine the search. */
	totalResults?: number
}>(), {
	loading: false,
	placeholder: '',
	searchResults: () => [] as T[],
	label: '',
	creatable: false,
	createPinned: false,
	confirmCreateOnEnter: false,
	creationDisabledMessage: '',
	createPlaceholder: () => useI18n().t('input.multiselect.createPlaceholder'),
	selectPlaceholder: () => useI18n().t('input.multiselect.selectPlaceholder'),
	multiple: false,
	inline: false,
	resultsPlacement: 'bottom',
	showEmpty: false,
	searchDelay: 200,
	closeAfterSelect: true,
	autocompleteEnabled: true,
	disabled: false,
	id: undefined,
	name: undefined,
	ariaLabel: undefined,
	totalResults: undefined,
})

const emit = defineEmits<{
	'update:modelValue': [value: T | T[] | null],
	/**
	 * Triggered every time the search query input changes
	 */
	'search': [query: string],
	/**
	 * Triggered every time an option from the search results is selected. Also triggers a change in v-model.
	 */
	'select': [value: T],
	/**
	 * If nothing or no exact match was found (or `createPinned` is set) and `creatable` is true, this event is triggered with the current value of the search query.
	 */
	'create': [query: string],
	/**
	 * If `multiple` is enabled, this will be fired every time an item is removed from the array of selected items.
	 */
	'remove': [value: T],
}>()

defineSlots<{
	items?(props: {items: T[], remove: (item: T) => void}): unknown
	tag?(props: {item: T}): unknown
	searchResult?(props: {option: T}): unknown
	createOption?(props: {query: string}): unknown
}>()

const listboxId = useId()

const accessibleName = computed(() => props.ariaLabel || props.placeholder || undefined)

function elementInResults(elem: string | T, label: string, query: string): boolean {
	// Don't make create available if we have an exact match in our search results.
	if (label !== '') {
		return (elem as Record<string, unknown>)[label] === query
	}

	return elem === query
}

const query = ref('')
const searchTimeout = ref<ReturnType<typeof setTimeout> | null>(null)
const localLoading = ref(false)
const showLoading = useDelayedLoading(() => props.loading)
const showSearchResults = ref(false)

// Split by `multiple` so the multiple value can never hold a single item or the query text.
const selectedItems = ref([]) as Ref<T[]>
const selectedItem = ref(null) as Ref<T | null>

onMounted(() => document.addEventListener('click', hideSearchResultsHandler))
onBeforeUnmount(() => document.removeEventListener('click', hideSearchResultsHandler))

const {modelValue, searchResults} = toRefs(props)

watch(
	modelValue,
	(value) => {
		if (props.multiple) {
			selectedItems.value = Array.isArray(value) ? value : []
			query.value = ''
			return
		}
		setSelectedObject(Array.isArray(value) ? null : value)
	},
	{
		immediate: true,
		deep: true,
	},
)

const searchResultsVisible = computed(() => {
	if (query.value === '' && !props.showEmpty) {
		return false
	}

	return showSearchResults.value && (
		(filteredSearchResults.value.length > 0) ||
		(props.creatable && query.value !== '') ||
		creationHintVisible.value
	)
})

const inputWrapper = ref<HTMLElement | null>(null)
const resultsEl = ref<HTMLElement | null>(null)
const resultsStyle = ref<Record<string, string>>({})
const resultsAbove = ref(false)
// 4rem app header ($navbar-height) plus a small margin, same as Popup.
const VIEWPORT_PADDING = {top: 72, right: 8, bottom: 8, left: 8}

async function updateResultsPosition() {
	if (!inputWrapper.value || !resultsEl.value) {
		return
	}
	let maxBlockSize = 0
	let inlineSize = 0
	const {x, y, placement} = await computePosition(inputWrapper.value, resultsEl.value, {
		placement: `${props.resultsPlacement}-start`,
		strategy: 'fixed',
		middleware: [
			flip({padding: VIEWPORT_PADDING, fallbackStrategy: 'initialPlacement'}),
			size({
				padding: VIEWPORT_PADDING,
				apply: ({availableHeight, rects}) => {
					maxBlockSize = availableHeight
					inlineSize = rects.reference.width
				},
			}),
		],
	})
	resultsAbove.value = placement.startsWith('top')
	resultsStyle.value = {
		left: `${x}px`,
		top: `${y}px`,
		inlineSize: `${inlineSize}px`,
		maxBlockSize: `min(50vh, ${Math.max(maxBlockSize, 0)}px)`,
	}
}

let stopAutoUpdate: (() => void) | null = null
watch([searchResultsVisible, resultsEl], ([visible, el]) => {
	stopAutoUpdate?.()
	stopAutoUpdate = null
	if (!visible || !el || !inputWrapper.value || props.inline) {
		resultsAbove.value = false
		return
	}
	stopAutoUpdate = autoUpdate(inputWrapper.value, el, updateResultsPosition)
}, {flush: 'post'})
onBeforeUnmount(() => stopAutoUpdate?.())

const queryHasExactMatch = computed(() => {
	const hasResult = filteredSearchResults.value.some((elem: T) => elementInResults(elem, props.label, query.value))
	const hasQueryAlreadyAdded = props.multiple && selectedItems.value.some((elem: T) => elementInResults(elem, props.label, query.value))

	return hasResult || hasQueryAlreadyAdded
})

const creatableAvailable = computed(() => props.creatable && query.value !== '' && (props.createPinned || !queryHasExactMatch.value))

// Shown in place of the create option when creation is disabled and the query matches nothing, so the field doesn't look dead.
const creationHintVisible = computed(() => props.creationDisabledMessage !== '' && !props.creatable && query.value !== '' && !queryHasExactMatch.value)

const moreResultsHintVisible = computed(() => searchResults.value.length > 0
	&& props.totalResults !== undefined
	&& props.totalResults > searchResults.value.length)

const filteredSearchResults = computed<T[]>(() => {
	if (props.multiple) {
		return searchResults.value.filter((item: T) => !selectedItems.value.some((e: T) => e === item))
	}

	return searchResults.value
})

const hasMultiple = computed(() => {
	return props.multiple && selectedItems.value.length > 0
})

const removalAvailable = computed(() => !props.multiple && selectedItem.value !== null && query.value !== '' && !(props.loading || localLoading.value))
function resetSelectedValue() {
	select(null)
}

const searchInput = ref<HTMLInputElement | null>(null)

// Searching will be triggered with a 200ms delay to avoid searching on every keyup event.
function search(e?: KeyboardEvent) {
	// The keyup of the Escape that just closed the results must not reopen them.
	if (e?.key === 'Escape') {
		return
	}

	if (ignoreNextKeyup) {
		return
	}

	// Updating the query with a binding does not work on mobile for some reason,
	// getting the value manual does.
	query.value = searchInput.value?.value || ''

	if (searchTimeout.value !== null) {
		clearTimeout(searchTimeout.value)
		searchTimeout.value = null
	}

	localLoading.value = true

	searchTimeout.value = setTimeout(() => {
		emit('search', query.value)
		setTimeout(() => {
			localLoading.value = false
		}, 100) // The duration of the loading timeout of the services
		showSearchResults.value = true
	}, props.searchDelay)
}

const multiselectRoot = ref<HTMLElement | null>(null)

function hideSearchResultsHandler(e: MouseEvent) {
	if (multiselectRoot.value) {
		closeWhenClickedOutside(e, multiselectRoot.value, closeSearchResults)
	}
}

function closeSearchResults() {
	showSearchResults.value = false
}

// A null relatedTarget is ignored: iOS Safari doesn't focus a tapped option, so closing here would drop the click.
function handleFocusOut(e: FocusEvent) {
	if (e.relatedTarget instanceof Node && !multiselectRoot.value?.contains(e.relatedTarget)) {
		closeSearchResults()
	}
}

// Enter picks a result on keyup; its keydown must not submit a surrounding form first.
function preventFormSubmitWhileOpen(e: KeyboardEvent) {
	if (searchResultsVisible.value) {
		e.preventDefault()
	}
}

function handleEscape(e: KeyboardEvent) {
	if (!searchResultsVisible.value) {
		return
	}
	// preventDefault cancels a wrapping native <dialog>'s Escape close request.
	e.preventDefault()
	e.stopPropagation()
	closeSearchResults()
}

// Set while refocusing the input so the resulting focus event doesn't reopen the just-closed list.
let suppressFocusOpen = false

// Enter activates a result option on keydown, so its keyup lands on the input we refocused and
// would select or search a second time.
let ignoreNextKeyup = false

function clearKeyupGuard() {
	ignoreNextKeyup = false
}

// Options unmount once the query resets, dropping focus to the body where keystrokes become global shortcuts.
function refocusInput() {
	ignoreNextKeyup = true
	suppressFocusOpen = true
	searchInput.value?.focus()
	suppressFocusOpen = false
}

function closeAndRefocus(e: KeyboardEvent) {
	e.preventDefault()
	e.stopPropagation()
	closeSearchResults()
	refocusInput()
}

function handleFocus() {
	if (suppressFocusOpen) {
		return
	}
	// We need the timeout to avoid the hideSearchResultsHandler hiding the search results right after the input
	// is focused. That would lead to flickering pre-loaded search results and hiding them right after showing.
	setTimeout(() => {
		showSearchResults.value = true
	}, 10)
}

function select(object: T | null) {
	if (object === null) {
		// Handle clearing the value
		if (!props.multiple) {
			selectedItem.value = null
			query.value = ''
			emit('update:modelValue', null)
			closeSearchResults()
			refocusInput()
		}
		return
	}

	if (props.multiple) {
		selectedItems.value.push(object)
		emit('update:modelValue', selectedItems.value)
		query.value = ''
	} else {
		emit('update:modelValue', object)
		setSelectedObject(object)
	}

	emit('select', object)
	if (props.closeAfterSelect && filteredSearchResults.value.length > 0 && (!creatableAvailable.value || props.createPinned)) {
		closeSearchResults()
	}
	refocusInput()
}

function setSelectedObject(object: T | null | undefined) {
	selectedItem.value = object ?? null

	if (object === null || typeof object === 'undefined') {
		query.value = ''
		return
	}

	query.value = props.label !== '' ? object[props.label] as string : String(object)
}

const results = ref<(Element | ComponentPublicInstance)[]>([])

function setResult(el: Element | ComponentPublicInstance | null, index: number) {
	if (el === null) {
		delete results.value[index]
	} else {
		results.value[index] = el
	}
}

function preSelect(index: number) {
	if (index < 0) {
		searchInput.value?.focus()
		return
	}

	const elems = results.value[index]
	if (typeof elems === 'undefined') {
		return
	}

	if (Array.isArray(elems)) {
		if (elems.length > 0 && 'focus' in elems[0]) {
			(elems[0] as HTMLElement).focus()
		}
		return
	}

	if ('focus' in elems) {
		(elems as HTMLElement).focus()
	}
}

function preSelectPinnedCreate(e: KeyboardEvent) {
	if (!props.createPinned || !creatableAvailable.value || !searchResultsVisible.value) {
		return
	}

	e.preventDefault()
	preSelect(filteredSearchResults.value.length)
}

function create() {
	if (query.value === '') {
		return
	}

	emit('create', query.value)
	if (props.multiple) {
		query.value = ''
	}
	closeSearchResults()
	refocusInput()
}

async function createOrSelectOnEnter() {
	if (ignoreNextKeyup) {
		return
	}

	if (props.confirmCreateOnEnter) {
		if (searchTimeout.value !== null) {
			clearTimeout(searchTimeout.value)
			searchTimeout.value = null
		}

		// Flush the debounced search; synchronous listeners update the result prop on the next render.
		emit('search', query.value)
		localLoading.value = false
		showSearchResults.value = true
		await nextTick()
	}

	if (!creatableAvailable.value && searchResults.value.length === 1) {
		select(searchResults.value[0])
		return
	}

	if (!creatableAvailable.value) {
		// Check if there's an exact match for our search term
		const exactMatch = filteredSearchResults.value.find((elem: T) => elementInResults(elem, props.label, query.value))
		if (exactMatch) {
			select(exactMatch)
		}

		return
	}

	if (props.confirmCreateOnEnter) {
		if (filteredSearchResults.value.length > 0) {
			select(filteredSearchResults.value[0])
		} else {
			preSelect(0)
		}
		return
	}

	create()
}

function remove(item: T) {
	const index = selectedItems.value.findIndex((e: T) => e === item)
	if (index !== -1) {
		selectedItems.value.splice(index, 1)
	}

	emit('update:modelValue', selectedItems.value)
	emit('remove', item)
}

function focus() {
	searchInput.value?.focus()
}
</script>

<style lang="scss" scoped>
.multiselect {
	inline-size: 100%;
	position: relative;
	container-type: inline-size;

	.control.is-loading::after {
		inset-block-start: .75rem;
	}

	&.is-disabled {
		.input-wrapper, .input, & {
			cursor: default !important;

			&:focus-within,&:focus-visible, &:hover, &:focus {
				border-color: transparent !important;
				background: transparent !important;
				box-shadow: none;
			}
		}
	}
}

.input-wrapper {
	padding: 0;
	background: var(--white);
	border-color: var(--grey-200);
	flex-wrap: wrap;
	block-size: auto;

	&:hover {
		border-color: var(--grey-300) !important;
	}

	.input {
		display: flex;
		max-inline-size: 100%;
		inline-size: 100%;
		align-items: center;
		border: none !important;
		transition: none;
		background: transparent;
		block-size: auto;

		&::placeholder {
			font-style: normal !important;
		}
	}

	&.has-multiple .input {
		max-inline-size: 250px;

		input {
			padding-inline-start: 0;
		}
	}

	&:focus-within {
		border-color: var(--primary) !important;
		background: var(--white) !important;
	}

	// doesn't seem to be used. maybe inside the slot?
	.loader {
		margin: 0 .5rem;
	}
}

.has-search-results .input-wrapper {
	border-radius: $radius $radius 0 0;
	border-color: var(--primary) !important;
	background: var(--white) !important;

	&, &:focus-within {
		border-block-end-color: var(--grey-200) !important;
	}
}

.has-search-results.opens-upwards .input-wrapper {
	border-radius: 0 0 $radius $radius;

	&, &:focus-within {
		border-block-start-color: var(--grey-200) !important;
		border-block-end-color: var(--primary) !important;
	}
}

.search-results {
	background: var(--white);
	border-radius: 0 0 $radius $radius;
	border: 1px solid var(--primary);
	border-block-start: none;

	max-block-size: 50vh;
	overflow: hidden auto;
	position: fixed;
	z-index: 100;
	box-sizing: border-box;
	clip-path: inset(0);

	.opens-upwards & {
		border-radius: $radius $radius 0 0;
		border-block-start: 1px solid var(--primary);
		border-block-end: none;
	}

	// Keeps keyboard-focused results from scrolling underneath the pinned create option.
	&.has-pinned-create {
		scroll-padding-block-end: 3.5rem;
	}
}

.search-results-inline {
	position: static;
}

.search-result-button {
	background: transparent;
	text-align: start;
	box-shadow: none;
	border-radius: 0;
	text-transform: none;
	font-family: $family-sans-serif;
	font-weight: normal;
	padding: .5rem;
	border: none;
	cursor: pointer;
	color: var(--grey-800);

	display: flex;
	align-items: center;
	overflow: hidden;
	max-inline-size: 100%;
	box-sizing: border-box;
	position: relative;

	> span:first-child {
		overflow: hidden;
		min-inline-size: 0;
		flex: 1 1 auto;
	}

	&.is-pinned {
		position: sticky;
		inset-block-end: 0;
		z-index: 1;
		background: var(--white);
		border-block-start: 1px solid var(--grey-200);
	}

	&:focus,
	&:hover {
		background: var(--grey-100);
		box-shadow: none !important;

		.hint-text {
			color: var(--text);
		}
	}

	&:active {
		background: var(--grey-200);
	}
}

.search-result {
	white-space: nowrap;
	text-overflow: ellipsis;
	overflow: hidden;
	padding: .5rem .75rem;
}


.hint-text {
	font-size: .75rem;
	color: transparent;
	transition: color $transition;
	padding-inline-start: .5rem;

	&.is-always-visible {
		color: var(--grey-500);
	}
}

@container (inline-size < 250px) {
	.hint-text {
		display: none;
	}
}

.search-result-hint {
	padding: .5rem .75rem;
	color: var(--grey-500);
	font-size: .85rem;
}

.create-icon {
	color: var(--success);
	margin-inline-end: .25rem;
	font-size: .75rem;
}

.has-removal-button {
	position: relative;
}

.removal-button {
	position: absolute;
	inset-inline-end: .5rem;
	color: var(--danger);
}
</style>
