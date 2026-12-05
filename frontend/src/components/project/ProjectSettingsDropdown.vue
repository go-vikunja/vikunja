<template>
	<Dropdown>
		<template #trigger="triggerProps">
			<slot
				name="trigger"
				v-bind="triggerProps"
			>
				<BaseButton
					class="dropdown-trigger"
					:aria-expanded="triggerProps.open"
					@click="triggerProps.toggleOpen"
				>
					<span class="is-sr-only">{{ $t('project.openSettingsMenu') }}</span>
					<Icon
						icon="ellipsis-h"
						class="icon"
					/>
				</BaseButton>
			</slot>
		</template>

		<template v-if="isSavedFilterProject(project)">
			<DropdownItem
				:to="{ name: 'filter.settings.edit', params: { projectId: project.id } }"
				icon="pen"
			>
				{{ $t('menu.edit') }}
			</DropdownItem>
			<DropdownItem
				:to="{ name: 'project.settings.views', params: { projectId: project.id } }"
				icon="eye"
			>
				{{ $t('menu.views') }}
			</DropdownItem>
			<slot name="before-delete" />
			<DropdownItem
				:to="{ name: 'filter.settings.delete', params: { projectId: project.id } }"
				icon="trash-alt"
				class="has-text-danger"
			>
				{{ $t('misc.delete') }}
			</DropdownItem>
		</template>

		<template v-else-if="project.is_archived">
			<DropdownItem
				v-if="isRouteAllowed(authStore.info, 'project.settings.archive')"
				:to="{ name: 'project.settings.archive', params: { projectId: project.id } }"
				icon="archive"
			>
				{{ $t('menu.unarchive') }}
			</DropdownItem>
		</template>
		<template v-else>
			<DropdownItem
				v-if="isRouteAllowed(authStore.info, 'project.settings.edit')"
				:to="{ name: 'project.settings.edit', params: { projectId: project.id } }"
				icon="pen"
			>
				{{ $t('menu.edit') }}
			</DropdownItem>
			<DropdownItem
				v-if="isRouteAllowed(authStore.info, 'project.settings.views')"
				:to="{ name: 'project.settings.views', params: { projectId: project.id } }"
				icon="eye"
			>
				{{ $t('menu.views') }}
			</DropdownItem>
			<DropdownItem
				v-if="backgroundsEnabled && isRouteAllowed(authStore.info, 'project.settings.background')"
				:to="{ name: 'project.settings.background', params: { projectId: project.id } }"
				icon="image"
			>
				{{ $t('menu.setBackground') }}
			</DropdownItem>
			<DropdownItem
				v-if="isRouteAllowed(authStore.info, 'project.settings.share')"
				:to="{ name: 'project.settings.share', params: { projectId: project.id } }"
				icon="share-alt"
			>
				{{ $t('menu.share') }}
			</DropdownItem>
			<DropdownItem
				v-if="isRouteAllowed(authStore.info, 'project.settings.duplicate')"
				:to="{ name: 'project.settings.duplicate', params: { projectId: project.id } }"
				icon="paste"
			>
				{{ $t('menu.duplicate') }}
			</DropdownItem>
			<DropdownItem
				v-if="isRouteAllowed(authStore.info, 'project.settings.archive')"
				v-tooltip="isDefaultProject ? $t('menu.cantArchiveIsDefault') : ''"
				:to="{ name: 'project.settings.archive', params: { projectId: project.id } }"
				icon="archive"
				:disabled="isDefaultProject"
			>
				{{ $t('menu.archive') }}
			</DropdownItem>
			<Subscription
				class="has-no-shadow"
				entity="project"
				:entity-id="project.id"
				:model-value="project.subscription ?? null"
				type="dropdown"
				@toggle="subscribed => subscriptionMutation.mutateAsync({projectId: project.id, subscribed})"
			/>
			<DropdownItem
				v-if="isRouteAllowed(authStore.info, 'project.settings.webhooks')"
				:to="{ name: 'project.settings.webhooks', params: { projectId: project.id } }"
				icon="bolt"
			>
				{{ $t('project.webhooks.title') }}
			</DropdownItem>
			<DropdownItem
				v-if="isRouteAllowed(authStore.info, 'project.createFromParent')"
				:to="{ name: 'project.createFromParent', params: { parentProjectId: project.id } }"
				icon="layer-group"
			>
				{{ $t('menu.createProject') }}
			</DropdownItem>
			<slot name="before-delete" />
			<DropdownItem
				v-if="isRouteAllowed(authStore.info, 'project.settings.delete')
					&& (forceAllActions || project.max_permission === PERMISSIONS.ADMIN)"
				v-tooltip="isDefaultProject ? $t('menu.cantDeleteIsDefault') : ''"
				:to="{ name: 'project.settings.delete', params: { projectId: project.id } }"
				icon="trash-alt"
				class="has-text-danger"
				:disabled="isDefaultProject"
			>
				{{ $t('menu.delete') }}
			</DropdownItem>
		</template>
	</Dropdown>
</template>

<script setup lang="ts">
import {computed} from 'vue'

import BaseButton from '@/components/base/BaseButton.vue'
import Dropdown from '@/components/misc/Dropdown.vue'
import DropdownItem from '@/components/misc/DropdownItem.vue'
import Subscription from '@/components/misc/Subscription.vue'
import type {Project} from '@/client/generated'

import {isSavedFilterProject, useSetProjectSubscriptionMutation} from '@/client/queries/projects'
import {useConfigStore} from '@/stores/config'
import {useAuthStore} from '@/stores/auth'
import {isRouteAllowed} from '@/helpers/capabilities'
import {PERMISSIONS} from '@/constants/permissions'

const props = withDefaults(defineProps<{
	project: Project & Required<Pick<Project, 'id'>>
	forceAllActions?: boolean
}>(), {
	forceAllActions: false,
})

const subscriptionMutation = useSetProjectSubscriptionMutation()

const configStore = useConfigStore()
const backgroundsEnabled = computed(() => configStore.enabled_background_providers?.length > 0)

const authStore = useAuthStore()
const isDefaultProject = computed(() => props.project?.id === authStore.settings.default_project_id)
</script>
