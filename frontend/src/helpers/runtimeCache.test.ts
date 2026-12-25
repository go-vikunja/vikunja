import {describe, it, expect} from 'vitest'
import {isApiRequest, isCacheableAsset, runtimeRoutes} from './runtimeCache'

describe('service worker routes', () => {
	it.each(['/api/v1/user?x=.json', '/base/api/v2/tasks/file.png', '/api/v3/user.json'])('keeps %s on the network', path => {
		const url = new URL(path, 'https://example.com')
		expect(isApiRequest(url)).toBe(true)
		expect(isCacheableAsset(url, true)).toBe(false)
	})

	it('only caches same-origin asset paths', () => {
		const asset = new URL('https://example.com/app.js?v=1')
		expect(isCacheableAsset(asset, true)).toBe(true)
		expect(isCacheableAsset(asset, false)).toBe(false)
		expect(isCacheableAsset(new URL('https://example.com/user?x=.json'), true)).toBe(false)
	})
})

describe('service worker route order', () => {
	it.each(['/api/v1/user?x=.json', '/base/api/v2/tasks/file.png'])('never caches %s', path => {
		const url = new URL(path, 'https://example.com')
		const index = runtimeRoutes.findIndex(({match}) => match({url, sameOrigin: true}))
		expect(index).toBe(0)
		expect(runtimeRoutes[index].strategy).toBe('NetworkOnly')
		expect(runtimeRoutes[index].options?.fetchOptions.cache).toBe('no-store')
	})

	it('caches same-origin assets only', () => {
		const url = new URL('https://example.com/app.js')
		expect(runtimeRoutes.find(({match}) => match({url, sameOrigin: true}))?.strategy).toBe('StaleWhileRevalidate')
		expect(runtimeRoutes.find(({match}) => match({url, sameOrigin: false}))).toBeUndefined()
	})
})
