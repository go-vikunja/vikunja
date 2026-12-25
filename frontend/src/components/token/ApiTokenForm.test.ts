import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {setActivePinia, createPinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import ApiTokenForm from './ApiTokenForm.vue'
import Datepicker from '@/components/input/Datepicker.vue'
import {VueQueryPlugin, QueryClient} from '@tanstack/vue-query'
import en from '@/i18n/lang/en.json'

const {getAvailableRoutes, create} = vi.hoisted(() => ({
	getAvailableRoutes: vi.fn(async () => ({data: {
		tasks: {
			create: {path: '/api/v1/projects/:project/tasks', method: 'PUT'},
			read_all: {path: '/api/v1/tasks', method: 'GET'},
		},
		projects: {
			read_all: {path: '/api/v1/projects', method: 'GET'},
			read_one: {path: '/api/v1/projects/:project', method: 'GET'},
		},
	}})),
	create: vi.fn(async ({body}: {body: Record<string, unknown>}) => ({data: {...body, id: 1, token: 'tk_test'}})),
}))

vi.mock('@/client/generated', () => ({tokenRoutes: getAvailableRoutes, tokensCreate: create}))
vi.mock('@/message', () => ({success: vi.fn(), error: vi.fn()}))

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

function mountForm(props = {}) {
	const errors: unknown[] = []
	const wrapper = mount(ApiTokenForm, {
		props,
		global: {
			plugins: [i18n, [VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}]],
			stubs: {
				XButton: {template: '<button v-bind="$attrs"><slot /></button>'},
				Datepicker: true,
			},
			config: {
				errorHandler(err) {
					errors.push(err)
				},
			},
		},
		attachTo: document.body,
	})
	return {wrapper, errors}
}

function setTitleFieldRef(wrapper: VueWrapper, value: unknown) {
	const {setupState} = wrapper.vm.$ as unknown as {setupState: Record<string, unknown>}
	setupState.apiTokenTitle = value
}

describe('ApiTokenForm', () => {
	let wrapper: VueWrapper | undefined

	beforeEach(() => {
		setActivePinia(createPinia())
		getAvailableRoutes.mockClear()
		create.mockClear()
	})

	afterEach(() => {
		wrapper?.unmount()
		wrapper = undefined
		document.body.innerHTML = ''
	})

	it('focuses the title field when submitting without a title', async () => {
		const mounted = mountForm()
		wrapper = mounted.wrapper
		await flushPromises()

		;(document.activeElement as HTMLElement | null)?.blur()
		await wrapper.find('form').trigger('submit')
		await flushPromises()

		expect(create).not.toHaveBeenCalled()
		expect(wrapper.text()).toContain('The title is required')
		expect(document.activeElement).toBe(wrapper.find('#apiTokenTitle').element)
		expect(mounted.errors).toEqual([])
	})

	it('does not crash when the title field ref is gone on submit', async () => {
		const mounted = mountForm()
		wrapper = mounted.wrapper
		await flushPromises()

		// Vue nulls template refs when the element unmounts, which is what the
		// submit handler saw in FRONTEND-OSS-2H1.
		setTitleFieldRef(wrapper, null)
		await wrapper.find('form').trigger('submit')
		await flushPromises()

		expect(create).not.toHaveBeenCalled()
		expect(wrapper.text()).toContain('The title is required')
		expect(mounted.errors).toEqual([])
	})

	it('rejects past custom expiries and submits the selected future date', async () => {
		const mounted = mountForm({
			initialTitle: 'Calendar',
			routes: {caldav: {access: {}}},
			lockedScopes: {caldav: ['access']},
		})
		wrapper = mounted.wrapper
		const expiry = wrapper.get('select#apiTokenExpiry')
		await expiry.setValue('custom')
		const picker = wrapper.getComponent(Datepicker)
		picker.vm.$emit('update:modelValue', new Date(0))
		await wrapper.get('form').trigger('submit')
		await flushPromises()
		expect(create).not.toHaveBeenCalled()
		expect(wrapper.text()).toContain(i18n.global.t('user.settings.apiTokens.expiryInvalid'))

		const date = new Date('2099-01-01T12:00:00Z')
		picker.vm.$emit('update:modelValue', date)
		await wrapper.get('form').trigger('submit')
		await flushPromises()
		expect(create).toHaveBeenCalledWith({body: expect.objectContaining({expires_at: date.toISOString()})})
		expect(wrapper.text()).not.toContain(i18n.global.t('user.settings.apiTokens.expiryInvalid'))
		expect((expiry.element as HTMLSelectElement).value).toBe('30')
		expect(mounted.errors).toEqual([])
	})

	it('creates a token with the available Veans permissions', async () => {
		const mounted = mountForm({
			initialTitle: 'Veans',
			routes: {
				tasks: {update: {}, delete: {}},
				projects: {tasks_by_index: {}, views_buckets_tasks_update: {}, delete: {}},
				tasks_attachments: {create: {}, delete: {}},
				tasks_references: {update: {}, delete: {}},
				teams: {read_all: {}},
			},
		})
		wrapper = mounted.wrapper
		const preset = wrapper.findAll('.preset-buttons button').find(button => button.text() === 'Veans')
		expect(preset).toBeDefined()
		await preset!.trigger('click')
		await wrapper.get('form').trigger('submit')
		await flushPromises()
		expect(create).toHaveBeenCalledWith(expect.objectContaining({
			body: expect.objectContaining({
				permissions: {
					tasks: ['update'],
					projects: ['tasks_by_index', 'views_buckets_tasks_update'],
					tasks_attachments: ['create'],
					tasks_references: ['update'],
				},
			}),
		}))
		expect(mounted.errors).toEqual([])
	})

	it('uses supplied routes and presets and retains locked scopes through group toggles', async () => {
		const mounted = mountForm({
			initialTitle: 'MCP',
			routes: {
				mcp: {access: {path: '/api/v2/mcp', method: 'ANY'}},
				tasks: {
					read_all: {path: '/api/v2/tasks', method: 'GET'},
					create: {path: '/api/v2/projects/:project/tasks', method: 'POST'},
				},
			},
			presets: [{id: 'readOnly', groups: {'*': ['read_all']}}],
			lockedScopes: {mcp: ['access']},
		})
		wrapper = mounted.wrapper
		await flushPromises()
		expect(getAvailableRoutes).not.toHaveBeenCalled()
		const buttons = wrapper.findAll('.preset-buttons button')
		expect(buttons).toHaveLength(1)
		await buttons[0].trigger('click')
		const locked = wrapper.findAll('input[type="checkbox"]:disabled')
		expect(locked).toHaveLength(2)
		for (const checkbox of locked) expect((checkbox.element as HTMLInputElement).checked).toBe(true)
		await wrapper.find('form').trigger('submit')
		await flushPromises()
		expect(create).toHaveBeenCalledWith(expect.objectContaining({
			body: expect.objectContaining({
				expires_at: expect.stringMatching(/^\d{4}-/),
				permissions: {
					mcp: ['access'],
					tasks: ['read_all'],
				},
			}),
		}))
		expect(mounted.errors).toEqual([])
	})

	it('keeps a locked permission when deselecting its partially locked group', async () => {
		const mounted = mountForm({
			initialTitle: 'MCP',
			routes: {
				tasks: {
					read_all: {path: '/api/v2/tasks', method: 'GET'},
					create: {path: '/api/v2/projects/:project/tasks', method: 'POST'},
				},
			},
			presets: [{id: 'fullAccess', groups: {'*': '*'}}],
			lockedScopes: {tasks: ['read_all']},
		})
		wrapper = mounted.wrapper
		await flushPromises()
		await wrapper.get('.preset-buttons button').trigger('click')
		await wrapper.findAll('input[type="checkbox"]')[0].setValue(false)
		await wrapper.find('form').trigger('submit')
		await flushPromises()
		expect(create).toHaveBeenCalledWith(expect.objectContaining({
			body: expect.objectContaining({
				expires_at: expect.stringMatching(/^\d{4}-/),
				permissions: {tasks: ['read_all']},
			}),
		}))
		expect(mounted.errors).toEqual([])
	})

	it('sends the bot owner id when created for a bot', async () => {
		const mounted = mountForm({
			ownerId: 7,
			initialTitle: 'Bot token',
			routes: {
				tasks: {read_all: {path: '/api/v2/tasks', method: 'GET'}},
			},
			presets: [
				{
					id: 'readOnly',
					groups: {'*': ['read_all']},
				},
			],
		})
		wrapper = mounted.wrapper
		await flushPromises()
		await wrapper.get('.preset-buttons button').trigger('click')
		await wrapper.find('form').trigger('submit')
		await flushPromises()
		expect(create).toHaveBeenCalledWith(expect.objectContaining({
			body: expect.objectContaining({
				owner_id: 7,
				expires_at: expect.stringMatching(/^\d{4}-/),
				permissions: {tasks: ['read_all']},
			}),
		}))
		expect(mounted.errors).toEqual([])
	})
})
