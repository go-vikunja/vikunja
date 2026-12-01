<script lang="ts" setup>
import {computed, nextTick, ref, watch, type ComponentPublicInstance} from 'vue'

import type {Webhook, WebhookWritable} from '@/client/generated'
import {useQuery} from '@tanstack/vue-query'
import {
	webhooksQuery,
	webhookEventsQuery,
	useCreateWebhookMutation,
	useDeleteWebhookMutation,
	useUpdateWebhookMutation,
	type WebhookScope,
} from '@/client/queries/webhooks'
import {useClampedPage} from '@/composables/useClampedPage'
import BaseButton from '@/components/base/BaseButton.vue'
import FancyCheckbox from '@/components/input/FancyCheckbox.vue'
import FormField from '@/components/input/FormField.vue'
import FormInput from '@/components/input/FormInput.vue'
import Expandable from '@/components/base/Expandable.vue'
import User from '@/components/misc/User.vue'
import PaginationEmit from '@/components/misc/PaginationEmit.vue'
import {formatDateShort} from '@/helpers/time/formatDate'
import {isValidHttpUrl} from '@/helpers/isValidHttpUrl'
import {useDelayedLoading} from '@/composables/useDelayedLoading'

const props = defineProps<{scope: WebhookScope}>()
const currentPage = ref(1)
const {data: webhookData, isFetching, isPending, isPlaceholderData} = useQuery(computed(() => webhooksQuery(props.scope, currentPage.value)))
const {data: eventData, isPending: isEventsPending} = useQuery(computed(() => webhookEventsQuery(props.scope.kind)))
const isLoadingInitial = computed(() => isPending.value || isEventsPending.value)
const showInitialLoader = useDelayedLoading(isLoadingInitial)
const reloading = useDelayedLoading(isPlaceholderData)
const webhooks = computed(() => webhookData.value?.items ?? [])
// total, not items: a page emptied by a delete is [] until the page clamps.
const hasWebhooks = computed(() => (webhookData.value?.total ?? 0) > 0)
const totalPages = computed(() => webhookData.value?.total_pages ?? 0)
useClampedPage(currentPage, {data: webhookData, isPlaceholderData})
const availableEvents = computed(() => eventData.value ?? [])
const createMutation = useCreateWebhookMutation()
const deleteMutation = useDeleteWebhookMutation()
const updateMutation = useUpdateWebhookMutation()
const loading = computed(() =>
	isFetching.value
	|| createMutation.isPending.value
	|| deleteMutation.isPending.value
	|| updateMutation.isPending.value,
)
function emptyDraft(): WebhookWritable & {target_url: string} {
	return {target_url: '', secret: '', basic_auth_user: '', basic_auth_password: '', events: []}
}

defineOptions({name: 'WebhookManager'})

const showNewForm = ref(false)
const showBasicAuth = ref(false)
const newWebhook = ref(emptyDraft())
const newWebhookEvents = ref<Record<string, boolean>>({})

function initEvents(events: string[]) {
	newWebhookEvents.value = Object.fromEntries(
		events.map(event => [event, false]),
	)
}

watch(availableEvents, (events) => {
	if (events) initEvents(events)
}, {immediate: true})

const webhookTargetUrlValid = ref(true)
const selectedEventsValid = ref(true)
const showDeleteModal = ref(false)
const webhookIdToDelete = ref<number>()

function validateTargetUrl() {
	webhookTargetUrlValid.value = isValidHttpUrl(newWebhook.value.target_url)
}

const eventGroups = computed(() => {
	const groups: Record<string, string[]> = {}
	for (const event of availableEvents.value) {
		const group = event.split('.')[0]
		groups[group] ??= []
		groups[group].push(event)
	}
	return groups
})

function allSelected(events: string[]) {
	return events.length > 0 && events.every(event => newWebhookEvents.value[event])
}

function setEventsSelected(events: string[], selected: boolean) {
	for (const event of events) {
		newWebhookEvents.value[event] = selected
	}
	validateSelectedEvents()
}

function getSelectedEventsArray() {
	return Object.entries(newWebhookEvents.value)
		.filter(([, use]) => use)
		.map(([event]) => event)
}

function validateSelectedEvents() {
	const events = getSelectedEventsArray()
	selectedEventsValid.value = events.length > 0
}

async function create() {
	validateTargetUrl()
	if (!webhookTargetUrlValid.value) {
		return
	}

	const selectedEvents = getSelectedEventsArray()
	newWebhook.value.events = selectedEvents

	validateSelectedEvents()
	if (!selectedEventsValid.value) {
		return
	}

	try {
		await createMutation.mutateAsync({scope: props.scope, body: newWebhook.value})
	} catch {
		return
	}
	newWebhook.value = emptyDraft()
	initEvents(availableEvents.value)
	showNewForm.value = false
}

function confirmDelete(webhookId: number) {
	webhookIdToDelete.value = webhookId
	showDeleteModal.value = true
}

const deleteButtons = new Map<number, HTMLElement>()

function setDeleteButton(id: number | undefined, el: Element | ComponentPublicInstance | null) {
	if (!id) return
	const element = (el as ComponentPublicInstance | null)?.$el
	if (element) {
		deleteButtons.set(id, element)
	} else {
		deleteButtons.delete(id)
	}
}

async function enable(webhook: Webhook) {
	if (!webhook.id) return
	try {
		await updateMutation.mutateAsync({
			scope: props.scope,
			id: webhook.id,
			body: {
				events: webhook.events,
				is_disabled: false,
			},
		})
	} catch {
		return
	}
	await nextTick()
	deleteButtons.get(webhook.id)?.focus()
}

function doDelete() {
	if (webhookIdToDelete.value) {
		deleteMutation.mutate({scope: props.scope, id: webhookIdToDelete.value})
	}
	webhookIdToDelete.value = undefined
	showDeleteModal.value = false
}
</script>

<template>
	<div
		class="loader-container"
		:class="{'is-loading': showInitialLoader || reloading}"
	>
		<XButton
			v-if="hasWebhooks && !showNewForm"
			icon="plus"
			class="mbe-4"
			@click="showNewForm = true"
		>
			{{ $t('project.webhooks.create') }}
		</XButton>

		<div
			v-if="!isLoadingInitial && (!hasWebhooks || showNewForm)"
			class="p-4"
		>
			<FormField
				id="targetUrl"
				v-model="newWebhook.target_url"
				:label="$t('project.webhooks.targetUrl')"
				required
				:placeholder="$t('project.webhooks.targetUrl')"
				:error="webhookTargetUrlValid ? null : $t('project.webhooks.targetUrlInvalid')"
				@focusout="validateTargetUrl"
			/>
			<FormField :label="$t('project.webhooks.secret')">
				<template #default="{id}">
					<FormInput
						:id="id"
						v-model="newWebhook.secret"
					/>
				</template>
			</FormField>
			<p class="help">
				{{ $t('project.webhooks.secretHint') }}
				<BaseButton href="https://vikunja.io/docs/webhooks/">
					{{ $t('project.webhooks.secretDocs') }}
				</BaseButton>
			</p>
			<BaseButton
				class="mbe-2 has-text-primary"
				@click="showBasicAuth = !showBasicAuth"
			>
				{{ $t('project.webhooks.basicauthlink') }}
			</BaseButton>
			<Expandable
				:open="showBasicAuth"
				class="content"
			>
				<FormField :label="$t('project.webhooks.basicauthuser')">
					<template #default="{id}">
						<FormInput
							:id="id"
							v-model="newWebhook.basic_auth_user"
						/>
					</template>
				</FormField>
				<FormField :label="$t('project.webhooks.basicauthpassword')">
					<template #default="{id}">
						<FormInput
							:id="id"
							v-model="newWebhook.basic_auth_password"
						/>
					</template>
				</FormField>
			</Expandable>
			<div class="field">
				<label
					class="label"
					for="events"
				>
					{{ $t('project.webhooks.events') }}
				</label>
				<p class="help">
					{{ $t('project.webhooks.eventsHint') }}
				</p>
				<div class="control">
					<FancyCheckbox
						:model-value="allSelected(availableEvents)"
						class="webhook-events-select-all has-text-weight-bold"
						@update:modelValue="checked => setEventsSelected(availableEvents, checked)"
					>
						{{ $t('project.webhooks.selectAllEvents') }}
					</FancyCheckbox>
					<div
						v-for="(events, group) in eventGroups"
						:key="group"
						class="webhook-events-group"
					>
						<FancyCheckbox
							:model-value="allSelected(events)"
							class="webhook-events-group-toggle is-capitalized has-text-weight-bold"
							@update:modelValue="checked => setEventsSelected(events, checked)"
						>
							{{ group }}
						</FancyCheckbox>
						<div class="mis-4">
							<FancyCheckbox
								v-for="event in events"
								:key="event"
								v-model="newWebhookEvents[event]"
								class="available-events-check"
								@update:modelValue="validateSelectedEvents"
							>
								{{ event }}
							</FancyCheckbox>
						</div>
					</div>
				</div>
				<p
					v-if="!selectedEventsValid"
					class="help is-danger"
				>
					{{ $t('project.webhooks.mustSelectEvents') }}
				</p>
			</div>
			<XButton
				icon="plus"
				:loading="loading"
				@click="create"
			>
				{{ $t('project.webhooks.create') }}
			</XButton>
		</div>

		<table
			v-if="webhooks.length > 0"
			class="table has-actions is-striped is-hoverable is-fullwidth"
		>
			<thead>
				<tr>
					<th>{{ $t('project.webhooks.targetUrl') }}</th>
					<th>{{ $t('project.webhooks.events') }}</th>
					<th>{{ $t('misc.created') }}</th>
					<th>{{ $t('misc.createdBy') }}</th>
					<th />
				</tr>
			</thead>
			<tbody>
				<tr
					v-for="w in webhooks"
					:key="w.id"
				>
					<td class="webhook-target-url">
						{{ w.target_url }}
						<p
							v-if="w.is_disabled"
							class="help"
						>
							{{ $t('project.webhooks.disabledWarning') }}
						</p>
					</td>
					<td>{{ (w.events ?? []).join(', ') }}</td>
					<td>{{ formatDateShort(w.created) }}</td>
					<td>
						<User
							:avatar-size="25"
							:user="w.created_by ?? {}"
						/>
					</td>

					<td class="actions">
						<XButton
							v-if="w.is_disabled"
							icon="play"
							:loading="updateMutation.isPending.value"
							@click="enable(w)"
						>
							{{ $t('project.webhooks.enable') }}
						</XButton>
						<XButton
							:ref="el => setDeleteButton(w.id, el)"
							danger
							icon="trash-alt"
							:aria-label="$t('project.webhooks.delete')"
							@click="() => w.id && confirmDelete(w.id)"
						/>
					</td>
				</tr>
			</tbody>
		</table>
		<PaginationEmit
			:total-pages="totalPages"
			:current-page="currentPage"
			@pageChanged="currentPage = $event"
		/>

		<Modal
			:enabled="showDeleteModal"
			@close="showDeleteModal = false"
			@submit="doDelete()"
		>
			<template #header>
				<span>{{ $t('project.webhooks.delete') }}</span>
			</template>

			<template #text>
				<p>{{ $t('project.webhooks.deleteText') }}</p>
			</template>
		</Modal>
	</div>
</template>

<style lang="scss" scoped>
.available-events-check {
	margin-inline-end: .5rem;
	inline-size: 12.5rem;
}

// Webhook URLs have no break opportunities, so without this the cell's min-content
// width forces the whole table wider than its container.
.webhook-target-url {
	overflow-wrap: anywhere;
}

.actions {
	white-space: nowrap;
}
</style>
