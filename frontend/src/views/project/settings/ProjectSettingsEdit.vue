<template>
	<CreateEdit
		v-model:loading="loadingModel"
		:title="$t('project.edit.header')"
		primary-icon=""
		:primary-label="$t('misc.save')"
		:primary-disabled="Boolean(loadError) || Boolean(planningError)"
		:tertiary="project.max_permission === PERMISSIONS.ADMIN ? $t('misc.delete') : undefined"
		@primary="save"
		@tertiary="$router.push({ name: 'project.settings.delete', params: { projectId } })"
	>
		<ErrorMessage v-if="loadError" />
		<template v-else>
			<FormField
				v-if="project.max_permission === PERMISSIONS.ADMIN"
				:label="$t('menu.share')"
			>
				<BaseButton :to="{name: 'project.settings.share', params: {projectId}}">
					<Icon icon="share-alt" />
					{{ $t('menu.share') }}
				</BaseButton>
			</FormField>
			<FormField
				id="title"
				v-model="project.title"
				v-focus
				:label="$t('project.title')"
				:disabled="isLoading"
				:placeholder="$t('project.edit.titlePlaceholder')"
				type="text"
				@keyup.enter="save"
			/>
			<FormField :label="$t('project.parent')">
				<ProjectSearch
					:model-value="parentProject"
					@update:modelValue="setParentProject"
				/>
			</FormField>
			<FormField :label="$t('project.edit.description')">
				<Editor
					id="projectdescription"
					v-model="project.description"
					:class="{ 'disabled': isLoading}"
					:disabled="isLoading"
					:placeholder="$t('project.edit.descriptionPlaceholder')"
				/>
			</FormField>

			<fieldset v-if="project.id > 0" class="mb-4">
				<legend class="label">{{ $t('project.planning.title') }}</legend>
				<div class="columns">
					<div v-for="field in planningFields" :key="field.key" class="column">
						<span class="label">{{ $t(field.label) }}</span>
						<Datepicker
							:model-value="project[field.key] ?? null"
							:choose-date-label="$t(field.label)"
							:title="$t(field.label)"
							:disabled="isLoading || isSaving"
							@update:model-value="setPlanningDate(field.key, $event)"
						/>
					</div>
				</div>
				<p v-if="planningError" class="help is-danger" role="alert">{{ planningError }}</p>
			</fieldset>

			<div class="columns">
				<div class="column">
					<FormField
						id="identifier"
						v-model="project.identifier"
						v-tooltip="$t('project.edit.identifierTooltip')"
						:label="$t('project.edit.identifier')"
						:disabled="isLoading"
						:placeholder="$t('project.edit.identifierPlaceholder')"
						type="text"
						maxlength="64"
						@keyup.enter="save"
					/>
				</div>

				<div class="column">
					<FormField :label="$t('project.edit.color')">
						<ColorPicker v-model="project.hex_color" />
					</FormField>
				</div>
			</div>
		</template>
	</CreateEdit>
</template>

<script setup lang="ts">
import {computed, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'

import Editor from '@/components/input/AsyncEditor'
import ColorPicker from '@/components/input/ColorPicker.vue'
import Datepicker from '@/components/input/Datepicker.vue'
import CreateEdit from '@/components/misc/CreateEdit.vue'
import FormField from '@/components/input/FormField.vue'
import ProjectSearch from '@/components/tasks/partials/ProjectSearch.vue'
import ErrorMessage from '@/components/misc/Error.vue'
import BaseButton from '@/components/base/BaseButton.vue'

import type {ProjectResponse} from '@/client/queries/projects'
import {useUpdateProjectMutation} from '@/client/queries/projects'

import {useBaseStore} from '@/stores/base'
import {useProjects} from '@/composables/useProjects'
import {useProject} from '@/composables/useProject'
import {useGoBack} from '@/composables/useGoBack'

import {useTitle} from '@/composables/useTitle'
import {PERMISSIONS} from '@/constants/permissions'

const props = defineProps<{
	projectId: number,
}>()

defineOptions({name: 'ProjectSettingEdit'})

const goBack = useGoBack()
const projectList = useProjects()

const {t} = useI18n({useScope: 'global'})

const {project, isLoaded, isLoading, error: loadError} = useProject(() => props.projectId)
const updateProject = useUpdateProjectMutation(t('project.edit.success'))

const parentProject = ref<ProjectResponse | null>(null)
const parentProjectChanged = ref(false)
const isSaving = ref(false)
const planningChanged = ref(false)
const planningFields = [
	{key: 'start_date', label: 'project.planning.start'},
	{key: 'end_date', label: 'project.planning.end'},
	{key: 'due_date', label: 'project.planning.due'},
] as const

watch(() => props.projectId, () => {
	planningChanged.value = false
})

function setPlanningDate(key: typeof planningFields[number]['key'], date: Date | null) {
	project.value[key] = date?.toISOString() ?? null
	planningChanged.value = true
}

const planningError = computed(() => {
	const {start_date: start, end_date: end, due_date: due} = project.value
	if (!planningChanged.value || !start) {
		return ''
	}
	if (end && Date.parse(end) < Date.parse(start)) {
		return t('project.planning.endBeforeStart')
	}
	if (due && Date.parse(due) < Date.parse(start)) {
		return t('project.planning.dueBeforeStart')
	}
	return ''
})

const loadingModel = computed({
	get: () => isSaving.value || isLoading.value,
	set(value: boolean) {
		isSaving.value = value
	},
})
watch(
	() => [
		props.projectId,
		project.value.id,
		projectList.projects[project.value.parent_project_id],
	] as const,
	([projectId, loadedProjectId, parent], previous) => {
		if (projectId !== previous?.[0] || projectId !== loadedProjectId) {
			parentProjectChanged.value = false
			parentProject.value = null
		}
		if (projectId !== loadedProjectId) {
			return
		}
		if (!parentProjectChanged.value) {
			parentProject.value = parent ?? null
		}
	},
	{immediate: true},
)

function setParentProject(parent: ProjectResponse | null) {
	parentProject.value = parent
	parentProjectChanged.value = true
}

useTitle(() => project.value.title ? t('project.edit.title', {project: project.value.title}) : '')

async function save() {
	if (isSaving.value || !isLoaded.value || planningError.value) {
		return
	}

	isSaving.value = true

	try {
		if (parentProjectChanged.value) {
			project.value.parent_project_id = parentProject.value?.id ?? 0
		}
		const updatedProject = await updateProject.mutateAsync({
			...project.value,
			update_planning_dates: planningChanged.value,
		})
		planningChanged.value = false
		useBaseStore().setCurrentProject(updatedProject)
		goBack()
	} finally {
		isSaving.value = false
	}
}
</script>
