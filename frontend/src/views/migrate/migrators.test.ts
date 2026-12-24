import {describe, expect, it} from 'vitest'
import {MIGRATORS} from './migrators'
import type {MigrationProvider} from '@/client/queries/migration'

const PROVIDERS = Object.keys(MIGRATORS) as MigrationProvider[]
describe('MIGRATORS', () => {
	it.each(PROVIDERS)('keys %s by its own id', provider => {
		expect(MIGRATORS[provider].id).toBe(provider)
	})
})
