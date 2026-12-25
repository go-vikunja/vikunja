<script setup lang="ts">
import {onBeforeUnmount, onMounted, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import DatepickerWithValues from '@/components/date/DatepickerWithValues.vue'
import {useLabels} from '@/composables/useLabels'
import {useProjects} from '@/composables/useProjects'
import {
	transformFilterStringForApi,
	transformFilterStringFromApi,
} from '@/helpers/filters'
import {useDebounceFn} from '@vueuse/core'

import {EditorContent, useEditor} from '@tiptap/vue-3'
import {Extension} from '@tiptap/core'
import StarterKit from '@tiptap/starter-kit'
import {Placeholder} from '@tiptap/extensions'
import {Plugin, PluginKey} from '@tiptap/pm/state'
import {
	createFilterHighlighter,
	filterHighlighterKey,
} from '@/components/input/filter/highlighter.ts'
import FilterAutocomplete from '@/components/input/filter/FilterAutocomplete'
import {toISOStringOrNull} from '@/helpers/time/toISOStringOrNull'

const props = defineProps<{
	projectId?: number,
	modelValue?: string,
}>()

const emit = defineEmits(['update:modelValue'])
const {t} = useI18n()

// Services and stores for autocomplete
const {labels, isPending, getLabelByExactTitle, getLabelById} = useLabels()
const projectList = useProjects()

// Date picker functionality
const currentOldDatepickerValue = ref('')
const currentDatepickerValue = ref('')
const currentDatepickerPos = ref(0)
const datePickerPopupOpen = ref(false)
const datePickerAnchor = ref<HTMLElement | null>(null)

// Create a custom extension for filter syntax highlighting
const FilterHighlighter = Extension.create({
	name: 'filterHighlighter',

	addProseMirrorPlugins() {
		return [
			createFilterHighlighter(() => labels.value),
		]
	},
})

// Create a custom extension for handling date clicks
const DateClickHandler = Extension.create({
	name: 'dateClickHandler',

	addProseMirrorPlugins() {
		return [
			new Plugin({
				key: new PluginKey('dateClickHandler'),
				props: {
					// Not handleClick: since prosemirror-view 1.43 it only fires for clicks that might start a drag.
					handleDOMEvents: {
						click: (_view, event) => {
							const target = event.target as HTMLElement
							if (target.classList.contains('date-value')) {
								event.preventDefault()
								event.stopPropagation()

								const dateValue = target.getAttribute('data-date-value') || ''
								const position = parseInt(target.getAttribute('data-position') || '0')

								currentOldDatepickerValue.value = dateValue
								currentDatepickerValue.value = dateValue
								currentDatepickerPos.value = position
								datePickerAnchor.value = target
								// This click light-dismissed an open picker on pointerup, but its toggle
								// event only lands after us — reopen once that has settled.
								datePickerPopupOpen.value = false
								setTimeout(() => {
									datePickerPopupOpen.value = true
								})

								return true
							}
							return false
						},
					},
				},
			}),
		]
	},
})

// Initialize TipTap editor
const editor = useEditor({
	editorProps: {
		attributes: {
			role: 'textbox',
			'aria-label': t('filters.query.label'),
		},
	},
	extensions: [
		StarterKit,
		Placeholder.configure({
			placeholder: t('filters.query.placeholder'),
		}),
		FilterHighlighter,
		DateClickHandler,
		FilterAutocomplete.configure({
			get projectId() {
				return props.projectId
			},
		}),
		Extension.create({
			name: 'enterHandler',
			addKeyboardShortcuts() {
				return {
					'Enter': () => {
						const popup = document.getElementById('filter-autocomplete-popup')
						const isAutocompleteVisible = popup && popup.style.display !== 'none'

						if (isAutocompleteVisible) {
							// Let the autocomplete handle the Enter key
							return false
						}

						return true
					},
				}
			},
		}),
	],
	content: '',
	onUpdate: ({editor}) => {
		const content = editor.getText()
		const processed = processContent(content)
		lastEmittedValue = processed
		emit('update:modelValue', processed)
	},
})

// Process the editor content to output snake_cased filter
const processContent = (content: string) => {
	return transformFilterStringForApi(
		content,
		labelTitle => getLabelByExactTitle(labelTitle)?.id || null,
		projectTitle => {
			const found = projectList.findProjectByExactname(projectTitle)
			return found?.id || null
		},
	)
}

let lastEmittedValue: string | undefined
let pendingEditorContent: string | undefined
let pendingModelValue: string | undefined
let waitingForLabels = false

// Watch for changes to the model value from external sources.
// Skip when the change originated from the editor itself (onUpdate emit)
// to avoid a destructive round-trip where whitespace normalization in
// transformFilterStringForApi changes the text and setContent resets the cursor.
watch(
	() => props.modelValue,
	value => {
		if (value === lastEmittedValue) {
			return
		}
		setEditorContentFromModelValue(value)
		lastEmittedValue = undefined
	},
	{immediate: true},
)

onMounted(() => setEditorContentFromModelValue(props.modelValue))

watch(isPending, pending => {
	if (pending || !waitingForLabels || editor.value?.getText() !== pendingEditorContent) {
		return
	}

	waitingForLabels = false
	setEditorContentFromModelValue(pendingModelValue)
})

watch(labels, () => {
	if (!editor.value) {
		return
	}

	editor.value.view.dispatch(editor.value.state.tr.setMeta(filterHighlighterKey, true))
})

function setEditorContentFromModelValue(newValue: string | undefined) {
	if (!editor.value) return

	const content = newValue ? transformFilterStringFromApi(
		newValue,
		labelId => getLabelById(labelId)?.title || null,
		projectId => projectList.projects[projectId]?.title || null,
	) : ''

	if (editor.value.getText() !== content) {
		// Preserve cursor position before updating content
		const currentPosition = editor.value.state.selection.from

		// Use JSON content format instead of a plain string to prevent
		// TipTap from parsing the value as HTML (reflected HTML injection
		// via the ?filter= URL parameter).
		editor.value.commands.setContent(content
			? {
				type: 'doc',
				content: [{
					type: 'paragraph',
					content: [{type: 'text', text: content}],
				}],
			}
			: '', {emitUpdate: false})

		// Restore cursor position after content update
		// Ensure position is within the new content bounds
		const maxPosition = editor.value.state.doc.content.size
		const safePosition = Math.min(currentPosition, maxPosition)
		editor.value.commands.setTextSelection(safePosition)
	}

	if (isPending.value) {
		pendingEditorContent = content
		pendingModelValue = newValue
		waitingForLabels = true
	}
}

function updateDateInQuery(newDate: string | Date | null) {
	if (!editor.value || !newDate) return

	const dateStr = typeof newDate === 'string' ? newDate : toISOStringOrNull(newDate)?.split('T')[0]
	if (!dateStr) return

	const currentText = editor.value.getText()
	const newText = currentText.replace(currentOldDatepickerValue.value, dateStr)
	currentOldDatepickerValue.value = dateStr

	editor.value.commands.setContent(newText
		? {
			type: 'doc',
			content: [{
				type: 'paragraph',
				content: [{type: 'text', text: newText}],
			}],
		}
		: '', {emitUpdate: false})
	const processed = processContent(newText)
	lastEmittedValue = processed
	emit('update:modelValue', processed)
}


// The blur from the editor might happen before the replacement after autocomplete select was done.
const blurDebounced = useDebounceFn(() => {
}, 500)

function focus() {
	editor.value?.commands.focus()
}

onBeforeUnmount(() => {
	editor.value?.destroy()
})

defineExpose({
	focus,
})
</script>

<template>
	<div class="filter-input">
		<div
			class="editor-wrapper"
			@blur="blurDebounced"
		>
			<EditorContent
				:editor="editor"
				class="editor-content"
			/>
		</div>
		<DatepickerWithValues
			v-model="currentDatepickerValue"
			v-model:open="datePickerPopupOpen"
			class="filter-datepicker"
			:anchor="datePickerAnchor"
			@update:modelValue="updateDateInQuery"
		/>
	</div>
</template>

<style lang="scss">
.filter-input {
	border: 1px solid var(--input-border-color);
	border-radius: var(--input-radius);
	background: var(--white);
	transition: border-color 0.2s ease;

	&:focus-within {
		border-color: var(--primary);
	}

	.filter-datepicker {
		position: absolute;
	}

	.ProseMirror {
		outline: none;
		white-space: pre-wrap;
		padding: 0 !important;

		// The wrapper's border is the focus indicator
		&:focus-visible {
			box-shadow: none;
		}

		.field {
			color: var(--code-literal);
		}
		
		.operator {
			color: var(--code-keyword);
		}
		
		.value {
			border-radius: $radius;
			padding: .125rem .25rem;
			background: var(--grey-100);
		}
		
		.label-value {
			border-radius: $radius;
			padding: .125rem .25rem;
		}
		
		.date-value {
			background-color: var(--primary);
			color: var(--white);
			border-radius: $radius;
			padding: 0.125em 0.25em;
			cursor: pointer;
			transition: background-color var(--transition);
			
			&:hover {
				background-color: var(--primary-dark);
			}
		}
		
		.grouping, .logical {
			color: var(--code-section);
		}
		
		.user-value {
			position: relative;
			padding-inline-start: 1.5em;
			
			&::before {
				content: attr(data-user);
				position: absolute;
				inset-inline-start: 0;
				inset-block-start: 50%;
				transform: translateY(-50%);
				inline-size: 1.2em;
				block-size: 1.2em;
				background-color: #3b82f6;
				color: white;
				border-radius: 50%;
				font-size: 0.8em;
				display: flex;
				align-items: center;
				justify-content: center;
				text-transform: uppercase;
			}
		}
		
		p.is-editor-empty:first-child::before {
			color: var(--grey-500);
			content: attr(data-placeholder);
			float: inline-start;
			block-size: 0;
			pointer-events: none;
		}
	}
}

.editor-wrapper {
	position: relative;
}

.editor-content {
	line-height: 1.5;
	padding: .5rem .75rem;
}
</style>
