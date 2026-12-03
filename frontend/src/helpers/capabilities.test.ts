import {describe, expect, it} from 'vitest'
import {getCapabilities, guestRedirect, isRouteAllowed} from './capabilities'

describe('capabilities', () => {
	it('grants everything to regular users and while the user is unknown', () => {
		for (const user of [{is_guest: false}, {}, null, undefined]) {
			const caps = getCapabilities(user)
			expect(caps.isGuest).toBe(false)
			expect(Object.values(caps).filter(v => v === true)).toHaveLength(Object.keys(caps).length - 1)
		}
	})

	it('withholds every capability from guests', () => {
		const caps = getCapabilities({is_guest: true})
		expect(caps.isGuest).toBe(true)
		expect(Object.values(caps).filter(v => v === true)).toEqual([true])
	})
})

describe('guestRedirect', () => {
	it('sends a guest from a hidden route to the bound project', () => {
		expect(guestRedirect({is_guest: true}, 'teams.index', 7)).toEqual({name: 'project.index', params: {projectId: 7}})
	})

	it('falls back to home without a bound project', () => {
		expect(guestRedirect({is_guest: true}, 'project.settings.share', 0)).toEqual({name: 'home'})
	})

	it('lets guests reach kept routes', () => {
		for (const name of ['home', 'project.view', 'tasks.range', 'labels.index', 'user.settings.caldav', 'user.settings.apiTokens', 'user.settings.deletion', 'user.settings.totp']) {
			expect(isRouteAllowed({is_guest: true}, name)).toBe(true)
		}
	})

	it('never redirects regular users', () => {
		expect(guestRedirect({is_guest: false}, 'teams.index', 7)).toBeUndefined()
	})
})
