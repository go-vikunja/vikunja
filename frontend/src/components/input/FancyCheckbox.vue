<template>
	<div
		v-cy="'checkbox'"
		class="base-checkbox fancy-checkbox"
		:class="{
			'is-disabled': disabled,
			'is-block': isBlock,
		}"
	>
		<label class="base-checkbox__label">
			<input
				type="checkbox"
				class="is-sr-only"
				:checked="modelValue"
				:indeterminate="indeterminate"
				:disabled="disabled || undefined"
				:aria-label="ariaLabel"
				@change="emit('update:modelValue', ($event.target as HTMLInputElement).checked)"
			>
			<CheckboxIcon
				class="fancy-checkbox__icon"
				:aria-hidden="Boolean(ariaLabel || $slots.default)"
			/>
			<span
				v-if="$slots.default"
				class="fancy-checkbox__content"
			>
				<slot />
			</span>
		</label>
	</div>
</template>

<script setup lang="ts">
import CheckboxIcon from '@/assets/checkbox.svg?component'

withDefaults(defineProps<{
	modelValue: boolean,
	indeterminate?: boolean,
	disabled?: boolean,
	isBlock?: boolean,
	ariaLabel?: string,
}>(), {
	disabled: false,
	isBlock: false,
	ariaLabel: undefined,
})

const emit = defineEmits<{
	'update:modelValue': [value: boolean]
}>()
</script>

<style lang="scss" scoped>
.base-checkbox__label {
	cursor: pointer;
	user-select: none;
	-webkit-tap-highlight-color: transparent;
	display: inline-flex;
}

.base-checkbox:has(input:disabled) .base-checkbox__label {
	cursor: not-allowed;
	pointer-events: none;
}

.fancy-checkbox {
  display: inline-block;
  padding-inline-end: 5px;
  padding-block-start: 3px;

	&.is-block {
		display: block;
		margin: .5rem .2rem;
	}
}

.fancy-checkbox__content {
	font-size: 0.8rem;
	vertical-align: top;
	padding-inline-start: .5rem;
}

.fancy-checkbox__icon:deep() {
	position: relative;
	z-index: 1;
	stroke: var(--stroke-color, #c8ccd4);
	transform: translate3d(0, 0, 0);
	transition: all 0.2s ease;

	path,
	polyline {
		transition: all 0.2s linear, color 0.2s ease;
	}
}

.fancy-checkbox:hover input:not(:disabled) + .fancy-checkbox__icon,
.fancy-checkbox input:is(:checked, :indeterminate) + .fancy-checkbox__icon {
	--stroke-color: var(--primary);
}

.fancy-checkbox input:focus-visible + .fancy-checkbox__icon {
	border-radius: 4px;
	@include focus-ring;
}

@supports not selector(:focus-visible) {
	.fancy-checkbox input:focus + .fancy-checkbox__icon {
		border-radius: 4px;
		@include focus-ring;
	}
}
</style>

<style lang="scss">
// Since css-has-pseudo doesn't work with deep classes,
// the following rules can't be scoped

.fancy-checkbox :not(input:checked) + .fancy-checkbox__icon {
	path {
		transition-delay: 0.05s;
	}
}

.fancy-checkbox__dash {
	display: none;
}

.fancy-checkbox input:indeterminate + .fancy-checkbox__icon .fancy-checkbox__dash {
	display: inline;
}

.fancy-checkbox input:checked:not(:indeterminate) + .fancy-checkbox__icon {
	path {
		stroke-dashoffset: 60;
	}

	polyline {
		stroke-dashoffset: 42;
		transition-delay: 0.15s;
	}
}
</style>
