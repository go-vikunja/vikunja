<template>
	<th :aria-sort="ARIA_SORT[order]">
		{{ label }}
		<BaseButton
			:aria-label="$t('project.table.sortBy', {column: label})"
			@click="emit('sort', $event)"
		>
			<Icon
				:icon="order === 'none' ? 'sort' : 'sort-up'"
				:rotation="order === 'desc' ? 180 : undefined"
				class="sort__icon"
			/>
		</BaseButton>
	</th>
</template>

<script setup lang="ts">
import BaseButton from '@/components/base/BaseButton.vue'
import type {SortOrder} from '@/composables/useTableSort'

withDefaults(defineProps<{
	label: string
	order?: SortOrder | 'none'
}>(), {
	order: 'none',
})

const emit = defineEmits<{
	sort: [event: MouseEvent]
}>()

const ARIA_SORT = {
	asc: 'ascending',
	desc: 'descending',
	none: undefined,
} as const
</script>

<style lang="scss" scoped>
.sort__icon {
	color: var(--grey-400);
}
</style>
