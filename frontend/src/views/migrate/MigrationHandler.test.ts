import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {flushPromises, mount, type VueWrapper} from '@vue/test-utils'
import {createPinia, setActivePinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {VueQueryPlugin} from '@tanstack/vue-query'

import MigrationHandler from './MigrationHandler.vue'
import {queryClient} from '@/client/queryClient'
import {error} from '@/message'
import en from '@/i18n/lang/en.json'

const sdk = vi.hoisted(() => ({
	migrationWekanStatus: vi.fn(),
	migrationPlankaStatus: vi.fn(),
	migrationTodoistStatus: vi.fn(),
	migrationTodoistAuth: vi.fn(),
	migrationTodoistMigrate: vi.fn(),
}))

const router = vi.hoisted(() => ({
	route: {query: {} as Record<string, string>, hash: ''},
	replace: vi.fn(),
}))

vi.mock('vue-router', async importOriginal => ({
	...await importOriginal<typeof import('vue-router')>(),
	useRoute: () => router.route,
	useRouter: () => ({replace: router.replace}),
}))

vi.mock('@/client/generated', async importOriginal => ({
	...await importOriginal<typeof import('@/client/generated')>(),
	...sdk,
	migrationCsvStatus: vi.fn(async () => {
		throw {status: 500, detail: 'Status unavailable'}
	}),
}))

vi.mock('@/message', async importOriginal => ({
	...await importOriginal<typeof import('@/message')>(),
	error: vi.fn(),
	success: vi.fn(),
}))

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

let wrapper: VueWrapper | undefined

describe('MigrationHandler', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
		queryClient.clear()
		vi.mocked(error).mockClear()
		router.route = {query: {}, hash: ''}
		router.replace.mockReset().mockResolvedValue(undefined)
		sdk.migrationTodoistMigrate.mockClear()
	})

	afterEach(() => {
		wrapper?.unmount()
		wrapper = undefined
	})

	it('reports a failed status read inline only', async () => {
		wrapper = mount(MigrationHandler, {
			props: {service: 'csv'},
			global: {
				plugins: [i18n, [VueQueryPlugin, {queryClient}]],
				stubs: {XButton: true},
			},
		})
		await flushPromises()

		expect(wrapper.text().split('Status unavailable')).toHaveLength(2)
		expect(error).not.toHaveBeenCalled()
	})

	it.each([
		['wekan', sdk.migrationWekanStatus, 'x-button-stub'],
		['planka', sdk.migrationPlankaStatus, 'migration-credentials-form-stub'],
		['todoist', sdk.migrationTodoistStatus, 'x-button-stub'],
	])('keeps the %s action busy until the status read settles', async (service, statusOperation, action) => {
		let settleStatus: (status: object) => void = () => {}
		statusOperation.mockReturnValueOnce(new Promise(resolve => {
			settleStatus = data => resolve({data})
		}))
		sdk.migrationTodoistAuth.mockResolvedValue({data: {url: 'https://todoist.example/auth'}})
		wrapper = mount(MigrationHandler, {
			props: {service},
			global: {
				plugins: [i18n, [VueQueryPlugin, {queryClient}]],
				stubs: {
					XButton: true,
					MigrationCredentialsForm: true,
				},
			},
		})
		await flushPromises()

		expect(wrapper.find(action).attributes('loading')).toBe('true')
		settleStatus({})
		await flushPromises()
		expect(wrapper.find(action).attributes('loading')).toBe('false')
	})

	it.each([
		{errorKind: 'credentials', offersForm: true},
		{errorKind: 'detail', offersForm: false},
	])('offers the form again after a failed migration only if nothing was imported: $errorKind', async ({errorKind, offersForm}) => {
		sdk.migrationPlankaStatus.mockResolvedValue({data: {started_at: '2026-01-01T00:00:00Z', finished_at: '2026-01-01T00:01:00Z', error_kind: errorKind}})
		wrapper = mount(MigrationHandler, {
			props: {service: 'planka'},
			global: {
				plugins: [i18n, [VueQueryPlugin, {queryClient}]],
				stubs: {MigrationCredentialsForm: true},
			},
		})
		await flushPromises()

		expect(wrapper.find('migration-credentials-form-stub').exists()).toBe(offersForm)
		expect(wrapper.text().includes('already imported')).toBe(!offersForm)
	})

	it('hands the callback state back with the code', async () => {
		sdk.migrationTodoistStatus.mockResolvedValue({data: {}})
		sdk.migrationTodoistAuth.mockResolvedValue({data: {url: 'https://todoist.example/auth'}})
		sdk.migrationTodoistMigrate.mockResolvedValue({data: {message: 'started'}})
		wrapper = mount(MigrationHandler, {
			props: {service: 'todoist', code: 'the-code', state: 'the-state'},
			global: {
				plugins: [i18n, [VueQueryPlugin, {queryClient}]],
				stubs: {XButton: true},
			},
		})
		await flushPromises()

		expect(sdk.migrationTodoistMigrate).toHaveBeenCalledWith(expect.objectContaining({
			body: {code: 'the-code', state: 'the-state'},
		}))
	})

	it('removes the oauth code from the url so a later visit cannot reuse it', async () => {
		router.route = {query: {code: 'work-account-code', state: 'work-account-state', other: 'kept'}, hash: ''}
		sdk.migrationTodoistStatus.mockResolvedValue({data: {started_at: '2026-01-01T00:00:00Z', finished_at: '2026-01-01T00:01:00Z'}})
		sdk.migrationTodoistAuth.mockResolvedValue({data: {url: 'https://todoist.example/auth'}})
		sdk.migrationTodoistMigrate.mockResolvedValue({data: {}})
		router.replace.mockImplementation(async () => wrapper?.setProps({code: undefined, state: undefined}))
		wrapper = mount(MigrationHandler, {
			props: {service: 'todoist', code: 'work-account-code', state: 'work-account-state'},
			global: {
				plugins: [i18n, [VueQueryPlugin, {queryClient}]],
				stubs: {XButton: {template: '<button><slot /></button>'}},
			},
		})
		await flushPromises()

		expect(router.replace).toHaveBeenCalledWith({query: {other: 'kept'}, hash: ''})

		await wrapper.find('.migration-buttons button').trigger('click')
		await flushPromises()
		expect(sdk.migrationTodoistMigrate).toHaveBeenCalledExactlyOnceWith({body: {code: 'work-account-code', state: 'work-account-state'}})
	})
})
