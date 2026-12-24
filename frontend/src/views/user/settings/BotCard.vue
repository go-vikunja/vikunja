<script setup lang="ts">
import {computed, ref} from 'vue'
import {useQuery} from '@tanstack/vue-query'

import XButton from '@/components/input/Button.vue'
import Message from '@/components/misc/Message.vue'
import Pagination from '@/components/misc/Pagination.vue'
import ApiTokenForm from '@/components/token/ApiTokenForm.vue'

import {useUpdateBotMutation} from '@/client/queries/bots'
import {botApiTokensQuery, useDeleteApiTokenMutation} from '@/client/queries/apiTokens'
import type {ApiToken, BotUser} from '@/client/generated'
import {useClampedPage} from '@/composables/useClampedPage'
import {formatDisplayDate} from '@/helpers/time/formatDate'

export type Bot = BotUser & Required<Pick<BotUser, 'id' | 'status'>>

const props = defineProps<{
	bot: Bot
}>()

defineEmits<{
	delete: []
}>()

const STATUS_ACTIVE = 0
const STATUS_DISABLED = 2
const STATUS_LOCKED = 3

const updateMutation = useUpdateBotMutation()
const deleteTokenMutation = useDeleteApiTokenMutation()

const tokenPage = ref(1)
const {data: tokens, isPlaceholderData} = useQuery(computed(() => botApiTokensQuery(props.bot.id, tokenPage.value)))
useClampedPage(tokenPage, {data: tokens, isPlaceholderData})
const newToken = ref('')
const showTokenForm = ref(false)
const tokenToDelete = ref<ApiToken>()
const editingName = ref(false)
const nameDraft = ref('')

async function toggleStatus() {
	const updated = {
		...props.bot,
		status: props.bot.status === STATUS_ACTIVE ? STATUS_DISABLED : STATUS_ACTIVE,
	}
	try { await updateMutation.mutateAsync({id: props.bot.id, body: updated}) } catch { /* Mutation reports the error. */ }
}

function startEditName() {
	nameDraft.value = props.bot.name ?? ''
	editingName.value = true
}

async function saveName() {
	const draft = nameDraft.value
	const updated = {
		...props.bot,
		name: draft.trim(),
	}
	try {
		await updateMutation.mutateAsync({id: props.bot.id, body: updated})
		if (nameDraft.value === draft) editingName.value = false
	} catch { /* Mutation reports the error. */ }
}

function onTokenCreated(token: ApiToken) {
	newToken.value = token.token ?? ''
	showTokenForm.value = false
}

async function deleteToken() {
	const id = tokenToDelete.value?.id
	tokenToDelete.value = undefined
	if (!id) return
	try { await deleteTokenMutation.mutateAsync(id) } catch { /* Mutation reports the error. */ }
}
</script>

<template>
	<div class="bot-card">
		<div class="bot-header">
			<strong>{{ bot.username }}</strong>
			<template v-if="editingName">
				<span class="bot-name-edit">—</span>
				<input
					v-model="nameDraft"
					v-focus
					class="input bot-name-input"
					:placeholder="$t('user.settings.bots.namePlaceholder')"
					@keyup.enter="saveName()"
					@keyup.esc="editingName = false"
				>
				<XButton
					variant="secondary"
					@click="saveName()"
				>
					{{ $t('misc.save') }}
				</XButton>
				<XButton
					variant="tertiary"
					@click="editingName = false"
				>
					{{ $t('misc.cancel') }}
				</XButton>
			</template>
			<template v-else>
				<span v-if="bot.name">— {{ bot.name }}</span>
				<span
					v-else
					class="no-name"
				>{{ $t('project.share.links.noName') }}</span>
				<XButton
					variant="tertiary"
					icon="pencil-alt"
					@click="startEditName()"
				>
					{{ $t('menu.edit') }}
				</XButton>
			</template>
			<span class="status">{{ $t(bot.status === STATUS_LOCKED ? 'admin.users.statusLocked' : bot.status === STATUS_ACTIVE ? 'admin.users.statusActive' : 'admin.users.statusDisabled') }}</span>
		</div>
		<div class="bot-actions">
			<XButton
				v-if="bot.status !== STATUS_LOCKED"
				variant="secondary"
				@click="toggleStatus()"
			>
				{{ bot.status === STATUS_ACTIVE ? $t('misc.disable') : $t('user.settings.bots.enable') }}
			</XButton>
			<XButton
				variant="tertiary"
				class="is-danger"
				@click="$emit('delete')"
			>
				{{ $t('misc.delete') }}
			</XButton>
		</div>

		<div class="tokens">
			<h4>{{ $t('user.settings.apiTokens.title') }}</h4>
			<Message
				v-if="newToken"
				variant="warning"
			>
				{{ $t('user.settings.apiTokens.tokenCreatedNotSeeAgain') }}
				<code>{{ newToken }}</code>
			</Message>
			<div
				v-if="tokens && tokens.items.length > 0"
				class="has-horizontal-overflow"
			>
				<table class="table">
					<thead>
						<tr>
							<th>{{ $t('user.settings.apiTokens.attributes.title') }}</th>
							<th>{{ $t('user.settings.apiTokens.attributes.expiresAt') }}</th>
							<th>{{ $t('misc.created') }}</th>
							<th class="has-text-end">
								{{ $t('misc.actions') }}
							</th>
						</tr>
					</thead>
					<tbody>
						<tr
							v-for="token in tokens.items"
							:key="token.id"
						>
							<td>{{ token.title }}</td>
							<td>{{ formatDisplayDate(token.expires_at) }}</td>
							<td>{{ formatDisplayDate(token.created) }}</td>
							<td class="has-text-end">
								<XButton
									variant="secondary"
									@click="tokenToDelete = token"
								>
									{{ $t('misc.delete') }}
								</XButton>
							</td>
						</tr>
					</tbody>
				</table>
			</div>
			<Pagination
				:total-pages="tokens?.total_pages ?? 0"
				:current-page="tokenPage"
				@pageChanged="tokenPage = $event"
			/>
			<p
				v-if="bot.status !== STATUS_ACTIVE"
				class="help"
			>
				{{ $t('user.settings.bots.tokensInactive') }}
			</p>
			<ApiTokenForm
				v-else-if="showTokenForm"
				:owner-id="bot.id"
				@created="onTokenCreated"
				@cancel="showTokenForm = false"
			/>
			<XButton
				v-else
				icon="plus"
				class="mbe-4"
				@click="showTokenForm = true"
			>
				{{ $t('user.settings.apiTokens.createToken') }}
			</XButton>
		</div>

		<Modal
			:enabled="tokenToDelete !== undefined"
			@close="tokenToDelete = undefined"
			@submit="deleteToken()"
		>
			<template #header>
				{{ $t('user.settings.apiTokens.delete.header') }}
			</template>

			<template #text>
				<p v-if="tokenToDelete">
					{{ $t('user.settings.apiTokens.delete.text1', {token: tokenToDelete.title}) }}<br>
					{{ $t('user.settings.apiTokens.delete.text2') }}
				</p>
			</template>
		</Modal>
	</div>
</template>

<style lang="scss" scoped>
.bot-card {
	padding: 1rem;
	margin-block-start: 1rem;
	border: 1px solid var(--grey-200);
	border-radius: 4px;
}

.bot-header {
	display: flex;
	gap: .5rem;
	align-items: center;
	margin-block-end: .5rem;
}

.bot-name-input {
	max-inline-size: 16rem;
}

.no-name {
	font-style: italic;
	color: var(--grey-500);
}

.status {
	margin-inline-start: auto;
	font-size: .85rem;
	color: var(--grey-600);
}

.bot-actions {
	display: flex;
	gap: .5rem;
	margin-block-end: 1rem;
}

.tokens {
	margin-block-start: 1rem;
	padding-block-start: 1rem;
	border-block-start: 1px solid var(--grey-200);
}
</style>
