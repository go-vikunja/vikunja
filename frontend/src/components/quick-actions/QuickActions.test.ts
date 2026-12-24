import {describe, it, expect, beforeEach, vi} from 'vitest'
import {defineComponent, h} from 'vue'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {setActivePinia, createPinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {createRouter, createMemoryHistory} from 'vue-router'
import {VueQueryPlugin, QueryClient} from '@tanstack/vue-query'

import QuickActions from '@/components/quick-actions/QuickActions.vue'
import SingleTaskInlineReadonly from '@/components/tasks/partials/SingleTaskInlineReadonly.vue'
import {useBaseStore} from '@/stores/base'
import {normalizeProject, type ProjectResponse} from '@/client/queries/projects'
import en from '@/i18n/lang/en.json'
import type {Task} from '@/client/generated'
import type {QuickAddPrefill} from '@/helpers/quickAddPrefill'

const sdk = vi.hoisted(() => ({
	teamsList: vi.fn(async () => ({data: {items: []}})),
	tasksList: vi.fn(async (_options: {query: {q?: string}}) => ({data: {items: [] as Task[]}})),
	labelsList: vi.fn(async () => ({data: {items: [{id: 7, title: 'urgent'}], total_pages: 1}})),
	projectsList: vi.fn(async () => ({data: {items: [{id: 5, title: 'Garden'}], total_pages: 1}})),
	projectsRead: vi.fn(async () => ({data: {id: 1, title: 'Test'}})),
}))

vi.mock('@/client/generated', () => sdk)

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

async function mountQuickActions(project: ProjectResponse | null, prefill: QuickAddPrefill | null = null) {
	const errors: unknown[] = []
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [{path: '/', name: 'home', component: {template: '<div />'}}],
	})
	await router.push('/')
	await router.isReady()

	// The stores can only be created from within a component setup because the
	// base store itself calls useI18n().
	const Host = defineComponent({
		setup() {
			const baseStore = useBaseStore()
			baseStore.setCurrentProject(project)
			baseStore.setQuickActionsActive(true, prefill)
			return () => h(QuickActions)
		},
	})

	const wrapper = mount(Host, {
		global: {
			plugins: [i18n, router, [VueQueryPlugin, {queryClient: new QueryClient()}]],
			stubs: {
				Modal: {template: '<div><slot /></div>'},
				QuickAddMagic: true,
				BaseButton: {template: '<a><slot /></a>'},
				Icon: true,
				XLabel: true,
				SingleTaskInlineReadonly: true,
			},
			directives: {focus: {}},
			config: {
				errorHandler(err: unknown) {
					errors.push(err)
				},
			},
		},
		attachTo: document.body,
	})
	await flushPromises()
	return {wrapper, errors}
}

function foundTaskIds(wrapper: VueWrapper) {
	return wrapper.findAllComponents(SingleTaskInlineReadonly).map(task => task.props('task').id)
}

describe('QuickActions', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
	})

	it('opens without a current project', async () => {
		const {wrapper, errors} = await mountQuickActions(null)

		expect(errors).toEqual([])
		expect(wrapper.find('.quick-actions').exists()).toBe(true)
	})

	it('opens with a current project', async () => {
		const {wrapper, errors} = await mountQuickActions(normalizeProject({id: 1, title: 'Test'}))

		expect(errors).toEqual([])
		expect(wrapper.find('.quick-actions').exists()).toBe(true)
	})

	it('prevents the Escape keydown default so closing does not leave fullscreen', async () => {
		const {wrapper, errors} = await mountQuickActions(null)

		const event = new KeyboardEvent('keydown', {key: 'Escape', bubbles: true, cancelable: true})
		wrapper.get('input.input').element.dispatchEvent(event)
		await flushPromises()

		expect(errors).toEqual([])
		expect(event.defaultPrevented).toBe(true)
		expect(useBaseStore().quickActionsActive).toBe(false)
	})

	it('searches tasks by text, project and labels at once', async () => {
		const {wrapper} = await mountQuickActions(null)

		await wrapper.get('input.input').setValue('water +Garden *urgent')

		await vi.waitFor(() => expect(sdk.tasksList).toHaveBeenCalledWith(expect.objectContaining({
			query: expect.objectContaining({
				q: 'water',
				filter: 'project = 5 && labels in 7',
			}),
		})))
	})

	it('lists tasks before anything is typed', async () => {
		sdk.tasksList.mockResolvedValueOnce({data: {items: [{id: 3, title: 'Water the plants'}]}})
		const {wrapper} = await mountQuickActions(null)

		await vi.waitFor(() => expect(foundTaskIds(wrapper)).toEqual([3]))
	})

	it('forgets the search when it closes', async () => {
		sdk.tasksList.mockImplementation(async ({query}) => ({
			data: {items: [query.q === 'plants' ? {id: 3, title: 'Water the plants'} : {id: 4, title: 'Buy soil'}]},
		}))
		const {wrapper} = await mountQuickActions(null)

		await wrapper.get('input.input').setValue('plants')
		await vi.waitFor(() => expect(foundTaskIds(wrapper)).toEqual([3]))

		const baseStore = useBaseStore()
		baseStore.setQuickActionsActive(false)
		await flushPromises()
		baseStore.setQuickActionsActive(true)

		await vi.waitFor(() => expect(foundTaskIds(wrapper)).toEqual([4]))
	})

	it('opens the new task command with a prefill', async () => {
		const {wrapper, errors} = await mountQuickActions(null, {title: 'Page', url: 'https://example.com', description: ''})

		expect(errors).toEqual([])
		expect((wrapper.get('input.input').element as HTMLInputElement).value).toBe('"Page"')
		expect(wrapper.get('.prefill-description').text()).toContain('https://example.com')
	})
})
