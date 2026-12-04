<template>
	<!-- Keeps the end of the page scrollable out from under the floating bar. -->
	<div
		ref="spacer"
		class="d-print-none"
		:style="{blockSize: `${bannersOffset}px`}"
	>
		<Teleport
			to="#bottom-banners-actions"
			:disabled="!hasStack"
		>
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
						{{ $t('input.multiselect.clear') }}
					</XButton>
				</div>

				<div class="bulk-edit-bar__actions">
					<XButton
						variant="secondary"
						icon="check"
						:shadow="false"
						:wrap="false"
						:loading="isPending"
						@click="apply({done: true})"
					>
						{{ $t('task.bulkEdit.markDone') }}
					</XButton>
					<XButton
						variant="secondary"
						icon="undo"
						:shadow="false"
						:wrap="false"
						:loading="isPending"
						@click="apply({done: false})"
					>
						{{ $t('task.bulkEdit.markUndone') }}
					</XButton>

					<Popup
						placement="top-start"
						:anchor="dueDateTrigger?.$el"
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
						:anchor="priorityTrigger?.$el"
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
							<Card
								v-if="isOpen"
								class="bulk-edit-bar__card"
							>
								<form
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
							</Card>
						</template>
					</Popup>

					<Popup
						placement="top-start"
						:anchor="assigneesTrigger?.$el"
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
							<Card
								v-if="isOpen"
								class="bulk-edit-bar__card"
							>
								<form
									class="bulk-edit-bar__form"
									@submit.prevent="applyAssignees(close)"
								>
									<p class="bulk-edit-bar__hint has-text-grey is-size-7">
										{{ $t('task.bulkEdit.replaceAssigneesHint') }}
									</p>
									<EditAssignees
										v-model="assignees"
										:project-id="projectId"
										:inline="isMobile"
									/>
									<XButton
										type="submit"
										:loading="isPending"
									>
										{{ $t('task.bulkEdit.replaceAssignees') }}
									</XButton>
								</form>
							</Card>
						</template>
					</Popup>

					<Popup
						placement="top-start"
						:anchor="moveTrigger?.$el"
						sheet-on-mobile
						:sheet-title="$t('task.detail.actions.moveProject')"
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
							<Card
								v-if="isOpen"
								class="bulk-edit-bar__card"
							>
								<div class="bulk-edit-bar__form">
									<ProjectSearch
										:filter="project => project.id !== projectId"
										@update:modelValue="project => moveTo(project, close)"
									/>
								</div>
							</Card>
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
						@click="apply({is_favorite: true})"
					/>
					<XButton
						v-tooltip="$t('task.detail.actions.unfavorite')"
						variant="secondary"
						:icon="['far', 'star']"
						:shadow="false"
						:wrap="false"
						:loading="isPending"
						:aria-label="$t('task.detail.actions.unfavorite')"
						@click="apply({is_favorite: false})"
					/>
				</div>
			</section>
		</Teleport>
	</div>
</template>

<script setup lang="ts">
import {ref, useTemplateRef, type ComponentPublicInstance} from 'vue'
import {useElementBounding, useEventListener} from '@vueuse/core'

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
import {isTypingTarget} from '@/helpers/shortcut'
import {useIsMobile} from '@/composables/useIsMobile'
import {useBottomBannersOffset} from '@/composables/useBottomBanners'

const props = defineProps<{
	taskIds: number[],
	allSelected: boolean,
	projectId: number,
}>()

const emit = defineEmits<{
	selectAll: [],
	clear: [],
}>()

const {isPending, mutateAsync} = useBulkUpdateTasksMutation()
const isMobile = useIsMobile()

const dueDate = ref<Date | null>(null)
const priority = ref<number>(PRIORITIES.UNSET)
const assignees = ref<User[]>([])

const dueDateTrigger = ref<ComponentPublicInstance | null>(null)
const priorityTrigger = ref<ComponentPublicInstance | null>(null)
const assigneesTrigger = ref<ComponentPublicInstance | null>(null)
const moveTrigger = ref<ComponentPublicInstance | null>(null)

// BottomBanners is not mounted in quick-add mode or unit tests.
const hasStack = document.getElementById('bottom-banners-actions') !== null
const {left, right} = useElementBounding(useTemplateRef('spacer'))
const bannersOffset = useBottomBannersOffset(() => ({left: left.value, right: right.value}))

async function apply(values: BulkUpdateTasksInput['values']): Promise<boolean> {
	if (isPending.value) {
		return false
	}
	try {
		await mutateAsync({taskIds: props.taskIds, values})
	} catch {
		// The mutation shows the error.
		return false
	}
	return true
}

async function applyFromPopup(
	values: BulkUpdateTasksInput['values'],
	close: () => void,
	trigger: ComponentPublicInstance | null,
) {
	if (await apply(values)) {
		close()
		trigger?.$el.focus()
	}
}

function applyDueDate(close: () => void) {
	return applyFromPopup({due_date: dueDate.value?.toISOString() ?? ''}, close, dueDateTrigger.value)
}

function applyPriority(close: () => void) {
	return applyFromPopup({priority: priority.value}, close, priorityTrigger.value)
}

function applyAssignees(close: () => void) {
	return applyFromPopup({assignees: assignees.value}, close, assigneesTrigger.value)
}

async function moveTo(project: ProjectResponse | null, close: () => void) {
	if (project === null) {
		return
	}
	if (await apply({project_id: project.id})) {
		close()
		emit('clear')
	}
}

useEventListener(window, 'keydown', (event: KeyboardEvent) => {
	if (event.key !== 'Escape' || event.defaultPrevented) {
		return
	}
	if (document.querySelector('.popup.is-open, dialog[open]')) {
		return
	}
	if (isTypingTarget(event)) {
		return
	}
	emit('clear')
})
</script>

<style lang="scss" scoped>
.bulk-edit-bar {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	justify-content: space-between;
	gap: .5rem 1rem;
	margin: 0 .75rem calc(.75rem + env(safe-area-inset-bottom));
	padding: .5rem .75rem;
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

// One scrollable row keeps the bar short on narrow screens; the popups live in the top layer.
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

.bulk-edit-bar__card {
	margin: 0;
}

.bulk-edit-bar__form {
	display: flex;
	flex-direction: column;
	gap: .75rem;
	min-inline-size: min(20rem, 80vw);
}

.bulk-edit-bar__hint {
	max-inline-size: 20rem;
}
</style>
