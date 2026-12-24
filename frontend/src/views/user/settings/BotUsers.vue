<script setup lang="ts">
import {computed, ref} from 'vue'
import {useI18n} from 'vue-i18n'
import {useRouteQuery} from '@vueuse/router'
import {useTitle} from '@/composables/useTitle'
import {useClampedPage} from '@/composables/useClampedPage'

import XButton from '@/components/input/Button.vue'
import FormField from '@/components/input/FormField.vue'
import Pagination from '@/components/misc/Pagination.vue'
import BotCard, {type Bot} from './BotCard.vue'

import {botsQuery, useCreateBotMutation, useDeleteBotMutation} from '@/client/queries/bots'
import {normalizePageNumber} from '@/client/queries/pagination'
import {useQuery} from '@tanstack/vue-query'
import type {BotUser} from '@/client/generated'
import {getErrorText, success} from '@/message'

const {t} = useI18n({useScope: 'global'})
useTitle(() => t('user.settings.bots.title'))

const page = useRouteQuery('page', '1', {transform: normalizePageNumber})
const {data: botPage, isPlaceholderData} = useQuery(computed(() => botsQuery(page.value)))
const createMutation = useCreateBotMutation()
const deleteMutation = useDeleteBotMutation()
const bots = computed(() => (botPage.value?.items ?? []).filter((bot): bot is Bot => typeof bot.id === 'number' && bot.id > 0 && typeof bot.status === 'number'))
const totalPages = computed(() => botPage.value?.total_pages ?? 0)
const hasBots = computed(() => (botPage.value?.total ?? 0) > 0)
useClampedPage(page, {data: botPage, isPlaceholderData})
const newBotUsername = ref('')
const newBotName = ref('')
const createError = ref<string | null>(null)
const showCreateForm = ref(false)

const showDeleteModal = ref<boolean>(false)
const botToDelete = ref<Bot>()

async function createBot() {
	createError.value = null
	const username = newBotUsername.value.startsWith('bot-') ? newBotUsername.value : `bot-${newBotUsername.value}`
	const payload: Pick<BotUser, 'username' | 'name'> = {username}
	const trimmedName = newBotName.value.trim()
	if (trimmedName !== '') {
		payload.name = trimmedName
	}
	const before = botPage.value
	try {
		const created = await createMutation.mutateAsync(payload)
		newBotUsername.value = ''
		newBotName.value = ''
		showCreateForm.value = false
		success({message: t('user.settings.bots.createSuccess', {username: created.username})})
		if (before && before.per_page > 0) {
			page.value = Math.ceil((before.total + 1) / before.per_page)
		}
	} catch (e: unknown) {
		createError.value = getErrorText(e)
	}
}

async function deleteBot() {
	const bot = botToDelete.value
	if (!bot) {
		return
	}
	showDeleteModal.value = false
	botToDelete.value = undefined
	try {
		await deleteMutation.mutateAsync(bot.id)
	} catch { /* Mutation reports the error. */ }
}
</script>

<template>
	<div
		class="content loader-container"
		:class="{'is-loading': isPlaceholderData}"
	>
		<h2>{{ $t('user.settings.bots.title') }}</h2>
		<p>{{ $t('user.settings.bots.description') }}</p>

		<div
			v-if="!hasBots || showCreateForm"
			class="create-form"
		>
			<FormField
				v-model="newBotUsername"
				:label="$t('user.auth.username')"
				:error="createError"
				placeholder="bot-myassistant"
			/>
			<FormField
				v-model="newBotName"
				:label="$t('admin.users.nameLabel')"
				:placeholder="$t('user.settings.bots.namePlaceholder')"
			/>
			<XButton
				:loading="createMutation.isPending.value"
				@click="createBot"
			>
				{{ $t('user.settings.bots.create') }}
			</XButton>
		</div>
		<XButton
			v-else
			icon="plus"
			class="mbe-4"
			@click="showCreateForm = true"
		>
			{{ $t('user.settings.bots.create') }}
		</XButton>

		<BotCard
			v-for="bot in bots"
			:key="bot.id"
			:bot="bot"
			@delete="() => {botToDelete = bot; showDeleteModal = true}"
		/>

		<Pagination
			:total-pages="totalPages"
			:current-page="page"
		/>

		<Modal
			:enabled="showDeleteModal"
			@close="showDeleteModal = false"
			@submit="deleteBot()"
		>
			<template #header>
				{{ $t('user.settings.bots.delete.header') }}
			</template>

			<template #text>
				<p v-if="botToDelete">
					{{ $t('user.settings.bots.delete.text1', {username: botToDelete.username}) }}<br>
					{{ $t('user.settings.bots.delete.text2') }}
				</p>
			</template>
		</Modal>
	</div>
</template>

<style lang="scss" scoped>
.create-form {
	display: flex;
	flex-direction: column;
	gap: .5rem;
	margin-block-end: 1rem;
}
</style>
