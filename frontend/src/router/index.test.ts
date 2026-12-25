import {describe, it, expect, vi, beforeEach} from 'vitest'
import type {RouteLocation} from 'vue-router'

const {success, error} = vi.hoisted(() => ({
	success: vi.fn(),
	error: vi.fn(),
}))

vi.mock('@/message', () => ({success, error}))
vi.mock('@/i18n', () => ({
	i18n: {global: {t: (key: string) => key}},
}))

import router, {getAuthForRoute} from './index'

describe('settings route matching', () => {
	it('routes negative project ids to saved-filter settings', () => {
		expect(router.resolve('/projects/-2/settings/edit').name).toBe('filter.settings.edit')
		expect(router.resolve('/projects/-2/settings/delete').name).toBe('filter.settings.delete')
		expect(router.resolve('/projects/-10/settings/edit').name).toBe('filter.settings.edit')
	})

	it('routes non-negative project ids to project settings', () => {
		expect(router.resolve('/projects/2/settings/edit').name).toBe('project.settings.edit')
		expect(router.resolve('/projects/2/settings/delete').name).toBe('project.settings.delete')
	})

	it('does not route the Favorites pseudo-project to saved-filter settings', () => {
		expect(router.resolve('/projects/-1/settings/edit').name).toBe('bad-not-found')
		expect(router.resolve('/projects/-1/settings/delete').name).toBe('bad-not-found')
	})

	it('builds settings urls from named routes with projectId params', () => {
		expect(router.resolve({name: 'project.settings.edit', params: {projectId: 2}}).path)
			.toBe('/projects/2/settings/edit')
		expect(router.resolve({name: 'project.settings.delete', params: {projectId: 2}}).path)
			.toBe('/projects/2/settings/delete')
		expect(router.resolve({name: 'filter.settings.edit', params: {projectId: -10}}).path)
			.toBe('/projects/-10/settings/edit')
		expect(router.resolve({name: 'filter.settings.delete', params: {projectId: -10}}).path)
			.toBe('/projects/-10/settings/delete')
	})
})

describe('task routes', () => {
	it('routes numeric ids to the task detail and anything else to the ref resolver', () => {
		expect(router.resolve('/tasks/12').name).toBe('task.detail')
		expect(router.resolve('/tasks/PROJ-12').name).toBe('task.by-ref')
		expect(router.resolve('/tasks/42-12').name).toBe('task.by-ref')
		expect(router.resolve('/tasks/by/upcoming').name).toBe('tasks.range')
	})
})

describe('legacy list routes', () => {
	it('matches old list urls so they redirect to projects', () => {
		for (const path of ['/lists', '/lists/5', '/lists/5/1']) {
			expect(router.resolve(path).name).toBe('lists')
		}
	})
})

function route(query: RouteLocation['query'] = {}, hash = '', name = 'home') {
	return {
		name,
		hash,
		query,
		params: {},
		fullPath: '/',
	} as unknown as RouteLocation
}

function authStoreStub({pending_email = 'new@example.com', ...overrides}: {pending_email?: string} & Record<string, unknown> = {}) {
	const server = {pending_email}
	const store = {
		authUser: true,
		authLinkShare: false,
		// stale on purpose: this session was opened before the change was requested elsewhere
		info: {pending_email: ''},
		verifyEmail: vi.fn(async () => {
			server.pending_email = ''
			return true
		}),
		refreshUserInfo: vi.fn(async () => {
			store.info = {...server}
		}),
		...overrides,
	}
	return store
}

describe('getAuthForRoute email confirmation', () => {
	beforeEach(() => {
		success.mockReset()
		error.mockReset()
		localStorage.clear()
	})

	it('redeems the token from the query and lands on the email settings page', async () => {
		const authStore = authStoreStub()

		const result = await getAuthForRoute(route({userEmailConfirm: 'token-123'}), authStore)

		expect(authStore.verifyEmail).toHaveBeenCalledWith('token-123')
		expect(localStorage.getItem('emailConfirmToken')).toBeNull()
		expect(result).toEqual({name: 'user.settings.email-update', hash: ''})
		expect(success).toHaveBeenCalledOnce()
	})

	it('refreshes before redeeming so a stale session still sees the pending change', async () => {
		const authStore = authStoreStub()

		await getAuthForRoute(route({userEmailConfirm: 'token-123'}), authStore)

		expect(authStore.refreshUserInfo).toHaveBeenCalledTimes(2)
		expect(success).toHaveBeenCalledOnce()
	})

	it('uses the first value when the token is repeated in the query', async () => {
		const authStore = authStoreStub()

		await getAuthForRoute(route({userEmailConfirm: ['token-123', 'token-456']}), authStore)

		expect(authStore.verifyEmail).toHaveBeenCalledWith('token-123')
	})

	it('does not claim success when nothing was pending', async () => {
		const authStore = authStoreStub({pending_email: '', info: {pending_email: 'stale@example.com'}})

		const result = await getAuthForRoute(route({userEmailConfirm: 'token-123'}), authStore)

		expect(result).toEqual({name: 'home', hash: ''})
		expect(success).not.toHaveBeenCalled()
	})

	it('redirects home and reports the original error when verification fails', async () => {
		const cause = {response: {data: {code: 4021}}}
		const authStore = authStoreStub({
			verifyEmail: vi.fn().mockRejectedValue({message: 'nope', cause} as unknown as Error),
		})

		const result = await getAuthForRoute(route({userEmailConfirm: 'token-123'}), authStore)

		expect(result).toEqual({name: 'home', hash: ''})
		expect(error).toHaveBeenCalledWith(cause)
	})

	it('ignores an empty token', async () => {
		const authStore = authStoreStub()

		await getAuthForRoute(route({userEmailConfirm: ''}), authStore)

		expect(authStore.verifyEmail).not.toHaveBeenCalled()
	})
})

describe('getAuthForRoute account tokens in the fragment', () => {
	const loggedOut = () => authStoreStub({authUser: false})

	beforeEach(() => {
		localStorage.clear()
	})

	it('redeems an email confirmation token for a signed-in user', async () => {
		const authStore = authStoreStub()

		await getAuthForRoute(route({}, '#userEmailConfirm=token-123'), authStore)

		expect(authStore.verifyEmail).toHaveBeenCalledWith('token-123')
	})

	it.each([
		['succeeds', {}],
		['fails', {verifyEmail: vi.fn().mockRejectedValue(new Error('invalid token'))}],
	])('does not carry the token into the redirect when redeeming %s', async (_, overrides) => {
		const authStore = authStoreStub(overrides)
		const to = route({}, '#userEmailConfirm=token-123')

		const result = await getAuthForRoute(to, authStore) as {name: string, hash?: string}
		// Mirrors how router.beforeEach builds the redirect (#4448).
		const next = {hash: to.hash, ...result}
		await getAuthForRoute(route({}, next.hash, next.name), authStore)

		expect(authStore.verifyEmail).toHaveBeenCalledOnce()
	})

	it('stores an email confirmation token for the login page', async () => {
		const result = await getAuthForRoute(route({}, '#userEmailConfirm=token-123'), loggedOut())

		expect(localStorage.getItem('emailConfirmToken')).toBe('token-123')
		expect(result).toEqual({name: 'user.login'})
	})

	it.each([
		['fragment', {}, '#userPasswordReset=token-123'],
		['query', {userPasswordReset: 'token-123'}, ''],
	])('moves a password reset token from the %s to the reset page fragment', async (_, query, hash) => {
		const result = await getAuthForRoute(route(query, hash), loggedOut())

		expect(result).toEqual({name: 'user.password-reset.reset', hash: '#userPasswordReset=token-123'})
	})

	it('stays on the reset page when the fragment carries the token', async () => {
		const result = await getAuthForRoute(route({}, '#userPasswordReset=token-123', 'user.password-reset.reset'), loggedOut())

		expect(result).toBeUndefined()
	})

	it('leaves the reset page without a token', async () => {
		const result = await getAuthForRoute(route({}, '', 'user.password-reset.reset'), loggedOut())

		expect(result).toEqual({name: 'user.login'})
	})
})

describe('scroll restoration', () => {
	it('scrolls a new route to the top left', () => {
		const route = router.currentRoute.value
		expect(router.options.scrollBehavior?.(route, route, null)).toEqual({left: 0, top: 0})
	})
})
