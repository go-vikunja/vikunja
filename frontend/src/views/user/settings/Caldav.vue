<template>
	<Card
		v-if="configStore.caldav_enabled"
		:title="$t('user.settings.caldav.title')"
	>
		<p>
			{{ $t('user.settings.caldav.howTo') }}
		</p>
		<FormField
			v-model="caldavUrl"
			type="text"
			readonly
			:aria-label="$t('user.settings.caldav.urlLabel')"
		>
			<template #addon>
				<XButton
					v-tooltip="$t('misc.copy')"
					:shadow="false"
					icon="paste"
					:aria-label="$t('misc.copy')"
					@click="copy(caldavUrl)"
				/>
			</template>
		</FormField>

		<h5 class="mbs-5 mbe-4 has-text-weight-bold">
			{{ $t('user.settings.caldav.tokens') }}
		</h5>

		<p>
			{{ isLocalUser ? $t('user.settings.caldav.tokensHowTo') : $t('user.settings.caldav.mustUseToken') }}
			<br>
			<i18n-t
				keypath="user.settings.caldav.usernameIs"
				scope="global"
			>
				<strong>{{ username }}</strong>
			</i18n-t>
		</p>

		<p class="mbs-2">
			<i18n-t
				keypath="user.settings.caldav.apiTokenHint"
				scope="global"
			>
				<template #link>
					<RouterLink :to="{name: 'user.settings.apiTokens'}">
						{{ $t('user.settings.apiTokens.title') }}
					</RouterLink>
				</template>
			</i18n-t>
		</p>

		<div
			v-if="tokens.length > 0"
			class="loader-container has-horizontal-overflow"
			:class="{'is-loading': tokenQuery.isPlaceholderData.value}"
		>
			<table class="table">
				<tr>
					<th>{{ $t('misc.id') }}</th>
					<th>{{ $t('user.settings.apiTokens.attributes.title') }}</th>
					<th>{{ $t('misc.created') }}</th>
					<th>{{ $t('user.settings.apiTokens.attributes.expiresAt') }}</th>
					<th class="has-text-end">
						{{ $t('misc.actions') }}
					</th>
				</tr>
				<tr
					v-for="row in tokens"
					:key="`${row.kind}-${row.token.id}`"
				>
					<td>{{ row.token.id }}</td>
					<td>{{ row.kind === 'api' ? row.token.title : '—' }}</td>
					<td>
						<TimeDisplay :date="row.token.created" />
					</td>
					<td>
						<TimeDisplay
							:date="row.kind === 'api' ? row.token.expires_at : undefined"
							fallback="—"
						/>
					</td>
					<td class="has-text-end">
						<XButton
							variant="secondary"
							@click="deleteToken(row)"
						>
							{{ $t('misc.delete') }}
						</XButton>
					</td>
				</tr>
			</table>
		</div>

		<Pagination
			:total-pages="totalPages"
			:current-page="page"
		/>

		<Message
			v-if="newToken"
			class="mbe-4"
		>
			<i18n-t
				keypath="user.settings.caldav.tokenCreated"
				scope="global"
			>
				<template #token>
					<code>{{ newToken.token }}</code>
				</template>
			</i18n-t><br>
			{{ $t('user.settings.caldav.wontSeeItAgain') }}
		</Message>

		<form
			class="mbs-5"
			@submit.prevent="createToken"
		>
			<FormField
				ref="titleField"
				v-model="title"
				:label="$t('user.settings.apiTokens.attributes.title')"
				:placeholder="$t('user.settings.apiTokens.attributes.titlePlaceholder')"
				:error="titleRequired ? $t('user.settings.apiTokens.titleRequired') : null"
				@input="titleRequired = false"
			/>
			<ApiTokenExpiry ref="expiry" />
			<XButton
				icon="plus"
				type="submit"
				class="mbe-4"
				:loading="createMutation.isPending.value"
			>
				{{ $t('user.settings.caldav.createToken') }}
			</XButton>
		</form>

		<p>
			<BaseButton
				:href="CALDAV_DOCS"
				target="_blank"
			>
				{{ $t('user.settings.caldav.more') }}
			</BaseButton>
		</p>
	</Card>
</template>

<script lang="ts" setup>
import {computed, ref, useTemplateRef} from 'vue'
import {useI18n} from 'vue-i18n'
import {useRouteQuery} from '@vueuse/router'

import {CALDAV_DOCS} from '@/urls'
import {useTitle} from '@/composables/useTitle'
import {useClampedPage} from '@/composables/useClampedPage'
import {useCopyToClipboard} from '@/composables/useCopyToClipboard'
import ApiTokenExpiry from '@/components/token/ApiTokenExpiry.vue'
import BaseButton from '@/components/base/BaseButton.vue'
import Message from '@/components/misc/Message.vue'
import FormField from '@/components/input/FormField.vue'
import Pagination from '@/components/misc/Pagination.vue'
import TimeDisplay from '@/components/misc/TimeDisplay.vue'
import {useQuery} from '@tanstack/vue-query'
import {
	caldavTokensQuery,
	isCaldavOnlyToken,
	caldavApiToken,
	useDeleteCaldavApiTokenMutation,
	useDeleteCaldavTokenMutation,
} from '@/client/queries/caldavTokens'
import {allApiTokensQuery, useCreateApiTokenMutation} from '@/client/queries/apiTokens'
import {normalizePageNumber} from '@/client/queries/pagination'
import type {ApiToken, Token} from '@/client/generated'
import {useConfigStore} from '@/stores/config'
import {useAuthStore} from '@/stores/auth'

const copy = useCopyToClipboard()

const {t} = useI18n({useScope: 'global'})
useTitle(() => `${t('user.settings.caldav.title')} - ${t('user.settings.title')}`)

const authStore = useAuthStore()
const configStore = useConfigStore()
const caldav_enabled = computed(() => configStore.caldav_enabled)
const page = useRouteQuery('page', '1', {transform: normalizePageNumber})
const tokenQuery = useQuery(computed(() => ({
	...caldavTokensQuery(page.value),
	enabled: caldav_enabled.value,
})))
const apiTokenQuery = useQuery(computed(() => ({
	...allApiTokensQuery(),
	enabled: caldav_enabled.value,
})))
const totalPages = computed(() => tokenQuery.data.value?.total_pages ?? 0)

type TokenRow = {kind: 'legacy', token: Token} | {kind: 'api', token: ApiToken}

// Only the legacy list is paged by the server.
const tokens = computed<TokenRow[]>(() => [
	...(tokenQuery.data.value?.items ?? []).map(token => ({kind: 'legacy' as const, token})),
	...(page.value === 1
		? (apiTokenQuery.data.value ?? []).filter(isCaldavOnlyToken).map(token => ({kind: 'api' as const, token}))
		: []),
])
useClampedPage(page, tokenQuery)
const createMutation = useCreateApiTokenMutation()
const deleteMutation = useDeleteCaldavTokenMutation()
const deleteApiTokenMutation = useDeleteCaldavApiTokenMutation()
const newToken = ref<ApiToken>()
const title = ref('CalDAV')
const titleField = useTemplateRef('titleField')
const titleRequired = ref(false)
const expiry = useTemplateRef('expiry')

async function createToken() {
	if (!title.value.trim()) {
		titleRequired.value = true
		titleField.value?.focus()
		return
	}
	const expiresAt = expiry.value?.getExpiry()
	if (!expiresAt) return
	try {
		newToken.value = await createMutation.mutateAsync(caldavApiToken({title: title.value.trim(), expiresAt}))
		title.value = 'CalDAV'
		expiry.value?.reset()
		page.value = 1
	} catch { return }
}

async function deleteToken(row: TokenRow) {
	const id = row.token.id
	if (!id) return
	try {
		if (row.kind === 'legacy') {
			await deleteMutation.mutateAsync(id)
			return
		}
		await deleteApiTokenMutation.mutateAsync(id)
		if (newToken.value?.id === id) newToken.value = undefined
	} catch { return }
}

const username = computed(() => authStore.info?.username)
const caldavUrl = computed(() => `${configStore.apiBase}/dav/principals/${username.value}/`)
const isLocalUser = computed(() => authStore.info?.is_local_user)
</script>
