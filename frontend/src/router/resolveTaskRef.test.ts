import {beforeEach, describe, expect, it, vi} from 'vitest'
import type {RouteLocation} from 'vue-router'
import {ApiError} from '@/client/problem'
import {ERROR_CODE_TASK_IS_IN_TRASH} from '@/client/queries/trashErrors'

const {taskIdByIndex, error} = vi.hoisted(() => ({
	taskIdByIndex: vi.fn(),
	error: vi.fn(),
}))
vi.mock('@/client/queries/tasks', () => ({taskIdByIndex}))
vi.mock('@/message', () => ({error}))

import {resolveTaskRef} from './resolveTaskRef'

function to(ref: string) {
	return {params: {ref}, query: {a: '1'}, hash: '#x'} as unknown as RouteLocation
}

describe('resolveTaskRef', () => {
	beforeEach(() => vi.resetAllMocks())

	it('redirects to the task detail', async () => {
		taskIdByIndex.mockResolvedValue(7)
		expect(await resolveTaskRef(to('PROJ-12')))
			.toEqual({name: 'task.detail', params: {id: 7}, query: {a: '1'}, hash: '#x'})
		expect(taskIdByIndex).toHaveBeenCalledWith('PROJ', 12)
	})

	it('falls through to the 404 for malformed refs without calling the api', async () => {
		expect(await resolveTaskRef(to('PROJ'))).toBeUndefined()
		expect(taskIdByIndex).not.toHaveBeenCalled()
	})

	it('falls through to the 404 for unreadable tasks', async () => {
		taskIdByIndex.mockRejectedValue(new ApiError({status: 404, detail: 'nope'}))
		expect(await resolveTaskRef(to('PROJ-12'))).toBeUndefined()
		expect(error).not.toHaveBeenCalled()
	})

	it('reports unexpected errors', async () => {
		const cause = {status: 500}
		taskIdByIndex.mockRejectedValue(cause)
		expect(await resolveTaskRef(to('PROJ-12'))).toBeUndefined()
		expect(error).toHaveBeenCalledWith(cause)
	})

	it('sends trashed tasks to the detail view for its trash notice', async () => {
		taskIdByIndex.mockRejectedValue(new ApiError({
			status: 404,
			detail: 'in trash',
			code: ERROR_CODE_TASK_IS_IN_TRASH,
			details: {id: 9, project_id: 1, deleted_at: '', can_restore: true},
		}))
		expect(await resolveTaskRef(to('PROJ-12'))).toEqual({name: 'task.detail', params: {id: 9}})
	})
})
