<template>
	<div
		ref="dropdown"
		class="dropdown"
	>
		<Popup
			placement="bottom-end"
			:anchor="dropdown"
			keep-anchor-visible
			@update:open="isOpen => isOpen || $emit('close')"
		>
			<template #trigger="{isOpen, toggle, close}">
				<slot
					name="trigger"
					:close="close"
					:toggle-open="toggle"
					:open="isOpen"
				>
					<BaseButton
						class="dropdown-trigger is-flex"
						:aria-label="triggerLabel"
						:aria-expanded="isOpen"
						@click="toggle"
					>
						<Icon
							:icon="triggerIcon"
							class="icon"
						/>
					</BaseButton>
				</slot>
			</template>
			<template #content="{isOpen, close}">
				<div
					v-if="isOpen"
					class="dropdown-menu"
				>
					<div class="dropdown-content">
						<slot :close="close" />
					</div>
				</div>
			</template>
		</Popup>
	</div>
</template>

<script setup lang="ts">
import {ref, type PropType} from 'vue'
import type {IconProp} from '@fortawesome/fontawesome-svg-core'

import Popup from '@/components/misc/Popup.vue'
import BaseButton from '@/components/base/BaseButton.vue'

defineProps({
	triggerIcon: {type: [String, Array, Object] as PropType<IconProp>, default: 'ellipsis-h'},
	triggerLabel: {type: String, default: undefined},
})

defineEmits<{
	'close': []
}>()

defineSlots<{
	'trigger': (props: {
		close: () => void,
		toggleOpen: () => void, 
		open: boolean
	}) => void,
	'default': (props: {close: () => void}) => void
}>()

const dropdown = ref<HTMLElement | null>(null)
</script>

<style lang="scss" scoped>
.dropdown {
	display: inline-flex;

	> :deep(.popup) {
		// Otherwise the bucket limit input stretches the menu.
		inline-size: min-content;
		min-inline-size: 12rem;
		background-color: var(--scheme-main);
		border-radius: $radius;
		padding-block: .5rem;
		box-shadow: var(--shadow-md);
	}
}

.dropdown-content :deep(.dropdown-divider) {
	background-color: var(--border);
	border: none;
	display: block;
	block-size: 1px;
	margin: 0.5rem 0;
}
</style>
