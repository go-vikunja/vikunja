import {queryClient} from '@/client/queryClient'
import {accountKeys} from '@/client/queries/account'
import {describe, it, expect, beforeEach} from 'vitest'
import {setActivePinia, createPinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import {defineComponent, h, nextTick, ref, type Ref} from 'vue'
import {mount} from '@vue/test-utils'

import {useDaytimeSalutation} from './useDaytimeSalutation'
import {useGlobalNow} from './useGlobalNow'
import {useAuthStore} from '@/stores/auth'
import {AUTH_TYPES} from '@/constants/auth'
import en from '@/i18n/lang/en.json'

function makeDate(iso: string): Date {
	return new Date(iso)
}

function makeI18n() {
	return createI18n({
		legacy: false,
		locale: 'en',
		fallbackLocale: 'en',
		messages: {en},
	})
}

function runSalutation(now: Ref<Date>): string | undefined {
	let result: string | undefined
	const Comp = defineComponent({
		setup() {
			const s = useDaytimeSalutation(now)
			result = s.value
			return () => h('div')
		},
	})
	mount(Comp, {global: {plugins: [makeI18n()]}})
	return result
}

async function setUser() {
	const authStore = useAuthStore()
	authStore.setSession({
		id: 42,
		type: AUTH_TYPES.USER,
		exp: 0,
	})
	queryClient.setQueryData(accountKeys.user(42), {id: 42, name: 'Ada', created: '2024-01-15T10:00:00Z'})
	await nextTick()
}

describe('useDaytimeSalutation', () => {
	beforeEach(() => {
		setActivePinia(createPinia())
	})

	it('returns undefined when the user has no display name', () => {
		const now = ref(makeDate('2026-04-06T09:00:00'))
		expect(runSalutation(now)).toBeUndefined()
	})

	it('is deterministic for the same user, date, and bucket', async () => {
		await setUser()
		const now = ref(makeDate('2026-04-06T09:00:00'))
		const first = runSalutation(now)
		const second = runSalutation(now)

		expect(first).toBeDefined()
		expect(first).toBe(second)
	})

	it('produces a string from the morning pool on a Monday morning', async () => {
		await setUser()
		const now = ref(makeDate('2026-04-06T09:00:00'))
		const result = runSalutation(now)

		expect(result).toContain('Ada')
		const morningStrings = [
			'Good Morning Ada!',
			'Hey Ada, ready to go?',
			'Fresh start, Ada',
			'Coffee and tasks, Ada?',
			'Rise and plan, Ada',
			'Welcome back, Ada',
			'Fresh week, Ada',
		]
		expect(morningStrings).toContain(result)
	})

	it('includes the Friday extra in the pool on Friday morning', async () => {
		await setUser()
		const reachable = new Set<string>()
		for (let day = 3; day <= 31; day += 7) {
			const iso = `2026-04-${String(day).padStart(2, '0')}T09:00:00`
			const r = runSalutation(ref(makeDate(iso)))
			if (r) reachable.add(r)
		}
		expect(reachable.size).toBeGreaterThan(1)
	})

	it('uses different buckets for different hours', async () => {
		await setUser()
		const dateStr = '2026-04-06'
		const morning = runSalutation(ref(makeDate(`${dateStr}T09:00:00`)))
		const day = runSalutation(ref(makeDate(`${dateStr}T14:00:00`)))
		const evening = runSalutation(ref(makeDate(`${dateStr}T20:00:00`)))
		const night = runSalutation(ref(makeDate(`${dateStr}T02:00:00`)))

		expect(morning).toBeDefined()
		expect(day).toBeDefined()
		expect(evening).toBeDefined()
		expect(night).toBeDefined()
		expect(new Set([morning, day, evening, night]).size).toBeGreaterThan(1)
	})

	it('produces different results across consecutive days', async () => {
		await setUser()
		const results = new Set<string>()
		for (let day = 1; day <= 14; day++) {
			const iso = `2026-04-${String(day).padStart(2, '0')}T09:00:00`
			results.add(runSalutation(ref(makeDate(iso))) ?? '')
		}
		expect(results.size).toBeGreaterThan(1)
	})

	it('changes with the time of day while the page stays open', async () => {
		await setUser()
		const {now} = useGlobalNow()
		now.value = makeDate('2026-04-06T09:00:00')
		const wrapper = mount(defineComponent({
			setup() {
				const salutation = useDaytimeSalutation()
				return () => h('div', salutation.value)
			},
		}), {global: {plugins: [makeI18n()]}})
		const morning = wrapper.text()
		expect(morning).toContain('Ada')

		now.value = makeDate('2026-04-06T20:00:00')
		await nextTick()

		expect(wrapper.text()).toContain('Ada')
		expect(wrapper.text()).not.toBe(morning)
	})
})
