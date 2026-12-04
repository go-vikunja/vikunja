<template>
	<div>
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
			:can-be-admin="share => !share.is_guest"
			:add="(projectId, user) => createShare.mutateAsync({projectId, username: user.username})"
			:update-permission="(projectId, share, permission) => updateShare.mutateAsync({
				projectId,
				username: share.username,
				permission,
			})"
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
				<td>
					{{ getDisplayName(share) }}
					<GuestBadge
						v-if="share.is_guest"
						class="mis-2"
					/>
					<span
						v-if="share.pending"
						v-cy="'guest-pending-badge'"
						class="tag mis-2"
					>{{ $t('project.share.guest.pending') }}</span>
					<small
						v-if="share.is_guest && share.email"
						v-cy="'guest-email'"
						class="is-block has-text-grey"
					>{{ share.email }}</small>
					<XButton
						v-if="canInviteGuests && share.pending"
						v-cy="'guest-resend'"
						variant="secondary"
						class="mbs-2"
						:loading="resendInvite.isPending.value"
						@click="resendInvite.mutate({projectId, username: share.username})"
					>
						{{ $t('project.share.guest.resend') }}
					</XButton>
				</td>
				<td>
					<b
						v-if="share.id === authStore.info?.id"
						class="is-success"
					>{{ $t('project.share.userTeam.you') }}</b>
				</td>
			</template>
		</SharingList>

		<GuestInviteForm
			v-if="userIsAdmin && canInviteGuests"
			:project-id="projectId"
		/>
	</div>
</template>

<script setup lang="ts">
import {computed, ref} from 'vue'
import {useQuery} from '@tanstack/vue-query'
import {
	projectUserSharesQuery,
	useCreateProjectUserShareMutation,
	useUpdateProjectUserShareMutation,
	useDeleteProjectUserShareMutation,
	useResendProjectGuestInviteMutation,
} from '@/client/queries/projectShares'
import {useUserSearch} from '@/composables/useUserSearch'
import {getDisplayName} from '@/helpers/user'
import {useAuthStore} from '@/stores/auth'
import {useConfigStore} from '@/stores/config'
import {PRO_FEATURE} from '@/constants/proFeatures'
import SharingList from '@/components/sharing/SharingList.vue'
import User from '@/components/misc/User.vue'
import GuestBadge from '@/components/misc/GuestBadge.vue'
import GuestInviteForm from '@/components/sharing/GuestInviteForm.vue'

const props = defineProps<{
	projectId: number
	userIsAdmin: boolean
}>()

const authStore = useAuthStore()
const configStore = useConfigStore()
const canInviteGuests = computed(() => authStore.currentAccount?.is_admin === true
	&& configStore.isProFeatureEnabled(PRO_FEATURE.GUEST_USERS)
	&& configStore.auth.local.enabled)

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
const resendInvite = useResendProjectGuestInviteMutation()
</script>
