import {QueryClient} from '@tanstack/vue-query'
import {beforeEach, describe, expect, it, vi} from 'vitest'

const sdk = vi.hoisted(() => ({taskReferencesList: vi.fn()}))
vi.mock('@/client/generated', () => sdk)

import {taskReferencesQuery} from './taskReferences'

let client: QueryClient
beforeEach(() => {
	vi.resetAllMocks()
	client = new QueryClient({defaultOptions: {queries: {retry: false}}})
})

describe('task references', () => {
	it('sweeps every page of the task and fills the guaranteed fields', async () => {
		sdk.taskReferencesList
			.mockResolvedValueOnce({data: {items: [{id: 1, url: 'https://a.example', title: 'A'}], total_pages: 2}})
			.mockResolvedValueOnce({data: {items: [{id: 2, url: 'https://b.example', title: 'B', provider: 'github'}], total_pages: 2}})

		const refs = await client.fetchQuery(taskReferencesQuery(7))

		expect(sdk.taskReferencesList).toHaveBeenNthCalledWith(1, {
			path: {task: 7},
			query: {page: 1},
			signal: expect.any(AbortSignal),
		})
		expect(sdk.taskReferencesList).toHaveBeenNthCalledWith(2, {
			path: {task: 7},
			query: {page: 2},
			signal: expect.any(AbortSignal),
		})
		expect(refs.map(r => [r.id, r.provider, r.kind, r.mime_type])).toEqual([
			[1, '', '', ''],
			[2, 'github', '', ''],
		])
	})
})
