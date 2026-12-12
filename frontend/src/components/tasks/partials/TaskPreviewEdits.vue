<template>
	<section class="preview-edit" aria-label="任务快捷编辑">
		<h3>快捷编辑</h3>
		<EditAssignees
			:model-value="task.assignees"
			:project-id="task.project_id"
			:task-id="task.id"
			:disabled="updating"
			@save-status="assigneeStatus = $event"
		/>
		<p v-if="assigneeStatus" :role="assigneeStatus === 'error' ? 'alert' : 'status'">
			{{ assigneeMessages[assigneeStatus] }}
		</p>
		<form class="preview-edit__fields" @submit.prevent="save">
			<div>
				<label :for="dateId">截止日期</label>
				<FormInput :id="dateId" :model-value="dueDate" type="datetime-local" @update:model-value="dueDate = String($event)" :disabled="updating" />
			</div>
			<div>
				<span class="preview-edit__label">优先级</span>
				<PrioritySelect v-model="priority" :disabled="updating" />
			</div>
			<div class="preview-edit__actions">
				<XButton type="submit" variant="secondary" :disabled="!changed || updating || assigneeStatus === 'saving'" :loading="updating">
					保存日期和优先级
				</XButton>
				<p v-if="feedback" :role="failed ? 'alert' : 'status'">{{ feedback }}</p>
			</div>
		</form>
	</section>
</template>

<script setup lang="ts">
import {computed, ref, useId, watch} from 'vue'
import EditAssignees from '@/components/tasks/partials/EditAssignees.vue'
import PrioritySelect from '@/components/tasks/partials/PrioritySelect.vue'
import FormInput from '@/components/input/FormInput.vue'
import {formatDate} from '@/helpers/time/formatDate'
import {useUpdateTaskMutation} from '@/client/queries/taskMutations'
import type {TaskResponse} from '@/client/queries/tasks'

const props = defineProps<{task: TaskResponse}>()
const mutation = useUpdateTaskMutation()
const dateId = useId()
const updating = mutation.isPending
const feedback = ref('')
const failed = ref(false)
const assigneeStatus = ref<'saving' | 'saved' | 'error' | null>(null)
const assigneeMessages = {saving: '正在保存负责人…', saved: '负责人已更新。', error: '负责人未保存，请重试。'}

const liveDate = computed(() => props.task.due_date ? formatDate(props.task.due_date, 'YYYY-MM-DD[T]HH:mm') ?? '' : '')
const livePriority = computed(() => props.task.priority ?? 0)
const dueDate = ref(liveDate.value)
const priority = ref(livePriority.value)
const changed = computed(() => dueDate.value !== liveDate.value || priority.value !== livePriority.value)

watch(liveDate, (value, previous) => {
	if (dueDate.value === previous) dueDate.value = value
})
watch(livePriority, (value, previous) => {
	if (priority.value === previous) priority.value = value
})
watch([dueDate, priority], () => {
	feedback.value = ''
	failed.value = false
})

async function save() {
	if (updating.value || !changed.value || assigneeStatus.value === 'saving') return
	const date = dueDate.value ? new Date(dueDate.value) : null
	if (date && !Number.isFinite(date.getTime())) {
		failed.value = true
		feedback.value = '请输入有效的截止日期。'
		return
	}
	try {
		await mutation.mutateAsync({
			id: props.task.id,
			...(dueDate.value !== liveDate.value ? {due_date: date?.toISOString() ?? ''} : {}),
			...(priority.value !== livePriority.value ? {priority: priority.value} : {}),
		})
		failed.value = false
		feedback.value = '日期和优先级已保存。'
	} catch {
		failed.value = true
		feedback.value = '更改未保存，请检查编辑权限后重试。'
	}
}
</script>

<style scoped lang="scss">
.preview-edit { margin: 0 1.5rem 1.25rem; padding: .85rem; border: 1px solid var(--card-border-color); border-radius: .5rem; }
.preview-edit h3 { margin-block-end: .6rem; color: var(--text-strong); font-weight: 650; }
.preview-edit__fields { margin-block-start: .7rem; display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, .7fr); gap: .6rem; }
.preview-edit__fields label, .preview-edit__label { display: block; margin-block-end: .25rem; font-size: .82rem; }
.preview-edit__actions { grid-column: 1 / -1; }
.preview-edit p { margin-block: .4rem 0; font-size: .8rem; }
.preview-edit [role="alert"] { color: var(--danger); }
@media (max-width: 420px) {
	.preview-edit__fields { grid-template-columns: minmax(0, 1fr); }
}
</style>
