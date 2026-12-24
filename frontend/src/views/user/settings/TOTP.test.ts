import {VueQueryPlugin} from '@tanstack/vue-query'
import {queryClient} from '@/client/queryClient'
import {accountKeys} from '@/client/queries/account'
import {describe, it, expect, beforeEach, afterEach, vi} from 'vitest'
import {mount, flushPromises, type VueWrapper} from '@vue/test-utils'
import {setActivePinia, createPinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import TOTP from './TOTP.vue'
import {ApiError} from '@/client/problem'
import {useConfigStore} from '@/stores/config'
import {useAuthStore} from '@/stores/auth'
import {AUTH_TYPES} from '@/constants/auth'
import en from '@/i18n/lang/en.json'

const {get, enroll, enable, disable, qrcode} = vi.hoisted(() => ({
	get: vi.fn(),
	enroll: vi.fn(),
	enable: vi.fn(),
	disable: vi.fn(),
	qrcode: vi.fn(async () => ({data: new Blob(['fake-jpeg-bytes'])})),
}))

vi.mock('@/client/generated', () => ({
	totpGet: get,
	totpEnroll: enroll,
	totpEnable: enable,
	totpDisable: disable,
	totpQrcode: qrcode,
}))

vi.mock('@/message', () => ({
	success: vi.fn(),
	error: vi.fn(),
}))

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

const NOT_ENROLLED = new ApiError({status: 412, code: 1016, detail: 'Totp is not enabled for this user.'})

let wrapper: VueWrapper | undefined
let errors: unknown[] = []

function mountComponent() {
	return mount(TOTP, {
		global: {
			plugins: [i18n, [VueQueryPlugin, {queryClient}]],
			stubs: {
				Card: {template: '<div><slot /></div>'},
				XButton: {
					template: '<button type="button" v-bind="$attrs" @click="$emit(\'click\', $event)"><slot /></button>',
					emits: ['click'],
				},
				FormField: true,
			},
			config: {
				errorHandler(err) {
					errors.push(err)
				},
			},
		},
	})
}

async function mountAndSettle() {
	wrapper = mountComponent()
	await flushPromises()
	return wrapper
}

// Enabled responses omit the secret, so the UI must rely on `enabled` alone.
describe('TOTP settings', () => {
	beforeEach(() => {
		queryClient.clear()
		setActivePinia(createPinia())
		errors = []
		get.mockReset()
		enroll.mockReset()
		enable.mockReset()
		disable.mockReset()
		qrcode.mockClear()

		const configStore = useConfigStore()
		configStore.totp_enabled = true
		const authStore = useAuthStore()
		authStore.setSession({
			id: 1,
			type: AUTH_TYPES.USER,
			exp: 0,
		})
		queryClient.setQueryData(accountKeys.user(1), {
			id: 1,
			username: 'user1',
			is_local_user: true,
		})
	})

	afterEach(() => {
		wrapper?.unmount()
		wrapper = undefined
	})

	it('shows the enroll button when totp is not enrolled', async () => {
		get.mockRejectedValueOnce(NOT_ENROLLED)

		const w = await mountAndSettle()

		expect(w.text()).toContain('Enroll')
		expect(qrcode).not.toHaveBeenCalled()
		expect(errors).toEqual([])
	})

	it('offers enrollment only once the status is known', async () => {
		let settleStatus: (reason: unknown) => void = () => {}
		get.mockReturnValueOnce(new Promise((_resolve, reject) => {
			settleStatus = reject
		}))

		const w = await mountAndSettle()

		expect(w.text()).not.toContain('Enroll')
		settleStatus(NOT_ENROLLED)
		await flushPromises()
		expect(w.text()).toContain('Enroll')
	})

	it('keeps the enrollment secret out of the mutation cache once enrolled', async () => {
		get.mockRejectedValueOnce(NOT_ENROLLED)
		const enrolled = {
			secret: 'SHAREDSECRET',
			enabled: false,
			url: 'otpauth://totp/x',
		}
		enroll.mockResolvedValueOnce({data: enrolled})
		get.mockResolvedValueOnce({data: enrolled})

		const w = await mountAndSettle()
		await w.findAll('button').find(b => b.text() === 'Enroll')!.trigger('click')
		await flushPromises()

		expect(enroll).toHaveBeenCalledTimes(1)
		expect(enroll).toHaveBeenCalledWith({body: {password: ''}})
		expect(w.text()).toContain('SHAREDSECRET')
		await vi.waitFor(() => expect(queryClient.getMutationCache().getAll()).toEqual([]))
	})

	it('shows the enrollment UI with the qrcode while enrollment is incomplete', async () => {
		get.mockResolvedValueOnce({data: {secret: 'SHAREDSECRET', enabled: false, url: 'otpauth://totp/x'}})

		const w = await mountAndSettle()

		expect(w.text()).toContain('SHAREDSECRET')
		expect(qrcode).toHaveBeenCalledTimes(1)
		expect(w.find('img').exists()).toBe(true)
	})

	it('shows the disable UI without the secret or a qrcode request when totp is enabled', async () => {
		get.mockResolvedValueOnce({data: {enabled: true}})

		const w = await mountAndSettle()

		expect(w.text()).toContain("You've successfully set up two factor authentication!")
		expect(w.text()).not.toContain('Enroll')
		expect(w.text()).not.toContain('scan')
		expect(w.find('img').exists()).toBe(false)
		expect(qrcode).not.toHaveBeenCalled()

		const disableBtn = w.findAll('button').find(b => b.text().toLowerCase().includes('disable'))
		expect(disableBtn).toBeTruthy()
		await disableBtn!.trigger('click')
		await flushPromises()
		expect(qrcode).not.toHaveBeenCalled()
		expect(errors).toEqual([])
	})
})
