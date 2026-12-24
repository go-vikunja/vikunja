<template>
	<FormSelect
		v-model.number="priority"
		:disabled="disabled"
		flat
		:aria-label="$t('task.attributes.priority')"
	>
		<option
			v-for="value in PRIORITIES"
			:key="value"
			:value="value"
		>
			{{ $t(PRIORITY_LABELS[value]) }}
		</option>
	</FormSelect>
</template>

<script setup lang="ts">
import FormSelect from '@/components/input/FormSelect.vue'
import {PRIORITIES, PRIORITY_LABELS} from '@/constants/priorities'

withDefaults(defineProps<{
	disabled?: boolean
}>(), {
	disabled: false,
})

const priority = defineModel<number>({
	required: true,
	default: 0,
})

</script>
