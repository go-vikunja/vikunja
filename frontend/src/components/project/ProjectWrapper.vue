<template>
	<div
		class="loader-container"
		:class="{
			'is-loading': isLoadingProject,
			'is-archived': currentProject.is_archived,
		}"
	>
		<h1 class="project-title-print">
			{{ getProjectTitle(currentProject) }}
		</h1>

		<header v-if="currentProject.id > 0" class="workspace-project-header d-print-none">
			<nav class="workspace-breadcrumb" aria-label="项目位置">
				<RouterLink :to="{name: 'projects.index'}">{{ $t('project.projects') }}</RouterLink>
				<span aria-hidden="true">/</span>
				<span aria-current="page">{{ getProjectTitle(currentProject) }}</span>
			</nav>
			<div class="workspace-project-identity">
				<span class="workspace-project-symbol" aria-hidden="true"><Icon icon="layer-group" /></span>
				<div class="workspace-project-copy">
					<div class="workspace-project-title-row">
						<h1>{{ getProjectTitle(currentProject) }}</h1>
						<BaseButton :to="{name: 'project.info', params: {projectId: currentProject.id}}">
							<Icon icon="circle-info" />
							{{ $t('project.planning.info') }}
						</BaseButton>
					</div>
					<p>{{ views.length }} 个视图 · 任务、缺陷和进度统一管理 <span v-if="currentProject.is_archived">· 已归档</span></p>
					<dl v-if="projectSchedule.length" class="workspace-project-schedule">
						<div v-for="{label, date} in projectSchedule" :key="label">
							<dt>{{ $t(label) }}</dt>
							<dd><time :datetime="date">{{ formatDate(date, 'lll') }}</time></dd>
						</div>
					</dl>
				</div>
			</div>
			<ProjectTaskOverview :key="currentProject.id" :project-id="currentProject.id" />
		</header>

		<div
			ref="switchViewContainerRef"
			class="switch-view-container d-print-none"
			:class="{'is-justify-content-flex-end': views.length === 1}"
		>
			<!-- Dropdown mode when buttons overflow -->
			<Dropdown
				v-if="isOverflowing && views.length > 1"
				class="switch-view-dropdown"
			>
				<template #trigger="{ toggleOpen, open }">
					<BaseButton
						class="switch-view switch-view-dropdown-trigger"
						:aria-expanded="open"
						@click="toggleOpen"
					>
						{{ activeViewTitle }}
						<Icon
							icon="chevron-down"
							class="dropdown-icon"
						/>
					</BaseButton>
				</template>
				<template #default="{ close }">
					<div @click="close">
						<DropdownItem
							v-for="view in views"
							:key="view.id"
							:to="getViewRoute(view)"
							:class="{'is-active': view.id === viewId}"
						>
							{{ getViewTitle(view) }}
						</DropdownItem>
					</div>
				</template>
			</Dropdown>

			<!-- Inline buttons, hidden when overflowing but kept in DOM for width measurement -->
			<div
				v-if="views.length > 1"
				ref="switchViewRef"
				class="switch-view"
				:class="{'switch-view--hidden': isOverflowing || !overflowChecked}"
				:aria-hidden="isOverflowing || undefined"
			>
				<BaseButton
					v-for="view in views"
					:key="view.id"
					class="switch-view-button"
					:class="{'is-active': view.id === viewId}"
					:to="getViewRoute(view)"
					:tabindex="isOverflowing ? -1 : undefined"
				>
					{{ getViewTitle(view) }}
				</BaseButton>
			</div>
			<div v-if="projectId > 0" class="project-bug-links">
				<RouterLink :to="{name: 'issues.index', query: {project_id: projectId}}" class="project-bug-link">
					<Icon icon="bug" />
					缺陷
				</RouterLink>
				<RouterLink
					v-if="!currentProject.is_archived && (currentProject.max_permission ?? 0) > 1"
					:to="{name: 'issues.index', query: {project_id: projectId, create: '1'}}"
					class="project-bug-link project-bug-create"
				>
					<Icon icon="plus" />
					报告缺陷
				</RouterLink>
			</div>
			<slot name="header" />
		</div>
		<CustomTransition name="fade">
			<Message
				v-if="currentProject.is_archived"
				variant="warning"
				class="mbe-4"
			>
				{{ $t('project.archivedMessage') }}
			</Message>
		</CustomTransition>

		<slot v-if="!isLoadingProject" />
	</div>
</template>

<script setup lang="ts">
import {computed, ref, watch, nextTick, onMounted} from 'vue'
import {useResizeObserver} from '@vueuse/core'
import {useI18n} from 'vue-i18n'

import BaseButton from '@/components/base/BaseButton.vue'
import Dropdown from '@/components/misc/Dropdown.vue'
import ProjectTaskOverview from '@/components/project/partials/ProjectTaskOverview.vue'
import DropdownItem from '@/components/misc/DropdownItem.vue'
import Icon from '@/components/misc/Icon'
import Message from '@/components/misc/Message.vue'
import CustomTransition from '@/components/misc/CustomTransition.vue'

import {getProjectTitle} from '@/helpers/getProjectTitle'
import {formatDate} from '@/helpers/time/formatDate'
import {useTitle} from '@/composables/useTitle'

import {useViewFiltersStore} from '@/stores/viewFilters'
import {useCurrentProject} from '@/composables/useCurrentProject'

import type {ProjectView} from '@/client/generated'
import {normalizeProject} from '@/client/queries/projects'

const props = defineProps<{
	isLoadingProject: boolean,
	projectId: number,
	viewId: number,
}>()

const {t} = useI18n()

const viewFiltersStore = useViewFiltersStore()
const {currentProject: queriedProject} = useCurrentProject()

const switchViewContainerRef = ref<HTMLElement>()
const switchViewRef = ref<HTMLElement>()
const isOverflowing = ref(false)
const overflowChecked = ref(false)

function checkOverflow() {
	if (!switchViewRef.value || !switchViewContainerRef.value) {
		return
	}
	const buttonsWidth = switchViewRef.value.scrollWidth
	const containerWidth = switchViewContainerRef.value.clientWidth
	isOverflowing.value = buttonsWidth > containerWidth
	overflowChecked.value = true
}

onMounted(() => {
	checkOverflow()
})

useResizeObserver(switchViewContainerRef, () => {
	requestAnimationFrame(() => checkOverflow())
})

const currentProject = computed(() => queriedProject.value ?? normalizeProject({id: 0}))
const projectSchedule = computed(() => [
	{label: 'project.planning.start', date: currentProject.value.start_date},
	{label: 'project.planning.end', date: currentProject.value.end_date},
	{label: 'project.planning.due', date: currentProject.value.due_date},
].filter((entry): entry is {label: string, date: string} => Boolean(entry.date)))

useTitle(() => currentProject.value?.id ? getProjectTitle(currentProject.value) : '')

const views = computed(() => currentProject.value.views)

const activeViewTitle = computed(() => {
	const activeView = views.value.find((view: ProjectView) => view.id === props.viewId)
	return activeView ? getViewTitle(activeView) : ''
})

// Re-check overflow when views change
watch(views, () => {
	nextTick(() => checkOverflow())
})

function getViewTitle(view: ProjectView) {
	switch (view.title) {
		case 'List':
			return t('project.list.title')
		case 'Gantt':
			return t('project.gantt.title')
		case 'Table':
			return t('project.table.title')
		case 'Kanban':
			return t('project.kanban.title')
	}

	return view.title ?? ''
}

function getViewRoute(view: ProjectView) {
	const viewId = view.id ?? 0
	const storedQuery = viewFiltersStore.getViewQuery(viewId)
	return {
		name: 'project.view',
		params: {projectId: props.projectId, viewId},
		query: storedQuery,
	}
}
</script>

<style lang="scss" scoped>
.workspace-project-header {
	padding: 1.05rem 1.3rem .95rem;
	margin-block-end: .9rem;
	background: var(--white);
	border: 1px solid var(--card-border-color);
	border-radius: 10px;
	box-shadow: 0 1px 3px rgba(15, 23, 42, .025);
}
.workspace-breadcrumb {
	display: flex;
	align-items: center;
	gap: .55rem;
	min-inline-size: 0;
	font-size: .75rem;
	color: var(--text-light);
	margin-block-end: .6rem;
}
.workspace-breadcrumb span:last-child { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.workspace-breadcrumb a { color: var(--text-light); }
.workspace-breadcrumb a:hover { color: var(--primary); }
.workspace-project-identity { display: flex; align-items: center; gap: .8rem; min-inline-size: 0; }
.workspace-project-symbol {
	inline-size: 2.4rem; block-size: 2.4rem; flex: none;
	display: inline-flex; align-items: center; justify-content: center;
	background: color-mix(in srgb, var(--primary) 9%, var(--white));
	border: 1px solid color-mix(in srgb, var(--primary) 18%, var(--card-border-color));
	border-radius: 9px; color: var(--primary);
}
.workspace-project-copy { min-inline-size: 0; }
.workspace-project-title-row {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: .4rem .75rem;
}

.workspace-project-schedule {
	display: flex;
	flex-wrap: wrap;
	gap: .25rem 1rem;
	margin-block-start: .4rem;
	font-size: .78rem;

	div {
		display: flex;
		flex-wrap: wrap;
		gap: .35rem;
	}

	dt {
		color: var(--text-light);
	}

	dd {
		margin: 0;
	}
}

.workspace-project-copy h1 {
	margin: 0; color: var(--text-strong); font-size: clamp(1.15rem, 1.8vw, 1.5rem);
	font-weight: 700; line-height: 1.3; overflow-wrap: anywhere;
}
.workspace-project-copy p { margin: .25rem 0 0; color: var(--text-light); font-size: .78rem; }
@media screen and (max-width: $tablet) {
	.workspace-project-header { padding: .8rem; margin-block-end: .65rem; }
	.workspace-project-copy p { font-size: .72rem; }
}
.project-bug-links {
	display: flex;
	align-items: center;
	flex-wrap: wrap;
	gap: .45rem;
	margin-inline-start: auto;
}
.project-bug-link {
	display: inline-flex;
	align-items: center;
	gap: .4rem;
	padding: .47rem .75rem;
	border: 1px solid var(--card-border-color);
	border-radius: 8px;
	font-size: .85rem;
	font-weight: 710;
	background: var(--white);
	color: var(--text-strong);
	white-space: nowrap;
	&:hover, &.router-link-active {background: var(--grey-50); color: var(--primary); border-color: var(--primary);}
}
.project-bug-create {
	background: color-mix(in srgb, var(--primary) 8%, var(--white));
	color: var(--primary);
}
@media screen and (max-width: $tablet) {
	.project-bug-links {margin-inline: 0;}
}

.switch-view-container {
	position: relative;
	min-block-size: $switch-view-height;
	margin-block-end: 1rem;
	
	display: flex;
	justify-content: space-between;
	align-items: center;	
	gap: 1rem;
	
	@media screen and (max-width: $tablet) {
		justify-content: center;
		flex-direction: column;
	}
}

.switch-view {
	background: var(--white);
	display: inline-flex;
	border-radius: $radius;
	font-size: .75rem;
	box-shadow: none;
	border: 1px solid var(--card-border-color);
	padding: .22rem;
	gap: .15rem;
}

.switch-view--hidden {
	position: absolute;
	visibility: hidden;
	pointer-events: none;
	white-space: nowrap;
	inset-inline-start: 0;
	inset-inline-end: 0;
	overflow: hidden;
}

.switch-view-dropdown-trigger {
	cursor: pointer;
	display: inline-flex;
	align-items: center;
	gap: .25rem;
	font-weight: bold;
	color: var(--switch-view-color);
	background: var(--switch-view-active-background);
}

.dropdown-icon {
	font-size: .6rem;
}

.switch-view-button {
	padding: .42rem .8rem;
	min-block-size: 2.1rem;
	display: block;
	white-space: nowrap;
	border-radius: $radius;
	transition: all 100ms;

	&:not(:last-child) {
		margin-inline-end: 0;
	}

	&:hover {
		color: var(--switch-view-color);
		background: var(--switch-view-active-background);
	}

	&.is-active {
		color: var(--switch-view-color);
		background: var(--switch-view-active-background);
		font-weight: 650;
		box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--primary) 14%, transparent);
	}
}

// FIXME: this should be in notification and set via a prop
.is-archived .notification.is-warning {
	margin-block-end: 1rem;
}

.project-title-print {
	display: none;
	font-size: 1.75rem;
	text-align: center;
	margin-block-end: .5rem;

	@media print {
		display: block;
	}
}
</style>
