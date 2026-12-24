<template>
	<Teleport :to="container">
		<div
			v-if="enabled && isDraggingFiles && !isDragOverEditor"
			class="dropzone"
		>
			<div class="drop-hint">
				<div class="icon">
					<Icon icon="cloud-upload-alt" />
				</div>
				<div class="hint">
					{{ $t('task.attachment.drop') }}
				</div>
			</div>
		</div>
	</Teleport>
</template>

<script setup lang="ts">
import {ref} from 'vue'
import {useDropZone} from '@vueuse/core'

const props = defineProps<{
	// Not a v-if: the listener also keeps the browser from opening a file dropped by a reader.
	enabled: boolean,
}>()

const emit = defineEmits<{
	drop: [files: File[]],
}>()

const EDITOR_SELECTOR = '.tiptap, .tiptap__editor, [contenteditable]'

// A modal dialog paints above everything in <body>, whatever its z-index.
const container = ref<HTMLElement>(document.body)
const isDraggingFiles = ref(false)
const isDragOverEditor = ref(false)

function targetsEditor(event: DragEvent) {
	return event.composedPath().some(element =>
		element instanceof HTMLElement && element.matches(EDITOR_SELECTOR),
	)
}

const {isOverDropZone} = useDropZone(document, {
	onEnter(_files, event) {
		// Skips text dragged out of the editor.
		if (!event.dataTransfer?.types.includes('Files')) {
			return
		}

		const dialogs = document.querySelectorAll<HTMLElement>('dialog.modal-dialog[open]')
		container.value = dialogs.item(dialogs.length - 1) ?? document.body
		isDraggingFiles.value = true
		isDragOverEditor.value = targetsEditor(event)
	},
	onOver(_files, event) {
		isDragOverEditor.value = targetsEditor(event)
	},
	onLeave(_files, event) {
		if (!isOverDropZone.value) {
			isDraggingFiles.value = false
		}
		isDragOverEditor.value = targetsEditor(event)
	},
	onDrop(files, event) {
		isDraggingFiles.value = false

		// TipTap handles files dropped onto the editor.
		if (props.enabled && files && !targetsEditor(event)) {
			emit('drop', files)
		}
	},
})
</script>

<style lang="scss" scoped>
.dropzone {
	position: fixed;
	background: hsla(var(--grey-100-hsl), 0.8);
	inset-block-start: 0;
	inset-inline-start: 0;
	inset-block-end: 0;
	inset-inline-end: 0;
	z-index: 4001; // above app chrome when teleported to body (no modal open)
	text-align: center;
}

.drop-hint {
	position: absolute;
	inset-block-end: 0;
	inset-inline-start: 0;
	inset-inline-end: 0;

	.icon {
		inline-size: 100%;
		font-size: 5rem;
		block-size: auto;
		text-shadow: var(--shadow-md);
		animation: bounce 2s infinite;

		@media (prefers-reduced-motion: reduce) {
			animation: none;
		}
	}

	.hint {
		margin: .5rem auto 2rem;
		border-radius: $radius;
		box-shadow: var(--shadow-md);
		background: var(--primary);
		padding: 1rem;
		color: $white; // Should always be white because of the background, regardless of the theme
		inline-size: 100%;
		max-inline-size: 300px;
	}
}

@keyframes bounce {
	0%,
	20%,
	53%,
	80%,
	100% {
		animation-timing-function: cubic-bezier(0.215, 0.61, 0.355, 1);
		transform: translate3d(0, 0, 0);
	}

	40%,
	43% {
		animation-timing-function: cubic-bezier(0.755, 0.05, 0.855, 0.06);
		transform: translate3d(0, -30px, 0);
	}

	70% {
		animation-timing-function: cubic-bezier(0.755, 0.05, 0.855, 0.06);
		transform: translate3d(0, -15px, 0);
	}

	90% {
		transform: translate3d(0, -4px, 0);
	}
}
</style>
