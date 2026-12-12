<template>
	<div
		v-cy="'showTasks'"
		class="is-max-width-desktop has-text-start"
	>
		<h2 class="mbe-2 title">
			{{ pageTitle }}
		</h2>
		<Message
			v-if="filteredLabels.length > 0"
			class="label-filter-info mbe-2"
		>
			<i18n-t
				keypath="task.show.filterByLabel"
				tag="span"
				class="filter-label-text"
			>
				<template #label>
					<XLabel
						v-for="label in filteredLabels"
						:key="label.id"
						:label="label"
					/>
				</template>
			</i18n-t>
			<BaseButton
				v-tooltip="$t('task.show.clearLabelFilter')"
				class="clear-filter-button"
				:aria-label="$t('task.show.clearLabelFilter')"
				@click="clearLabelFilter"
			>
				<Icon icon="times" />
			</BaseButton>
		</Message>
		<Message
			v-if="savedFilterIgnored"
			class="mbe-2"
		>
			{{ $t('task.show.savedFilterIgnored') }}
		</Message>
		<p
			v-if="!showAll"
			class="show-tasks-options"
		>
			<DatepickerWithRange
				:model-value="{dateFrom: dateFrom ?? null, dateTo: dateTo ?? null}"
				@update:modelValue="setDate"
			>
				<template #trigger="{toggle}">
					<XButton
						variant="primary"
						:shadow="false"
						class="mbe-2"
						@click.prevent.stop="toggle()"
					>
						{{ $t('task.show.select') }}
					</XButton>
				</template>
			</DatepickerWithRange>
			<FancyCheckbox
				:model-value="showNulls"
				class="mie-2"
				@update:modelValue="setShowNulls"
			>
				{{ $t('task.show.noDates') }}
			</FancyCheckbox>
			<FancyCheckbox
				:model-value="showOverdue"
				@update:modelValue="setShowOverdue"
			>
				{{ $t('task.show.overdue') }}
			</FancyCheckbox>
		</p>
		<template v-if="!loading && !hasTasks && showNothingToDo">
			<h3 class="has-text-centered mbs-6">
				{{ $t('task.show.noTasks') }}
			</h3>
			<img class="empty-kty-logo" src="/images/kty-logo.svg" alt="开天眼" />
		</template>

		<Card
			v-if="hasTasks"
			:padding="false"
			class="has-overflow"
			:has-content="false"
			:loading="loading"
		>
			<div
				v-for="group in taskGroups"
				:key="group.kind"
				:class="{'urgent-task-group': group.kind === 'urgent'}"
			>
				<h3
					v-if="group.kind === 'urgent'"
					:id="urgentHeadingId"
					class="urgent-task-heading"
				>
					<Icon
						icon="exclamation-circle"
						aria-hidden="true"
					/>
					{{ $t('task.show.urgentTasks') }}
					<span class="urgent-task-count">{{ group.tasks.length }}</span>
				</h3>
				<ul
					class="tasks"
					:aria-labelledby="group.kind === 'urgent' ? urgentHeadingId : undefined"
				>
					<li
						v-for="task in group.tasks"
						:key="task.id"
					>
						<SingleTaskInProject
							:show-project="true"
							:the-task="task"
							:show-priority="group.kind === 'urgent'"
							:can-mark-as-done="(projectList.projects[task.project_id]?.max_permission ?? 0) > PERMISSIONS.READ"
							@taskUpdated="updateTasks"
						/>
					</li>
				</ul>
			</div>
		</Card>
		<div
			v-else
			:class="{ 'is-loading': showLoading}"
			class="spinner"
		/>
	</div>
</template>

<script setup lang="ts">
import {computed, ref, useId, watch, watchEffect} from 'vue'
import {useQuery} from '@tanstack/vue-query'
import {useRoute, useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'

import {formatDate} from '@/helpers/time/formatDate'
import {setTitle} from '@/helpers/setTitle'

import BaseButton from '@/components/base/BaseButton.vue'
import Icon from '@/components/misc/Icon'
import Message from '@/components/misc/Message.vue'
import FancyCheckbox from '@/components/input/FancyCheckbox.vue'
import SingleTaskInProject from '@/components/tasks/partials/SingleTaskInProject.vue'
import DatepickerWithRange from '@/components/date/DatepickerWithRange.vue'
import XLabel from '@/components/tasks/partials/Label.vue'
import {DATE_RANGES} from '@/components/date/dateRanges'
import {useAuthStore} from '@/stores/auth'
import {useProjects} from '@/composables/useProjects'
import {useLabels} from '@/composables/useLabels'
import {allTasksQuery, type TaskFilterParams, type TaskScope} from '@/client/queries/tasks'
import {useTasks} from '@/composables/useTasks'
import {useDelayedLoading} from '@/composables/useDelayedLoading'
import {isUrgentPriority, PRIORITIES} from '@/constants/priorities'
import {PERMISSIONS} from '@/constants/permissions'

const props = withDefaults(defineProps<{
	dateFrom?: Date | string,
	dateTo?: Date | string,
	showNulls?: boolean,
	showOverdue?: boolean,
	labelIds?: string[],
	assignedToMe?: boolean,
}>(), {
	showNulls: false,
	showOverdue: false,
	dateFrom: undefined,
	dateTo: undefined,
	labelIds: undefined,
	assignedToMe: false,
})

const emit = defineEmits<{
	'tasksLoaded': [loaded: true],
	'clearLabelFilter': [],
}>()

const authStore = useAuthStore()
const projectList = useProjects()
const {getLabelById} = useLabels()

const route = useRoute()
const router = useRouter()
const {t} = useI18n({useScope: 'global'})

const taskScope = ref<TaskScope | null>(null)
const taskQuery = useTasks(
	() => taskScope.value ?? {},
	{enabled: () => authStore.authenticated && taskScope.value !== null},
)
const urgentHeadingId = useId()
const hasMoreTasks = computed(() => taskQuery.totalPages.value > 1)
const urgentQuery = useQuery(computed(() => {
	const scope = taskScope.value
	const params = scope?.params
	return {
		...allTasksQuery({
			...scope,
			params: {...params, filter: [params?.filter, 'priority >= ' + PRIORITIES.URGENT].filter(Boolean).join(' && ')},
		}),
		// A complete first page already contains every urgent task; only search
		// beyond it when the existing overview query was capped.
		enabled: authStore.authenticated && scope !== null && hasMoreTasks.value,
	}
}))
const taskGroups = computed(() => {
	const tasks = taskQuery.tasks.value
	const urgentSource = hasMoreTasks.value ? urgentQuery.data.value ?? tasks : tasks
	// The API can include null priority when "show tasks without date" is on.
	const urgent = urgentSource.filter(task => !task.done && isUrgentPriority(task.priority))
	return [
		{kind: 'urgent', tasks: urgent},
		{kind: 'standard', tasks: tasks.filter(task => !isUrgentPriority(task.priority))},
	].filter(group => group.tasks.length > 0)
})
const showNothingToDo = ref(false)


setTimeout(() => showNothingToDo.value = true, 100)

const showAll = computed(() => typeof props.dateFrom === 'undefined' || typeof props.dateTo === 'undefined')

const filteredLabels = computed(() => {
	if (!props.labelIds || props.labelIds.length === 0) {
		return []
	}
	return props.labelIds
		.map(id => getLabelById(Number(id)))
		.filter(label => label !== null && label !== undefined)
})

const savedFilterIgnored = computed(() => {
	return filteredLabels.value.length > 0
		&& filterIdUsedOnOverview.value
		&& typeof projectList.projects[filterIdUsedOnOverview.value] !== 'undefined'
})

const pageTitle = computed(() => {
	// We need to define "key" because it is the first parameter in the array and we need the second
	const predefinedRange = Object.entries(DATE_RANGES)
		.find(([, value]) => props.dateFrom === value[0] && props.dateTo === value[1])
		?.[0]
	if (typeof predefinedRange !== 'undefined') {
		return t(`input.datepickerRange.ranges.${predefinedRange}`)
	}

	return showAll.value
		? t('task.show.titleCurrent')
		: t('task.show.fromuntil', {
			from: formatDate(props.dateFrom, 'LL'),
			until: formatDate(props.dateTo, 'LL'),
		})
})
const hasTasks = computed(() => taskGroups.value.length > 0)
const userAuthenticated = computed(() => authStore.authenticated)
const loading = computed(() => taskQuery.isFetching.value || urgentQuery.isFetching.value)
const showLoading = useDelayedLoading(loading)
const filterIdUsedOnOverview = computed(() => authStore.settings?.frontend_settings?.filter_id_used_on_overview)

interface dateStrings {
	dateFrom: Date | string | null,
	dateTo: Date | string | null,
}

function setDate(dates: dateStrings) {
	const from = dates.dateFrom ?? props.dateFrom
	const to = dates.dateTo ?? props.dateTo
	router.push({
		name: route.name as string,
		query: {
			from: from instanceof Date ? from.toISOString() : from,
			to: to instanceof Date ? to.toISOString() : to,
			showOverdue: props.showOverdue ? 'true' : 'false',
			showNulls: props.showNulls ? 'true' : 'false',
		},
	})
}

function setShowOverdue(show: boolean) {
	router.push({
		name: route.name as string,
		query: {
			...route.query,
			showOverdue: show ? 'true' : 'false',
		},
	})
}

function setShowNulls(show: boolean) {
	router.push({
		name: route.name as string,
		query: {
			...route.query,
			showNulls: show ? 'true' : 'false',
		},
	})
}

function clearLabelFilter() {
	emit('clearLabelFilter')
}

async function loadPendingTasks(from: Date|string|undefined, to: Date|string|undefined, filterId: number | null | undefined) {
	// FIXME: HACK! This should never happen.
	// Since this route is authentication only, users would get an error message if they access the page unauthenticated.
	// Since this component is mounted as the home page before unauthenticated users get redirected
	// to the login page, they will almost always see the error message.
	if (!userAuthenticated.value) {
		return
	}

	// Fail closed on the personal overview until the authenticated username is available.
	if (props.assignedToMe && !authStore.info?.username) {
		taskScope.value = null
		return
	}

	const params: TaskFilterParams = {
		sort_by: ['due_date', 'id'],
		order_by: ['asc', 'desc'],
		// On Home, list only explicitly assigned tasks; project access alone is not assignment.
		filter: props.assignedToMe && authStore.info?.username
			? 'done = false && assignees = ' + JSON.stringify(authStore.info.username)
			: 'done = false',
		filter_include_nulls: props.showNulls,
		q: '',
		expand: ['comment_count', 'is_unread'],
	}

	if (!showAll.value) {

		params.filter += ` && due_date < '${to instanceof Date ? to.toISOString() : to}'`

		// NOTE: Ideally we could also show tasks with a start or end date in the specified range, but the api
		//       is not capable (yet) of combining multiple filters with 'and' and 'or'.

		if (!props.showOverdue) {
			params.filter += ` && due_date > '${from instanceof Date ? from.toISOString() : from}'`
		}
	}

	// Add label filtering
	if (props.labelIds && props.labelIds.length > 0) {
		const labelFilter = `labels in ${props.labelIds.join(', ')}`
		params.filter += params.filter ? ` && ${labelFilter}` : labelFilter
	}

	let projectId = null
	if (showAll.value && filterId && typeof projectList.projects[filterId] !== 'undefined'
		&& (!props.labelIds || props.labelIds.length === 0)) {
		projectId = filterId
	}

	taskScope.value = {project: projectId, params: {...params, filter_timezone: authStore.settings.timezone}}
}

watch(taskQuery.data, data => { if (data) emit('tasksLoaded', true) })

function updateTasks() {
	return Promise.all([
		taskQuery.refetch(),
		...(hasMoreTasks.value ? [urgentQuery.refetch()] : []),
	])
}

// Keep sidebar setting changes from reloading tasks.
watch(
	[
		() => props.dateFrom,
		() => props.dateTo,
		filterIdUsedOnOverview,
		() => props.showOverdue,
		() => props.showNulls,
		() => props.labelIds,
		() => props.assignedToMe,
		() => authStore.info?.username,
	],
	([from, to, filterId]) => loadPendingTasks(from, to, filterId),
	{immediate: true},
)
watchEffect(() => setTitle(pageTitle.value))
</script>

<style lang="scss" scoped>
/* Match the project list's Microsoft To Do-inspired density in task overview. */
.title {font-size: clamp(1.25rem, 2vw, 1.6rem); font-weight: 550; letter-spacing: -.02em;}
.show-tasks-options {padding: .65rem .85rem; background: var(--white); border: 1px solid var(--card-border-color); border-radius: 9px; margin-block: .6rem 1rem;}
:deep(.single-task) {max-inline-size: 100%;}

.tasks {
	list-style: none;
	padding: .5rem .7rem .85rem;
	margin: 0;

	> li {
		list-style: none;
		margin: 0;
	}
}

.urgent-task-group {
	margin: .7rem;
	border: 1px solid color-mix(in srgb, var(--danger) 40%, var(--card-border-color));
	border-inline-start: .25rem solid var(--danger);
	border-radius: $radius;
	background-color: color-mix(in srgb, var(--danger) 6%, var(--white));

	.tasks {
		padding-block-start: 0;
	}

	:deep(.task .tasktext .task-link) {
		font-weight: 700;
	}
}

.urgent-task-heading {
	display: flex;
	align-items: center;
	gap: .5rem;
	margin: 0;
	padding: .65rem .7rem .5rem;
	color: var(--danger-text);
	font-size: .95rem;
	font-weight: 750;
}

.urgent-task-count {
	border: 1px solid currentcolor;
	border-radius: 999px;
	padding-inline: .45em;
	font-size: .75em;
	font-variant-numeric: tabular-nums;
}

.show-tasks-options {
	display: flex;
	flex-direction: column;
}

.empty-kty-logo {
	display: block;
	inline-size: clamp(96px, 13vw, 160px);
	block-size: clamp(96px, 13vw, 160px);
	object-fit: contain;
	margin: 1.5rem auto 0;
}

.label-filter-info {
	margin-block-end: 1rem;
	
	.clear-filter-button {
		margin-inline-start: auto;
		padding: 0.25rem 0.5rem;
		
		&:hover {
			color: var(--danger);
		}
	}

	:deep(.message.info) {
		inline-size: 100%;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 0.5rem;
	}
}
</style>
