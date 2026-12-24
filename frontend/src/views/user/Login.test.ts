import {expect, it, vi} from 'vitest'
import {flushPromises, mount} from '@vue/test-utils'
import {createPinia, setActivePinia} from 'pinia'
import {createI18n} from 'vue-i18n'

import {ApiError} from '@/client/problem'
import en from '@/i18n/lang/en.json'
import Login from './Login.vue'

const {authLogin} = vi.hoisted(() => ({authLogin: vi.fn()}))

vi.mock('@/client/generated', async importOriginal => ({
	...await importOriginal<typeof import('@/client/generated')>(),
	authLogin,
}))
vi.mock('@/router', () => ({default: {push: vi.fn()}}))
vi.mock('vue-router', async importOriginal => ({
	...await importOriginal<typeof import('vue-router')>(),
	useRoute: () => ({hash: ''}),
	useRouter: () => ({push: vi.fn()}),
}))

it('asks for the TOTP passcode when the login requires one', async () => {
	setActivePinia(createPinia())
	authLogin.mockRejectedValue(new ApiError({status: 412, code: 1017, detail: 'Invalid totp passcode.'}))
	const wrapper = mount(Login, {
		global: {
			plugins: [createI18n({legacy: false, locale: 'en', messages: {en}})],
			stubs: {RouterLink: true, XButton: true, Icon: true},
			directives: {focus: {}, tooltip: {}},
		},
	})
	await wrapper.find('#username').setValue('user1')
	await wrapper.find('#password').setValue('12345678')
	expect(wrapper.find('#totpPasscode').exists()).toBe(false)

	await wrapper.find('form').trigger('submit')
	await flushPromises()

	expect(wrapper.find('.message.danger').exists()).toBe(false)
	await wrapper.find('#totpPasscode').setValue('000000')

	await wrapper.find('form').trigger('submit')
	await flushPromises()

	expect(authLogin.mock.calls.map(([{body}]) => body.totp_passcode)).toEqual([undefined, '000000'])
	expect(wrapper.find('#totpPasscode').exists()).toBe(true)
	expect(wrapper.find('.message.danger').text()).toBe('The TOTP passcode is invalid.')
})
