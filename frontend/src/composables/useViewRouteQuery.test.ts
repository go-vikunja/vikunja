import {afterEach, describe, expect, it} from 'vitest'
import {defineComponent, h, type Ref} from 'vue'
import {enableAutoUnmount, flushPromises, mount} from '@vue/test-utils'
import {createMemoryHistory, createRouter} from 'vue-router'

import {useViewRouteQuery} from './useViewRouteQuery'

const VIEW = '/projects/1/4?filter=done+%3D+false'

async function setup(path: string) {
	const router = createRouter({
		history: createMemoryHistory(),
		routes: [
			{path: '/projects/:projectId/:viewId', name: 'project.view', component: {render: () => null}},
			{path: '/tasks/:id', name: 'task.detail', component: {render: () => null}},
		],
	})
	await router.push(path)

	let filter!: Ref<string | undefined>
	mount(defineComponent({
		setup() {
			filter = useViewRouteQuery('filter')
			return () => h('div')
		},
	}), {global: {plugins: [router]}})

	return {router, filter}
}

enableAutoUnmount(afterEach)

afterEach(() => {
	window.history.replaceState(null, '')
})

describe('useViewRouteQuery', () => {
	it('reads and writes the current route query', async () => {
		const {router, filter} = await setup(VIEW)
		expect(filter.value).toBe('done = false')

		filter.value = 'done = true'
		await flushPromises()

		expect(router.currentRoute.value.query.filter).toBe('done = true')
	})

	it('keeps the backdrop view query while a task modal is open', async () => {
		const {router, filter} = await setup(VIEW)

		window.history.replaceState({backdropView: VIEW}, '')
		await router.push('/tasks/1')

		expect(filter.value).toBe('done = false')

		filter.value = 'done = true'
		await flushPromises()

		expect(router.currentRoute.value.fullPath).toBe('/tasks/1')
	})
})
