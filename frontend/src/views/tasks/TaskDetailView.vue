<template>
	<div
		ref="taskViewContainer"
		class="loader-container task-view-container"
		:class="{
			'is-loading': taskBusy || !visible,
			'is-modal': isModal,
		}"
	>
		<!-- Removing everything until the task is loaded to prevent empty initialization of other components -->
		<div
			v-if="visible"
			class="task-view"
		>
			<header class="task-issue-header">
			<BaseButton
				v-if="!isModal"
				class="back-button mbs-2"
				@click="lastProject ? router.back() : router.push(projectRoute)"
			>
				<Icon icon="arrow-left" />
				{{ $t('task.detail.back') }}
			</BaseButton>
			<Heading
				ref="heading"
				:task="task"
				:can-write="canWrite"
				:has-close="isModal"
				@close="$emit('close')"
			/>
			<nav
				v-if="project?.id"
				aria-label="Breadcrumb"
				class="subtitle"
			>
				<template
					v-for="p in projectList.getAncestors(project)"
					:key="p.id"
				>
					<a
						v-if="typeof router.options.history.state.back === 'string' && router.options.history.state.back.includes('/projects/'+p.id+'/')"
						v-shortcut="p.id === project?.id ? SHORTCUTS.taskDetail.openProject : ''"
						@click="router.back()"
					>
						{{ getProjectTitle(p) }}
					</a>
					<RouterLink
						v-else
						v-shortcut="p.id === project?.id ? SHORTCUTS.taskDetail.openProject : ''"
						:to="{ name: 'project.index', params: { projectId: p.id } }"
					>
						{{ getProjectTitle(p) }}
					</RouterLink>
					<span
						v-if="p.id !== project?.id"
						class="has-text-grey-light"
					> &gt; </span>
				</template>
				<BucketSelect
					:task="task"
					:can-write="canWrite"
				/>
			</nav>

			</header>

			<ChecklistSummary :task="task" />

			<!-- Content and buttons -->
			<div class="columns mbs-2">
				<!-- Content -->
				<div
					:class="{'is-two-thirds': canWrite}"
					class="column detail-content"
				>
					<div class="columns details">
						<div
							v-if="activeFields.assignees"
							class="column assignees"
						>
							<!-- Assignees -->
							<div class="detail-title">
								<Icon icon="users" />
								{{ $t('task.attributes.assignees') }}
							</div>
							<EditAssignees
								v-if="canWrite"
								:ref="e => setFieldRef('assignees', e)"
								v-model="task.assignees"
								:project-id="task.project_id"
								:task-id="task.id"
							/>
							<AssigneeList
								v-else
								:assignees="task.assignees ?? []"
								:project-id="task.project_id"
								class="mbs-2"
							/>
						</div>
						<CustomTransition
							name="flash-background"
							appear
						>
							<div
								v-if="activeFields.priority"
								class="column"
							>
								<!-- Priority -->
								<div class="detail-title">
									<Icon icon="exclamation-circle" />
									{{ $t('task.attributes.priority') }}
								</div>
								<PrioritySelect
									:ref="e => setFieldRef('priority', e)"
									v-model="task.priority"
									:disabled="!canWrite"
									@update:modelValue="setPriority"
								/>
							</div>
						</CustomTransition>
						<CustomTransition
							name="flash-background"
							appear
						>
							<div
								v-if="activeFields.dueDate"
								class="column"
							>
								<!-- Due Date -->
								<div class="detail-title">
									<Icon icon="calendar" />
									{{ $t('task.attributes.dueDate') }}
								</div>
								<div class="date-input">
									<Datepicker
										ref="dueDatePicker"
										v-model="dueDateInput"
										:choose-date-label="$t('task.detail.chooseDueDate')"
										:title="$t('task.attributes.dueDate')"
										:disabled="taskBusy || !canWrite"
										@closeOnChange="saveTask()"
									/>
									<BaseButton
										v-if="task.due_date && canWrite"
										class="remove"
										:aria-label="$t('task.detail.removeDueDate')"
										@click="() => {task.due_date = '';saveTask()}"
									>
										<span class="icon is-small">
											<Icon icon="times" />
										</span>
									</BaseButton>
								</div>
							</div>
						</CustomTransition>
						<CustomTransition
							name="flash-background"
							appear
						>
							<div
								v-if="activeFields.percentDone"
								class="column"
							>
								<!-- Progress -->
								<div class="detail-title">
									<Icon icon="percent" />
									{{ $t('task.attributes.percentDone') }}
								</div>
								<PercentDoneSelect
									:ref="e => setFieldRef('percentDone', e)"
									v-model="task.percent_done"
									:disabled="!canWrite"
									@update:modelValue="setPercentDone"
								/>
							</div>
						</CustomTransition>
						<CustomTransition
							name="flash-background"
							appear
						>
							<div
								v-if="activeFields.startDate"
								class="column"
							>
								<!-- Start Date -->
								<div class="detail-title">
									<Icon icon="play" />
									{{ $t('task.attributes.startDate') }}
								</div>
								<div class="date-input">
									<Datepicker
										ref="startDatePicker"
										v-model="startDateInput"
										:choose-date-label="$t('task.detail.chooseStartDate')"
										:title="$t('task.attributes.startDate')"
										:disabled="taskBusy || !canWrite"
										@closeOnChange="saveTask()"
									/>
									<BaseButton
										v-if="task.start_date && canWrite"
										class="remove"
										:aria-label="$t('task.detail.removeStartDate')"
										@click="() => {task.start_date = '';saveTask()}"
									>
										<span class="icon is-small">
											<Icon icon="times" />
										</span>
									</BaseButton>
								</div>
							</div>
						</CustomTransition>
						<CustomTransition
							name="flash-background"
							appear
						>
							<div
								v-if="activeFields.endDate"
								class="column"
							>
								<!-- End Date -->
								<div class="detail-title">
									<Icon icon="stop" />
									{{ $t('task.attributes.endDate') }}
								</div>
								<div class="date-input">
									<Datepicker
										ref="endDatePicker"
										v-model="endDateInput"
										:choose-date-label="$t('task.detail.chooseEndDate')"
										:title="$t('task.attributes.endDate')"
										:disabled="taskBusy || !canWrite"
										@closeOnChange="saveTask()"
									/>
									<BaseButton
										v-if="task.end_date && canWrite"
										class="remove"
										:aria-label="$t('task.detail.removeEndDate')"
										@click="() => {task.end_date = '';saveTask()}"
									>
										<span class="icon is-small">
											<Icon icon="times" />
										</span>
									</BaseButton>
								</div>
							</div>
						</CustomTransition>
						<CustomTransition
							name="flash-background"
							appear
						>
							<div
								v-if="activeFields.reminders"
								class="column"
							>
								<!-- Reminders -->
								<div class="detail-title">
									<Icon :icon="['far', 'clock']" />
									{{ $t('task.attributes.reminders') }}
								</div>
								<Reminders
									:ref="e => setFieldRef('reminders', e)"
									v-model="task.reminders"
									:default-relative-to="remindersDefaultRelativeTo"
									:disabled="!canWrite"
									@update:modelValue="saveTask()"
								/>
							</div>
						</CustomTransition>
						<CustomTransition
							name="flash-background"
							appear
						>
							<div
								v-if="activeFields.repeatAfter"
								class="column"
							>
								<!-- Repeat after -->
								<div class="is-flex is-justify-content-space-between">
									<div class="detail-title">
										<Icon icon="history" />
										{{ $t('task.attributes.repeat') }}
									</div>
									<BaseButton
										v-if="canWrite"
										class="remove"
										:aria-label="$t('task.detail.removeRepeat')"
										@click="removeRepeatAfter"
									>
										<span class="icon is-small">
											<Icon icon="times" />
										</span>
									</BaseButton>
								</div>
								<RepeatAfter
									:ref="e => setFieldRef('repeatAfter', e)"
									:model-value="task"
									:disabled="!canWrite"
									@update:modelValue="saveTask($event)"
								/>
							</div>
						</CustomTransition>
						<CustomTransition
							name="flash-background"
							appear
						>
							<div
								v-if="activeFields.color"
								class="column"
							>
								<!-- Color -->
								<div class="detail-title">
									<Icon icon="fill-drip" />
									{{ $t('task.attributes.color') }}
								</div>
								<ColorPicker
									:ref="e => setFieldRef('color', e)"
									v-model="taskColor"
									menu-position="bottom"
									@update:modelValue="saveTask()"
								/>
							</div>
						</CustomTransition>
					</div>

					<!-- Labels -->
					<div
						v-if="activeFields.labels"
						class="labels-list details"
					>
						<div class="detail-title">
							<span class="icon is-grey">
								<Icon icon="tags" />
							</span>
							{{ $t('task.attributes.labels') }}
						</div>
						<EditLabels
							:ref="e => setFieldRef('labels', e)"
							v-model="task.labels"
							:disabled="!canWrite"
							:task-id="taskId"
							:creatable="!authStore.isLinkShareAuth"
							:creation-disabled-message="authStore.isLinkShareAuth ? $t('task.label.linkShareCannotCreate') : ''"
						/>
					</div>

					<!-- Bug status is shared with the Bug list, not a separate task state. -->
					<div v-if="isBugTask" class="details bug-status-field">
						<label for="bug-detail-status">缺陷状态</label>
						<select id="bug-detail-status" :value="issueStatus(task)" :disabled="!canWrite || changingBugStatus" @change="changeBugStatus">
							<option v-for="(label, status) in ISSUE_STATUS_LABELS" :key="status" :value="status">{{ label }}</option>
						</select>
					</div>

					<!-- Description -->
					<div class="details content description">
						<Description
							:model-value="task"
							:can-write="canWrite"
						/>
					</div>
					
					<!-- Reactions -->
					<Reactions
						:model-value="task.reactions"
						entity-kind="tasks"
						:entity-id="task.id"
						class="details d-print-none"
						:disabled="!canWrite"
					/>

					<!-- Attachments -->
					<div
						v-show="activeFields.attachments || hasAttachments || isBugTask"
						class="content attachments"
					>
						<Attachments
							:ref="e => { setFieldRef('attachments', e); attachmentsRef = e as any }"
							:edit-enabled="canWrite"
							:task="task"
						/>
					</div>

					<!-- Daily work logs belong to the task and automatically inherit its IDs. -->
					<TaskDailyWorklogs
						v-if="task.id > 0 && task.project_id > 0 && !authStore.isLinkShareAuth"
						:task-id="task.id"
						:project-id="task.project_id"
					/>

					<!-- Related Tasks -->
					<div
						v-if="activeFields.relatedTasks"
						class="content details mbe-0"
					>
						<h2 class="task-section-title">
							<span class="icon is-grey">
								<Icon icon="sitemap" />
							</span>
							{{ $t('task.attributes.relatedTasks') }}
						</h2>
						<RelatedTasks
							:ref="e => setFieldRef('relatedTasks', e)"
							:edit-enabled="canWrite"
							:initial-related-tasks="task.related_tasks"
							:project-id="task.project_id"
							:show-no-relations-notice="true"
							:task-id="taskId"
						/>
					</div>

					<!-- Move Task -->
					<div
						v-if="activeFields.moveProject"
						class="content details"
					>
						<h2 class="task-section-title">
							<span class="icon is-grey">
								<Icon icon="list" />
							</span>
							{{ $t('task.detail.move') }}
						</h2>
						<div class="field has-addons">
							<div class="control is-expanded">
								<ProjectSearch
									:ref="e => setFieldRef('moveProject', e)"
									:filter="project => project.id !== task.project_id"
									@update:modelValue="changeProject"
								/>
							</div>
						</div>
					</div>

					<!-- Transactional, read-only modification history -->
					<ChangeHistory
						v-if="task.id > 0 && !authStore.isLinkShareAuth"
						kind="task"
						:entity-id="task.id"
					/>

					<!-- Comments -->
					<Comments
						:can-write="canWrite"
						:task-id="taskId"
						:project-id="task.project_id"
					/>

					<!-- Marker element for scroll-to-bottom button visibility -->
					<div
						ref="contentBottomMarker"
						class="content-bottom-marker"
					/>
				</div>
				
				<!-- Task Actions -->
				<div
					v-if="canWrite || isModal"
					class="column is-one-third action-buttons d-print-none"
				>
					<template v-if="canWrite">
						<XButton
							v-shortcut="SHORTCUTS.taskDetail.done"
							:class="{'is-pending': !task.done}"
							class="button--mark-done"
							icon="check-double"
							variant="secondary"
							@click="toggleTaskDone()"
						>
							{{ task.done ? $t('task.detail.undone') : $t('task.detail.done') }}
						</XButton>
						<TaskSubscription
							entity="task"
							:entity-id="task.id"
							:model-value="task.subscription ?? null"
							@toggle="toggleSubscription"
						/>
						<XButton
							v-shortcut="SHORTCUTS.taskDetail.favorite"
							variant="secondary"
							:icon="task.is_favorite ? 'star' : ['far', 'star']"
							@click="toggleFavorite"
						>
							{{
								task.is_favorite ? $t('task.detail.actions.unfavorite') : $t('task.detail.actions.favorite')
							}}
						</XButton>
						
						<span class="action-heading">{{ $t('task.detail.organization') }}</span>
						
						<XButton
							v-shortcut="SHORTCUTS.taskDetail.labels"
							variant="secondary"
							icon="tags"
							@click="setFieldActive('labels')"
						>
							{{ $t('task.detail.actions.label') }}
						</XButton>
						<XButton
							v-shortcut="SHORTCUTS.taskDetail.priority"
							variant="secondary"
							icon="exclamation-circle"
							@click="setFieldActive('priority')"
						>
							{{ $t('task.detail.actions.priority') }}
						</XButton>
						<XButton
							variant="secondary"
							icon="percent"
							@click="setFieldActive('percentDone')"
						>
							{{ $t('task.detail.actions.percentDone') }}
						</XButton>
						<XButton
							v-shortcut="SHORTCUTS.taskDetail.color"
							variant="secondary"
							icon="fill-drip"
							:icon-color="color"
							@click="setFieldActive('color')"
						>
							{{ $t('task.detail.actions.color') }}
						</XButton>
						
						<span class="action-heading">{{ $t('task.detail.management') }}</span>

						<XButton
							v-shortcut="SHORTCUTS.taskDetail.assignees"
							v-cy="'taskDetail.assign'"
							variant="secondary"
							icon="users"
							@click="setFieldActive('assignees')"
						>
							{{ $t('task.detail.actions.assign') }}
						</XButton>
						<XButton
							v-shortcut="SHORTCUTS.taskDetail.attachments"
							variant="secondary"
							icon="paperclip"
							@click="openAttachments()"
						>
							{{ $t('task.detail.actions.attachments') }}
						</XButton>
						<XButton
							v-shortcut="SHORTCUTS.taskDetail.relatedTasks"
							variant="secondary"
							icon="sitemap"
							@click="setRelatedTasksActive()"
						>
							{{ $t('task.detail.actions.relatedTasks') }}
						</XButton>
						<XButton
							v-shortcut="SHORTCUTS.taskDetail.moveProject"
							variant="secondary"
							icon="list"
							@click="setFieldActive('moveProject')"
						>
							{{ $t('task.detail.actions.moveProject') }}
						</XButton>
						<XButton
							variant="secondary"
							icon="copy"
							@click="duplicateCurrentTask"
						>
							{{ $t('task.detail.actions.duplicate') }}
						</XButton>

						<span class="action-heading">{{ $t('task.detail.dateAndTime') }}</span>


						<XButton
							v-shortcut="SHORTCUTS.taskDetail.dueDate"
							variant="secondary"
							icon="calendar"
							@click="setFieldActive('dueDate')"
						>
							{{ $t('task.detail.actions.dueDate') }}
						</XButton>
						<XButton
							variant="secondary"
							icon="play"
							@click="setFieldActive('startDate')"
						>
							{{ $t('task.detail.actions.startDate') }}
						</XButton>
						<XButton
							variant="secondary"
							icon="stop"
							@click="setFieldActive('endDate')"
						>
							{{ $t('task.detail.actions.endDate') }}
						</XButton>
						<XButton
							v-shortcut="SHORTCUTS.taskDetail.reminder"
							variant="secondary"
							:icon="['far', 'clock']"
							@click="setFieldActive('reminders')"
						>
							{{ $t('task.detail.actions.reminders') }}
						</XButton>
						<XButton
							variant="secondary"
							icon="history"
							@click="setFieldActive('repeatAfter')"
						>
							{{ $t('task.detail.actions.repeatAfter') }}
						</XButton>
						<XButton
							v-shortcut="SHORTCUTS.taskDetail.delete"
							icon="trash-alt"
							:shadow="false"
							class="is-danger is-outlined task-delete-action"
							@click="showDeleteModal = true"
						>
							{{ $t('task.detail.actions.delete') }}
						</XButton>
					</template>

					<!-- Created / Updated [by] -->
					<CreatedUpdated :task="task" />
				</div>
			</div>
			<!-- Created / Updated [by] -->
			<CreatedUpdated
				v-if="!canWrite && !isModal"
				:task="task"
			/>
		</div>

		<BaseButton
			v-if="showScrollToCommentsButton"
			v-tooltip="$t('task.detail.scrollToBottom')"
			class="scroll-to-comments-button d-print-none"
			:aria-label="$t('task.detail.scrollToBottom')"
			@click="scrollToBottom"
		>
			<Icon icon="chevron-down" />
		</BaseButton>

		<Modal
			:enabled="showDeleteModal"
			@close="showDeleteModal = false"
			@submit="deleteTask()"
		>
			<template #header>
				<span>{{ $t('task.detail.delete.header') }}</span>
			</template>

			<template #text>
				<p class="tw:text-balance">
					{{ $t('task.detail.delete.text1') }}
				</p>
				<p class="tw:text-balance">
					{{ $t('task.detail.delete.text2') }}
				</p>
			</template>
		</Modal>
	</div>
</template>

<script lang="ts" setup>
import {parseDateOrNull} from '@/helpers/parseDateOrNull'
import {ref, reactive, computed, watch, nextTick, onBeforeUnmount, onMounted, useTemplateRef, type ComponentPublicInstance} from 'vue'
import {useRouter, useRoute, type RouteLocation, onBeforeRouteLeave} from 'vue-router'
import {useI18n} from 'vue-i18n'
import {unrefElement, useDebounceFn, useElementSize, useIntersectionObserver, useMutationObserver} from '@vueuse/core'
import {klona} from 'klona/lite'

import {useTask} from '@/composables/useTask'
import {getHexColor} from '@/helpers/task'
import {issueKind, issueStatus, statusTaskPatch, ISSUE_STATUS_LABELS, type IssueStatus} from '@/helpers/issues'
import {createTaskDraft, mergeTask} from '@/helpers/task'

import type {Task as ITask} from '@/client/generated'
import type {ProjectResponse} from '@/client/queries/projects'

import {PRIORITIES} from '@/constants/priorities'
import {PERMISSIONS} from '@/constants/permissions'
import {SHORTCUTS} from '@/constants/shortcuts'

import BaseButton from '@/components/base/BaseButton.vue'

// partials
import Attachments from '@/components/tasks/partials/Attachments.vue'
import TaskDailyWorklogs from '@/components/time-tracking/TaskDailyWorklogs.vue'
import ChangeHistory from '@/components/history/ChangeHistory.vue'
import ChecklistSummary from '@/components/tasks/partials/ChecklistSummary.vue'
import ColorPicker from '@/components/input/ColorPicker.vue'
import Comments from '@/components/tasks/partials/Comments.vue'
import CreatedUpdated from '@/components/tasks/partials/CreatedUpdated.vue'
import Datepicker from '@/components/input/Datepicker.vue'
import Description from '@/components/tasks/partials/Description.vue'
import EditAssignees from '@/components/tasks/partials/EditAssignees.vue'
import EditLabels from '@/components/tasks/partials/EditLabels.vue'
import Heading from '@/components/tasks/partials/Heading.vue'
import ProjectSearch from '@/components/tasks/partials/ProjectSearch.vue'
import PercentDoneSelect from '@/components/tasks/partials/PercentDoneSelect.vue'
import PrioritySelect from '@/components/tasks/partials/PrioritySelect.vue'
import RelatedTasks from '@/components/tasks/partials/RelatedTasks.vue'
import Reminders from '@/components/tasks/partials/Reminders.vue'
import RepeatAfter from '@/components/tasks/partials/RepeatAfter.vue'
import TaskSubscription from '@/components/misc/Subscription.vue'
import CustomTransition from '@/components/misc/CustomTransition.vue'
import AssigneeList from '@/components/tasks/partials/AssigneeList.vue'
import BucketSelect from '@/components/tasks/partials/BucketSelect.vue'
import Reactions from '@/components/input/Reactions.vue'

import {getProjectTitle} from '@/helpers/getProjectTitle'
import {scrollIntoView} from '@/helpers/scrollIntoView'
import {getScrollParent} from '@/helpers/getScrollParent'
import {TASK_REPEAT_MODES} from '@/types/IRepeatMode'
import {REMINDER_PERIOD_RELATIVE_TO_TYPES} from '@/types/IReminderPeriodRelativeTo'
import {playPopSound} from '@/helpers/playPop'
import {taskLoadErrorAction} from './taskDetailError'

import {
	useUpdateTaskMutation,
	useDeleteTaskMutation,
	useFavoriteTaskMutation,
	useDuplicateTaskMutation,
	useMarkTaskReadMutation,
} from '@/client/queries/taskMutations'
import {useProjects} from '@/composables/useProjects'
import {useAuthStore} from '@/stores/auth'
import {useBaseStore} from '@/stores/base'

import {useTitle} from '@/composables/useTitle'
import {useTaskDetailShortcuts} from '@/composables/useTaskDetailShortcuts'
import {useDelayedLoading} from '@/composables/useDelayedLoading'

import {error, success} from '@/message'
import type {Action as MessageAction} from '@/message'
import {useSetTaskSubscriptionMutation} from '@/client/queries/subscriptions'

const props = defineProps<{
	taskId: number,
	backdropView?: RouteLocation['fullPath'],
}>()

defineEmits<{
	'close': [],
}>()

const router = useRouter()
const route = useRoute()
const {t} = useI18n({useScope: 'global'})

const projectList = useProjects()
const updateTask = useUpdateTaskMutation()
const deleteTaskMutation = useDeleteTaskMutation()
const favoriteTask = useFavoriteTaskMutation()
const duplicateTask = useDuplicateTaskMutation()
const markTaskRead = useMarkTaskReadMutation()
const subscriptionMutation = useSetTaskSubscriptionMutation()
const taskMutating = computed(() => [
	updateTask,
	deleteTaskMutation,
	favoriteTask,
	duplicateTask,
	markTaskRead,
].some(mutation => mutation.isPending.value))
const authStore = useAuthStore()
const baseStore = useBaseStore()

const taskQuery = useTask(
	() => props.taskId ?? 0,
	() => [
		'reactions',
		'is_unread',
		'buckets',
	],
)
const task = ref(createTaskDraft())

// Only fields edited here stay local; the rest follows the cache.
function followServerFields(loaded: ITask) {
	const {priority, percent_done, due_date, start_date, end_date, reminders, repeat_after, repeat_mode} = task.value
	task.value = {
		...createTaskDraft(klona(loaded)),
		priority,
		percent_done,
		due_date,
		start_date,
		end_date,
		reminders,
		repeat_after,
		repeat_mode,
	}
}

function seedTask(loaded: ITask) {
	task.value = createTaskDraft(klona(loaded))
	taskColor.value = task.value.hex_color ?? ''
}

const dueDateInput = computed({
	get: () => parseDateOrNull(task.value.due_date),
	set: (date: Date | string | null) => {
		task.value.due_date = parseDateOrNull(date)?.toISOString() ?? ''
	},
})
const startDateInput = computed({
	get: () => parseDateOrNull(task.value.start_date),
	set: (date: Date | string | null) => {
		task.value.start_date = parseDateOrNull(date)?.toISOString() ?? ''
	},
})
const endDateInput = computed({
	get: () => parseDateOrNull(task.value.end_date),
	set: (date: Date | string | null) => {
		task.value.end_date = parseDateOrNull(date)?.toISOString() ?? ''
	},
})
const hasAttachments = computed(() => (task.value.attachments?.length ?? 0) > 0)
const isBugTask = computed(() => issueKind(task.value) === 'bug')
const changingBugStatus = ref(false)
async function changeBugStatus(event: Event) {
	const control = event.target as HTMLSelectElement
	const previous = issueStatus(task.value)
	const status = control.value as IssueStatus
	if (!canWrite.value || changingBugStatus.value || status === previous) return
	changingBugStatus.value = true
	try {
		const patch = statusTaskPatch(status)
		await saveTask({...klona(task.value), ...patch})
	} catch (cause) {
		control.value = previous
		error(cause)
	} finally {
		changingBugStatus.value = false
	}
}

const remindersDefaultRelativeTo = computed(() => {
	if (parseDateOrNull(task.value.due_date)) {
		return REMINDER_PERIOD_RELATIVE_TO_TYPES.DUEDATE
	}
	if (parseDateOrNull(task.value.start_date)) {
		return REMINDER_PERIOD_RELATIVE_TO_TYPES.STARTDATE
	}
	if (parseDateOrNull(task.value.end_date)) {
		return REMINDER_PERIOD_RELATIVE_TO_TYPES.ENDDATE
	}
	return null
})
const taskNotFound = ref(false)
const taskTitle = computed(() => task.value.title)
useTitle(taskTitle)

const lastProject = computed(() => {
	const backRoute = router.options.history.state?.back
	if (!backRoute || typeof backRoute !== 'string') {
		return null
	}

	const projectMatch = backRoute.match(/\/projects\/(-?\d+)/)
	if (!projectMatch || !projectMatch[1]) {
		return null
	}

	const id = parseInt(projectMatch[1])

	return projectList.projects[id] ?? null
})

const lastProjectOrTaskProject = computed(() => lastProject.value ?? project.value)

onBeforeRouteLeave(async () => {
	if (taskNotFound.value) {
		return
	}

	if (!lastProjectOrTaskProject.value) {
		await new Promise<void>((resolve) => {
			const timeout = setTimeout(() => {
				stop()
				resolve()
			}, 5000) // 5 second timeout

			const stop = watch(lastProjectOrTaskProject, (p) => {
				if (p) {
					clearTimeout(timeout)
					stop()
					resolve()
				}
			})
		})
	}

	if (lastProjectOrTaskProject.value) {
		baseStore.setCurrentProjectIfNotSet(lastProjectOrTaskProject.value)
	}
})

// We doubled the task color property here because verte does not have a real change property, leading
// to the color property change being triggered when the # is removed from it, leading to an update,
// which leads in turn to a change... This creates an infinite loop in which the task is updated, changed,
// updated, changed, updated and so on.
// To prevent this, we put the task color property in a separate value which is set to the task color
// when it is saved and loaded.
const taskColor = ref('')

// Used to avoid flashing of empty elements if the task content is not yet loaded.
const visible = ref(false)

const project = computed(() => projectList.projects[task.value.project_id ?? 0])

const projectRoute = computed(() => ({
	name: 'project.index',
	params: {projectId: task.value.project_id},
	hash: route.hash,
}))

const canWrite = computed(() => (
	(taskQuery.task.value?.max_permission ?? 0) > PERMISSIONS.READ
))

const color = computed(() => getHexColor(task.value.hex_color))

const isModal = computed(() => Boolean(props.backdropView))

const heading = ref<HTMLElement | null>(null)

async function scrollToHeading() {
	scrollIntoView(unrefElement(heading))
}

const attachmentsRef = ref<InstanceType<typeof Attachments> | null>(null)

const taskViewContainer = ref<HTMLElement | null>(null)
const scrollContainer = ref<HTMLElement | null>(null)
const contentBottomMarker = ref<HTMLElement | null>(null)
const bottomMarkerVisible = ref(true)
const isScrollable = ref(false)

function resolveScrollContainer() {
	// Null after unmount; deferred callers must not fall back to `document` then.
	if (!taskViewContainer.value) {
		return
	}

	scrollContainer.value = getScrollParent(taskViewContainer.value)
}

function updateScrollable() {
	const scroller = scrollContainer.value
	if (!scroller) {
		isScrollable.value = false
		return
	}

	isScrollable.value = scroller.scrollHeight > scroller.clientHeight + 1
}

const showScrollToCommentsButton = computed(() => {
	return isScrollable.value && !bottomMarkerVisible.value
})

function scrollToBottom() {
	if (!contentBottomMarker.value) {
		return
	}

	contentBottomMarker.value.scrollIntoView({
		behavior: 'smooth',
		block: 'end',
		inline: 'nearest',
	})
}

useIntersectionObserver(
	contentBottomMarker,
	([entry]) => {
		bottomMarkerVisible.value = entry?.isIntersecting ?? true
	},
	{threshold: 0.1},
)

const debouncedMutationHandler = useDebounceFn(async () => {
	await nextTick()
	resolveScrollContainer()
	updateScrollable()
}, 100)

useMutationObserver(
	taskViewContainer,
	debouncedMutationHandler,
	{subtree: true, childList: true},
)
onBeforeUnmount(() => debouncedMutationHandler.cancel())

const {height: scrollContainerHeight} = useElementSize(scrollContainer)
watch(scrollContainerHeight, () => updateScrollable())

onMounted(async () => {
	await nextTick()
	resolveScrollContainer()
	updateScrollable()
})

const taskBusy = useDelayedLoading(() => taskQuery.isFetching.value || taskMutating.value)


type FieldType =
	| 'assignees'
	| 'attachments'
	| 'color'
	| 'dueDate'
	| 'endDate'
	| 'labels'
	| 'moveProject'
	| 'percentDone'
	| 'priority'
	| 'relatedTasks'
	| 'reminders'
	| 'repeatAfter'
	| 'startDate'

const activeFields: { [type in FieldType]: boolean } = reactive({
	assignees: false,
	attachments: false,
	color: false,
	dueDate: false,
	endDate: false,
	labels: false,
	moveProject: false,
	percentDone: false,
	priority: false,
	relatedTasks: false,
	reminders: false,
	repeatAfter: false,
	startDate: false,
})

function setActiveFields() {
	// Set all active fields based on values in the model
	activeFields.assignees = (task.value.assignees?.length ?? 0) > 0
	activeFields.attachments = (task.value.attachments?.length ?? 0) > 0
	activeFields.dueDate = Boolean(parseDateOrNull(task.value.due_date))
	activeFields.endDate = Boolean(parseDateOrNull(task.value.end_date))
	activeFields.labels = (task.value.labels?.length ?? 0) > 0
	activeFields.percentDone = (task.value.percent_done ?? 0) > 0
	activeFields.priority = task.value.priority !== PRIORITIES.UNSET
	activeFields.relatedTasks = Object.keys(task.value.related_tasks ?? {}).length > 0
	activeFields.reminders = (task.value.reminders?.length ?? 0) > 0
	activeFields.repeatAfter = (task.value.repeat_after ?? 0) > 0
		|| task.value.repeat_mode !== TASK_REPEAT_MODES.REPEAT_MODE_DEFAULT
	activeFields.startDate = Boolean(parseDateOrNull(task.value.start_date))
}

watch(taskQuery.task, async (loaded, previous) => {
	if (!loaded) return
	if (loaded.id !== previous?.id) {
		seedTask(loaded)
		setActiveFields()
	} else {
		followServerFields(loaded)
	}
	if (loaded.is_unread) markTaskRead.mutateAsync(loaded.id).catch(() => {})
	if (lastProject.value) baseStore.setCurrentProjectIfNotSet(lastProject.value)
	await nextTick()
	if (loaded.id !== previous?.id) scrollToHeading()
	resolveScrollContainer()
	updateScrollable()
	visible.value = true
}, {immediate: true})
watch(taskQuery.error, cause => {
	if (!cause) return
	const action = taskLoadErrorAction(cause)
	if (action === 'ignore') return
	if (action === 'notFound') {
		taskNotFound.value = true
		router.replace({name: 'not-found'})
		return
	}
	error(cause)
	visible.value = true
})

const activeFieldElements: { [id in FieldType]: HTMLElement | null } = reactive({
	assignees: null,
	attachments: null,
	color: null,
	dueDate: null,
	endDate: null,
	labels: null,
	moveProject: null,
	percentDone: null,
	priority: null,
	relatedTasks: null,
	reminders: null,
	repeatAfter: null,
	startDate: null,
})

const dueDatePicker = useTemplateRef<InstanceType<typeof Datepicker>>('dueDatePicker')
const startDatePicker = useTemplateRef<InstanceType<typeof Datepicker>>('startDatePicker')
const endDatePicker = useTemplateRef<InstanceType<typeof Datepicker>>('endDatePicker')

function setFieldRef(name: FieldType, e: Element | ComponentPublicInstance | null) {
	const element = e instanceof Element ? e : e?.$el
	activeFieldElements[name] = element instanceof HTMLElement ? element : null
}

function setFieldActive(fieldName: keyof typeof activeFields) {
	activeFields[fieldName] = true
	nextTick(() => {
		let datepicker: InstanceType<typeof Datepicker> | null = null
		switch (fieldName) {
			case 'dueDate':
				datepicker = dueDatePicker.value
				break
			case 'startDate':
				datepicker = startDatePicker.value
				break
			case 'endDate':
				datepicker = endDatePicker.value
				break
		}
		const el: HTMLElement | null = datepicker?.$el ?? activeFieldElements[fieldName]

		if (!el) {
			return
		}

		el.focus()

		// Finish scrolling before the datepicker sheet locks the page.
		scrollIntoView(el, datepicker ? 'instant' : 'smooth')

		datepicker?.open()
	})
}

function openAttachments() {
	activeFields.attachments = true
	nextTick(() => {
		const el = activeFieldElements.attachments
		if (el) {
			scrollIntoView(el)
		}
		attachmentsRef.value?.openFilePicker()
	})
}

async function saveTask(
	currentTask: ITask | null = null,
	undoCallback?: () => void,
) {
	if (currentTask === null) {
		currentTask = klona(task.value)
	}

	if (!canWrite.value) {
		return
	}

	currentTask.hex_color = taskColor.value

	// If no end date is being set, but a start date and due date,
	// use the due date as the end date
	if (
		!parseDateOrNull(currentTask.end_date) &&
		Boolean(parseDateOrNull(currentTask.start_date)) &&
		Boolean(parseDateOrNull(currentTask.due_date))
	) {
		currentTask.end_date = currentTask.due_date
	}

	seedTask(mergeTask(task.value, await updateTask.mutateAsync({...currentTask, id: currentTask.id!})))
	setActiveFields()

	let actions: MessageAction[] = []
	if (undoCallback) {
		actions = [{
			title: t('task.undo'),
			callback: undoCallback,
		}]
	}
	success({message: t('task.detail.updateSuccess')}, actions)
}

useTaskDetailShortcuts({
	task: () => task.value,
	taskTitle: () => taskTitle.value,
	onSave: saveTask,
})

const showDeleteModal = ref(false)

async function deleteTask() {
	await deleteTaskMutation.mutateAsync(task.value.id!)
	success({message: t('task.detail.deleteSuccess')})
	router.push({name: 'project.index', params: {projectId: task.value.project_id}})
}

async function toggleTaskDone() {
	const newTask = {
		...task.value,
		done: !task.value.done,
	}

	if (newTask.done) {
		playPopSound()
	}

	await saveTask(
		newTask,
		toggleTaskDone,
	)
}

async function changeProject(project: ProjectResponse | null) {
	if (project === null) {
		return
	}
	await saveTask({
		...task.value,
		project_id: project.id,
	})
	baseStore.setCurrentProject(project)
}

function toggleSubscription(subscribed: boolean) {
	if (subscriptionMutation.isPending.value) return
	subscriptionMutation.mutate({taskId: task.value.id!, subscribed})
}

async function toggleFavorite() {
	await favoriteTask.mutateAsync({...task.value, id: task.value.id!})
}

async function duplicateCurrentTask() {
	const duplicatedTask = await duplicateTask.mutateAsync(task.value.id!)
	if (duplicatedTask) {
		success({message: t('task.detail.duplicateSuccess')})
		router.push({
			name: 'task.detail',
			params: {id: duplicatedTask.id},
		})
	}
}

async function setPriority(priority: number) {
	const newTask: ITask = {
		...task.value,
		priority,
	}

	return saveTask(newTask)
}

async function setPercentDone(percentDone: number) {
	const newTask: ITask = {
		...task.value,
		percent_done: percentDone,
	}

	return saveTask(newTask)
}

async function removeRepeatAfter() {
	task.value.repeat_after = 0
	task.value.repeat_mode = TASK_REPEAT_MODES.REPEAT_MODE_DEFAULT
	await saveTask()
}

function setRelatedTasksActive() {
	setFieldActive('relatedTasks')

	// If the related tasks are already available, show the form again
	const el = activeFieldElements['relatedTasks']
	if (!el) {
		return
	}
	for (const child of Array.from(el.children)) {
		if ((child as HTMLElement).id === 'showRelatedTasksFormButton') {
			(child as HTMLElement).click()
			break
		}
	}
}
</script>

<style lang="scss" scoped>
/* One contained header for task and Bug detail views. */
.task-issue-header {
	padding: 1rem 1.2rem .85rem;
	margin-block-end: 1rem;
	border: 1px solid var(--card-border-color);
	border-radius: 10px;
	background: var(--white);
	box-shadow: 0 1px 2px rgba(15,23,42,.035);
}
.task-issue-header :deep(.heading) { border-bottom: 0; padding-block: .35rem .5rem; }
.task-issue-header .subtitle { margin: 0; padding: .45rem 0 0; border-top: 1px solid var(--card-border-color); border-bottom: 0; }
.task-issue-header .back-button { margin-block: 0 .5rem; }
@media screen and (max-width: $tablet) {
	.task-issue-header { padding: .75rem; border-radius: 8px; }
}

/* Shared, compact task/Bug description surface. */
.task-view .detail-content > .description {
	padding: .85rem 1rem;
	border: 1px solid var(--card-border-color);
	border-radius: 8px;
	background: var(--white);
	box-shadow: none;
}
.task-view .detail-content > .description :deep(.task-section-title) {
	margin-block-end: .65rem;
}
.task-view .detail-content > .description :deep(.tiptap__editor) {
	min-block-size: 0;
	padding: .35rem .1rem;
}
.task-view .detail-content > .attachments {
	margin-block: .7rem 1.15rem;
}


/* Issue properties: lightweight GitHub-style sidebar sections. */
.task-view .action-buttons {
	background: transparent;
}
.task-view .action-buttons :deep(.detail-title),
.task-view .action-buttons :deep(.action-button-label) {
	color: var(--text-light);
	font-size: .78rem;
	font-weight: 650;
}
.task-view .action-buttons :deep(.button) {
	min-block-size: 2.15rem;
	border: 1px solid var(--card-border-color);
	background: var(--white);
	color: var(--text);
	font-size: .8rem;
	font-weight: 450;
	justify-content: flex-start;
	padding-inline: .65rem;
	transition: background-color .12s ease, border-color .12s ease;
}
.task-view .action-buttons :deep(.button:hover),
.task-view .action-buttons :deep(.button:focus-visible) {
	border-color: var(--grey-400);
	background: var(--grey-50);
}
.task-view .action-buttons .task-delete-action {
	border-color: var(--danger) !important;
	color: var(--danger) !important;
}
.task-view .action-buttons .task-delete-action:hover,
.task-view .action-buttons .task-delete-action:focus-visible {
	background: var(--danger) !important;
	color: var(--white) !important;
}


/* GitHub issue-style detail layout. Keep existing task interactions and permissions. */
.task-view {
	max-inline-size: 1500px;
	margin-inline: auto;
}
.task-view :deep(.task-section-title) {
	font-size: 1rem;
	font-weight: 550;
	border-bottom: 1px solid var(--card-border-color);
	padding-block-end: .7rem;
	margin-block-end: 1rem;
}
.task-view .subtitle {
	background: transparent;
	border-bottom: 1px solid var(--card-border-color);
	border-radius: 0;
	padding: .6rem 0 .9rem;
	margin-block-end: 1.3rem;
}
.task-view .detail-content {
	min-inline-size: 0;
}
.task-view .detail-content > .details,
.task-view .detail-content > .content {
	margin-block-end: 1.25rem;
}
.task-view .action-buttons {
	border-inline-start: 1px solid var(--card-border-color);
	padding-inline-start: 1.25rem;
}
.task-view .action-buttons :deep(.button) {
	border-radius: 6px;
	box-shadow: none;
}
.task-view .action-buttons .task-delete-action {
	border: 1px solid var(--danger) !important;
}
@media screen and (max-width: $desktop) {
	.task-view .action-buttons {
		border-inline-start: 0;
		border-block-start: 1px solid var(--card-border-color);
		padding-inline-start: .75rem;
		padding-block-start: 1rem;
	}
}

.bug-status-field {
	display: flex;
	align-items: center;
	gap: .75rem;
	padding: .65rem .85rem;
	border: 1px solid var(--card-border-color);
	border-radius: 8px;
	background: var(--white);
	label {font-weight: 650; white-space: nowrap;}
	select {min-inline-size: 9rem; padding: .4rem .6rem; border: 1px solid var(--card-border-color); border-radius: 6px; background: var(--white); color: var(--text);}
}

.task-delete-action {
	border: 1px solid var(--danger) !important;
	border-radius: 8px;
	&:hover, &:focus-visible {
		background: var(--danger) !important;
		color: var(--white) !important;
	}
}

.task-view-container {
	// simulate sass lighten($primary, 30) by increasing lightness 30% to 73%
	--primary-light: hsla(var(--primary-h), var(--primary-s), 73%, var(--primary-a));
	padding-block-end: 0;

	@media screen and (min-width: $desktop) {
		padding-block-end: 1rem;
	}
}

.task-view {
	padding-block-start: .6rem;
	padding-inline: .25rem;
	background: transparent;

	@media screen and (min-width: $desktop) {
		padding: 1rem .6rem 1.5rem;
	}
}

.is-modal .task-view {
	border-radius: 14px;
	padding: clamp(.85rem, 2vw, 1.5rem);
	color: var(--text);
	background-color: var(--white) !important;

	@media screen and (width <= calc(#{$desktop} + 1px)) {
		border-radius: 0;
	}
}

.task-view * {
	transition: opacity 50ms ease;
}

.is-loading .task-view * {
	opacity: 0;
}


.subtitle {
	color: var(--text-light);
	font-size: .87rem;
	margin-block: .35rem 1.2rem;
	padding: .55rem .8rem;
	border-radius: 9px;
	background: var(--grey-50);

	a {
		color: var(--text-strong);
	}
}

h2 .button {
	vertical-align: middle;
}

.icon.is-grey {
	color: var(--grey-400);
}

.date-input {
	display: flex;
	align-items: center;
}

.remove {
	color: var(--danger);
	vertical-align: middle;
	padding-inline-start: .5rem;
	line-height: 1;
}

:deep(.datepicker) {
	inline-size: 100%;

	.show {
		color: var(--text);
		padding: .25rem .5rem;
		transition: background-color $transition;
		border-radius: $radius;
		display: block;
		margin: .1rem 0;
		inline-size: 100%;
		text-align: start;

		&:hover {
			background: var(--white);
		}
	}

	&.disabled .show:hover {
		background: transparent;
	}
}

.details {
	padding-block-end: 0.75rem;
	flex-flow: row wrap;
	margin-block-end: 0;

	.detail-title {
		display: block;
		color: var(--grey-400);
	}

	.none {
		font-style: italic;
	}

	// Break after the 2nd element
	.column:nth-child(2n) {
		page-break-after: always; // CSS 2.1 syntax
		break-after: always; // New syntax
	}

}

.details.labels-list,
.assignees {
	:deep(.multiselect) {
		.input-wrapper {
			&:not(:focus-within, :hover) {
				background: transparent;
				border-color: transparent;
			}
		}
	}
}

:deep(.details),
:deep(.heading) {
	.input:not(.has-defaults),
	.textarea,
	.select:not(.has-defaults) select {
		cursor: pointer;
		transition: all $transition-duration;

		&::placeholder {
			color: var(--text-light);
			opacity: 1;
			font-style: italic;
		}

		&:not(:disabled) {
			&:hover,
			&:active,
			&:focus {
				background: var(--scheme-main);
				border-color: var(--border);
				cursor: text;
			}

			&:hover,
			&:active {
				cursor: text;
				border-color: var(--link)
			}
		}
	}

	.select:not(.has-defaults):after {
		opacity: 0;
	}

	.select:not(.has-defaults):hover:after {
		opacity: 1;
	}
}

.attachments {
	margin-block-end: 0;

	table tr:last-child td {
		border-inline-end: none;
	}
}

.action-buttons {
	background: var(--white);
	border: 1px solid var(--card-border-color);
	border-radius: 15px;
	padding: 1.1rem;
	box-shadow: 0 5px 22px rgba(15, 23, 42, .045);
	// Use compact paired actions instead of a tall full-width button stack.
	// The primary completion action and headings remain full-width.
	display: grid;
	grid-template-columns: repeat(2, minmax(0, 1fr));
	align-content: start;
	gap: .5rem;

	@media screen and (max-width: $tablet) {
		grid-template-columns: 1fr;
	}

	@media screen and (min-width: $tablet) {
		position: sticky;
		inset-block-start: $navbar-height + 1.5rem;
		align-self: flex-start;
	}

	> .action-heading,
	> .button--mark-done {
		grid-column: 1 / -1;
	}

	.button {
		inline-size: 100%;
		min-inline-size: 0;
		margin-block-end: 0;
		justify-content: flex-start;
		text-align: start;

		&.has-light-text {
			color: var(--white);
		}

		&.button--mark-done {
			background-color: transparent;
			box-shadow: none;

			// bright brand green with fixed dark text passes contrast in both themes
			&.is-pending {
				background-color: var(--success);
				color: hsl(215, 27.9%, 16.9%);

				&:hover,
				&:focus {
					filter: brightness(1.05);
				}
			}
		}
	}
}

// keep the title clear of the modal's fixed close button
.is-modal .heading {
	@media screen and (min-width: $tablet) and (max-width: $desktop) {
		padding-inline-end: 3.5rem;
	}
}

.is-modal .action-buttons {
	// we need same top margin for the modal close button 
	@media screen and (min-width: $tablet) {
		inset-block-start: 6.5rem;
	}
	// this is the moment when the fixed close button is outside the modal
	// => we can fill up the space again
	@media screen and (width >= calc(#{$desktop} + 84px)) {
		inset-block-start: 0;
	}
}

.checklist-summary {
	padding-inline-start: .25rem;
}

.detail-content {
	min-inline-size: 0;
	background: var(--white);
	border: 1px solid var(--card-border-color);
	border-radius: 15px;
	padding: clamp(1rem, 1.8vw, 1.6rem) !important;
	box-shadow: 0 5px 22px rgba(15, 23, 42, .045);
	@media print {
		inline-size: 100% !important;
		box-shadow: none;
		border: 0;
	}
}
.task-view > :deep(.heading) {
	margin-block-end: .4rem;
	padding-inline: .3rem;
}
.task-view > .columns {
	align-items: flex-start;
	gap: clamp(.8rem, 1.5vw, 1.3rem);
	margin-inline: 0;
}
.task-view > .columns > .column { min-inline-size: 0; }
.task-view > .columns > .detail-content {
	flex: 1 1 0;
	inline-size: auto;
}
.task-view > .columns > .action-buttons {
	flex: 0 0 clamp(270px, 29%, 365px);
	inline-size: auto;
}
.detail-content > .details {
	margin-inline: 0;
	gap: .5rem;
}
.detail-content > .details > .column {
	flex: 1 1 min(100%, 220px);
	min-inline-size: 0;
	padding: .7rem .9rem;
	border: 1px solid var(--card-border-color);
	border-radius: 10px;
	background: var(--grey-50);
	break-after: auto;
}
.task-view :deep(.task-section-title) {
	font-size: 1rem;
	font-weight: 760;
	line-height: 1.35;
	color: var(--text-strong);
	padding-block-end: .6rem;
	margin-block-end: 1rem;
	border-block-end: 1px solid var(--card-border-color);
}
.task-view :deep(.task-worklogs) {
	padding: 1rem;
	border: 1px solid var(--card-border-color);
	border-radius: 12px;
	background: var(--grey-50);
	margin-block: 1.1rem;
}
@media screen and (max-width: $tablet) {
	.task-view > .columns { display: block; }
	.task-view > .columns > .column { inline-size: 100%; }
	.detail-content { margin-block-end: 1rem; }
}

// The editor remains a large writing surface when content exists, but an
// empty task description or comment should not create a tall blank spacer.
.task-view :deep(.description .tiptap__editor-is-edit-enabled) {
	min-block-size: 5.5rem;
}
.task-view :deep(.comments-container .tiptap__editor-is-edit-enabled) {
	min-block-size: 5.5rem;
}

.action-heading {
	text-transform: uppercase;
	color: var(--text-light);
	font-size: .71rem;
	letter-spacing: .085em;
	font-weight: 760;
	margin: .85rem 0 .15rem;
	display: inline-block;
}

.scroll-to-comments-button {
	position: fixed;
	// Position above the keyboard shortcuts button (which is at bottom: calc(1rem - 4px))
	inset-block-end: 2.5rem;
	inset-inline-end: .75rem;
	z-index: 10;
	inline-size: 2rem;
	block-size: 2rem;
	border-radius: 100%;
	display: flex;
	align-items: center;
	justify-content: center;
	padding: 0;
	background-color: var(--site-background);
	border: 1px solid var(--grey-300);
	color: var(--grey-500);
	box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
	transition: all $transition;

	&:hover {
		background-color: var(--grey-100);
		color: var(--grey-700);
	}

	@media screen and (max-width: $tablet) {
		// Hide on mobile since keyboard shortcuts button is also hidden
		display: none;
	}
}

/* Clear task metadata hierarchy; keep all existing editors and permission gates. */
.task-issue-header{border-radius:8px;box-shadow:0 2px 5px rgba(15,23,42,.03);}
.task-view .details{gap:.55rem;margin-inline:0;padding:.65rem .75rem;border:1px solid var(--card-border-color);border-radius:8px;background:var(--white);}
.task-view .details>.column{min-inline-size:0;padding:.45rem .65rem;}
.task-view .details .detail-title{font-size:.76rem;font-weight:650;color:var(--text-light);margin-block-end:.4rem;}
.task-view .detail-content>.description,.task-view .detail-content>.attachments{border-radius:8px;}
.task-view :deep(.comments-container){max-inline-size:100%;}
.task-view .action-buttons{min-inline-size:0;}
.task-view .action-buttons :deep(.button){min-block-size:2.4rem;}
.task-view :deep(input),.task-view :deep(textarea),.task-view :deep(select){max-inline-size:100%;}
@media screen and (max-width:$tablet){.task-view{padding-inline:.25rem;}.task-view .details{padding:.45rem;}.task-view .details>.column{padding:.5rem;}.task-view .action-buttons{margin-block-start:.8rem;}}
</style>

<style lang="scss">
// global style to override position when the modal task detail is active
.modal-content .scroll-to-comments-button {
	inset-block-end: .75rem;
	inset-inline-end: 1rem;
}

// the task card spans the full width here, so the modal's white close button sits on it instead of the scrim
@media screen and (min-width: $tablet) and (max-width: $desktop) {
	.modal-dialog:has(.task-view-container.is-modal) .modal-container > .close {
		color: var(--text);
	}
}
</style>
