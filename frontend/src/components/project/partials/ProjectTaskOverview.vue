<template>
	<div :aria-label="$t('project.taskOverview.title')">
		<div v-if="overview.data.value" class="task-overview">
			<BaseButton
				v-for="metric in metrics"
				:key="metric.key"
				class="task-overview__item"
				:class="{'has-text-danger': metric.key === 'overdue' && Number(metric.value) > 0}"
				@click="selected = metric.key"
			>
				<strong>{{ metric.value }}</strong>
				<span>{{ $t('project.taskOverview.' + metric.key) }}</span>
			</BaseButton>
		</div>
		<p v-else-if="overview.isError.value" role="status">{{ $t('project.taskOverview.failed') }}</p>
	</div>
	<Modal
		v-if="selected !== null"
		wide
		:aria-label="$t('project.taskOverview.' + selected)"
		@close="selected = null"
	>
		<div class="task-overview__drilldown">
			<h2>{{ $t('project.taskOverview.' + selected) }}</h2>
			<p v-if="tasks.isPending.value" role="status">{{ $t('misc.loading') }}</p>
			<p v-else-if="tasks.isError.value" role="status">{{ $t('project.taskOverview.tasksFailed') }}</p>
			<p v-else-if="!tasks.data.value?.items.length">{{ $t('project.taskOverview.empty') }}</p>
			<ul v-else>
				<li v-for="task in tasks.data.value.items" :key="task.id">
					<RouterLink :to="{name: 'task.detail', params: {id: task.id}}" @click="selected = null">
						{{ task.title }}
					</RouterLink>
					<time v-if="task.due_date" :datetime="task.due_date">{{ formatDate(task.due_date, 'lll') }}</time>
				</li>
			</ul>
			<div v-if="(tasks.data.value?.total_pages ?? 0) > 1" class="task-overview__pagination">
				<XButton variant="secondary" :disabled="page === 1" @click="page--">{{ $t('misc.previous') }}</XButton>
				<span>{{ page }} / {{ tasks.data.value?.total_pages }}</span>
				<XButton variant="secondary" :disabled="page >= (tasks.data.value?.total_pages ?? 0)" @click="page++">{{ $t('misc.next') }}</XButton>
			</div>
		</div>
	</Modal>
</template>

<script setup lang="ts">
import {useQuery} from '@tanstack/vue-query'
import {computed, ref, watch} from 'vue'

import {projectTaskOverviewQuery, tasksQuery} from '@/client/queries/tasks'
import BaseButton from '@/components/base/BaseButton.vue'
import Modal from '@/components/misc/Modal.vue'
import XButton from '@/components/input/Button.vue'
import {formatDate} from '@/helpers/time/formatDate'

type Metric = 'total' | 'done' | 'overdue' | 'dueSoon'
const props = defineProps<{projectId: number}>()
const overview = useQuery(() => projectTaskOverviewQuery(props.projectId))
const selected = ref<Metric | null>(null)
const page = ref(1)
watch(selected, () => { page.value = 1 }, {flush: 'sync'})

const metrics = computed<{key: Metric, value: number | string}[]>(() => {
	const data = overview.data.value
	return data ? [
		{key: 'total', value: data.total},
		{key: 'done', value: data.done + ' / ' + data.total},
		{key: 'overdue', value: data.overdue},
		{key: 'dueSoon', value: data.dueSoon},
	] : []
})
const filter = computed(() => {
	const data = overview.data.value
	switch (selected.value) {
		case 'done': return 'done = true'
		case 'overdue': return data?.asOf ? "done = false && due_date > 0001-01-01 && due_date < '" + data.asOf + "'" : ''
		case 'dueSoon': return data?.asOf && data.dueBefore ? "done = false && due_date >= '" + data.asOf + "' && due_date < '" + data.dueBefore + "'" : ''
		default: return ''
	}
})
const tasks = useQuery(() => ({
	...tasksQuery({
		project: props.projectId,
		params: {
			filter: filter.value,
			filter_timezone: 'UTC',
			per_page: 20,
			sort_by: selected.value === 'overdue' || selected.value === 'dueSoon' ? ['due_date', 'id'] : ['id'],
		},
	}, page.value),
	enabled: selected.value !== null && overview.data.value !== undefined,
}))
</script>

<style scoped lang="scss">
.task-overview {
	display: flex;
	flex-wrap: wrap;
	gap: .5rem;
	margin-block-start: .85rem;
}

.task-overview__item {
	display: inline-flex;
	align-items: baseline;
	gap: .45rem;
	padding: .35rem .65rem;
	border: 1px solid var(--grey-200);
	border-radius: .45rem;
	background: var(--white);
	color: var(--text);
	font-size: .875rem;
	text-align: start;

	&:hover, &:focus-visible {
		border-color: var(--primary);
		color: var(--primary);
	}
}

.task-overview__drilldown h2 {
	font-size: 1.2rem;
	font-weight: 600;
	margin-block-end: .75rem;
}

.task-overview__drilldown li {
	display: flex;
	flex-wrap: wrap;
	justify-content: space-between;
	gap: .25rem .75rem;
	padding-block: .45rem;
	border-block-end: 1px solid var(--grey-200);
	overflow-wrap: anywhere;
}

.task-overview__pagination {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: .5rem;
	margin-block-start: 1rem;
}
</style>
