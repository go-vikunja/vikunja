import type {RouteLocation} from 'vue-router'
import {taskIdByIndex} from '@/client/queries/tasks'
import {parseTaskRef} from '@/helpers/task'
import {error} from '@/message'
import {taskLoadErrorAction} from '@/views/tasks/taskDetailError'

// Falling through renders the route's 404 component, keeping the URL as typed.
export async function resolveTaskRef(to: RouteLocation) {
	const ref = parseTaskRef(to.params.ref as string)
	if (!ref) return

	try {
		const id = await taskIdByIndex(ref.project, ref.index)
		return {name: 'task.detail', params: {id}, query: to.query, hash: to.hash}
	} catch (e) {
		const result = taskLoadErrorAction(e)
		switch (result.action) {
			case 'inTrash':
				return {name: 'task.detail', params: {id: result.inTrash.id}}
			case 'ignore':
				return false
			case 'report':
				error(e)
		}
	}
}
