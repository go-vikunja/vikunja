<template>
	<li
		class="list-menu loader-container is-loading-small"
		:class="{
			'is-loading': showLoading,
			'is-drop-target': isDropTarget,
		}"
		:data-project-id="project.id"
	>
		<div class="navigation-item">
			<BaseButton
				v-if="canCollapse && childProjects?.length > 0"
				class="collapse-project-button"
				:aria-label="$t('navigation.toggleChildProjects')"
				@click="childProjectsOpen = !childProjectsOpen"
			>
				<Icon
					icon="chevron-down"
					:class="{ 'project-is-collapsed': !childProjectsOpen }"
				/>
			</BaseButton>
			<!-- Must stay outside the link: Vivaldi cancels native drags that start inside an <a> (#4653) -->
			<span
				v-if="
					canEditOrder &&
						caps.canEditProjects &&
						project.id > 0 &&
						typeof project.max_permission === 'number' &&
						project.max_permission > PERMISSIONS.READ
				"
				class="icon menu-item-icon handle drag-handle"
				@mousedown.stop
				@click.stop.prevent
				@touchstart.stop
			>
				<Icon icon="grip-lines" />
			</span>
			<BaseButton
				:to="{ name: 'project.index', params: { projectId: project.id} }"
				class="list-menu-link"
				:class="{'router-link-exact-active': currentProject?.id === project.id}"
			>
				<span
					v-if="!canCollapse || childProjects?.length === 0"
					class="collapse-project-button-placeholder"
				/>
				<div class="color-bubble-wrapper">
					<ColorBubble
						v-if="project.hex_color !== ''"
						:color="project.hex_color"
						:aria-label="$t('project.color')"
					/>
					<span
						v-else-if="project.id < -1"
						class="saved-filter-icon icon menu-item-icon"
					>
						<Icon icon="filter" />
					</span>
					<span
						v-else-if="isFavoritesPseudoProject(project)"
						class="saved-filter-icon icon menu-item-icon"
					>
						<Icon icon="star" />
					</span>
				</div>
				<span class="project-menu-title">{{ getProjectTitle(project) }}</span>
				<span
					v-if="project.is_shared"
					v-tooltip="$t('project.sharedWithOthers')"
					class="shared-icon"
				>
					<Icon icon="users" />
					<span class="is-sr-only">{{ $t('project.sharedWithOthers') }}</span>
				</span>
			</BaseButton>
			<BaseButton
				v-if="canToggleFavorite"
				class="favorite"
				:class="{'is-favorite': project.is_favorite}"
				@click="toggleProjectFavorite"
			>
				<span class="is-sr-only">{{ project.is_favorite ? $t('project.unfavorite') : $t('project.favorite') }}</span>
				<Icon :icon="project.is_favorite ? 'star' : ['far', 'star']" />
			</BaseButton>
			<ProjectSettingsDropdown
				v-if="typeof project.max_permission === 'number' && project.max_permission > PERMISSIONS.READ"
				class="menu-list-dropdown"
				:project="project"
			>
				<template #trigger="{toggleOpen, open}">
					<BaseButton
						class="menu-list-dropdown-trigger"
						:aria-expanded="open"
						@click="toggleOpen"
					>
						<span class="is-sr-only">{{ $t('project.openSettingsMenu') }}</span>
						<Icon
							icon="ellipsis-h"
							class="icon"
						/>
					</BaseButton>
				</template>
			</ProjectSettingsDropdown>
		</div>
		<ProjectsNavigation
			v-if="childProjectsOpen && canCollapse"
			:model-value="childProjects"
			:can-edit-order="true"
			:can-collapse="canCollapse"
		/>
	</li>
</template>

<script setup lang="ts">
import {computed, ref, onUnmounted, watch} from 'vue'
import {useProjects} from '@/composables/useProjects'
import {useCurrentProject} from '@/composables/useCurrentProject'
import {useTaskDragState} from '@/composables/useTaskDragState'
import {useDelayedLoading} from '@/composables/useDelayedLoading'
import {useCapabilities} from '@/composables/useCapabilities'
import {useStorage} from '@vueuse/core'

import type {ProjectResponse} from '@/client/queries/projects'

import BaseButton from '@/components/base/BaseButton.vue'
import ProjectSettingsDropdown from '@/components/project/ProjectSettingsDropdown.vue'
import {getProjectTitle} from '@/helpers/getProjectTitle'
import ColorBubble from '@/components/misc/ColorBubble.vue'
import ProjectsNavigation from '@/components/home/ProjectsNavigation.vue'
import {PERMISSIONS} from '@/constants/permissions'
import {
	getSavedFilterIdFromProjectId,
	isFavoritesPseudoProject,
	isSavedFilterProject,
	usePatchProjectFavoriteMutation,
} from '@/client/queries/projects'
import {usePatchSavedFilterFavoriteMutation} from '@/client/queries/savedFilters'

const props = defineProps<{
	project: ProjectResponse,
	isLoading?: boolean,
	canCollapse?: boolean,
	canEditOrder?: boolean,
}>()

const showLoading = useDelayedLoading(() => props.isLoading)

const {draggedTask} = useTaskDragState()
const isHoveredDuringDrag = ref(false)

// Track mouse position during drag to detect hover (mouseenter doesn't fire during drag)
function handleMouseMove(e: MouseEvent) {
	if (!draggedTask.value) {
		isHoveredDuringDrag.value = false
		return
	}

	// Synthetic drag events carry no pointer position, and elementsFromPoint throws on NaN
	if (!Number.isFinite(e.clientX) || !Number.isFinite(e.clientY)) {
		return
	}

	const elementsUnderMouse = document.elementsFromPoint(e.clientX, e.clientY)
	const isOverThisProject = elementsUnderMouse.some(el => {
		const projectId = (el as HTMLElement).dataset?.projectId
		return projectId && parseInt(projectId, 10) === props.project.id
	})

	isHoveredDuringDrag.value = isOverThisProject
}

// Only add the listener when a task is being dragged
// Use capture phase to receive events before Sortable.js can prevent them
watch(draggedTask, task => {
	if (task) {
		document.addEventListener('mousemove', handleMouseMove, true)
		document.addEventListener('dragover', handleMouseMove, true)
	} else {
		document.removeEventListener('mousemove', handleMouseMove, true)
		document.removeEventListener('dragover', handleMouseMove, true)
		isHoveredDuringDrag.value = false
	}
}, {immediate: true})

onUnmounted(() => {
	document.removeEventListener('mousemove', handleMouseMove, true)
	document.removeEventListener('dragover', handleMouseMove, true)
})

// Show drop target highlight when a task is being dragged and this project is hovered
const isDropTarget = computed(() => {
	if (!draggedTask.value || !isHoveredDuringDrag.value) {
		return false
	}
	// Highlight any valid project (not a pseudo project, has write permission)
	// The actual drop logic will handle the case when it's the same project (no-op)
	return props.project.id > 0
		&& typeof props.project.max_permission === 'number'
		&& props.project.max_permission > PERMISSIONS.READ
})

const projectList = useProjects()
const caps = useCapabilities()
const projectFavoriteMutation = usePatchProjectFavoriteMutation()
const savedFilterFavoriteMutation = usePatchSavedFilterFavoriteMutation()
const {currentProject} = useCurrentProject()

// Persist open state across browser reloads. Using a separate ref for the state 
// allows us to use only one entry in local storage instead of one for every project id.
type OpenState = { [key: number]: boolean }
const childProjectsOpenState = useStorage<OpenState>('navigation-child-projects-open', {})
const childProjectsOpen = computed({
	get() {
		return childProjectsOpenState.value[props.project.id] ?? true
	},
	set(open) {
		childProjectsOpenState.value[props.project.id] = open
	},
})

const childProjects = computed(() => {
	return projectList.getChildProjects(props.project.id)
		.filter(p => !p.is_archived)
})

const canToggleFavorite = computed(() => {
	// Allow favorite toggle for:
	// 1. Regular projects (id > 0) with write permission
	// 2. Saved filters (id < -1) - user owns their own filters
	if (isFavoritesPseudoProject(props.project) || !caps.value.canEditProjects) return false
	if (props.project.id > 0) {
		return typeof props.project.max_permission === 'number' &&
			props.project.max_permission > PERMISSIONS.READ
	}
	// Saved filters (negative IDs except -1)
	return isSavedFilterProject(props.project)
})

async function toggleProjectFavorite() {
	const project = props.project
	if (!canToggleFavorite.value || project.is_archived) {
		return
	}

	const isFavorite = !project.is_favorite
	if (isSavedFilterProject(project)) {
		await savedFilterFavoriteMutation.mutateAsync({
			id: getSavedFilterIdFromProjectId(project.id),
			isFavorite,
		})
		return
	}
	await projectFavoriteMutation.mutateAsync({id: project.id, isFavorite})
}
</script>

<style lang="scss" scoped>
.list-menu {
	transition: background-color $transition;
}

.project-is-collapsed {
	transform: rotate(-90deg);
}

.favorite {
	transition: opacity $transition, color $transition;
	opacity: 0;

	&:hover,
	&.is-favorite {
		opacity: 1;
		color: var(--warning);
	}
}

.list-menu:hover > div > .favorite {
	opacity: 1;
}

.list-menu:hover .navigation-item > .drag-handle {
	opacity: 1;
}

.list-menu:hover .color-bubble-wrapper > .color-bubble {
	opacity: 0;
}

.color-bubble-wrapper {
	position: relative;
	inline-size: 1rem;
	block-size: 1rem;
	display: flex;
	align-items: center;
	justify-content: flex-start;
	margin-inline-end: .25rem;
	flex-shrink: 0;

	.color-bubble, .icon {
		transition: all $transition;
		position: absolute;
		inline-size: 12px;
		margin: 0 !important;
		padding: 0 !important;
	}

	// Line up with the icons of the top menu, which start left of the color bubbles
	.saved-filter-icon {
		inline-size: 1rem;
		inset-inline-start: -.25rem;
	}
}

.drag-handle {
	opacity: 0;
	cursor: grab;
	transition: opacity $transition;
	position: absolute;
	// Sits over the color bubble: 2rem collapse button or placeholder plus the link's physical left/right padding
	inset-inline-start: 2.25rem;
	inline-size: 12px;
	block-size: 1rem;
	// Above the link's positioned color bubble, or it swallows the pointer
	z-index: 1;
	margin: 0;
	padding: 0;
	display: flex;
	align-items: center;
	justify-content: center;

	[dir="rtl"] & {
		inset-inline-start: 2.5rem;
	}

	&:active {
		cursor: grabbing;
	}
}

.project-menu-title {
	overflow: hidden;
	text-overflow: ellipsis;
}

.shared-icon {
	flex-shrink: 0;
	margin-inline-start: .375rem;
	color: var(--grey-400);
	font-size: .75rem;
}

@media (pointer: coarse) {
	.drag-handle {
		display: none !important;
	}

	.color-bubble {
		opacity: 1 !important;
	}
}

.navigation-item {
	position: relative;
	transition: background-color $transition, box-shadow $transition;
}

.navigation-item:has(*:focus-visible) {
	box-shadow: 0 0 0 2px hsla(var(--primary-hsl), 0.5);
	background-color: var(--white);

	.favorite, .menu-list-dropdown {
		opacity: 1;
	}
}

.navigation-item a:focus-visible {
	// The focus ring is already added to the navigation-item, so we don't need to add it again.
	box-shadow: none;
}

.is-drop-target {
	background-color: hsla(var(--primary-hsl), 0.15);
	border-radius: $radius;

	.navigation-item {
		background-color: hsla(var(--primary-hsl), 0.1);
		box-shadow: inset 0 0 0 2px var(--primary);
		border-radius: $radius;
	}
}
</style>
