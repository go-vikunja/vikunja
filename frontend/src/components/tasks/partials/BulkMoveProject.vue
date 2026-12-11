<template>
	<div class="bulk-edit-bar__form">
		<ProjectSearch
			v-if="target === null"
			:filter="project => project.id !== sourceProjectId"
			@update:modelValue="chooseTarget"
		/>
		<p
			v-else-if="isPending"
			role="status"
		>
			{{ $t('misc.loading') }}
		</p>
		<form
			v-else
			class="bulk-edit-bar__form"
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
						<option value="">
							{{ $t('project.kanban.defaultBucket') }}
						</option>
						<template v-if="groups.length === 1">
							<option
								v-for="bucket in groups[0].buckets"
								:key="bucket.id"
								:value="String(bucket.id)"
							>
								{{ bucket.title }}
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
									{{ bucket.title }}
								</option>
							</optgroup>
						</template>
					</select>
				</div>
			</div>
			<div class="bulk-move__actions">
				<XButton
					variant="secondary"
					@click="target = null"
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
import {useQueries, useQuery} from '@tanstack/vue-query'

import ProjectSearch from '@/components/tasks/partials/ProjectSearch.vue'

import {bucketsQuery} from '@/client/queries/kanban'
import {projectQuery, type ProjectResponse} from '@/client/queries/projects'

const props = defineProps<{
	sourceProjectId: number,
	pending: boolean,
	// Resolves to whether the move happened.
	move: (projectId: number, bucketId?: number) => Promise<boolean>,
}>()

// ProjectSearch re-emits one mutated object, so copy what is needed.
const target = ref<{id: number, title: string} | null>(null)
const targetId = computed(() => target.value?.id ?? null)
const bucketId = ref('')
const selectId = useId()
const select = useTemplateRef<HTMLSelectElement>('select')

const {data: project, isPending} = useQuery(computed(() => projectQuery(targetId.value ?? 0)))

const manualViews = computed(() => (project.value?.views ?? []).filter(view =>
	view.view_kind === 'kanban' && view.bucket_configuration_mode === 'manual'))

const bucketResults = useQueries({
	queries: computed(() => manualViews.value.map(view => bucketsQuery(targetId.value ?? 0, view.id ?? 0))),
})

const groups = computed(() => manualViews.value
	.map((view, index) => ({
		view,
		buckets: (bucketResults.value[index]?.data ?? []).filter(bucket => bucket.id !== undefined),
	}))
	.filter(group => group.buckets.length > 0))

function chooseTarget(chosen: ProjectResponse | null) {
	bucketId.value = ''
	target.value = chosen && {id: chosen.id, title: chosen.title}
}

// A failed project load (isPending false, no data) still shows the form so the default move works.
watch(() => [targetId.value, isPending.value] as const, async ([id, loading]) => {
	if (id === null || loading) {
		return
	}
	if (project.value && manualViews.value.length === 0) {
		if (!await props.move(id)) {
			target.value = null
		}
		return
	}
	await nextTick()
	select.value?.focus()
}, {flush: 'post'})

function submit() {
	if (target.value === null || props.pending) {
		return
	}
	return props.move(target.value.id, bucketId.value === '' ? undefined : Number(bucketId.value))
}
</script>

<style lang="scss" scoped>
.bulk-move__actions {
	display: flex;
	justify-content: space-between;
	gap: .5rem;
}
</style>
