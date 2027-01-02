<template>
	<!-- Keeps the end of the page scrollable out from under the floating bar. -->
	<div
		ref="spacer"
		class="d-print-none"
		:style="{blockSize: `${bannersOffset}px`}"
	>
		<Teleport to="#bottom-banners-actions">
			<section
				ref="bar"
				class="bulk-edit-bar"
				:aria-label="$t('task.bulkEdit.label')"
			>
				<div class="bulk-edit-bar__selection">
					<span
						class="bulk-edit-bar__count"
						role="status"
					>
						{{ countLabel }}
					</span>
					<XButton
						v-if="!selection.allSelected.value && !selection.limitReached.value"
						variant="tertiary"
						@click="selection.selectAll()"
					>
						{{ selectAllLabel ?? $t('task.bulkEdit.selectAll') }}
					</XButton>
					<XButton
						v-if="selection.matchingTotal.value !== undefined"
						variant="tertiary"
						@click="selectAllMatching()"
					>
						{{ $t('task.bulkEdit.selectAllMatching', {count: selection.matchingTotal.value}, selection.matchingTotal.value) }}
					</XButton>
				</div>

				<div class="bulk-edit-bar__actions">
					<XButton
						v-tooltip="$t('task.bulkEdit.markDone')"
						variant="secondary"
						icon="check"
						:shadow="false"
						:wrap="false"
						:loading="isPending"
						:aria-label="$t('task.bulkEdit.markDone')"
						@click="apply({done: true})"
					/>
					<XButton
						v-tooltip="$t('task.bulkEdit.markUndone')"
						variant="secondary"
						icon="undo"
						:shadow="false"
						:wrap="false"
						:loading="isPending"
						:aria-label="$t('task.bulkEdit.markUndone')"
						@click="apply({done: false})"
					/>

					<Popup
						placement="top-start"
						:anchor="dueDateTrigger?.$el"
						sheet-on-mobile
						:sheet-title="$t('task.detail.properties.dueDate')"
					>
						<template #trigger="{toggle}">
							<XButton
								ref="dueDateTrigger"
								v-tooltip="$t('task.detail.properties.dueDate')"
								variant="secondary"
								icon="calendar"
								:shadow="false"
								:wrap="false"
								:aria-label="$t('task.detail.properties.dueDate')"
								@click.stop="toggle()"
							/>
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
								v-tooltip="$t('task.attributes.priority')"
								variant="secondary"
								icon="exclamation"
								:shadow="false"
								:wrap="false"
								:aria-label="$t('task.attributes.priority')"
								@click.stop="toggle()"
							/>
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
								v-tooltip="$t('task.bulkEdit.replaceAssignees')"
								variant="secondary"
								icon="users"
								:shadow="false"
								:wrap="false"
								:aria-label="$t('task.bulkEdit.replaceAssignees')"
								@click.stop="toggle()"
							/>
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
										results-placement="top"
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
						placement="top"
						:anchor="labelsTrigger?.$el"
						sheet-on-mobile
						:sheet-title="labelsTitle"
					>
						<template #trigger="{toggle, isOpen}">
							<XButton
								ref="labelsTrigger"
								v-tooltip="$t('label.title')"
								variant="secondary"
								icon="tags"
								:shadow="false"
								:wrap="false"
								:aria-label="$t('label.title')"
								:aria-expanded="isOpen"
								@click.stop="toggle()"
							/>
						</template>
						<template #content="{isOpen, close}">
							<Card
								v-if="isOpen"
								:title="isMobile ? '' : labelsTitle"
								class="bulk-edit-bar__card"
							>
								<BulkLabelChecklist
									:tasks="selection.selectedTasks.value"
									:pending="isPending"
									@apply="changes => applyFromPopup({}, close, labelsTrigger, changes)"
								/>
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
								v-tooltip="$t('task.detail.actions.moveProject')"
								variant="secondary"
								icon="list"
								:shadow="false"
								:wrap="false"
								:aria-label="$t('task.detail.actions.moveProject')"
								@click.stop="toggle()"
							/>
						</template>
						<template #content="{isOpen, close}">
							<Card
								v-if="isOpen"
								class="bulk-edit-bar__card"
							>
								<BulkMoveProject
									:source-project-id="projectId"
									:pending="isPending"
									:move="(project, bucket) => moveTo(project, bucket, close)"
								/>
							</Card>
						</template>
					</Popup>

					<XButton
						v-tooltip="favoriteLabel"
						variant="secondary"
						:icon="allFavorite ? 'star' : ['far', 'star']"
						:shadow="false"
						:wrap="false"
						:loading="isPending"
						:aria-label="favoriteLabel"
						@click="apply({is_favorite: !allFavorite})"
					/>
				</div>

				<XButton
					ref="clearTrigger"
					v-tooltip="$t('input.multiselect.clear')"
					variant="tertiary"
					icon="times"
					:wrap="false"
					:aria-label="$t('input.multiselect.clear')"
					@click="selection.clear()"
				/>
			</section>
		</Teleport>

		<Modal
			:enabled="confirmation !== null"
			:teleport-to="confirmHost"
			@close="settleConfirmation(false)"
			@submit="settleConfirmation(true)"
		>
			<template #header>
				<span>{{ $t('task.bulkEdit.confirmTitle', {count: confirmTotal}, confirmTotal) }}</span>
			</template>
			<template #text>
				<p class="tw:text-balance">
					{{ $t('task.bulkEdit.confirmText') }}
				</p>
			</template>
		</Modal>
	</div>
</template>

<script setup lang="ts">
import {computed, onBeforeUnmount, ref, useTemplateRef, type ComponentPublicInstance} from 'vue'
import {useElementBounding, useEventListener} from '@vueuse/core'
import {useI18n} from 'vue-i18n'

import BaseButton from '@/components/base/BaseButton.vue'
import Modal from '@/components/misc/Modal.vue'
import Popup from '@/components/misc/Popup.vue'
import DatepickerPanel from '@/components/input/DatepickerPanel.vue'
import PrioritySelect from '@/components/tasks/partials/PrioritySelect.vue'
import BulkLabelChecklist from '@/components/tasks/partials/BulkLabelChecklist.vue'
import EditAssignees from '@/components/tasks/partials/EditAssignees.vue'
import BulkMoveProject from '@/components/tasks/partials/BulkMoveProject.vue'

import {
	useBulkUpdateTasksMutation,
	type BulkUpdateTasksInput,
	type TaskSelectionTarget,
} from '@/client/queries/taskMutations'
import type {TaskSelection} from '@/composables/useTaskSelection'
import type {User} from '@/client/generated'
import {PRIORITIES} from '@/constants/priorities'
import {isTypingTarget} from '@/helpers/shortcut'
import {useBottomBannersOffset} from '@/composables/useBottomBanners'
import {useIsMobile} from '@/composables/useIsMobile'
import {captureFocus} from '@/composables/useFocusAfterRemoval'

const props = defineProps<{
	selection: Pick<
		TaskSelection,
		| 'target'
		| 'selectedTasks'
		| 'count'
		| 'allSelected'
		| 'limitReached'
		| 'matchingTotal'
		| 'selectAll'
		| 'selectAllMatching'
		| 'clear'
	>,
	projectId: number,
	selectAllLabel?: string,
}>()

const {t} = useI18n({useScope: 'global'})

const {isPending, mutateAsync} = useBulkUpdateTasksMutation()

const selectedCount = computed(() => props.selection.count.value)
const countLabel = computed(() => {
	const count = selectedCount.value
	if (props.selection.target.value.kind === 'query') {
		return t('task.bulkEdit.selectedAll', {count}, count)
	}
	return props.selection.limitReached.value
		? t('task.bulkEdit.selectedMaximum', {count}, count)
		: t('task.bulkEdit.selected', {count}, count)
})

const isMobile = useIsMobile()
const labelsTitle = computed(() => t('task.bulkEdit.labelsTitle', {count: selectedCount.value}, selectedCount.value))
// Only the loaded rows are known in query mode, so it always favorites rather than guess.
const allFavorite = computed(() => props.selection.target.value.kind === 'ids'
	&& props.selection.selectedTasks.value.every(task => task.is_favorite))
const favoriteLabel = computed(() => allFavorite.value
	? t('task.detail.actions.unfavorite')
	: t('task.detail.actions.favorite'))

const dueDate = ref<Date | null>(null)
const priority = ref<number>(PRIORITIES.UNSET)
const assignees = ref<User[]>([])

const dueDateTrigger = ref<ComponentPublicInstance | null>(null)
const priorityTrigger = ref<ComponentPublicInstance | null>(null)
const labelsTrigger = ref<ComponentPublicInstance | null>(null)
const assigneesTrigger = ref<ComponentPublicInstance | null>(null)
const moveTrigger = ref<ComponentPublicInstance | null>(null)
const clearTrigger = ref<ComponentPublicInstance | null>(null)

const confirmation = ref<((confirmed: boolean) => void) | null>(null)
// Kept after the dialog closes so its text does not change during the fade-out.
const confirmTotal = ref(0)
const confirmHost = ref<string | HTMLElement>('body')
const bar = useTemplateRef('bar')

function confirmQuery(total: number) {
	confirmTotal.value = total
	// showModal() hides every popover the dialog is not nested in.
	confirmHost.value = bar.value?.querySelector<HTMLElement>('.popup.is-open') ?? 'body'
	return new Promise<boolean>(resolve => { confirmation.value = resolve })
}

function settleConfirmation(confirmed: boolean) {
	confirmation.value?.(confirmed)
	confirmation.value = null
}

onBeforeUnmount(() => settleConfirmation(false))

async function selectAllMatching() {
	const moveFocus = captureFocus()
	props.selection.selectAllMatching()
	await moveFocus(() => clearTrigger.value?.$el)
}

function isSameQuery(a: TaskSelectionTarget, b: TaskSelectionTarget) {
	return a.kind === 'query' && b.kind === 'query' && a.selector === b.selector
}

const {left, right} = useElementBounding(useTemplateRef('spacer'))
const bannersOffset = useBottomBannersOffset(() => ({left: left.value, right: right.value}))

async function apply(values: BulkUpdateTasksInput['values'], labelChanges?: BulkUpdateTasksInput['labelChanges']): Promise<boolean> {
	if (isPending.value || confirmation.value) {
		return false
	}
	const target = props.selection.target.value
	if (target.kind === 'query' && !await confirmQuery(target.total)) {
		return false
	}
	try {
		await mutateAsync({target, values, labelChanges})
	} catch {
		// The mutation shows the error.
		return false
	}
	// The matched tasks have changed or left the view, so the selection no longer describes them.
	if (isSameQuery(target, props.selection.target.value)) {
		props.selection.clear()
	}
	return true
}

async function applyFromPopup(
	values: BulkUpdateTasksInput['values'],
	close: () => void,
	trigger: ComponentPublicInstance | null,
	labelChanges?: BulkUpdateTasksInput['labelChanges'],
) {
	const moveFocus = captureFocus()
	if (await apply(values, labelChanges)) {
		close()
		await moveFocus(() => trigger?.$el, () => document.getElementById('main-content'))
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

async function moveTo(project: number, bucket: number | undefined, close: () => void) {
	const moveFocus = captureFocus()
	// No bucket_id key at all for the default: `fields` is built from the keys.
	const moved = await apply(bucket === undefined ? {project_id: project} : {project_id: project, bucket_id: bucket})
	if (moved) {
		close()
		await moveFocus(() => moveTrigger.value?.$el, () => document.getElementById('main-content'))
	}
	return moved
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
	props.selection.clear()
})
</script>

<style lang="scss" scoped>
.bulk-edit-bar {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: .5rem;
	margin: 0 .75rem calc(.75rem + env(safe-area-inset-bottom));
	padding: .5rem .75rem;
	border-radius: $radius;
	background: var(--white);
	box-shadow: var(--shadow-lg);
}

.bulk-edit-bar__selection {
	display: flex;
	flex: 1 1 0;
	flex-wrap: wrap;
	align-items: center;
	gap: .5rem;
}

// The popups live in the top layer, so overflow-x does not clip them.
.bulk-edit-bar__actions {
	display: flex;
	align-items: center;
	gap: .25rem;
	max-inline-size: 100%;
	padding: .25rem;
	overflow-x: auto;

	@media screen and (max-width: $tablet) {
		order: 1;
		flex-basis: 100%;
	}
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
