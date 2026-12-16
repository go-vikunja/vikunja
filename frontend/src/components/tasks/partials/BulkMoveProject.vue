<template>
	<div class="bulk-edit-bar__form">
		<ProjectSearch
			v-if="target === undefined"
			v-focus
			select-placeholder=""
			:filter="project => project.id !== sourceProjectId"
			@update:modelValue="chooseTarget"
		/>
		<form
			v-else
			class="bulk-move__form"
			@submit.prevent="submit"
		>
			<p class="has-text-weight-bold">
				{{ target.title }}
			</p>
			<div class="field">
				<label
					class="label"
					:for="selectId"
				>
					{{ $t('task.bulkEdit.bucket') }}
				</label>
				<div class="select is-fullwidth">
					<select
						:id="selectId"
						ref="select"
						v-model="bucketId"
					>
						<template v-if="groups.length === 1">
							<option
								v-for="bucket in groups[0].buckets"
								:key="bucket.id"
								:value="String(bucket.id)"
							>
								{{ bucket.label }}
							</option>
						</template>
						<template v-else>
							<optgroup
								v-for="group in groups"
								:key="group.view.id"
								:label="group.view.title"
							>
								<option
									v-for="bucket in group.buckets"
									:key="bucket.id"
									:value="String(bucket.id)"
								>
									{{ bucket.label }}
								</option>
							</optgroup>
						</template>
					</select>
				</div>
			</div>
			<div class="bulk-move__actions">
				<XButton
					variant="secondary"
					@click="targetId = null"
				>
					{{ $t('task.bulkEdit.chooseAnotherProject') }}
				</XButton>
				<XButton
					type="submit"
					:loading="pending"
				>
					{{ $t('task.detail.actions.moveProject') }}
				</XButton>
			</div>
		</form>
	</div>
</template>

<script setup lang="ts">
import {computed, nextTick, ref, useId, useTemplateRef, watch} from 'vue'
import {useQueries} from '@tanstack/vue-query'
import {useI18n} from 'vue-i18n'

import ProjectSearch from '@/components/tasks/partials/ProjectSearch.vue'

import {bucketsQuery} from '@/client/queries/kanban'
import type {ProjectResponse} from '@/client/queries/projects'
import {useProjects} from '@/composables/useProjects'

const props = defineProps<{
	sourceProjectId: number,
	pending: boolean,
	move: (projectId: number, bucketId?: number) => Promise<boolean>,
}>()

const {t} = useI18n({useScope: 'global'})
const projectList = useProjects()
const targetId = ref<number | null>(null)
const target = computed<ProjectResponse | undefined>(() =>
	targetId.value === null ? undefined : projectList.projects[targetId.value])
const bucketId = ref('')
const selectId = useId()
const select = useTemplateRef<HTMLSelectElement>('select')

const manualViews = computed(() => (target.value?.views ?? []).filter(view =>
	view.view_kind === 'kanban' && view.bucket_configuration_mode === 'manual'))

const bucketResults = useQueries({
	queries: computed(() => manualViews.value.map(view => bucketsQuery(targetId.value ?? 0, view.id ?? 0))),
})

const groups = computed(() => manualViews.value
	.map((view, index) => {
		const buckets = (bucketResults.value[index]?.data ?? []).filter(bucket => bucket.id !== undefined)
		// Same fallback as the API's getDefaultBucketID.
		const defaultBucketId = view.default_bucket_id || buckets[0]?.id
		return {
			view,
			defaultBucketId,
			buckets: buckets.map(bucket => ({
				id: bucket.id,
				label: bucket.id === defaultBucketId
					? t('task.bulkEdit.defaultBucket', {title: bucket.title})
					: bucket.title,
			})),
		}
	})
	.filter(group => group.buckets.length > 0))

// Waits for the first view's buckets so a faster later view can't win.
const preselectedBucketId = computed(() => groups.value[0]?.view.id === manualViews.value[0]?.id
	? groups.value[0]?.defaultBucketId
	: undefined)

watch(preselectedBucketId, id => {
	if (id !== undefined && bucketId.value === '') {
		bucketId.value = String(id)
	}
}, {immediate: true})

function chooseTarget(chosen: ProjectResponse | null) {
	bucketId.value = ''
	targetId.value = chosen?.id ?? null
}

watch(targetId, async id => {
	if (id === null) {
		return
	}
	if (manualViews.value.length === 0) {
		if (!await props.move(id)) {
			targetId.value = null
		}
		return
	}
	await nextTick()
	select.value?.focus()
}, {flush: 'post'})

function submit() {
	if (targetId.value === null || props.pending) {
		return
	}
	const bucket = Number(bucketId.value)
	// The untouched default sends no bucket_id, so each kanban view keeps using its own default.
	return props.move(targetId.value, bucket === 0 || bucket === preselectedBucketId.value ? undefined : bucket)
}
</script>

<style lang="scss" scoped>
.bulk-move__form {
	display: flex;
	flex-direction: column;
	gap: .75rem;
}

.bulk-move__actions {
	display: flex;
	justify-content: space-between;
	gap: .5rem;
}
</style>
