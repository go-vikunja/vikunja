<template>
	<section
		class="bulk-edit-bar d-print-none"
		:aria-label="$t('task.bulkEdit.label')"
	>
		<div class="bulk-edit-bar__selection">
			<span
				class="bulk-edit-bar__count"
				role="status"
			>
				{{ $t('task.bulkEdit.selected', {count: taskIds.length}, taskIds.length) }}
			</span>
			<XButton
				v-if="!allSelected"
				variant="tertiary"
				@click="emit('selectAll')"
			>
				{{ $t('task.bulkEdit.selectAll') }}
			</XButton>
			<XButton
				variant="tertiary"
				@click="emit('clear')"
			>
				{{ $t('task.bulkEdit.clear') }}
			</XButton>
		</div>

		<div class="bulk-edit-bar__actions">
			<XButton
				variant="secondary"
				icon="check"
				:shadow="false"
				:wrap="false"
				:loading="isPending"
				@click="apply(['done'], {done: true})"
			>
				{{ $t('task.bulkEdit.markDone') }}
			</XButton>
			<XButton
				variant="secondary"
				icon="undo"
				:shadow="false"
				:wrap="false"
				:loading="isPending"
				@click="apply(['done'], {done: false})"
			>
				{{ $t('task.bulkEdit.markUndone') }}
			</XButton>

			<Popup
				placement="top-start"
				:anchor="dueDateTriggerEl"
				sheet-on-mobile
				:sheet-title="$t('task.detail.properties.dueDate')"
			>
				<template #trigger="{toggle}">
					<XButton
						ref="dueDateTrigger"
						variant="secondary"
						icon="calendar"
						:shadow="false"
						:wrap="false"
						@click.stop="toggle()"
					>
						{{ $t('task.detail.properties.dueDate') }}
					</XButton>
				</template>
				<template #header-action>
					<BaseButton
						class="bottom-sheet__header-action"
						@click.stop="dueDate = null"
					>
						{{ $t('input.datepicker.clear') }}
					</BaseButton>
				</template>
				<template #content="{isOpen, close}">
					<DatepickerPanel
						v-if="isOpen"
						v-model="dueDate"
						@confirm="applyDueDate(close)"
					/>
				</template>
			</Popup>

			<Popup
				placement="top-start"
				:anchor="priorityTriggerEl"
				sheet-on-mobile
				:sheet-title="$t('task.attributes.priority')"
			>
				<template #trigger="{toggle}">
					<XButton
						ref="priorityTrigger"
						variant="secondary"
						icon="exclamation"
						:shadow="false"
						:wrap="false"
						@click.stop="toggle()"
					>
						{{ $t('task.attributes.priority') }}
					</XButton>
				</template>
				<template #content="{isOpen, close}">
					<form
						v-if="isOpen"
						class="bulk-edit-bar__form"
						@submit.prevent="applyPriority(close)"
					>
						<PrioritySelect v-model="priority" />
						<XButton
							type="submit"
							:loading="isPending"
						>
							{{ $t('task.bulkEdit.setPriority') }}
						</XButton>
					</form>
				</template>
			</Popup>

			<Popup
				placement="top-start"
				:anchor="assigneesTriggerEl"
				sheet-on-mobile
				:sheet-title="$t('task.bulkEdit.replaceAssignees')"
			>
				<template #trigger="{toggle}">
					<XButton
						ref="assigneesTrigger"
						variant="secondary"
						icon="users"
						:shadow="false"
						:wrap="false"
						@click.stop="toggle()"
					>
						{{ $t('task.bulkEdit.replaceAssignees') }}
					</XButton>
				</template>
				<template #content="{isOpen, close}">
					<form
						v-if="isOpen"
						class="bulk-edit-bar__form"
						@submit.prevent="applyAssignees(close)"
					>
						<p class="bulk-edit-bar__hint">
							{{ $t('task.bulkEdit.replaceAssigneesHint') }}
						</p>
						<EditAssignees
							v-model="assignees"
							:project-id="projectId"
						/>
						<XButton
							type="submit"
							:loading="isPending"
						>
							{{ $t('task.bulkEdit.replaceAssignees') }}
						</XButton>
					</form>
				</template>
			</Popup>

			<Popup
				placement="top-start"
				:anchor="moveTriggerEl"
				sheet-on-mobile
				:sheet-title="$t('task.detail.move')"
			>
				<template #trigger="{toggle}">
					<XButton
						ref="moveTrigger"
						variant="secondary"
						icon="list"
						:shadow="false"
						:wrap="false"
						@click.stop="toggle()"
					>
						{{ $t('task.detail.actions.moveProject') }}
					</XButton>
				</template>
				<template #content="{isOpen, close}">
					<div
						v-if="isOpen"
						class="bulk-edit-bar__form"
					>
						<ProjectSearch
							:filter="project => project.id !== projectId"
							@update:modelValue="project => moveTo(project, close)"
						/>
					</div>
				</template>
			</Popup>

			<XButton
				v-tooltip="$t('task.detail.actions.favorite')"
				variant="secondary"
				icon="star"
				:shadow="false"
				:wrap="false"
				:loading="isPending"
				:aria-label="$t('task.detail.actions.favorite')"
				@click="apply(['is_favorite'], {is_favorite: true})"
			/>
			<XButton
				v-tooltip="$t('task.detail.actions.unfavorite')"
				variant="secondary"
				:icon="['far', 'star']"
				:shadow="false"
				:wrap="false"
				:loading="isPending"
				:aria-label="$t('task.detail.actions.unfavorite')"
				@click="apply(['is_favorite'], {is_favorite: false})"
			/>
		</div>
	</section>
</template>

<script setup lang="ts">
import {computed, ref, type ComponentPublicInstance} from 'vue'
import {useI18n} from 'vue-i18n'
import {useEventListener} from '@vueuse/core'

import BaseButton from '@/components/base/BaseButton.vue'
import Popup from '@/components/misc/Popup.vue'
import DatepickerPanel from '@/components/input/DatepickerPanel.vue'
import PrioritySelect from '@/components/tasks/partials/PrioritySelect.vue'
import EditAssignees from '@/components/tasks/partials/EditAssignees.vue'
import ProjectSearch from '@/components/tasks/partials/ProjectSearch.vue'

import {useBulkUpdateTasksMutation, type BulkUpdateTasksInput} from '@/client/queries/taskMutations'
import type {ProjectResponse} from '@/client/queries/projects'
import type {User} from '@/client/generated'
import {PRIORITIES} from '@/constants/priorities'
import {success} from '@/message'

const props = defineProps<{
	taskIds: number[],
	allSelected: boolean,
	projectId: number,
}>()

const emit = defineEmits<{
	selectAll: [],
	clear: [],
}>()

const {t} = useI18n({useScope: 'global'})

const bulkUpdate = useBulkUpdateTasksMutation()
const isPending = computed(() => bulkUpdate.isPending.value)

const dueDate = ref<Date | null>(null)
const priority = ref<number>(PRIORITIES.UNSET)
const assignees = ref<User[]>([])

function useTriggerEl() {
	const trigger = ref<ComponentPublicInstance | null>(null)
	return [trigger, computed<HTMLElement | null>(() => trigger.value?.$el ?? null)] as const
}
const [dueDateTrigger, dueDateTriggerEl] = useTriggerEl()
const [priorityTrigger, priorityTriggerEl] = useTriggerEl()
const [assigneesTrigger, assigneesTriggerEl] = useTriggerEl()
const [moveTrigger, moveTriggerEl] = useTriggerEl()

async function apply(
	fields: BulkUpdateTasksInput['fields'],
	values: BulkUpdateTasksInput['values'],
): Promise<number[] | null> {
	if (bulkUpdate.isPending.value) {
		return null
	}
	const taskIds = [...props.taskIds]
	try {
		await bulkUpdate.mutateAsync({taskIds, fields, values})
	} catch {
		// The mutation shows the error.
		return null
	}
	success({message: t('task.bulkEdit.success', {count: taskIds.length}, taskIds.length)})
	return taskIds
}

async function applyDueDate(close: () => void) {
	if (await apply(['due_date'], {due_date: dueDate.value?.toISOString() ?? ''})) {
		close()
	}
}

async function applyPriority(close: () => void) {
	if (await apply(['priority'], {priority: priority.value})) {
		close()
	}
}

async function applyAssignees(close: () => void) {
	if (await apply(['assignees'], {assignees: assignees.value})) {
		close()
	}
}

async function moveTo(project: ProjectResponse | null, close: () => void) {
	if (project === null) {
		return
	}
	const movedIds = await apply(['project_id'], {project_id: project.id})
	if (!movedIds) {
		return
	}
	close()
	// Moved tasks may already be pruned from the selection; keep anything the user picked meanwhile.
	if (props.taskIds.every(id => movedIds.includes(id))) {
		emit('clear')
	}
}

useEventListener(document, 'keydown', (event: KeyboardEvent) => {
	if (event.key !== 'Escape' || event.defaultPrevented) {
		return
	}
	// That Escape belongs to the open popup, dialog or field.
	if (document.querySelector('.popup.is-open, dialog[open]')) {
		return
	}
	if (event.target instanceof HTMLElement && event.target.closest('input, textarea, select, [contenteditable="true"]')) {
		return
	}
	emit('clear')
})
</script>

<style lang="scss" scoped>
.bulk-edit-bar {
	position: sticky;
	inset-block-end: 0;
	z-index: 5;
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	justify-content: space-between;
	gap: .5rem 1rem;
	margin-block-start: 1rem;
	padding: .5rem .75rem;
	padding-block-end: calc(.5rem + env(safe-area-inset-bottom));
	border-radius: $radius;
	background: var(--white);
	box-shadow: var(--shadow-lg);
}

.bulk-edit-bar__selection {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: .5rem;
}

// One scrollable row keeps the sticky bar short on narrow screens; the popups live in the top layer.
.bulk-edit-bar__actions {
	display: flex;
	align-items: center;
	gap: .5rem;
	max-inline-size: 100%;
	padding: .25rem;
	overflow-x: auto;
}

.bulk-edit-bar__count {
	font-weight: 700;
	font-variant-numeric: tabular-nums;
}

.bulk-edit-bar__form {
	display: flex;
	flex-direction: column;
	gap: .75rem;
	min-inline-size: min(20rem, 80vw);
	padding: 1rem;
	border-radius: $radius;
	background: var(--white);
	box-shadow: var(--shadow-lg);
}

.bulk-edit-bar__hint {
	max-inline-size: 20rem;
	color: var(--grey-500);
	font-size: .875rem;
}
</style>
