import {defineComponent, nextTick, reactive, ref, type Ref} from 'vue'
import {shallowMount} from '@vue/test-utils'
import {beforeEach, describe, expect, it, vi} from 'vitest'

import {normalizeProject, type ProjectResponse} from '@/client/queries/projects'

const state = vi.hoisted(() => ({
	project: undefined as Ref<ProjectResponse> | undefined,
	projects: undefined as Record<number, ProjectResponse> | undefined,
	savedParentProjectIds: [] as number[],
	savedPlanning: [] as Partial<ProjectResponse>[],
}))

vi.mock('@/components/input/AsyncEditor', () => ({default: defineComponent({name: 'AsyncEditor', render: () => null})}))

vi.mock('@/client/queries/projects', async importOriginal => ({
	...await importOriginal<typeof import('@/client/queries/projects')>(),
	useUpdateProjectMutation: () => ({
		isPending: ref(false),
		mutateAsync: vi.fn(async (project: ProjectResponse) => {
			state.savedParentProjectIds.push(project.parent_project_id)
			state.savedPlanning.push(project)
			return project
		}),
	}),
}))

vi.mock('@/composables/useProject', () => ({
	useProject: () => ({
		project: state.project,
		isLoading: ref(false),
		isLoaded: ref(true),
		error: ref(null),
	}),
}))

vi.mock('@/composables/useProjects', () => ({
	useProjects: () => ({projects: state.projects}),
}))

vi.mock('@/stores/base', () => ({
	useBaseStore: () => ({setCurrentProject: vi.fn()}),
}))

vi.mock('@/composables/useTitle', () => ({useTitle: vi.fn()}))
vi.mock('@/composables/useGoBack', () => ({useGoBack: () => vi.fn()}))
vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

const ProjectSearchStub = defineComponent({
	name: 'ProjectSearch',
	props: ['modelValue'],
	emits: ['update:modelValue'],
	template: '<div />',
})
const SlotStub = defineComponent({template: '<div><slot /></div>'})

import ProjectSettingsEdit from './ProjectSettingsEdit.vue'

describe('ProjectSettingsEdit', () => {
	beforeEach(() => {
		state.project = ref(normalizeProject({id: 101, parent_project_id: 100}))
		state.projects = reactive({})
		state.savedParentProjectIds = []
		state.savedPlanning = []
	})

	it('preserves an inaccessible parent when saving without changing it', async () => {
		const wrapper = shallowMount(ProjectSettingsEdit, {
			props: {projectId: 101},
			global: {
				stubs: {
					CreateEdit: SlotStub,
					FormField: SlotStub,
					ProjectSearch: ProjectSearchStub,
				},
				mocks: {$t: (key: string) => key, $router: {push: vi.fn()}},
				directives: {focus: () => {}, tooltip: () => {}},
			},
		})

		await (wrapper.vm as unknown as {save: () => Promise<void>}).save()

		expect(state.savedParentProjectIds).toEqual([100])
		expect(state.project!.value.parent_project_id).toBe(100)
	})

	it('saves selected dates, supports clearing them, and blocks a reversed range', async () => {
		const wrapper = shallowMount(ProjectSettingsEdit, {
			props: {projectId: 101},
			global: {
				stubs: {
					CreateEdit: SlotStub,
					FormField: SlotStub,
					ProjectSearch: ProjectSearchStub,
					Datepicker: defineComponent({
						name: 'Datepicker',
						props: ['modelValue'],
						emits: ['update:modelValue'],
						template: '<div />',
					}),
				},
				mocks: {$t: (key: string) => key, $router: {push: vi.fn()}},
				directives: {focus: () => {}, tooltip: () => {}},
			},
		})

		const [start, end, due] = wrapper.findAllComponents({name: 'Datepicker'})
		const save = () => (wrapper.vm as unknown as {save: () => Promise<void>}).save()
		start.vm.$emit('update:modelValue', new Date('2026-12-15T08:00:00Z'))
		end.vm.$emit('update:modelValue', new Date('2026-12-14T08:00:00Z'))
		await nextTick()
		expect(wrapper.get('[role=alert]').text()).toBe('project.planning.endBeforeStart')
		await save()
		expect(state.savedPlanning).toHaveLength(0)

		end.vm.$emit('update:modelValue', new Date('2026-12-20T08:00:00Z'))
		due.vm.$emit('update:modelValue', null)
		await nextTick()
		await save()
		expect(state.savedPlanning[0]).toMatchObject({
			update_planning_dates: true,
			start_date: '2026-12-15T08:00:00.000Z',
			end_date: '2026-12-20T08:00:00.000Z',
			due_date: null,
		})
	})

	it('selects the parent when navigation projects load after project detail', async () => {
		const wrapper = shallowMount(ProjectSettingsEdit, {
			props: {projectId: 101},
			global: {
				stubs: {
					CreateEdit: SlotStub,
					FormField: SlotStub,
					ProjectSearch: ProjectSearchStub,
				},
				mocks: {$t: (key: string) => key, $router: {push: vi.fn()}},
				directives: {focus: () => {}, tooltip: () => {}},
			},
		})

		const projectSearch = wrapper.findComponent({name: 'ProjectSearch'})
		expect(projectSearch.props('modelValue') == null).toBe(true)

		state.projects![100] = normalizeProject({id: 100, title: 'Parent Project'})
		await nextTick()

		expect(projectSearch.props('modelValue')).toMatchObject({
			id: 100,
			title: 'Parent Project',
		})
	})

	it('resets the parent selection when the route reuses the component', async () => {
		state.projects![100] = normalizeProject({id: 100, title: 'First Parent'})
		const wrapper = shallowMount(ProjectSettingsEdit, {
			props: {projectId: 101},
			global: {
				stubs: {
					CreateEdit: SlotStub,
					FormField: SlotStub,
					ProjectSearch: ProjectSearchStub,
				},
				mocks: {$t: (key: string) => key, $router: {push: vi.fn()}},
				directives: {focus: () => {}, tooltip: () => {}},
			},
		})

		const projectSearch = wrapper.findComponent({name: 'ProjectSearch'})
		projectSearch.vm.$emit('update:modelValue', normalizeProject({id: 200, title: 'Changed Parent'}))
		await nextTick()
		expect(projectSearch.props('modelValue')).toMatchObject({id: 200})

		await wrapper.setProps({projectId: 102})
		state.project!.value = normalizeProject({id: 102, parent_project_id: 300})
		await nextTick()
		expect(projectSearch.props('modelValue')).toBeNull()

		state.projects![300] = normalizeProject({id: 300, title: 'Second Parent'})
		await nextTick()
		expect(projectSearch.props('modelValue')).toMatchObject({
			id: 300,
			title: 'Second Parent',
		})
	})

	it('rehydrates a shared parent when cached project details replace each other', async () => {
		state.projects![100] = normalizeProject({id: 100, title: 'Shared Parent'})
		const wrapper = shallowMount(ProjectSettingsEdit, {
			props: {projectId: 101},
			global: {
				stubs: {
					CreateEdit: SlotStub,
					FormField: SlotStub,
					ProjectSearch: ProjectSearchStub,
				},
				mocks: {$t: (key: string) => key, $router: {push: vi.fn()}},
				directives: {focus: () => {}, tooltip: () => {}},
			},
		})

		const projectSearch = wrapper.findComponent({name: 'ProjectSearch'})
		projectSearch.vm.$emit('update:modelValue', normalizeProject({id: 200, title: 'Changed Parent'}))
		await nextTick()

		const routeChange = wrapper.setProps({projectId: 102})
		state.project!.value = normalizeProject({id: 102, parent_project_id: 100})
		await routeChange

		expect(projectSearch.props('modelValue')).toMatchObject({
			id: 100,
			title: 'Shared Parent',
		})
		await (wrapper.vm as unknown as {save: () => Promise<void>}).save()
		expect(state.savedParentProjectIds).toEqual([100])
	})
})
