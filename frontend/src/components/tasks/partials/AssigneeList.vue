<script setup lang="ts" generic="T extends IUser">
import type {User as IUser} from '@/client/generated'
import BaseButton from '@/components/base/BaseButton.vue'
import UserNameTag from '@/components/misc/UserNameTag.vue'
import {getDisplayName} from '@/helpers/user'

withDefaults(defineProps<{
	assignees: T[],
	disabled?: boolean,
	projectId?: number,
	/** add this boolean prop to enable removal of assignees */
	canRemove?: boolean,
}>(), {
	canRemove: false,
})

defineEmits<{
	remove: [user: T],
}>()
</script>

<template>
	<div
		v-if="assignees.length > 0"
		class="assignees-list"
	>
		<span
			v-for="user in assignees"
			:key="user.id"
			class="assignee"
		>
			<UserNameTag
				:project-id="projectId"
				:user="user"
			/>
			<BaseButton
				v-if="canRemove && !disabled"
				class="remove-assignee"
				:aria-label="$t('task.detail.removeAssignee', {user: getDisplayName(user)})"
				@click="$emit('remove', user)"
			>
				<Icon icon="times" />
			</BaseButton>
		</span>
	</div>
</template>

<style scoped lang="scss">
.assignees-list {
	display: flex;
	flex-wrap: wrap;
	min-inline-size: 0;
	gap: .25rem .4rem;
}

.assignee {
	display: inline-flex;
	align-items: center;
	gap: .25rem;
	min-inline-size: 0;
	max-inline-size: 100%;

}

.remove-assignee {
	flex: 0 0 auto;
	display: inline-grid;
	place-items: center;
	color: var(--danger);
	font-size: .75rem;
	inline-size: 24px;
	block-size: 24px;
	border-radius: $radius;

	&:hover {
		background: var(--grey-100);
	}
}
</style>
