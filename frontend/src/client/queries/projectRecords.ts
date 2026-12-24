import type {QueryClient} from '@tanstack/vue-query'
import {removeProjectFromHistory} from '@/modules/projectHistory'
import {bucketKeys, kanbanKeys} from './kanban'
import {projectKeys, type ProjectListResult} from './projects'
import {isId, type RecordHandler} from './recordHandler'
import {scheduleRefresh} from './refreshScheduler'
import {listQueries} from './taskChangeImpact'
import {evictTasks} from './taskEviction'
import {boardScope, listScope, scopeCovers} from './taskScopes'
import {taskKeys, type TaskResponse} from './tasks'

export type ProjectRecordMessage = {
	resource: 'project'
	operation: 'deleted' | 'invalidated'
	id: number
}

function evictProject(client: QueryClient, id: number) {
	const cache = client.getQueryCache()
	// Before the index forgets which lists included the project as a subproject.
	evictTasks(client, {
		matches: task => task.project_id === id,
		project: id,
	})
	cache.findAll({
		predicate: ({queryKey: [root, ...rest]}) => (root === kanbanKeys.all[0] || root === bucketKeys.all[0])
			? rest[0] === id
			: root === taskKeys.all[0] && taskKeys.projectOf([root, ...rest]) === id,
	}).forEach(query => cache.remove(query))
	// The access message names every lost project, so accessible subprojects stay.
	client.setQueryData<ProjectListResult>(projectKeys.list(), current => current && {
		...current,
		projects: current.projects.filter(project => project.id !== id),
	})
	const detail = cache.find({
		queryKey: projectKeys.detail(id),
		exact: true,
	})
	// An open project view only shows its error once there is no data.
	if (detail?.isActive()) detail.reset()
	else client.removeQueries({queryKey: projectKeys.detail(id)})
	removeProjectFromHistory({id})
}

function refreshProjectTasks(client: QueryClient, id: number) {
	const cache = client.getQueryCache()
	const affected = [
		...listQueries(client).filter(({queryKey}) => scopeCovers(client, listScope(queryKey), id)),
		...cache.findAll({queryKey: kanbanKeys.all}).filter(({queryKey}) => scopeCovers(client, boardScope(queryKey), id)),
		// Without data the detail may be waiting for this access.
		...cache.findAll({queryKey: taskKeys.details}).filter(({state}) => {
			const detail = state.data as TaskResponse | undefined
			return !detail || detail.project_id === id
		}),
	]
	affected.forEach(({queryKey}) => scheduleRefresh(client, queryKey, {exact: true}))
	scheduleRefresh(client, [...bucketKeys.all, id])
}

export const projectRecordHandler: RecordHandler<ProjectRecordMessage> = {
	parse: (operation, {id}) => isId(id) && (operation === 'deleted' || operation === 'invalidated')
		? {
			resource: 'project',
			operation,
			id,
		}
		: null,
	// An invalidation refreshes everything an eviction would have removed.
	merge: (_held, next) => next,
	apply: (client, {operation, id}) => {
		if (operation === 'deleted') evictProject(client, id)
		else refreshProjectTasks(client, id)
		scheduleRefresh(client, projectKeys.detail(id), {exact: true})
		scheduleRefresh(client, projectKeys.list(), {exact: true})
	},
}
