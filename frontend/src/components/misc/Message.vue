<template>
	<div
		class="message-wrapper"
		:role="variant === 'danger' ? 'alert' : undefined"
	>
		<div
			class="message"
			:class="variant"
		>
			<slot />
		</div>
	</div>
</template>

<script lang="ts" setup>
withDefaults(defineProps<{
	variant?: 'info' | 'danger' | 'warning' | 'success',
}>(), {
	variant: 'info',
})
</script>

<style lang="scss" scoped>
.message-wrapper {
	border-radius: $radius;
	background: var(--white);
	// Modal dialogs set white text for their dark backdrop
	color: var(--text);
}

.message {
	padding: .75rem 1rem;
	border-radius: $radius;
}

.info {
	border: 1px solid var(--primary);
	background: hsla(var(--primary-hsl), .05);
}

.danger {
	border: 1px solid var(--danger);
	background: hsla(var(--danger-h), var(--danger-s), var(--danger-l), .05);
}

.warning {
	border: 1px solid var(--warning);
	background: hsla(var(--warning-h), var(--warning-s), var(--warning-l), .05);
}

.success {
	border: 1px solid var(--success);
	background: hsla(var(--success-h), var(--success-s), var(--success-l), .05);
}
</style>
