import {describe, expect, it, vi} from 'vitest'
import {mount, RouterLinkStub} from '@vue/test-utils'

import Pagination from './Pagination.vue'

const route = {
	name: 'project.view',
	params: {projectId: '3'},
	query: {s: 'abc'},
}
vi.mock('vue-router', () => ({useRoute: () => route}))

function mountPagination(props: {totalPages: number, currentPage: number, onPageChanged?: (page: number) => void}) {
	return mount(Pagination, {
		props,
		global: {
			mocks: {$t: (key: string) => key},
			stubs: {RouterLink: RouterLinkStub},
		},
	})
}

describe('Pagination', () => {
	it('links to the pages of the current route', () => {
		const wrapper = mountPagination({
			totalPages: 3,
			currentPage: 1,
		})

		expect(wrapper.findAllComponents(RouterLinkStub).map(link => link.props('to'))).toEqual(
			[2, 1, 2, 3].map(page => ({...route, query: {s: 'abc', page}})),
		)
	})

	it('shows a gap on both sides of the current page', () => {
		const wrapper = mountPagination({
			totalPages: 20,
			currentPage: 10,
		})

		expect(wrapper.findAll('.pagination-list li').map(item => item.text())).toEqual(
			['1', '…', '9', '10', '11', '…', '20'],
		)
	})

	it('reports the page to a listener instead of linking to it', async () => {
		const onPageChanged = vi.fn()
		const wrapper = mountPagination({
			totalPages: 3,
			currentPage: 2,
			onPageChanged,
		})

		expect(wrapper.findComponent(RouterLinkStub).exists()).toBe(false)
		for (const button of wrapper.findAll('button')) {
			await button.trigger('click')
		}
		expect(onPageChanged.mock.calls).toEqual([[1], [3], [1], [2], [3]])
	})
})
