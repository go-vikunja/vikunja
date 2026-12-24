<template>
	<img
		v-if="blobUrl"
		:src="blobUrl"
		alt=""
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
import {computed} from 'vue'
import type {TaskAttachment as IAttachment} from '@/client/generated'
import {useAttachmentUrl} from '@/composables/useAttachmentUrl'
import {canPreviewAudio, canPreviewImage, canPreviewPdf, canPreviewVideo} from '@/helpers/attachmentPreview'

const props = defineProps<{
	modelValue?: IAttachment
}>()

const {url: blobUrl} = useAttachmentUrl(
	() => props.modelValue && canPreviewImage(props.modelValue) ? props.modelValue : null,
	'md',
)
const icon = computed(() => {
	if (!props.modelValue) return 'file'
	if (canPreviewPdf(props.modelValue)) return 'file-pdf'
	if (canPreviewAudio(props.modelValue)) return 'volume-high'
	return canPreviewVideo(props.modelValue) ? 'play' : 'file'
})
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
