<script setup lang="ts">
import {computed, useSlots, useId, ref, useAttrs} from 'vue'

import FormInput from '@/components/input/FormInput.vue'

interface Props {
	modelValue?: string | number
	label?: string
	error?: string | null
	id?: string
	disabled?: boolean
	loading?: boolean
	layout?: 'stacked' | 'two-col'
}

const props = withDefaults(defineProps<Props>(), {
	layout: 'stacked',
})
const emit = defineEmits<{
	'update:modelValue': [value: string | number]
}>()

defineOptions({
	inheritAttrs: false,
})

const slots = useSlots()
const generatedId = useId()

const inputId = computed(() => props.id ?? generatedId)
const errorId = computed(() => props.error ? `${inputId.value}-error` : undefined)
const attrs = useAttrs()
const describedBy = computed(() => [attrs['aria-describedby'], errorId.value].filter(Boolean).join(' ') || undefined)
const hasAddon = computed(() => !!slots.addon)

const fieldClasses = computed(() => [
	'field',
	{'has-addons': hasAddon.value},
])

const controlClasses = computed(() => [
	'control',
	{'is-expanded': hasAddon.value},
])

const inputRef = ref<InstanceType<typeof FormInput> | null>(null)
defineExpose({
	get value() {
		return inputRef.value?.value ?? ''
	},
	focus() {
		inputRef.value?.focus()
	},
})
</script>

<template>
	<div :class="fieldClasses">
		<label
			v-if="layout === 'two-col'"
			class="two-col"
		>
			<span>{{ label }}</span>
			<slot :id="inputId" />
		</label>
		<template v-else>
			<label
				v-if="label"
				:for="inputId"
				class="label"
			>
				{{ label }}
			</label>
			<div :class="controlClasses">
				<slot :id="inputId">
					<FormInput
						:id="inputId"
						ref="inputRef"
						v-bind="$attrs"
						:model-value="modelValue"
						:disabled="disabled"
						:loading="loading"
						:aria-invalid="error ? true : undefined"
						:aria-describedby="describedBy"
						@update:modelValue="emit('update:modelValue', $event)"
					/>
				</slot>
			</div>
			<div
				v-if="$slots.addon"
				class="control"
			>
				<slot name="addon" />
			</div>
		</template>
		<p
			v-if="error"
			:id="errorId"
			class="help is-danger"
			role="alert"
		>
			{{ error }}
		</p>
	</div>
</template>

<style lang="scss" scoped>
label.two-col {
	display: flex;
	align-items: center;
	gap: .5rem;
}

label.two-col > span,
label.two-col :deep(input),
label.two-col :deep(.input),
label.two-col :deep(.select),
label.two-col :deep(.timezone-select),
label.two-col :deep(.multiselect) {
	flex: 0 0 50%;
	box-sizing: border-box;
}
</style>
