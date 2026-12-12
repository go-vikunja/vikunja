<template>
	<div class="mbs-2 mbe-4">
		<p v-if="history.isPending.value" role="status">{{ $t('misc.loading') }}</p>
		<p v-else-if="history.isError.value" class="help is-danger" role="alert">{{ $t('task.detail.actions.worklogs.history.loadError') }}</p>
		<p v-else-if="!history.data.value?.items.length">{{ $t('task.detail.actions.worklogs.history.empty') }}</p>
		<ul v-else>
			<li v-for="revision in history.data.value.items" :key="revision.id" class="mbe-2">
				<strong>{{ $t('task.detail.actions.worklogs.history.editedBy', {
					user: revision.editor_username || '#' + revision.editor_id,
					date: formatDateLong(revision.created),
				}) }}</strong>
				<div v-if="revision.previous_work_date !== revision.work_date">
					{{ $t('task.detail.actions.worklogs.history.date', {before: revision.previous_work_date?.slice(0, 10), after: revision.work_date?.slice(0, 10)}) }}
				</div>
				<div v-if="revision.previous_minutes !== revision.minutes">
					{{ $t('task.detail.actions.worklogs.history.duration', {before: revision.previous_minutes, after: revision.minutes}) }}
				</div>
				<div v-if="revision.previous_comment !== revision.comment">
					{{ $t('task.detail.actions.worklogs.history.note', {before: revision.previous_comment || '—', after: revision.comment || '—'}) }}
				</div>
			</li>
		</ul>
		<PaginationEmit
			v-if="(history.data.value?.total_pages ?? 0) > 1"
			:total-pages="history.data.value?.total_pages ?? 0"
			:current-page="page"
			@pageChanged="page = $event"
		/>
	</div>
</template>

<script setup lang="ts">
import {ref} from 'vue'
import PaginationEmit from '@/components/misc/PaginationEmit.vue'
import {useWorklogHistory} from '@/client/queries/worklogs'
import {formatDateLong} from '@/helpers/time/formatDate'

const props = defineProps<{entryId: number}>()
const page = ref(1)
const history = useWorklogHistory(() => props.entryId, page)
</script>
