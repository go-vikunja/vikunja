<template>
	<ProjectWrapper
		class="project-table"
		:is-loading-project="isLoadingProject"
		:project-id="projectId"
		:view-id
	>
		<template #header>
			<div class="filter-container">
				<Popup
					placement="bottom-start"
					:anchor="columnsTriggerEl"
				>
					<template #trigger="{toggle}">
						<XButton
							ref="columnsTrigger"
							icon="th"
							variant="secondary"
							class="mie-2"
							@click.prevent.stop="toggle()"
						>
							{{ $t('project.table.columns') }}
						</XButton>
					</template>
					<template #content="{isOpen}">
						<Card
							class="columns-filter"
							:class="{'is-open': isOpen}"
						>
							<FancyCheckbox
								v-for="(label, key) in columnLabels"
								:key="key"
								v-model="activeColumns[key]"
							>
								{{ label }}
							</FancyCheckbox>
						</Card>
					</template>
				</Popup>
				<FilterPopup
					v-if="!isSavedFilterProject({id: projectId})"
					v-model="params"
					:view
					@update:modelValue="taskList.loadTasks()"
				/>
			</div>
		</template>

		<template #default>
			<div
				:class="{'is-loading': loading}"
				class="loader-container"
			>
				<Card
					:padding="false"
					:has-content="false"
				>
					<div class="has-horizontal-overflow">
						<table class="table has-actions is-hoverable is-fullwidth mbe-0">
							<thead>
								<tr>
									<template
										v-for="(label, key) in columnLabels"
										:key="key"
									>
										<SortableHeader
											v-if="activeColumns[key] && SORT_KEYS[key]"
											:label="label"
											:order="sortBy[SORT_KEYS[key]]"
											@sort="sort(SORT_KEYS[key], $event)"
										/>
										<th v-else-if="activeColumns[key]">
											{{ label }}
										</th>
									</template>
								</tr>
							</thead>
							<tbody>
								<tr
									v-for="t in tasks"
									:key="t.id"
									:aria-selected="canWrite ? selection.isSelected(t.id) : undefined"
									:tabindex="canWrite ? 0 : undefined"
									v-bind="selection.rowListeners(t.id)"
									@keydown="toggleFocusedRow(t.id, $event)"
								>
									<td v-if="activeColumns.index">
										<RouterLink :to="taskDetailRoutes[t.id]">
											{{ getTaskIdentifier(t) }}
										</RouterLink>
									</td>
									<td v-if="activeColumns.done">
										<Done
											:is-done="t.done"
											variant="small"
										/>
									</td>
									<td v-if="activeColumns.project">
										<RouterLink
											v-if="projectList.projects[t.project_id]"
											:to="{ name: 'project.index', params: { projectId: t.project_id } }"
										>
											{{ projectList.projects[t.project_id].title }}
										</RouterLink>
									</td>
									<td v-if="activeColumns.title">
										<TaskGlanceTooltip :task="t">
											<RouterLink :to="taskDetailRoutes[t.id]">
												{{ t.title }}
											</RouterLink>
										</TaskGlanceTooltip>
									</td>
									<td v-if="activeColumns.priority">
										<PriorityLabel
											:priority="t.priority"
											:show-all="true"
										/>
									</td>
									<td v-if="activeColumns.labels">
										<Labels :labels="t.labels" />
									</td>
									<td v-if="activeColumns.assignees">
										<AssigneeList
											v-if="t.assignees.length > 0"
											:assignees="t.assignees"
											:avatar-size="28"
											class="mis-1"
											:inline="true"
										/>
									</td>
									<DateTableCell
										v-if="activeColumns.dueDate"
										:date="t.due_date"
									/>
									<td v-if="activeColumns.commentCount">
										<CommentCount :task="t" />
									</td>
									<DateTableCell
										v-if="activeColumns.startDate"
										:date="t.start_date"
									/>
									<DateTableCell
										v-if="activeColumns.endDate"
										:date="t.end_date"
									/>
									<td v-if="activeColumns.percentDone">
										{{ t.percent_done * 100 }}%
									</td>
									<DateTableCell
										v-if="activeColumns.doneAt"
										:date="t.done_at"
									/>
									<DateTableCell
										v-if="activeColumns.created"
										:date="t.created"
									/>
									<DateTableCell
										v-if="activeColumns.updated"
										:date="t.updated"
									/>
									<td v-if="activeColumns.createdBy">
										<User
											:avatar-size="27"
											:show-username="false"
											:user="t.created_by ?? {}"
										/>
									</td>
								</tr>
							</tbody>
						</table>
					</div>

					<AddTask
						v-if="canWrite"
						class="table-view__add-task d-print-none"
						:autofocus="false"
					/>

					<Pagination
						:total-pages="totalPages"
						:current-page="currentPage"
					/>
				</Card>

				<BulkEditBar
					v-if="selection.hasSelection.value"
					:selection="selection"
					:project-id="projectId"
				/>
			</div>
		</template>
	</ProjectWrapper>
</template>

<script setup lang="ts">
import {computed, ref, type ComponentPublicInstance, type Ref, watch} from 'vue'

import {useStorage} from '@vueuse/core'
import {useI18n} from 'vue-i18n'

import ProjectWrapper from '@/components/project/ProjectWrapper.vue'
import Done from '@/components/misc/Done.vue'
import User from '@/components/misc/User.vue'
import PriorityLabel from '@/components/tasks/partials/PriorityLabel.vue'
import Labels from '@/components/tasks/partials/Labels.vue'
import TaskGlanceTooltip from '@/components/tasks/partials/TaskGlanceTooltip.vue'
import DateTableCell from '@/components/tasks/partials/DateTableCell.vue'
import CommentCount from '@/components/tasks/partials/CommentCount.vue'
import FancyCheckbox from '@/components/input/FancyCheckbox.vue'
import SortableHeader from '@/components/misc/SortableHeader.vue'
import FilterPopup from '@/components/project/partials/FilterPopup.vue'
import Pagination from '@/components/misc/Pagination.vue'
import Popup from '@/components/misc/Popup.vue'
import AddTask from '@/components/tasks/AddTask.vue'
import BulkEditBar from '@/components/tasks/partials/BulkEditBar.vue'

import type {SortBy} from '@/composables/useTaskList'
import {useTaskList} from '@/composables/useTaskList'
import type {TaskResponse} from '@/client/queries/tasks'
import type {ProjectView} from '@/client/generated'
import {useTableSort} from '@/composables/useTableSort'
import {useDelayedLoading} from '@/composables/useDelayedLoading'
import AssigneeList from '@/components/tasks/partials/AssigneeList.vue'
import {getTaskIdentifier} from '@/helpers/task'
import { camelCase } from 'change-case'
import {isSavedFilterProject} from '@/client/queries/projects'
import {useProjects} from '@/composables/useProjects'
import {useCurrentProject} from '@/composables/useCurrentProject'
import {useTaskSelection} from '@/composables/useTaskSelection'
import {useMatchingTasks} from '@/composables/useTasks'
import {eventToShortcutString} from '@/helpers/shortcut'

const props = defineProps<{
	isLoadingProject: boolean,
	projectId: number,
	viewId: number,
	view: ProjectView,
}>()

const i18n = useI18n({useScope: 'global'})
const projectList = useProjects()
const {canWrite} = useCurrentProject()

const columnsTrigger = ref<ComponentPublicInstance | null>(null)
const columnsTriggerEl = computed<HTMLElement | null>(() => (columnsTrigger.value?.$el as HTMLElement) ?? null)

const ACTIVE_COLUMNS_DEFAULT = {
	index: true,
	done: true,
	project: false,
	title: true,
	priority: false,
	labels: true,
	assignees: true,
	dueDate: true,
	startDate: false,
	endDate: false,
	percentDone: false,
	created: false,
	updated: false,
	createdBy: false,
	doneAt: false,
	commentCount: false,
}

// Has to follow the order of the cells in the template
const columnLabels = computed<Record<keyof typeof ACTIVE_COLUMNS_DEFAULT, string>>(() => ({
	index: '#',
	done: i18n.t('task.attributes.done'),
	project: i18n.t('task.attributes.project'),
	title: i18n.t('task.attributes.title'),
	priority: i18n.t('task.attributes.priority'),
	labels: i18n.t('task.attributes.labels'),
	assignees: i18n.t('task.attributes.assignees'),
	dueDate: i18n.t('task.attributes.dueDate'),
	commentCount: i18n.t('task.attributes.commentCount'),
	startDate: i18n.t('task.attributes.startDate'),
	endDate: i18n.t('task.attributes.endDate'),
	percentDone: i18n.t('task.attributes.percentDone'),
	doneAt: i18n.t('task.attributes.doneAt'),
	created: i18n.t('task.attributes.created'),
	updated: i18n.t('task.attributes.updated'),
	createdBy: i18n.t('task.attributes.createdBy'),
}))

const SORT_KEYS: Partial<Record<keyof typeof ACTIVE_COLUMNS_DEFAULT, keyof SortBy>> = {
	index: 'index',
	done: 'done',
	title: 'title',
	priority: 'priority',
	dueDate: 'due_date',
	startDate: 'start_date',
	endDate: 'end_date',
	percentDone: 'percent_done',
	doneAt: 'done_at',
	created: 'created',
	updated: 'updated',
}

const SORT_BY_DEFAULT: SortBy = {
	index: 'desc',
}

const activeColumns = useStorage('tableViewColumns', {...ACTIVE_COLUMNS_DEFAULT})
const sortBy = useStorage<SortBy>('tableViewSortBy', {...SORT_BY_DEFAULT})

const taskList = useTaskList(
	() => props.projectId, 
	() => props.viewId, 
	sortBy.value,
	() => ['comment_count', 'is_unread'],
	() => props.view,
)

const {
	params,
	totalPages,
	selector,
	currentPage,
	sortByParam,
} = taskList
const loading = useDelayedLoading(taskList.loading)
const tasks: Ref<TaskResponse[]> = taskList.tasks

watch(
	() => activeColumns.value,
	() => setActiveColumnsSortParam(),
	{deep: true},
)

const {sort} = useTableSort<keyof SortBy>(sortBy, setActiveColumnsSortParam)

function setActiveColumnsSortParam() {
	sortByParam.value = (Object.keys(sortBy.value) as (keyof SortBy)[])
		.filter(prop => activeColumns.value[camelCase(prop) as keyof typeof activeColumns.value])
		.reduce<SortBy>((obj, key) => {
			obj[key] = sortBy.value[key]
			return obj
		}, {})
}

const matching = useMatchingTasks(selector, () => canWrite.value && totalPages.value > 1)
const selection = useTaskSelection(computed(() => canWrite.value ? tasks.value : []), matching)

function toggleFocusedRow(id: number, e: KeyboardEvent) {
	if (e.target === e.currentTarget && ['KeyX', ' '].includes(eventToShortcutString(e))) {
		e.preventDefault()
		selection.toggle(id)
	}
}

const taskDetailRoutes = computed(() => Object.fromEntries(
	tasks.value.map(({id}) => ([
		id,
		{
			name: 'task.detail',
			params: {id},
		},
	])),
))
</script>

<style lang="scss" scoped>
.table {
	background: transparent;
	overflow-x: auto;
	overflow-y: hidden;

	tr[aria-selected="true"],
	&.is-hoverable tbody tr[aria-selected="true"]:hover {
		background-color: hsla(var(--primary-hsl), .15);
	}

	tr[aria-selected="true"] > td:first-child {
		// Not a box-shadow: Firefox paints a seam next to the cell with one.
		background: linear-gradient(var(--primary), var(--primary)) no-repeat left / 3px 100%;

		[dir="rtl"] & {
			background-position: right;
		}
	}

	// box-shadow, the global focus ring, does not paint on rows of a collapsed table.
	tbody tr[tabindex]:focus-visible {
		box-shadow: none;
		outline: 2px solid hsla(var(--primary-hsl), .5);
		outline-offset: -2px;
	}

	th {
		white-space: nowrap;
	}

	.user {
		margin: 0;
	}
}

.table-view__add-task {
	padding: 1rem;
}

.columns-filter {
	margin: 0;

	:deep(.card-content .content) {
		display: flex;
		flex-direction: column;
	}

}

.link-share-view .card {
	border: none;
	box-shadow: none;
}
</style>
