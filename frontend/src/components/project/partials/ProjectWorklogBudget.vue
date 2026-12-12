<template>
	<section class="worklog-budget" :aria-label="$t('project.worklogBudget.title')">
		<h3 class="has-text-weight-semibold">{{ $t('project.worklogBudget.title') }}</h3>
		<p class="help">{{ $t('project.worklogBudget.hint') }}</p>
		<p v-if="isError" class="help is-danger" role="alert">
			{{ $t('project.worklogBudget.failed') }}
			<XButton type="button" variant="tertiary" @click="refetch()">{{ $t('project.worklogBudget.retry') }}</XButton>
		</p>
		<dl v-else class="worklog-budget__metrics" :aria-busy="isPending">
			<div>
				<dt>{{ $t('project.worklogBudget.budget') }}</dt>
				<dd>{{ isPending ? '—' : budgetMinutes ? hoursText(budgetMinutes) : $t('project.worklogBudget.unset') }}</dd>
			</div>
			<div>
				<dt>{{ $t('project.worklogBudget.logged') }}</dt>
				<dd>{{ isPending ? '—' : hoursText(loggedMinutes) }}</dd>
			</div>
			<div v-if="budgetMinutes" :class="{'has-text-danger': remaining < 0}">
				<dt>{{ $t(remaining < 0 ? 'project.worklogBudget.over' : 'project.worklogBudget.remaining') }}</dt>
				<dd>{{ hoursText(Math.abs(remaining)) }}</dd>
			</div>
		</dl>
		<form v-if="canEdit && isSuccess" class="worklog-budget__form" @submit.prevent="save">
			<div>
				<label class="label" :for="inputId">{{ $t('project.worklogBudget.input') }}</label>
				<FormInput
					:id="inputId"
					:model-value="draft"
					type="number"
					min="0"
					:max="MAX_PROJECT_BUDGET_HOURS"
					step="any"
					inputmode="decimal"
					:aria-describedby="inputId + '-help'"
					:disabled="mutation.isPending.value"
					@update:model-value="edit"
				/>
				<p :id="inputId + '-help'" class="help">{{ $t('project.worklogBudget.inputHint') }}</p>
			</div>
			<XButton type="submit" :disabled="!changed || mutation.isPending.value" :loading="mutation.isPending.value">
				{{ $t('project.worklogBudget.save') }}
			</XButton>
		</form>
		<p v-if="message" class="help" :class="{'is-danger': message !== 'saved'}" :role="message === 'saved' ? 'status' : 'alert'">
			{{ $t('project.worklogBudget.' + message) }}
		</p>
	</section>
</template>

<script setup lang="ts">
import {computed, ref, useId, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import FormInput from '@/components/input/FormInput.vue'
import {useProjectWorklogBudget, useUpdateProjectWorklogBudget} from '@/client/queries/worklogs'
import {MAX_PROJECT_BUDGET_HOURS, parseProjectBudgetHours, projectBudgetHoursForInput} from '@/helpers/projectWorklogBudget'

const props = defineProps<{projectId: number, canEdit: boolean}>()
const {t, n} = useI18n({useScope: 'global'})
const inputId = useId()
const {data, isError, isPending, isSuccess, refetch} = useProjectWorklogBudget(() => props.projectId)
const mutation = useUpdateProjectWorklogBudget()
const budgetMinutes = computed(() => data.value?.budgetMinutes ?? 0)
const loggedMinutes = computed(() => data.value?.loggedMinutes ?? 0)
const remaining = computed(() => budgetMinutes.value - loggedMinutes.value)
const draft = ref('')
const message = ref<'saved' | 'invalid' | 'saveFailed' | ''>('')
const minutes = computed(() => parseProjectBudgetHours(draft.value))
const changed = computed(() => minutes.value !== budgetMinutes.value)

watch([() => props.projectId, budgetMinutes], ([id, value], previous) => {
	const [previousId, previousValue] = previous ?? []
	if (id !== previousId || draft.value === projectBudgetHoursForInput(previousValue ?? 0)) {
		draft.value = projectBudgetHoursForInput(value)
		message.value = ''
	}
}, {immediate: true})

function hoursText(value: number) {
	return t('project.worklogBudget.hours', {hours: n(value / 60, {maximumFractionDigits: 2})})
}
function edit(value: unknown) {
	draft.value = String(value ?? '')
	message.value = ''
}
async function save() {
	if (!props.canEdit || !isSuccess.value || !changed.value || mutation.isPending.value) return
	const id = props.projectId
	const value = minutes.value
	if (value === null) {
		message.value = 'invalid'
		return
	}
	try {
		await mutation.mutateAsync({id, minutes: value})
		if (id !== props.projectId) return
		draft.value = projectBudgetHoursForInput(value)
		message.value = 'saved'
	} catch {
		if (id === props.projectId) message.value = 'saveFailed'
	}
}
</script>

<style scoped>
.worklog-budget {
	margin-block: 1rem;
	border-block-end: 1px solid var(--card-border-color);
	padding-block-end: 1rem;
}

.worklog-budget__metrics,
.worklog-budget__form {
	display: flex;
	align-items: flex-start;
	flex-wrap: wrap;
	gap: .75rem 1.5rem;
	margin-block-start: .75rem;
}

.worklog-budget__metrics dt {
	font-size: .8rem;
}

.worklog-budget__metrics dd {
	font-weight: 650;
}
</style>
