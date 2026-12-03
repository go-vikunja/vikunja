<template>
	<div>
		<Message
			v-if="shownError"
			v-cy="'guest-invite-accept-error'"
			variant="danger"
			class="mbe-4"
		>
			{{ shownError }}
		</Message>
		<form
			v-if="token"
			id="guest-invite-form"
			@submit.prevent="accept"
		>
			<p class="mbe-4">
				{{ $t('user.auth.guestInvite.description') }}
			</p>
			<FormField
				id="name"
				v-model="name"
				v-focus
				:label="$t('user.auth.guestInvite.name')"
				name="name"
				required
				type="text"
				autocomplete="name"
			/>
			<div class="field">
				<label
					class="label"
					for="password"
				>{{ $t('user.auth.password') }}</label>
				<Password
					v-model="password"
					autocomplete="new-password"
					@submit="accept"
				/>
			</div>
			<XButton
				:loading="authStore.isLoading"
				:disabled="!name || !password"
				@click="accept"
			>
				{{ $t('user.auth.guestInvite.submit') }}
			</XButton>
		</form>
	</div>
</template>

<script setup lang="ts">
import {computed, ref} from 'vue'
import {useRoute, useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'

import {isRequestContextAbort} from '@/client/requestContext'
import FormField from '@/components/input/FormField.vue'
import Password from '@/components/input/Password.vue'
import Message from '@/components/misc/Message.vue'
import {getSensitiveParam} from '@/helpers/sensitiveQueryParams'
import {getErrorText} from '@/message'
import {useAuthStore} from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const {t} = useI18n({useScope: 'global'})

const token = computed(() => getSensitiveParam(route, 'guestInvite'))
const name = ref('')
const password = ref('')
const errorMsg = ref('')
const shownError = computed(() => errorMsg.value || (token.value ? '' : t('user.auth.guestInvite.tokenMissing')))

async function accept() {
	if (authStore.isLoading || !token.value || !name.value || !password.value) return
	errorMsg.value = ''
	let projectId: number | undefined
	try {
		const user = await authStore.acceptGuestInvite({token: token.value, name: name.value, password: password.value})
		projectId = user?.settings?.default_project_id
	} catch (e) {
		if (isRequestContextAbort(e)) return
		errorMsg.value = getErrorText(e)
		return
	}
	await router.push(projectId ? {name: 'project.index', params: {projectId}} : {name: 'home'})
}
</script>
