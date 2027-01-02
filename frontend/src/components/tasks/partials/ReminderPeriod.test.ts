import {describe, expect, it} from 'vitest'
import {mount} from '@vue/test-utils'

import ReminderPeriod from './ReminderPeriod.vue'
import {SECONDS_A_DAY} from '@/constants/date'

function mountPeriod(relative_period: number) {
	return mount(ReminderPeriod, {
		props: {modelValue: {relative_period, relative_to: 'due_date', reminder: ''}},
		global: {mocks: {$t: (key: string) => key}},
	})
}

function signValue(wrapper: ReturnType<typeof mountPeriod>): string {
	const sign = wrapper.get('select[aria-label="task.reminder.periodDirection"]')
	return (sign.element as HTMLSelectElement).value
}

describe('ReminderPeriod', () => {
	it('shows "after" for a reminder stored after the relative date', () => {
		expect(signValue(mountPeriod(SECONDS_A_DAY))).toBe('1')
	})

	it('shows "before" for a reminder stored before the relative date', () => {
		expect(signValue(mountPeriod(-SECONDS_A_DAY))).toBe('-1')
	})
})
