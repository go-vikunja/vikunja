<template>
	<div>
		<Message
			v-if="errorMessage && !linking"
			variant="danger"
		>
			{{ errorMessage }}
		</Message>
		<Message
			v-if="errorMessageFromQuery"
			variant="danger"
			class="mbs-2"
		>
			{{ errorMessageFromQuery }}
		</Message>
		<Message v-if="loading && !needsTotp">
			{{ $t('user.auth.authenticating') }}
		</Message>

		<LinkIdentityConfirm
			v-if="linking"
			:provider-key="route.params.provider as string"
			:code="route.query.code as string"
			:state="queryState"
			:has-session="authStore.authUser"
			:initial-error="errorMessage"
		/>

		<form
			v-if="needsTotp"
			@submit.prevent="submitTotpAndRestart"
		>
			<Message class="mbe-2">
				{{ $t('user.auth.openIdTotpRequired') }}
			</Message>
			<FormField
				id="openIdTotpPasscode"
				ref="totpInput"
				v-model="totpPasscode"
				v-focus
				:label="$t('user.auth.totpTitle')"
				autocomplete="one-time-code"
				:placeholder="$t('user.auth.totpPlaceholder')"
				required
				type="text"
				inputmode="numeric"
			/>
			<XButton
				:loading="loading"
				:disabled="!totpPasscode"
				class="mbs-2"
				@click="submitTotpAndRestart"
			>
				{{ $t('user.auth.openIdTotpSubmit') }}
			</XButton>
		</form>
	</div>
</template>


<script setup lang="ts">
import type {VikunjaErrorModel} from '@/client/generated'
import {ref, computed, onMounted} from 'vue'
import {useRoute} from 'vue-router'
import {useI18n} from 'vue-i18n'

import {getErrorText} from '@/message'
import Message from '@/components/misc/Message.vue'
import FormField from '@/components/input/FormField.vue'
import {useRedirectToLastVisited} from '@/composables/useRedirectToLastVisited'
import {
	endOpenIdFlow,
	isLinkingIdentity,
	redirectToProvider,
} from '@/helpers/redirectToProvider'
import LinkIdentityConfirm from '@/components/user/LinkIdentityConfirm.vue'

import {useAuthStore} from '@/stores/auth'
import {useConfigStore} from '@/stores/config'
import {ERROR_CODE_TOTP_REQUIRED} from '@/constants/auth'
import type {IProvider} from '@/types/IProvider'

defineOptions({name: 'Auth'})

const {t} = useI18n({useScope: 'global'})

const route = useRoute()
const {redirectIfSaved} = useRedirectToLastVisited()

const authStore = useAuthStore()
const configStore = useConfigStore()

const loading = computed(() => authStore.isLoading)
const errorMessage = ref('')
const errorMessageFromQuery = ref('')
// vue-router parses a bare `?state` as null.
const queryState = computed(() => typeof route.query.state === 'string' ? route.query.state : '')

const needsTotp = ref(false)
const totpPasscode = ref('')

const linking = ref(false)

function pendingTotpKey(provider: string): string {
	return `openid_pending_totp_${provider}`
}

function findProvider(providerKey: string): IProvider | undefined {
	return configStore.auth.openid_connect.providers?.find((p: IProvider) => p.key === providerKey)
}

async function authenticateWithCode() {
	errorMessage.value = ''

	const providerKey = route.params.provider as string

	if (typeof route.query.error !== 'undefined') {
		sessionStorage.removeItem(pendingTotpKey(providerKey))
		// Query text is attacker-controllable, show it only for our own flow.
		const storedErrorState = localStorage.getItem('state')
		const stateMatches = Boolean(storedErrorState) && queryState.value === storedErrorState
		errorMessage.value = stateMatches && typeof route.query.message === 'string'
			? route.query.message
			: t('user.auth.openIdGeneralError')
		errorMessageFromQuery.value = stateMatches && typeof route.query.error === 'string'
			? route.query.error
			: ''
		if (isLinkingIdentity(queryState.value)) {
			linking.value = true
			return
		}
		endOpenIdFlow(queryState.value)
		return
	}

	const storedState = localStorage.getItem('state')
	if (!storedState || queryState.value !== storedState) {
		sessionStorage.removeItem(pendingTotpKey(providerKey))
		errorMessage.value = t('user.auth.openIdStateError')
		return
	}

	if (isLinkingIdentity(queryState.value)) {
		linking.value = true
		return
	}

	endOpenIdFlow(queryState.value)

	// sessionStorage (not localStorage): per-tab, cleared on tab close.
	const pendingPasscode = sessionStorage.getItem(pendingTotpKey(providerKey)) ?? undefined
	if (pendingPasscode) {
		sessionStorage.removeItem(pendingTotpKey(providerKey))
	}

	try {
		await authStore.openIdAuth({
			provider: providerKey,
			code: route.query.code as string,
			totpPasscode: pendingPasscode,
		})

		redirectIfSaved()
	} catch (e) {
		if ((e as VikunjaErrorModel)?.code === ERROR_CODE_TOTP_REQUIRED) {
			needsTotp.value = true
			return
		}
		errorMessage.value = getErrorText(e)
	}
}

async function submitTotpAndRestart() {
	if (!totpPasscode.value) {
		return
	}

	const providerKey = route.params.provider as string
	const provider = findProvider(providerKey)
	if (!provider) {
		errorMessage.value = t('user.auth.openIdGeneralError')
		return
	}

	sessionStorage.setItem(pendingTotpKey(providerKey), totpPasscode.value)
	// The auth code is single-use; restart the OIDC flow so the next callback reads the stashed passcode.
	redirectToProvider(provider)
}

onMounted(() => authenticateWithCode())
</script>
