<template>
	<SharingList
		v-model:search="search"
		:project-id="projectId"
		:user-is-admin="userIsAdmin"
		:shares="shares"
		:candidates="candidates"
		:search-loading="isFetching"
		search-label="username"
		:is-mutating="createShare.isPending.value || updateShare.isPending.value || deleteShare.isPending.value"
		:type-name="$t('project.share.userTeam.typeUser', 1)"
		:type-names="$t('project.share.userTeam.typeUser', 2)"
		:share-name="getDisplayName"
		:add="(projectId, user) => createShare.mutateAsync({projectId, username: user.username})"
		:update-permission="(projectId, share, permission) => updateShare.mutateAsync({projectId, username: share.username, permission})"
		:remove="(projectId, share) => deleteShare.mutateAsync({projectId, username: share.username})"
	>
		<template #candidate="{candidate}">
			<User
				:avatar-size="24"
				:show-username="true"
				:user="candidate"
			/>
		</template>
		<template #share="{share}">
			<td>{{ getDisplayName(share) }}</td>
			<td>
				<b
					v-if="share.id === authStore.info?.id"
					class="is-success"
				>{{ $t('project.share.userTeam.you') }}</b>
			</td>
		</template>
		<template
			v-if="canTransferOwner"
			#actions="{share}"
		>
			<XButton
				v-if="!share.bot_owner_id"
				variant="secondary"
				class="mie-2"
				:aria-disabled="transferOwner.isPending.value || undefined"
				@click="openTransfer(share)"
			>
				{{ $t('project.share.transferOwner.action') }}
			</XButton>
		</template>
	</SharingList>

	<Modal
		:enabled="transferTarget !== null"
		@close="transferTarget = null"
		@submit="transfer()"
	>
		<template #header>
			<span>{{ $t('project.share.transferOwner.header', {project: projectTitle}) }}</span>
		</template>
		<template #text>
			<p v-if="transferTarget">
				{{ $t('project.share.transferOwner.text', {user: getDisplayName(transferTarget), project: projectTitle}) }}
			</p>
		</template>
		<template #actions>
			<XButton
				variant="tertiary"
				@click="transferTarget = null"
			>
				{{ $t('misc.cancel') }}
			</XButton>
			<XButton
				danger
				:loading="transferOwner.isPending.value"
				@click="transfer()"
			>
				{{ $t('project.share.transferOwner.confirm') }}
			</XButton>
		</template>
	</Modal>
</template>

<script setup lang="ts">
import {computed, ref, watch} from 'vue'
import {useQuery} from '@tanstack/vue-query'
import {projectUserSharesQuery, useCreateProjectUserShareMutation, useUpdateProjectUserShareMutation, useDeleteProjectUserShareMutation, useTransferProjectOwnerMutation} from '@/client/queries/projectShares'
import {useUserSearch} from '@/composables/useUserSearch'
import {getDisplayName} from '@/helpers/user'
import {useAuthStore} from '@/stores/auth'
import SharingList from '@/components/sharing/SharingList.vue'
import User from '@/components/misc/User.vue'
import Modal from '@/components/misc/Modal.vue'
import XButton from '@/components/input/Button.vue'

const props = defineProps<{
	projectId: number
	userIsAdmin: boolean
	canTransferOwner: boolean
	projectTitle: string
}>()

const authStore = useAuthStore()

function hasUsername<T extends {username?: string}>(user: T): user is T & {username: string} {
	return Boolean(user.username)
}

const {data} = useQuery(computed(() => ({...projectUserSharesQuery(props.projectId), enabled: props.projectId > 0})))
const shares = computed(() => (data.value ?? []).filter(hasUsername))
const search = ref('')
const {users, isFetching} = useUserSearch(search)
const candidates = computed(() => users.value.filter(hasUsername).filter(user => user.id !== authStore.info?.id))

const createShare = useCreateProjectUserShareMutation()
const updateShare = useUpdateProjectUserShareMutation()
const deleteShare = useDeleteProjectUserShareMutation()
const transferOwner = useTransferProjectOwnerMutation()

const transferTarget = ref<(typeof shares.value)[number] | null>(null)
watch(() => props.projectId, () => { transferTarget.value = null })

function openTransfer(share: NonNullable<typeof transferTarget.value>) {
	if (transferOwner.isPending.value) return
	transferTarget.value = share
}

function transfer() {
	const target = transferTarget.value
	if (!target?.id || transferOwner.isPending.value) return
	transferOwner.mutate({projectId: props.projectId, ownerId: target.id}, {
		onSettled: () => { transferTarget.value = null },
	})
}
</script>
