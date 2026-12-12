import {shallowMount} from '@vue/test-utils'
import {defineComponent} from 'vue'
import {describe, expect, it, vi} from 'vitest'

import {normalizeProject, type ProjectResponse} from '@/client/queries/projects'

const {currentProject} = vi.hoisted(() => ({
	currentProject: {value: null as ProjectResponse | null},
}))

vi.mock('@/composables/useCurrentProject', () => ({
	useCurrentProject: () => ({currentProject}),
}))

vi.mock('@/stores/viewFilters', () => ({
	useViewFiltersStore: () => ({getViewQuery: () => ({})}),
}))

vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

vi.mock('@/composables/useTitle', () => ({useTitle: () => {}}))

import ProjectWrapper from './ProjectWrapper.vue'

function mountWrapper(projectId: number) {
	return shallowMount(ProjectWrapper, {
		props: {
			isLoadingProject: false,
			projectId,
			viewId: 10,
		},
		global: {
			mocks: {$t: (key: string) => key},
			stubs: {
				RouterLink: true,
				BaseButton: defineComponent({
					name: 'BaseButton',
					props: ['to'],
					template: '<a><slot /></a>',
				}),
			},
		},
	})
}

describe('ProjectWrapper', () => {
	// The task detail modal renders a project view as its backdrop, where the project id can
	// resolve to NaN – the query then has no project to hand out.
	it('renders when the project is not loaded', () => {
		currentProject.value = null

		const wrapper = mountWrapper(NaN)

		expect(wrapper.find('.switch-view-container').exists()).toBe(true)
		expect(wrapper.find('.switch-view').exists()).toBe(false)
	})

	it('renders the view switcher for a loaded project', () => {
		currentProject.value = {
			id: 1,
			title: 'Test',
			views: [
				{id: 10, title: 'List', view_kind: 'list'},
				{id: 11, title: 'Kanban', view_kind: 'kanban'},
			],
		} as ProjectResponse

		const wrapper = mountWrapper(1)

		expect(wrapper.find('.switch-view').exists()).toBe(true)
	})
	it('exposes project info and the planned dates in the header', () => {
		currentProject.value = normalizeProject({
			id: 4,
			title: 'Scheduled project',
			views: [],
			start_date: '2026-12-15T08:00:00Z',
			due_date: '2026-12-22T08:00:00Z',
		})

		const wrapper = mountWrapper(4)

		const links = wrapper.findAllComponents({name: 'BaseButton'})
		const info = links.find(link => link.text().includes('project.planning.info'))
		expect(info?.props('to')).toEqual({name: 'project.info', params: {projectId: 4}})
		expect(wrapper.findAll('time').map(time => time.attributes('datetime'))).toEqual([
			'2026-12-15T08:00:00Z',
			'2026-12-22T08:00:00Z',
		])
	})

})
