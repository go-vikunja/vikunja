<template>
	<BaseButton
		v-if="marker && !markerVisible"
		v-tooltip="$t('task.detail.scrollToBottom')"
		class="scroll-to-comments-button d-print-none"
		:aria-label="$t('task.detail.scrollToBottom')"
		@click="scrollToBottom"
	>
		<Icon icon="chevron-down" />
	</BaseButton>
</template>

<script lang="ts" setup>
import {ref} from 'vue'
import {useIntersectionObserver} from '@vueuse/core'

import BaseButton from '@/components/base/BaseButton.vue'

const props = defineProps<{
	marker: HTMLElement | null,
}>()

const markerVisible = ref(true)

function scrollToBottom() {
	props.marker?.scrollIntoView({
		behavior: 'smooth',
		block: 'end',
		inline: 'nearest',
	})
}

useIntersectionObserver(
	() => props.marker,
	([entry]) => {
		markerVisible.value = entry?.isIntersecting ?? true
	},
	{threshold: 0.1},
)
</script>

<style lang="scss" scoped>
.scroll-to-comments-button {
	position: fixed;
	// Position above the keyboard shortcuts button (which is at bottom: calc(1rem - 4px))
	inset-block-end: calc(var(--bottom-banners-end-height, 0px) + 2.5rem);
	inset-inline-end: .75rem;
	z-index: 10;
	inline-size: 2rem;
	block-size: 2rem;
	border-radius: 100%;
	display: flex;
	align-items: center;
	justify-content: center;
	padding: 0;
	background-color: var(--site-background);
	border: 1px solid var(--grey-300);
	color: var(--grey-500);
	box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
	transition: all $transition;

	&:hover {
		background-color: var(--grey-100);
		color: var(--grey-700);
	}

	@media screen and (max-width: $tablet) {
		// Hide on mobile since keyboard shortcuts button is also hidden
		display: none;
	}
}

.modal-content .scroll-to-comments-button {
	inset-block-end: .75rem;
	inset-inline-end: 1rem;
}
</style>
