<template>
	<img
		v-if="blobUrl"
		:src="blobUrl"
		alt="Attachment preview"
	>
	<div
		v-else
		class="icon-wrapper"
	>
		<Icon
			size="6x"
			:icon="icon"
		/>
	</div>
</template>

<script setup lang="ts">
import {computed, onBeforeUnmount, ref, watch} from 'vue'
import {fetchAttachmentUrl, releaseAttachmentUrl} from '@/helpers/attachments'
import type {TaskAttachment as IAttachment} from '@/client/generated'
import type {AttachmentIdentity} from '@/client/queries/attachments'
import {canPreviewAudio, canPreviewImage, canPreviewPdf, canPreviewVideo} from '@/helpers/attachmentPreview'

const props = defineProps<{
	modelValue?: IAttachment
}>()

const blobUrl = ref<string | undefined>(undefined)
const icon = computed(() => {
	if (!props.modelValue) return 'file'
	if (canPreviewPdf(props.modelValue)) return 'file-pdf'
	if (canPreviewAudio(props.modelValue)) return 'volume-high'
	return canPreviewVideo(props.modelValue) ? 'play' : 'file'
})

function isPreviewable(attachment?: IAttachment): attachment is IAttachment & AttachmentIdentity {
	return Boolean(attachment?.id && attachment.task_id && canPreviewImage(attachment))
}

// Keyed on the ids, not the prop object: a list refetch hands over an equal attachment as a new object.
watch(
	() => isPreviewable(props.modelValue) ? `${props.modelValue.task_id}-${props.modelValue.id}` : null,
	async (key, _previous, onCleanup) => {
		releaseAttachmentUrl(blobUrl.value)
		blobUrl.value = undefined
		const attachment = props.modelValue
		if (key === null || !isPreviewable(attachment)) {
			return
		}

		let stale = false
		onCleanup(() => {
			stale = true
		})

		try {
			const url = await fetchAttachmentUrl(attachment, 'md')
			if (stale) {
				releaseAttachmentUrl(url)
				return
			}
			blobUrl.value = url
		} catch {
			// keep the generic file icon
		}
	},
	{immediate: true},
)

onBeforeUnmount(() => releaseAttachmentUrl(blobUrl.value))
</script>

<style scoped lang="scss">
img {
	inline-size: 100%;
	border-radius: $radius;
	object-fit: cover;
}

.icon-wrapper {
	color: var(--grey-500);
}
</style>
