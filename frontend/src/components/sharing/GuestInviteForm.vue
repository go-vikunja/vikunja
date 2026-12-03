<template>
	<form
		v-cy="'guest-invite-form'"
		class="mbs-4 mbe-4"
		@submit.prevent="invite"
	>
		<h3 class="has-text-weight-bold share-heading">
			{{ $t('project.share.guest.title') }}
		</h3>
		<p class="help mbe-2">
			{{ $t('project.share.guest.description') }}
		</p>

		<FormField :label="$t('user.auth.email')">
			<template #default="{id}">
				<FormInput
					:id="id"
					v-model="email"
					data-cy="guest-invite-email"
					type="email"
					required
					autocomplete="off"
				/>
			</template>
		</FormField>

		<FormCheckbox
			v-model="randomUsername"
			data-cy="guest-invite-random-username"
			:label="$t('project.share.guest.randomUsername')"
		/>
		<FormField
			v-if="!randomUsername"
			:label="$t('user.auth.username')"
		>
			<template #default="{id}">
				<FormInput
					:id="id"
					v-model="username"
					data-cy="guest-invite-username"
					type="text"
					required
					autocomplete="off"
				/>
			</template>
		</FormField>

		<FormField :label="$t('project.share.permission.title')">
			<template #default="{id}">
				<FormSelect
					:id="id"
					v-model="permission"
					data-cy="guest-invite-permission"
					:options="permissionOptions"
				/>
			</template>
		</FormField>

		<Message
			v-if="errorMessage"
			v-cy="'guest-invite-error'"
			variant="danger"
			class="mbe-2"
		>
			{{ errorMessage }}
		</Message>

		<XButton
			v-cy="'guest-invite-submit'"
			:loading="inviteMutation.isPending.value"
			:disabled="!email || (!randomUsername && !username)"
			@click="invite"
		>
			{{ $t('project.share.guest.invite') }}
		</XButton>
	</form>
</template>

<script setup lang="ts">
import {computed, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'

import {useInviteProjectGuestMutation} from '@/client/queries/projectShares'
import {isRequestContextAbort} from '@/client/requestContext'
import {PERMISSIONS, type Permission} from '@/constants/permissions'
import {getErrorText} from '@/message'
import FormCheckbox from '@/components/input/FormCheckbox.vue'
import FormField from '@/components/input/FormField.vue'
import FormInput from '@/components/input/FormInput.vue'
import FormSelect from '@/components/input/FormSelect.vue'
import Message from '@/components/misc/Message.vue'

const props = defineProps<{
	projectId: number
}>()

const {t} = useI18n({useScope: 'global'})
const inviteMutation = useInviteProjectGuestMutation()

const email = ref('')
const username = ref('')
const randomUsername = ref(true)
const permission = ref<Permission>(PERMISSIONS.READ)
const errorMessage = ref('')

const permissionOptions = computed(() => [
	{value: PERMISSIONS.READ, label: t('project.share.permission.read')},
	{value: PERMISSIONS.READ_WRITE, label: t('project.share.permission.readWrite')},
])

watch(() => props.projectId, () => {
	email.value = ''
	username.value = ''
	errorMessage.value = ''
})

async function invite() {
	if (inviteMutation.isPending.value || !email.value) return
	errorMessage.value = ''
	try {
		await inviteMutation.mutateAsync({
			projectId: props.projectId,
			email: email.value,
			permission: permission.value,
			username: randomUsername.value ? undefined : username.value,
		})
	} catch (e) {
		if (isRequestContextAbort(e)) return
		errorMessage.value = getErrorText(e)
		return
	}
	email.value = ''
	username.value = ''
}
</script>
