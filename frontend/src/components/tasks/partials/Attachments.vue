<template>
	<div class="attachments">
		<h2 class="task-section-title attachments-heading">
			<button
				class="attachments-toggle"
				:aria-expanded="!collapsed"
				aria-controls="attachments-body"
				@click="collapsed = !collapsed"
			>
				<span class="icon is-grey">
					<Icon icon="paperclip" />
				</span>
				{{ $t('task.attachment.title') }}
				<span
					v-if="attachments.length > 0"
					class="attachments-count"
				>
					{{ attachments.length }}
				</span>
				<Icon
					icon="chevron-down"
					class="attachments-chevron"
					:class="{'is-collapsed': collapsed}"
				/>
			</button>
			<span
				v-if="!collapsed && attachments.length > 0"
				class="view-mode-switch"
				role="group"
				:aria-label="$t('task.attachment.viewMode')"
			>
				<BaseButton
					v-for="mode in VIEW_MODES"
					:key="mode.value"
					v-tooltip="$t(mode.label)"
					:aria-label="$t(mode.label)"
					:aria-pressed="viewMode === mode.value"
					class="view-mode-button"
					:class="{'is-active': viewMode === mode.value}"
					@click="viewMode = mode.value"
				>
					<Icon :icon="mode.icon" />
				</BaseButton>
			</span>
		</h2>

		<input
			v-if="editEnabled"
			id="files"
			ref="filesRef"
			multiple
			type="file"
			@change="uploadNewAttachment()"
		>

		<ProgressBar
			v-if="uploadBatch !== null"
			:value="uploadProgress"
			:aria-label="$t('task.attachment.upload')"
			is-primary
		/>

		<Expandable :open="!collapsed">
			<div id="attachments-body">
				<div
					v-if="attachments.length > 0"
					class="files"
					:class="`is-${viewMode}`"
				>
					<div
						v-for="a in attachments"
						:key="a.id"
						class="attachment"
					>
						<button
							class="preview-open"
							tabindex="-1"
							aria-hidden="true"
							@click="viewOrDownload(a)"
						>
							<FilePreview
								class="attachment-preview"
								:model-value="a"
							/>
						</button>
						<div class="attachment-info-column">
							<button
								v-tooltip="attachmentMetaTooltip(a)"
								class="attachment-open"
								@click="viewOrDownload(a)"
							>
								<span class="filename">{{ a.file?.name }}</span>
								<span
									v-if="task.cover_image_attachment_id === a.id"
									class="is-task-cover"
								>
									{{ $t('task.attachment.usedAsCover') }}
								</span>
							</button>
							<AudioPreview
								v-if="viewMode !== 'gallery' && canPreviewAudio(a)"
								:ref="el => setAudioPlayerRef(a, el)"
								:attachment="a"
							/>
						</div>
						<span class="attachment-size">
							{{ getHumanSize(a.file?.size ?? 0) }}
						</span>
						<span class="attachment-created">
							<User
								:user="a.created_by ?? {}"
								:avatar-size="20"
								:show-username="false"
								:is-inline="true"
							/>
							<span
								v-tooltip="formatDateLong(a.created)"
								class="attachment-date"
							>
								{{ formatDisplayDate(a.created) }}
							</span>
						</span>
						<p class="attachment-actions">
							<BaseButton
								v-tooltip="$t('task.attachment.downloadTooltip')"
								:aria-label="$t('task.attachment.downloadTooltip')"
								class="attachment-info-meta-button"
								@click.prevent.stop="download(a)"
							>
								<Icon icon="download" />
							</BaseButton>
							<BaseButton
								v-tooltip="$t('task.attachment.copyUrlTooltip')"
								:aria-label="$t('task.attachment.copyUrlTooltip')"
								class="attachment-info-meta-button"
								@click.stop="copyUrl(a)"
							>
								<Icon icon="copy" />
							</BaseButton>
							<BaseButton
								v-if="editEnabled"
								v-tooltip="$t('task.attachment.deleteTooltip')"
								:aria-label="$t('task.attachment.deleteTooltip')"
								class="attachment-info-meta-button"
								@click.prevent.stop="setAttachmentToDelete(a)"
							>
								<Icon icon="trash-alt" />
							</BaseButton>
							<BaseButton
								v-if="editEnabled && canPreviewImage(a)"
								v-tooltip="task.cover_image_attachment_id === a.id
									? $t('task.attachment.unsetAsCover')
									: $t('task.attachment.setAsCover')"
								:aria-label="task.cover_image_attachment_id === a.id
									? $t('task.attachment.unsetAsCover')
									: $t('task.attachment.setAsCover')"
								class="attachment-info-meta-button"
								@click.prevent.stop="setCoverImage(task.cover_image_attachment_id === a.id ? null : a)"
							>
								<Icon :icon="task.cover_image_attachment_id === a.id ? 'eye-slash' : 'eye'" />
							</BaseButton>
						</p>
					</div>
				</div>

				<TaskReferences :task-id="task.id ?? 0" />

				<XButton
					v-if="editEnabled"
					:aria-disabled="loading || undefined"
					class="mbe-4"
					icon="cloud-upload-alt"
					variant="secondary"
					:shadow="false"
					@click="openFilePicker()"
				>
					{{ $t('task.attachment.upload') }}
				</XButton>
			</div>
		</Expandable>

		<!-- Dropzone -->
		<Teleport :to="dropzoneTeleportTarget">
			<div
				v-if="editEnabled"
				:class="{hidden: !showDropzone}"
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

		<!-- Delete modal -->
		<Modal
			:enabled="attachmentToDelete !== null"
			@close="setAttachmentToDelete(null)"
			@submit="deleteAttachment()"
		>
			<template #header>
				<span>{{ $t('task.attachment.delete') }}</span>
			</template>

			<template #text>
				<p v-if="attachmentToDelete">
					{{ $t('task.attachment.deleteText1', {filename: attachmentToDelete.file?.name}) }}<br>
					<strong class="has-text-white">{{ $t('misc.cannotBeUndone') }}</strong>
				</p>
			</template>
		</Modal>

		<ImageLightbox
			v-if="preview?.kind === 'image'"
			:key="preview.blobUrl"
			:blob-url="preview.blobUrl"
			:alt="preview.name"
			@close="closePreview"
		/>

		<!-- Attachment PDF modal -->
		<Modal
			:enabled="preview?.kind === 'pdf'"
			:wide="true"
			:aria-label="$t('misc.pdfPreview')"
			@close="closePreview"
		>
			<iframe
				v-if="preview?.kind === 'pdf'"
				:src="preview.blobUrl"
				:title="preview.name"
				class="pdf-preview-iframe"
			/>
		</Modal>

		<!-- Attachment video modal -->
		<Modal
			:enabled="previewLoading || preview?.kind === 'video'"
			:wide="true"
			:aria-label="$t('misc.videoPreview')"
			@close="closePreview"
		>
			<Loading v-if="previewLoading" />
			<div
				v-else-if="previewFailed"
				class="video-preview-error"
			>
				<p>{{ $t('misc.videoLoadFailed') }}</p>
				<XButton
					icon="download"
					variant="secondary"
					@click="downloadVideoPreview"
				>
					{{ $t('misc.download') }}
				</XButton>
			</div>
			<video
				v-else-if="preview?.kind === 'video'"
				:src="preview.blobUrl"
				:aria-label="preview.name"
				class="video-preview"
				controls
				playsinline
				@error="onVideoError"
			/>
		</Modal>
	</div>
</template>

<script setup lang="ts">
import {ref, computed, nextTick, watch, onMounted, onBeforeUnmount, type ComponentPublicInstance} from 'vue'
import {useDropZone, useStorage} from '@vueuse/core'

import User from '@/components/misc/User.vue'
import ProgressBar from '@/components/misc/ProgressBar.vue'
import Loading from '@/components/misc/Loading.vue'
import BaseButton from '@/components/base/BaseButton.vue'
import Expandable from '@/components/base/Expandable.vue'

import {useUploadAttachmentsMutation, useDeleteAttachmentMutation} from '@/client/queries/attachments'
import {canPreviewAudio, canPreviewImage, previewKind, type PreviewKind} from '@/helpers/attachmentPreview'
import {getDisplayName} from '@/helpers/user'
import type {TaskAttachment as IAttachment} from '@/client/generated'
import type {Task as ITask} from '@/client/generated'

import {formatDateLong, formatDisplayDate} from '@/helpers/time/formatDate'
import {downloadAttachment, fetchAttachmentUrl, generateAttachmentUrl, releaseAttachmentUrl} from '@/helpers/attachments'
import {downloadBlob} from '@/helpers/downloadBlob'
import {getHumanSize} from '@/helpers/getHumanSize'
import {useCopyToClipboard} from '@/composables/useCopyToClipboard'
import {error, success} from '@/message'
import {isRequestContextAbort} from '@/client/requestContext'
import {useUpdateTaskMutation} from '@/client/queries/taskMutations'
import {useI18n} from 'vue-i18n'
import FilePreview from '@/components/tasks/partials/FilePreview.vue'
import ImageLightbox from '@/components/misc/ImageLightbox.vue'
import AudioPreview from '@/components/tasks/partials/AudioPreview.vue'
import TaskReferences from '@/components/tasks/partials/TaskReferences.vue'

type AudioPreviewInstance = InstanceType<typeof AudioPreview>

const props = withDefaults(defineProps<{
	task: ITask,
	editEnabled?: boolean,
}>(), {
	editEnabled: true,
})

const EDITOR_SELECTOR = '.tiptap, .tiptap__editor, [contenteditable]'

function eventTargetsEditor(event: Event | null | undefined): boolean {
	if (!event) {
		return false
	}

	const target = event.target
	if (target instanceof HTMLElement && target.closest(EDITOR_SELECTOR)) {
		return true
	}

	if (typeof event.composedPath === 'function') {
		return event.composedPath().some(element =>
			element instanceof HTMLElement && element.matches(EDITOR_SELECTOR),
		)
	}

	return false
}

const updateTask = useUpdateTaskMutation()
const {t} = useI18n({useScope: 'global'})

const attachments = computed(() => props.task.attachments ?? [])

type ViewMode = 'detailed' | 'list' | 'gallery'
const VIEW_MODES = [
	{value: 'detailed', icon: 'table-list', label: 'task.attachment.viewDetailed'},
	{value: 'list', icon: 'list', label: 'task.attachment.viewList'},
	{value: 'gallery', icon: 'th', label: 'task.attachment.viewGallery'},
] as const satisfies readonly {value: ViewMode, icon: string, label: string}[]

const collapsed = useStorage('taskAttachmentsCollapsed', false)
const viewMode = useStorage<ViewMode>('taskAttachmentsViewMode', 'detailed')
const uploadMutation = useUploadAttachmentsMutation()
const deleteMutation = useDeleteAttachmentMutation()
const uploadBatch = ref<{
	completed: number,
	total: number,
} | null>(null)
// the fetch client reports no byte progress, so the first file can only be shown as indeterminate
const uploadProgress = computed(() => uploadBatch.value === null || uploadBatch.value.completed === 0
	? undefined
	: (uploadBatch.value.completed / uploadBatch.value.total) * 100)
const loading = computed(() => uploadBatch.value !== null
	|| uploadMutation.isPending.value
	|| deleteMutation.isPending.value
	|| updateTask.isPending.value)

const isDraggingFiles = ref(false)
const isDragOverEditor = ref(false)

function resetDragState() {
	isDraggingFiles.value = false
	isDragOverEditor.value = false
}

/**
 * Check if a drag event contains actual files (not text being dragged).
 * This prevents the file upload overlay from appearing when dragging text
 * from within the editor to outside it.
 */
function eventContainsFiles(event: Event | null | undefined): boolean {
	if (!event || !(event instanceof DragEvent)) {
		return false
	}
	return event.dataTransfer?.types.includes('Files') ?? false
}

const {isOverDropZone} = useDropZone(document, {
	onEnter(files, event) {
		if (!props.editEnabled) {
			return
		}

		// Only show dropzone if actual files are being dragged, not text
		if (!eventContainsFiles(event)) {
			return
		}

		isDraggingFiles.value = true
		isDragOverEditor.value = eventTargetsEditor(event)
	},
	onOver(files, event) {
		if (!props.editEnabled) {
			return
		}

		isDragOverEditor.value = eventTargetsEditor(event)
	},
	onLeave(files, event) {
		if (!props.editEnabled) {
			return
		}

		if (!isOverDropZone.value) {
			resetDragState()
			return
		}

		isDragOverEditor.value = eventTargetsEditor(event)
	},
	onDrop(files, event) {
		if (!props.editEnabled) {
			return
		}

		const dropOverEditor = eventTargetsEditor(event)
		resetDragState()

		// Ignore drops over editor - let TipTap handle them
		if (dropOverEditor || !files || files.length === 0) {
			return
		}

		uploadFilesToTask(files)
	},
})

const showDropzone = computed(() =>
	props.editEnabled && isDraggingFiles.value && !isDragOverEditor.value,
)

// A <dialog> opened with showModal() (e.g. the Kanban task detail) renders in
// the browser's top layer, so the full-screen dropzone overlay teleported to
// <body> would paint behind it regardless of z-index. Teleport it into the
// topmost open dialog instead, mirroring Notification.vue.
const dropzoneTeleportTarget = ref<string | HTMLElement>('body')
let dialogObserver: MutationObserver | null = null

function syncDropzoneTeleportTarget() {
	const dialogs = document.querySelectorAll<HTMLDialogElement>('dialog.modal-dialog[open]')
	dropzoneTeleportTarget.value = dialogs.item(dialogs.length - 1) ?? 'body'
}

onMounted(() => {
	syncDropzoneTeleportTarget()
	dialogObserver = new MutationObserver(syncDropzoneTeleportTarget)
	dialogObserver.observe(document.body, {
		attributes: true,
		attributeFilter: ['open'],
		childList: true,
		subtree: true,
	})
})

onBeforeUnmount(() => {
	dialogObserver?.disconnect()
	dialogObserver = null
})

watch(() => props.editEnabled, enabled => {
	if (!enabled) {
		resetDragState()
	}
})

function attachmentMetaTooltip(attachment: IAttachment): string {
	const createdBy = t('task.attachment.createdBy', [
		formatDateLong(attachment.created),
		getDisplayName(attachment.created_by ?? {}),
	])

	return attachment.file?.mime
		? `${attachment.file?.mime} · ${createdBy}`
		: createdBy
}

const filesRef = ref<HTMLInputElement | null>(null)

function openFilePicker() {
	if (loading.value) {
		return
	}

	collapsed.value = false
	filesRef.value?.click()
}

async function uploadNewAttachment() {
	const input = filesRef.value
	const files = input?.files

	if (files && files.length > 0) {
		await uploadFilesToTask(files)
	}

	// without this, re-picking the same file fires no change event
	if (input) input.value = ''
}

async function uploadFilesToTask(files: File[] | FileList) {
	if (loading.value) {
		return
	}

	const taskId = props.task.id!
	const batch = Array.from(files)
	uploadBatch.value = {
		completed: 0,
		total: batch.length,
	}
	for (const [index, file] of batch.entries()) {
		try {
			const result = await uploadMutation.mutateAsync({taskId, files: [file]})
			for (const err of result.errors ?? []) error(err)
		} catch {
			// mutation already toasts; keep uploading the remaining files
		}
		uploadBatch.value = {
			completed: index + 1,
			total: batch.length,
		}
	}
	// render the finished bar before it disappears
	await nextTick()
	uploadBatch.value = null
}

const attachmentToDelete = ref<IAttachment | null>(null)

function setAttachmentToDelete(attachment: IAttachment | null) {
	attachmentToDelete.value = attachment
}

async function deleteAttachment() {
	if (attachmentToDelete.value === null) {
		return
	}

	const target = attachmentToDelete.value
	try {
		await deleteMutation.mutateAsync({taskId: props.task.id!, id: target.id!})
	} catch {
		return
	}
	if (attachmentToDelete.value === target) setAttachmentToDelete(null)
}

interface Preview {
	kind: PreviewKind
	blobUrl: string
	name: string
}

const preview = ref<Preview | null>(null)
const previewLoading = ref(false)
const previewFailed = ref(false)
let previewRequestToken = 0

function replacePreview(next: Preview | null) {
	releaseAttachmentUrl(preview.value?.blobUrl)
	preview.value = next
}

function closePreview() {
	// an in-flight blob must not re-open the dismissed modal
	previewRequestToken++
	replacePreview(null)
	previewLoading.value = false
	previewFailed.value = false
}

// a detached <video> can still fire error after its blob url was revoked
function onVideoError(e: Event) {
	if ((e.target as HTMLVideoElement).src !== preview.value?.blobUrl) {
		return
	}
	previewFailed.value = true
}

function downloadVideoPreview() {
	const current = preview.value
	if (current === null) {
		return
	}

	// downloadBlob revokes the url itself, so hand over ownership before closing
	preview.value = null
	downloadBlob(current.blobUrl, current.name)
	closePreview()
}

onBeforeUnmount(closePreview)

const audioPlayers = new Map<IAttachment['id'], AudioPreviewInstance>()

function setAudioPlayerRef(attachment: IAttachment, el: Element | ComponentPublicInstance | null) {
	if (el === null) {
		audioPlayers.delete(attachment.id!)
		return
	}

	audioPlayers.set(attachment.id, el as AudioPreviewInstance)
}

async function download(attachment: IAttachment) {
	try {
		await downloadAttachment(attachment)
	} catch (e) {
		if (!isRequestContextAbort(e)) {
			error(e)
		}
	}
}

async function viewOrDownload(attachment: IAttachment) {
	if (canPreviewAudio(attachment) && audioPlayers.has(attachment.id!)) {
		await audioPlayers.get(attachment.id!)!.play()
		return
	}

	const kind = previewKind(attachment)
	if (kind === null) {
		await download(attachment)
		return
	}

	closePreview()

	previewRequestToken++
	const requestToken = previewRequestToken

	// only video is big enough that the full-buffer wait reads as a dead click
	previewLoading.value = kind === 'video'

	try {
		const blobUrl = await fetchAttachmentUrl({id: attachment.id!, task_id: attachment.task_id!})
		// stale response: release without assigning, the img may still be decoding the current url
		if (requestToken !== previewRequestToken) {
			releaseAttachmentUrl(blobUrl)
			return
		}
		previewLoading.value = false
		replacePreview({kind, blobUrl, name: attachment.file?.name ?? ''})
	} catch (e) {
		if (requestToken !== previewRequestToken) {
			return
		}
		previewLoading.value = false
		if (!isRequestContextAbort(e)) {
			error(e)
		}
	}
}

const copy = useCopyToClipboard()

function copyUrl(attachment: IAttachment) {
	copy(generateAttachmentUrl(props.task.id!, attachment.id!))
}

async function setCoverImage(attachment: IAttachment | null) {
	await updateTask.mutateAsync({...props.task, id: props.task.id!, cover_image_attachment_id: attachment?.id ?? 0})
	success({message: t('task.attachment.successfullyChangedCoverImage')})
}

defineExpose({openFilePicker})
</script>

<style lang="scss" scoped>
.attachments {
	input[type="file"] {
		display: none;
	}

	@media screen and (max-width: $tablet) {
		.button {
			inline-size: 100%;
		}
	}
}

.attachments-heading {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: .5rem;
}

.attachments-toggle {
	display: flex;
	align-items: center;
	gap: .25rem;
	padding: 0;
	border: 0;
	background: transparent;
	color: inherit;
	font: inherit;
	cursor: pointer;
}

.attachments-count {
	padding: 0 .4rem;
	border-radius: $radius;
	background: var(--grey-200);
	color: var(--grey-700);
	font-size: .75rem;
	font-weight: normal;
}

.attachments-chevron {
	font-size: .75rem;
	color: var(--grey-500);
	transition: transform $transition;

	&.is-collapsed {
		transform: rotate(-90deg);
	}
}

.view-mode-switch {
	display: flex;
	gap: .25rem;
	font-size: .9rem;
}

.view-mode-button {
	padding: .25rem .4rem;
	border-radius: $radius;
	color: var(--grey-500);

	&:hover,
	&.is-active {
		color: var(--text);
		background: var(--grey-200);
	}
}

.files {
	margin-block-end: 1rem;
}

.attachment {
	border-radius: $radius;
	transition: background-color $transition;

	&:hover,
	&:focus-within {
		background-color: var(--grey-200);
	}
}

// Redundant mouse-only click target; the real control is button.attachment-open.
.preview-open {
	display: flex;
	align-items: center;
	justify-content: center;
	overflow: hidden;
	padding: 0;
	border: 0;
	border-radius: $radius;
	background: var(--grey-100);
	cursor: pointer;

	:deep(img) {
		block-size: 100%;
	}
}

.attachment-info-column {
	display: flex;
	flex-direction: column;
	align-items: flex-start;
	min-inline-size: 0;
}

.attachment-open {
	display: flex;
	align-items: center;
	gap: .25rem;
	inline-size: 100%;
	min-inline-size: 0;
	padding: 0;
	border: 0;
	background: transparent;
	color: var(--text);
	font: inherit;
	font-weight: bold;
	text-align: start;
	cursor: pointer;
}

.filename {
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
	min-inline-size: 0;
}

.attachment-size,
.attachment-created,
.attachment-actions {
	color: var(--grey-500);
	font-size: .85rem;
	white-space: nowrap;
}

.attachment-created {
	display: flex;
	align-items: center;
	gap: .25rem;

	:deep(.avatar-wrapper) {
		margin-inline-end: 0;
	}
}

.attachment-actions {
	display: flex;
	margin: 0;
}

.attachment-info-meta-button {
	color: var(--link);
	padding: .25rem;
}

.files.is-detailed .attachment {
	display: grid;
	grid-template-columns: 9rem auto 1fr;
	grid-template-rows: auto auto auto 1fr;
	grid-template-areas:
		"preview name name"
		"preview created size"
		"preview audio audio"
		"preview actions actions";
	align-items: center;
	padding: .5rem;

	.preview-open {
		grid-area: preview;
		display: block;
		overflow: visible;
		inline-size: 8rem;
		block-size: 5.2rem;
		background: transparent;
	}

	// lets the name and audio player take their own grid areas
	.attachment-info-column {
		display: contents;
	}

	.attachment-open {
		grid-area: name;
		min-block-size: 2rem;
	}

	.filename {
		white-space: normal;
		word-break: break-all;
	}

	.attachment-created,
	.attachment-size,
	.attachment-actions {
		font-size: .9rem;
	}

	.attachment-created {
		grid-area: created;
		padding-inline-end: .25rem;
	}

	.attachment-date {
		display: none;
	}

	.attachment-size {
		grid-area: size;
	}

	.audio-player,
	.audio-play {
		grid-area: audio;
		justify-self: start;
	}

	.attachment-actions {
		grid-area: actions;
		align-self: start;
		margin-block-start: .25rem;
	}
}

.files.is-list {
	display: grid;
	grid-template-columns: 2.5rem minmax(0, 1fr) auto auto auto;
	column-gap: .75rem;

	.attachment {
		display: grid;
		grid-column: 1 / -1;
		grid-template-columns: subgrid;
		align-items: center;
		padding: .25rem .5rem;

		& + .attachment {
			border-block-start: 1px solid var(--grey-200);
		}
	}

	.preview-open {
		inline-size: 2.5rem;
		block-size: 2.5rem;

		:deep(.icon-wrapper svg) {
			font-size: 1.25rem;
		}
	}

	.attachment-size {
		text-align: end;
	}

	@media screen and (max-width: $tablet) {
		grid-template-columns: 2.5rem minmax(0, 1fr) auto;

		.attachment-size,
		.attachment-created {
			display: none;
		}
	}
}

.files.is-gallery {
	display: grid;
	grid-template-columns: repeat(auto-fill, minmax(8rem, 1fr));
	gap: .75rem;

	.attachment {
		position: relative;
		display: flex;
		flex-direction: column;
		gap: .25rem;
		padding: .4rem;
	}

	.preview-open {
		inline-size: 100%;
		aspect-ratio: 4 / 3;

		:deep(.icon-wrapper svg) {
			font-size: 2.5rem;
		}
	}

	.attachment-open {
		font-size: .85rem;
	}

	.attachment-created {
		display: none;
	}

	.attachment-actions {
		position: absolute;
		inset-block-start: .6rem;
		inset-inline-end: .6rem;
		border-radius: $radius;
		background: var(--white);
		box-shadow: var(--shadow-sm);
	}

	// touch devices can't hover, so they always see the actions
	@media (hover: hover) {
		.attachment:not(:hover, :focus-within) .attachment-actions {
			opacity: 0;
		}
	}
}

.dropzone {
	position: fixed;
	background: hsla(var(--grey-100-hsl), 0.8);
	inset-block-start: 0;
	inset-inline-start: 0;
	inset-block-end: 0;
	inset-inline-end: 0;
	z-index: 4001; // above app chrome when teleported to body (no modal open)
	text-align: center;

	&.hidden {
		display: none;
	}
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

.pdf-preview-iframe {
	inline-size: 100%;
	max-inline-size: calc(100% - 4rem);
	block-size: calc(100vh - 40px);
	border: none;
	margin: 0 auto;
	display: block;
}

.video-preview {
	inline-size: auto;
	max-inline-size: calc(100% - 4rem);
	max-block-size: calc(100vh - 40px);
	margin: 0 auto;
	display: block;
}

// unlike the video and iframe branches, the error state has no opaque media of its own to sit on
.video-preview-error {
	max-inline-size: 25rem;
	margin: 0 auto;
	padding: 2rem;
	border-radius: $radius;
	background: var(--white);
	color: var(--text);
	text-align: center;

	p {
		margin-block-end: 1rem;
	}
}

.is-task-cover {
	background: var(--primary);
	color: var(--white);
	flex-shrink: 0;
	padding: .25rem .35rem;
	border-radius: 4px;
	font-size: .75rem;
}
</style>
