import {defineComponent, effectScope, h, ref} from 'vue'
import {mount} from '@vue/test-utils'
import {VueQueryPlugin} from '@tanstack/vue-query'
import {beforeEach, describe, expect, it, vi} from 'vitest'

import {queryClient} from '@/client/queryClient'

const sdk = vi.hoisted(() => ({
	projectsList: vi.fn(),
	projectsRead: vi.fn(),
}))
const useBaseStore = vi.hoisted(() => vi.fn())

vi.mock('@/client/generated', () => sdk)
vi.mock('@/stores/base', () => ({useBaseStore}))

import {useCurrentProject} from './useCurrentProject'

async function mountCurrentProject(projectId: number) {
	useBaseStore.mockReturnValue({currentProjectId: ref(projectId)})
	let current!: ReturnType<typeof useCurrentProject>
	const component = defineComponent({
		setup() {
			current = useCurrentProject()
			return () => h('div')
		},
	})
	const wrapper = mount(component, {
		global: {
			plugins: [[VueQueryPlugin, {queryClient}]],
		},
	})

	return {
		wrapper,
		current,
	}
}

describe('useCurrentProject', () => {
	beforeEach(() => {
		queryClient.clear()
		Object.values(sdk).forEach(mock => mock.mockReset())
		sdk.projectsRead.mockResolvedValue({data: {id: 42, title: 'Project'}})
		sdk.projectsList.mockResolvedValue({data: {items: [], total_pages: 1}})
	})

	it('can be created outside a Vue injection context', () => {
		useBaseStore.mockReturnValue({currentProjectId: ref(0)})
		const scope = effectScope()

		expect(() => scope.run(() => useCurrentProject())).not.toThrow()
		scope.stop()
	})

	it('activates only the detail query for a real project', async () => {
		const {wrapper} = await mountCurrentProject(42)

		await vi.waitFor(() => expect(sdk.projectsRead).toHaveBeenCalledOnce())

		expect(sdk.projectsList).not.toHaveBeenCalled()
		wrapper.unmount()
	})

	it.each([-1, -2])('activates only the navigation query for pseudo-project %i', async projectId => {
		const {wrapper} = await mountCurrentProject(projectId)

		await vi.waitFor(() => expect(sdk.projectsList).toHaveBeenCalledOnce())

		expect(sdk.projectsRead).not.toHaveBeenCalled()
		wrapper.unmount()
	})

	it.each([
		{
			what: 'a project with write permission',
			project: {max_permission: 1},
			writable: true,
		},
		{
			what: 'a project with read permission',
			project: {max_permission: 0},
			writable: false,
		},
		{
			what: 'an archived project',
			project: {
				max_permission: 2,
				is_archived: true,
			},
			writable: false,
		},
	])('tells whether $what takes changes', async ({project, writable}) => {
		sdk.projectsRead.mockResolvedValue({data: {id: 42, ...project}})
		const {wrapper, current} = await mountCurrentProject(42)
		await vi.waitFor(() => expect(current.currentProject.value).not.toBeNull())

		expect(current.canWrite.value).toBe(writable)
		expect(current.canEditTasks.value).toBe(writable)
		wrapper.unmount()
	})

	it.each([
		{
			id: -1,
			max_permission: 0,
		},
		{
			id: -2,
			max_permission: 2,
		},
	])('only takes edits of existing tasks in pseudo-project $id', async project => {
		sdk.projectsList.mockResolvedValue({data: {items: [project], total_pages: 1}})
		const {wrapper, current} = await mountCurrentProject(project.id)
		await vi.waitFor(() => expect(current.currentProject.value).not.toBeNull())

		expect(current.canWrite.value).toBe(false)
		expect(current.canEditTasks.value).toBe(true)
		wrapper.unmount()
	})
})
