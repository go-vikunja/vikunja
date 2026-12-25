<script setup lang="ts">
import {computed, ref} from 'vue'
import {useI18n} from 'vue-i18n'
import {useQuery} from '@tanstack/vue-query'
import type {BulkTaskLabelChanges} from '@/client/generated'
import {labelsQuery, sortLabelsAlphabetically} from '@/client/queries/labels'
import type {TaskResponse} from '@/client/queries/tasks'
import FancyCheckbox from '@/components/input/FancyCheckbox.vue'
import Label from '@/components/tasks/partials/Label.vue'

const props = defineProps<{
	tasks: TaskResponse[]
	pending: boolean
}>()
const emit = defineEmits<{apply: [changes: BulkTaskLabelChanges]}>()

const {t} = useI18n({useScope: 'global'})
const {data: labels, isPending: loading, error} = useQuery(labelsQuery())
const search = ref('')
const draft = ref(new Map<number, boolean>())
const counts = computed(() => {
	const counts = new Map<number, number>()
	for (const task of props.tasks) {
		for (const label of task.labels) {
			if (label.id) counts.set(label.id, (counts.get(label.id) ?? 0) + 1)
		}
	}
	return counts
})
const availableLabels = computed(() => {
	const byId = new Map(labels.value?.map(label => [label.id, label]))
	for (const task of props.tasks) {
		for (const label of task.labels) {
			if (!byId.has(label.id)) byId.set(label.id, label)
		}
	}
	return sortLabelsAlphabetically([...byId.values()])
})

const rows = computed(() => {
	const query = search.value.trim().toLocaleLowerCase()
	return availableLabels.value.flatMap(label => {
		if (!label.id || !label.title?.toLocaleLowerCase().includes(query)) return []
		const original = counts.value.get(label.id) ?? 0
		const picked = draft.value.get(label.id)
		const count = picked === undefined ? original : picked ? props.tasks.length : 0
		return [{id: label.id, label, count}]
	})
})

function toggle(id: number, count: number) {
	const original = counts.value.get(id) ?? 0
	const next = count === props.tasks.length ? 0 : props.tasks.length
	const restoreMixed = draft.value.get(id) === false && original > 0 && original < props.tasks.length
	if (next === original || restoreMixed) {
		draft.value.delete(id)
	} else {
		draft.value.set(id, next > 0)
	}
}

function countText(count: number) {
	const total = props.tasks.length
	if (count === 0) return t('task.bulkEdit.labelNone')
	if (count === total) return t('task.bulkEdit.labelAll', {total})
	return t('task.bulkEdit.labelCount', {count, total})
}

function apply() {
	if (props.pending || !draft.value.size) return
	const add: number[] = []
	const remove: number[] = []
	for (const [id, checked] of draft.value) {
		if (checked) add.push(id)
		else remove.push(id)
	}
	emit('apply', {add, remove})
}
</script>

<template>
	<form
		class="bulk-label-checklist"
		@submit.prevent="apply"
	>
		<input
			v-model="search"
			v-focus
			type="search"
			class="input"
			:placeholder="$t('task.bulkEdit.searchLabels')"
			:aria-label="$t('task.bulkEdit.searchLabels')"
		>
		<p
			v-if="loading"
			role="status"
		>
			{{ $t('misc.loading') }}
		</p>
		<p
			v-else-if="error"
			role="alert"
		>
			{{ error.message }}
		</p>
		<p
			v-else-if="!rows.length"
			role="status"
		>
			{{ $t('filters.noResults') }}
		</p>
		<div
			v-else
			class="bulk-label-checklist__rows"
		>
			<FancyCheckbox
				v-for="row in rows"
				:key="row.id"
				class="bulk-label-checklist__row"
				:model-value="row.count === tasks.length"
				:indeterminate="row.count > 0 && row.count < tasks.length"
				:disabled="pending"
				@update:modelValue="toggle(row.id, row.count)"
			>
				<Label :label="row.label" />
				<span class="bulk-label-checklist__count">
					{{ countText(row.count) }}
				</span>
			</FancyCheckbox>
		</div>
		<XButton
			type="submit"
			:disabled="!draft.size || pending"
			:loading="pending"
		>
			{{ $t('task.bulkEdit.apply') }}
		</XButton>
	</form>
</template>

<style lang="scss" scoped>
.bulk-label-checklist {
	display: grid;
	gap: .75rem;
	inline-size: min(20rem, 75vw);
}

.bulk-label-checklist__rows {
	max-block-size: min(18rem, 40dvh);
	overflow-y: auto;
}

.bulk-label-checklist__row {
	display: block;
	padding: 0;

	:deep(.base-checkbox__label) {
		display: flex;
		align-items: center;
		padding: .375rem;
	}

	:deep(.fancy-checkbox__content) {
		display: flex;
		align-items: center;
		gap: .5rem;
		flex: 1;
		min-inline-size: 0;
	}

	.tag {
		max-inline-size: 65%;
		block-size: auto;
		overflow-wrap: anywhere;
		white-space: normal;
	}
}

.bulk-label-checklist__count {
	margin-inline-start: auto;
	white-space: nowrap;
	font-size: .875rem;
	font-variant-numeric: tabular-nums;
}
</style>
