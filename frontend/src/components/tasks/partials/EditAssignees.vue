<template>
	<Multiselect
		v-model="assignees"
		class="edit-assignees"
		:class="{'has-assignees': assignees.length > 0}"
		:loading="usersLoading || saving"
		:disabled="disabled"
		:aria-busy="saving"
		:placeholder="$t('task.assignee.placeholder')"
		:multiple="true"
		:search-results="foundUsers"
		:show-empty="true"
		label="name"
		:select-placeholder="$t('task.assignee.selectPlaceholder')"
		:autocomplete-enabled="false"
		@search="findUser"
		@select="addAssignee"
		@focus="preloadUsers"
	>
		<template #items="{items}">
			<AssigneeList
				:assignees="items"
				:project-id="projectId"
				:disabled="disabled"
				can-remove
				@remove="removeAssignee"
			/>
		</template>
		<template #searchResult="{option: user}">
			<UserNameTag
				:user="user"
			/>
		</template>
	</Multiselect>
</template>

<script setup lang="ts">
import {ref, computed, watch} from 'vue'
import {useI18n} from 'vue-i18n'

import UserNameTag from '@/components/misc/UserNameTag.vue'
import Multiselect from '@/components/input/Multiselect.vue'

import {useProjectUserSearch} from '@/composables/useUserSearch'
import {success} from '@/message'
import {useAuthStore} from '@/stores/auth'
import {useAddTaskAssigneeMutation, useRemoveTaskAssigneeMutation} from '@/client/queries/taskMutations'

import type {User as IUser} from '@/client/generated'
import {getDisplayName, type UserWithId} from '@/helpers/user'
import AssigneeList from '@/components/tasks/partials/AssigneeList.vue'

const props = withDefaults(defineProps<{
	modelValue: IUser[] | undefined,
	taskId: number,
	projectId: number,
	disabled?: boolean,
}>(), {
	disabled: false,
})

const emit = defineEmits<{
	'update:modelValue': [value: IUser[] | undefined],
	'save-status': [status: 'saving' | 'saved' | 'error'],
}>()

const authStore = useAuthStore()
const addAssigneeMutation = useAddTaskAssigneeMutation()
const removeAssigneeMutation = useRemoveTaskAssigneeMutation()
const {t} = useI18n({useScope: 'global'})

const userSearch = ref('')
const searchEnabled = ref(false)
const {users: userResults, isFetching: usersLoading} = useProjectUserSearch(() => props.projectId, userSearch, searchEnabled)
const assignees = ref<UserWithId[]>([])
const saving = ref(false)

function preloadUsers() {
	searchEnabled.value = true
}

watch(
	() => props.modelValue,
	(value) => {
		assignees.value = withIds(value ?? [])
	},
	{
		immediate: true,
		deep: true,
	},
)

async function saveAssignee(user: UserWithId, adding: boolean) {
	if (saving.value || props.disabled) return
	saving.value = true
	emit('save-status', 'saving')
	try {
		const mutation = adding ? addAssigneeMutation : removeAssigneeMutation
		await mutation.mutateAsync({user, taskId: props.taskId})
		const remaining = withIds(props.modelValue ?? []).filter(assignee => assignee.id !== user.id)
		assignees.value = adding ? [...remaining, user] : remaining
		emit('update:modelValue', assignees.value)
		emit('save-status', 'saved')
		success({message: t(adding ? 'task.assignee.assignSuccess' : 'task.assignee.unassignSuccess')})
	} catch {
		assignees.value = withIds(props.modelValue ?? [])
		emit('save-status', 'error')
	} finally {
		saving.value = false
	}
}

function addAssignee(user: UserWithId) {
	if (saving.value || props.disabled) {
		// The multiselect may already have shown the click locally.
		assignees.value = withIds(props.modelValue ?? [])
		return
	}
	return saveAssignee(user, true)
}

function removeAssignee(user: UserWithId) {
	return saveAssignee(user, false)
}

function findUser(query = '') {
	userSearch.value = query
	searchEnabled.value = true
}

function withIds(users: IUser[]): UserWithId[] {
	return users.flatMap(user => user.id === undefined ? [] : [{...user, id: user.id}])
}

const foundUsers = computed(() => withIds(userResults.value)
	.filter(({id}) => !assignees.value.some(assignee => assignee.id === id))
	.map(user => ({...user, name: getDisplayName(user)}))
	.sort((a, b) => {
		if (a.id === authStore.info?.id) return -1
		if (b.id === authStore.info?.id) return 1
		return a.name.localeCompare(b.name)
	}),
)
</script>

<style lang="scss">
.edit-assignees.has-assignees.multiselect {
	.input {
		padding-inline-start: 0;
	}

	.assignees-list {
		flex-basis: 100%;
		padding: .375rem .25rem 0;
	}
}
</style>
