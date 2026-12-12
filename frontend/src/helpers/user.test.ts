import {describe, it, expect} from 'vitest'

import {getDirectoryDisplayName, getDisplayName} from '@/helpers/user'
import type {User as IUser} from '@/client/generated'

function makeUser(overrides: Partial<IUser> = {}): IUser {
	return {
		id: 1,
		username: 'testuser',
		...overrides,
	}
}

describe('getDisplayName', () => {
	it('falls back when generated optional fields are absent', () => {
		expect(getDisplayName({username: 'sam'})).toBe('sam')
		expect(getDisplayName({})).toBe('')
	})

	it('should return the name when set', () => {
		const user = makeUser({name: 'Jane Doe'})
		expect(getDisplayName(user)).toBe('Jane Doe')
	})

	it('should fall back to username when name is empty', () => {
		const user = makeUser({name: '', username: 'janedoe'})
		expect(getDisplayName(user)).toBe('janedoe')
	})
})

it('distinguishes two candidates who share a name', () => {
	expect(getDirectoryDisplayName({name: '王伟', employee_number: '00012'})).toBe('王伟 (00012)')
	expect(getDirectoryDisplayName({name: '王伟', employee_number: '00013'})).toBe('王伟 (00013)')
})

it('falls back to the username or the plain name without empty parentheses', () => {
	expect(getDirectoryDisplayName({username: 'wei', employee_number: '00012'})).toBe('wei (00012)')
	expect(getDirectoryDisplayName({name: '王伟', username: 'wei'})).toBe('王伟')
})
