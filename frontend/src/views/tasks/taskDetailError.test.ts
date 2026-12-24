import {describe, expect, it} from 'vitest'

import {ApiError} from '@/client/problem'
import {taskLoadErrorAction} from './taskDetailError'

describe('taskLoadErrorAction', () => {
	it('ignores the request context fence abort', () => {
		const abort = new DOMException('Client request context changed', 'AbortError')
		expect(taskLoadErrorAction(abort)).toEqual({action: 'ignore'})
	})

	it('keeps trashed tasks in place with their trash details', () => {
		const inTrash = {
			id: 1,
			project_id: 1,
			deleted_at: '2026-01-01T00:00:00Z',
			can_restore: true,
		}
		expect(taskLoadErrorAction(new ApiError({
			status: 404,
			code: 4040,
			detail: 'in trash',
			details: inTrash,
		}))).toEqual({
			action: 'inTrash',
			inTrash,
		})
	})

	it('keeps tasks in trashed projects in place with the project trash details', () => {
		const inTrash = {
			id: 3,
			deleted_at: '2026-01-01T00:00:00Z',
			can_restore: true,
			trashed_root_id: 2,
			can_restore_root: false,
		}
		expect(taskLoadErrorAction(new ApiError({
			status: 404,
			code: 3018,
			detail: 'project in trash',
			details: inTrash,
		}))).toEqual({
			action: 'projectInTrash',
			inTrash,
		})
	})

	it('sends 403 and 404 to not found', () => {
		expect(taskLoadErrorAction(new ApiError({status: 403, detail: 'nope'}))).toEqual({action: 'notFound'})
		expect(taskLoadErrorAction(new ApiError({status: 404, detail: 'nope'}))).toEqual({action: 'notFound'})
	})

	it('reports everything else', () => {
		expect(taskLoadErrorAction(new ApiError({status: 500, detail: 'nope'}))).toEqual({action: 'report'})
		expect(taskLoadErrorAction(new Error('boom'))).toEqual({action: 'report'})
	})
})
