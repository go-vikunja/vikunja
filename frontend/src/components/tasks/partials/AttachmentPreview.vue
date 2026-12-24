<template>
	<ImageLightbox
		v-if="kind === 'image' && url"
		:key="url"
		:blob-url="url"
		:alt="attachment?.file?.name"
		@close="$emit('close')"
	/>

	<Modal
		:enabled="kind === 'pdf' && url !== undefined"
		:wide="true"
		:aria-label="$t('misc.pdfPreview')"
		@close="$emit('close')"
	>
		<iframe
			v-if="kind === 'pdf'"
			:src="url"
			:title="attachment?.file?.name"
			class="pdf-preview-iframe"
		/>
	</Modal>

	<Modal
		:enabled="kind === 'video'"
		:wide="true"
		:aria-label="$t('misc.videoPreview')"
		@close="$emit('close')"
	>
		<template v-if="kind === 'video'">
			<Loading v-if="url === undefined" />
			<div
				v-else-if="url === failedUrl"
				class="video-preview-error"
			>
				<p>{{ $t('misc.videoLoadFailed') }}</p>
				<XButton
					icon="download"
					variant="secondary"
					@click="downloadVideo"
				>
					{{ $t('misc.download') }}
				</XButton>
			</div>
			<video
				v-else
				:src="url"
				:aria-label="attachment?.file?.name"
				class="video-preview"
				controls
				playsinline
				@error="failedUrl = ($event.target as HTMLVideoElement).src"
			/>
		</template>
	</Modal>
</template>

<script setup lang="ts">
import {computed, ref, watch} from 'vue'

import ImageLightbox from '@/components/misc/ImageLightbox.vue'
import Loading from '@/components/misc/Loading.vue'

import type {TaskAttachment as IAttachment} from '@/client/generated'
import {isRequestContextAbort} from '@/client/requestContext'
import {useAttachmentUrl} from '@/composables/useAttachmentUrl'
import {previewKind} from '@/helpers/attachmentPreview'
import {error} from '@/message'

const props = defineProps<{
	attachment: IAttachment | null,
}>()

const emit = defineEmits<{
	close: [],
	download: [attachment: IAttachment],
}>()

const kind = computed(() => props.attachment && previewKind(props.attachment))
const {url, error: loadError} = useAttachmentUrl(() => props.attachment)
// The url, not a flag: a detached <video> can still fire error after its blob url was revoked.
const failedUrl = ref<string>()

watch(loadError, cause => {
	if (cause === null) {
		return
	}
	emit('close')
	if (!isRequestContextAbort(cause)) {
		error(cause)
	}
})

function downloadVideo() {
	if (props.attachment) {
		emit('download', props.attachment)
	}
	emit('close')
}
</script>

<style lang="scss" scoped>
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
</style>
