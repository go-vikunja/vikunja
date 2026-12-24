<template>
	<Modal
		:overflow="true"
		:wide="wide"
		:aria-label="title"
		@close="goBack()"
	>
		<Card
			:title="title"
			:shadow="false"
			:padding="false"
			class="has-text-start"
			:loading="loading"
			:show-close="true"
			@close="goBack()"
		>
			<div class="p-4">
				<slot />
			</div>

			<template #footer>
				<slot name="footer">
					<XButton
						v-if="tertiary !== ''"
						:shadow="false"
						variant="tertiary"
						@click.prevent.stop="$emit('tertiary', $event)"
					>
						{{ tertiary }}
					</XButton>
					<XButton
						variant="secondary"
						@click.prevent.stop="goBack()"
					>
						{{ $t('misc.cancel') }}
					</XButton>
					<XButton
						v-if="hasPrimaryAction"
						variant="primary"
						:icon="primaryIcon || undefined"
						:disabled="primaryDisabled"
						class="mis-2"
						:loading="loading"
						@click.prevent.stop="primary"
					>
						{{ primaryLabel || $t('misc.create') }}
					</XButton>
				</slot>
			</template>
		</Card>
	</Modal>
</template>

<script setup lang="ts">
import type {IconProp} from '@fortawesome/fontawesome-svg-core'

import type {PropType} from 'vue'

import {useGoBack} from '@/composables/useGoBack'

const props = defineProps({
	title: {type: String, required: true},
	primaryLabel: {type: String, default: ''},
	primaryIcon: {type: [String, Array, Object] as PropType<IconProp | ''>, default: 'plus'},
	primaryDisabled: {type: Boolean, default: false},
	hasPrimaryAction: {type: Boolean, default: true},
	tertiary: {type: String, default: ''},
	wide: {type: Boolean, default: false},
	loading: {type: Boolean, default: false},
})

const emit = defineEmits<{
	'primary': [event: MouseEvent],
	'tertiary': [event: MouseEvent],
}>()

const goBack = useGoBack()

function primary(event: MouseEvent) {
	if (!props.loading) {
		emit('primary', event)
	}
}
</script>
