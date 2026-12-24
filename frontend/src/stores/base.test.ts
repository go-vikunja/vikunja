import {createPinia, setActivePinia} from 'pinia'
import {beforeEach, describe, expect, it, vi} from 'vitest'

import {AUTH_TYPES} from '@/constants/auth'
import {queryClient} from '@/client/queryClient'

const auth = vi.hoisted(() => ({
	token: null as string | null,
}))

const sdk = vi.hoisted(() => ({
	userShow: vi.fn(),
}))

vi.mock('@/client/generated', async (importOriginal) => ({
	...await importOriginal<typeof import('@/client/generated')>(),
	...sdk,
}))

vi.mock('@/helpers/auth', async importOriginal => ({
	decodeToken: (await importOriginal<typeof import('@/helpers/auth')>()).decodeToken,
	getToken: () => auth.token,
	refreshToken: vi.fn(),
	removeToken: vi.fn(() => {
		auth.token = null
	}),
	saveToken: vi.fn((token: string) => {
		auth.token = token
	}),
}))

vi.mock('@/router', () => ({
	default: {push: vi.fn(), isReady: vi.fn().mockResolvedValue(undefined)},
}))

vi.mock('@/helpers/redirectToProvider', () => ({
	getRedirectUrlFromCurrentFrontendPath: vi.fn(),
	redirectToProvider: vi.fn(),
	redirectToProviderOnLogout: vi.fn(),
}))

vi.mock('@/composables/useWebSocket', () => ({
	useWebSocket: () => ({
		disconnect: vi.fn(),
		closeStaleConnection: vi.fn(),
	}),
}))

vi.mock('vue-i18n', async (importOriginal) => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

vi.mock('@/helpers/checkAndSetApiUrl', async (importOriginal) => ({
	...await importOriginal<typeof import('@/helpers/checkAndSetApiUrl')>(),
	checkAndSetApiUrl: vi.fn().mockResolvedValue('http://localhost/api/v1'),
}))

vi.mock('@/helpers/desktopAuth', () => ({
	isDesktopApp: () => false,
}))

vi.mock('@/composables/useMenuActive', async () => {
	const {ref} = await import('vue')
	return {
		useMenuActive: () => ({
			menuActive: ref(false),
			setMenuActive: vi.fn(),
		}),
	}
})

import {useAuthStore} from './auth'
import {ERROR_RATE_LIMITED, useBaseStore} from './base'
import {ApiError} from '@/client/problem'

describe('base store identity reset', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
		auth.token = null
		queryClient.clear()
		Object.values(sdk).forEach(mock => mock.mockReset())
	})

	it('keeps the current view id when the project is already current', async () => {
		const store = useBaseStore()
		await store.appReady

		store.setCurrentProject({id: 42}, 5)
		store.setCurrentProjectIfNotSet({id: 42})

		expect(store.currentProjectViewId).toBe(5)

		store.setCurrentProjectIfNotSet({id: 43})

		expect(store.currentProjectId).toBe(43)
		expect(store.currentProjectViewId).toBeUndefined()
	})

	it.each([
		{label: 'user switch', next: {id: 2, type: AUTH_TYPES.USER}, resets: true},
		{label: 'link share with the same numeric id', next: {id: 1, type: AUTH_TYPES.LINK_SHARE}, resets: true},
		{label: 'same identity', next: {id: 1, type: AUTH_TYPES.USER}, resets: false},
	])('$label resets the current project: $resets', async ({next, resets}) => {
		const authStore = useAuthStore()
		const baseStore = useBaseStore()
		await baseStore.appReady

		authStore.setSession({
			id: 1,
			type: AUTH_TYPES.USER,
			exp: 0,
		})
		baseStore.setCurrentProject({id: 42})

		authStore.setSession({
			...next,
			exp: 0,
		})

		expect(baseStore.currentProjectId).toBe(resets ? 0 : 42)
	})

	it.each([
		{status: 429, shown: ERROR_RATE_LIMITED},
		{status: 500, shown: 'server message'},
	])('shows "$shown" when the first user request fails with a $status', async ({status, shown}) => {
		auth.token = `header.${btoa(JSON.stringify({
			id: 1,
			type: AUTH_TYPES.USER,
			exp: Math.floor(Date.now() / 1000) + 3600,
		}))}.signature`
		sdk.userShow.mockRejectedValue(new ApiError({status, detail: 'server message'}))

		const store = useBaseStore()
		await store.appReady

		expect(store.error).toBe(shown)
	})
})
