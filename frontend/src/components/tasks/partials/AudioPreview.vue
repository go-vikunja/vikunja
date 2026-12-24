<template>
	<audio
		v-if="blobUrl"
		ref="playerRef"
		:src="blobUrl"
		:aria-label="attachment.file?.name"
		class="audio-player"
		controls
		autoplay
		@play="stopOtherPlayers"
		@error="onAudioError"
	/>
	<XButton
		v-else
		:loading="wanted"
		:aria-label="$t('task.attachment.playFile', {file: attachment.file?.name})"
		class="audio-play"
		icon="play"
		variant="secondary"
		:shadow="false"
		@click="wanted = true"
	>
		{{ $t('task.attachment.play') }}
	</XButton>
</template>

<script lang="ts">
// Module scope: starting a player pauses whichever one was playing before it.
let playing: HTMLAudioElement | null = null
</script>

<script setup lang="ts">
import {onBeforeUnmount, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import {useAttachmentUrl} from '@/composables/useAttachmentUrl'
import {isRequestContextAbort} from '@/client/requestContext'
import type {TaskAttachment as IAttachment} from '@/client/generated'
import {error} from '@/message'

const props = defineProps<{
	attachment: IAttachment
}>()

const {t} = useI18n({useScope: 'global'})

const playerRef = ref<HTMLAudioElement | null>(null)
// Fetched on demand: the download endpoint needs the auth header, so no plain-url streaming.
const wanted = ref(false)
const {url: blobUrl, error: loadError} = useAttachmentUrl(() => wanted.value ? props.attachment : null)

watch(loadError, cause => {
	if (cause === null) return
	wanted.value = false
	if (!isRequestContextAbort(cause)) error(cause)
})

// Undecodable files only fail once the element has the blob, so swap back to the play button.
function onAudioError() {
	if (blobUrl.value === undefined) {
		return
	}

	releaseAudio()
	error({message: t('task.attachment.audioError')})
}

function stopOtherPlayers(e: Event) {
	const player = e.currentTarget as HTMLAudioElement

	if (playing !== null && playing !== player) {
		playing.pause()
	}
	playing = player
}

async function play() {
	if (blobUrl.value === undefined) {
		// The element autoplays as soon as it gets the blob.
		wanted.value = true
		return
	}

	try {
		await playerRef.value?.play()
	} catch {
		// AbortError when another player pauses this one mid-start, NotAllowedError without a user gesture - neither deserves a toast.
	}
}

function releaseAudio() {
	wanted.value = false
	if (playing === playerRef.value) {
		playing?.pause()
		playing = null
	}
}

// Scalar key: an array getter always compares changed, so every list refetch would kill playback.
watch(() => `${props.attachment.task_id}-${props.attachment.id}`, releaseAudio, {flush: 'sync'})
onBeforeUnmount(releaseAudio)

defineExpose({play})
</script>

<style scoped lang="scss">
.audio-player {
	inline-size: 100%;
	max-inline-size: 30rem;
	block-size: 2.5rem;
	margin-block: 0 1em;
}

.audio-play {
	max-inline-size: 30rem;
	margin-block: 0 1em;
}
</style>
