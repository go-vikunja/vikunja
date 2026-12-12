import {mount} from '@vue/test-utils'
import {describe, expect, it, vi} from 'vitest'

import AssigneeList from './AssigneeList.vue'

vi.mock('vue-i18n', async importOriginal => ({
	...await importOriginal<typeof import('vue-i18n')>(),
	useI18n: () => ({t: (key: string) => key}),
}))

describe('AssigneeList', () => {
	it('shows distinct full names for people with the same surname', () => {
		const wrapper = mount(AssigneeList, {
			props: {
				assignees: [
					{id: 1, name: '王子涵', username: 'wang1'},
					{id: 2, name: '王小明', username: 'wang2'},
					{id: 3, username: 'wang3'},
				],
			},
			global: {
				directives: {tooltip: {}},
			},
		})

		expect(wrapper.find('img').exists()).toBe(false)
		expect(wrapper.findAll('.user-name-tag').map(name => name.text())).toEqual([
			'王子涵',
			'王小明',
			'wang3',
		])
	})
})
