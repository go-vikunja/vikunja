import {ref, shallowRef, watch, computed, type ComputedGetter, type DeepReadonly} from 'vue'
import {useRouter, isNavigationFailure} from 'vue-router'
import type {LocationQueryRaw} from 'vue-router'
import {useRouteQuery} from '@vueuse/router'

import {
	getDefaultTaskFilterParams,
	type TaskExpansion,
	type TaskFilterParams,
} from '@/client/queries/tasks'
import {normalizePageNumber} from '@/client/queries/pagination'
import {isRequestContextAbort} from '@/client/requestContext'
import {useTasks} from '@/composables/useTasks'
import {error} from '@/message'
import {useAuthStore} from '@/stores/auth'
import {useViewFiltersStore} from '@/stores/viewFilters'
import {useIncludeSubprojects} from '@/composables/useIncludeSubprojects'
import type {BulkTaskSelector, ProjectView} from '@/client/generated'
import {INCLUDE_SUBPROJECTS_QUERY_PARAM} from '@/constants/projectView'

export type Order = 'asc' | 'desc' | 'none'

export interface SortBy {
	id?: Order
	index?: Order
	done?: Order
	title?: Order
	priority?: Order
	due_date?: Order
	start_date?: Order
	end_date?: Order
	percent_done?: Order
	created?: Order
	updated?: Order
	done_at?: Order,
	position?: Order,
}

const VALID_SORT_FIELDS = new Set<string>(
	['id', 'index', 'done', 'title', 'priority', 'due_date', 'start_date',
		'end_date', 'percent_done', 'created', 'updated', 'done_at', 'position'],
)

function parseSortQuery(raw: string, fallback: SortBy): SortBy {
	const result: Record<string, Order> = {}
	for (const part of raw.split(',')) {
		const [field, order] = part.split(':')
		if (!VALID_SORT_FIELDS.has(field)) continue
		if (order !== 'asc' && order !== 'desc') continue
		result[field] = order
	}
	return Object.keys(result).length > 0 ? result as SortBy : {...fallback}
}

function serializeSortBy(sortBy: SortBy, defaultSort: SortBy): string | undefined {
	const keys = Object.keys(sortBy) as (keyof SortBy)[]
	const defaultKeys = Object.keys(defaultSort) as (keyof SortBy)[]
	const isDefault = keys.length === defaultKeys.length &&
		keys.every(k => sortBy[k] === defaultSort[k])
	if (isDefault) return undefined
	return keys.map(k => `${k}:${sortBy[k]}`).join(',')
}

const SORT_BY_DEFAULT: SortBy = {
	id: 'desc',
}

interface TaskListQueryState {
	sort?: string
	filter?: string
	s?: string
	page?: number
	includeSubprojects?: string
}

export function buildStoredQuery(state: TaskListQueryState): LocationQueryRaw {
	const query: LocationQueryRaw = {}
	if (state.sort) query.sort = state.sort
	if (state.filter) query.filter = state.filter
	if (state.s) query.s = state.s
	if (state.page && state.page > 1) query.page = String(state.page)
	if (state.includeSubprojects) query[INCLUDE_SUBPROJECTS_QUERY_PARAM] = state.includeSubprojects
	return query
}

// The id is only a tie-breaker for the explicitly selected sort fields.
function formatSortOrder(sortBy: SortBy, params: TaskFilterParams): TaskFilterParams {
	const sortKeys = Object.keys(sortBy) as (keyof SortBy)[]
	const idIndex = sortKeys.indexOf('id')
	if (idIndex >= 0) {
		sortKeys.splice(idIndex, 1)
		sortKeys.push('id')
	}
	params.sort_by = sortKeys
	params.order_by = sortKeys.map(key => sortBy[key] ?? 'none')
	return params
}

/**
 * This mixin provides a base set of methods and properties to get tasks.
 */
export function useTaskList(
	projectIdGetter: ComputedGetter<number>,
	projectViewIdGetter: ComputedGetter<number>,
	sortByDefault: SortBy = SORT_BY_DEFAULT,
	expandGetter: ComputedGetter<TaskExpansion> = () => ['subtasks'],
	viewGetter: ComputedGetter<ProjectView | DeepReadonly<ProjectView> | undefined> = () => undefined,
) {
	
	const projectId = computed(() => projectIdGetter())
	const projectViewId = computed(() => projectViewIdGetter())

	const router = useRouter()
	const viewFiltersStore = useViewFiltersStore()

	const params = ref<TaskFilterParams>({...getDefaultTaskFilterParams()})

	const page = useRouteQuery('page', '1', { transform: normalizePageNumber })
	const filter = useRouteQuery('filter')
	const s = useRouteQuery('s')
	const {includeSubprojects, queryParam: includeSubprojectsParam} = useIncludeSubprojects(viewGetter)

	watch(filter, v => { params.value.filter = String(v ?? '') }, { immediate: true })
	watch(s, v => { params.value.q = String(v ?? '') }, { immediate: true })

	watch(() => params.value.filter, v => { filter.value = v || undefined })
	watch(() => params.value.q, v => { s.value = v || undefined })

	const sortQuery = useRouteQuery('sort')

	const sortBy = computed<SortBy>({
		get() {
			const raw = sortQuery.value as string | undefined
			if (!raw) return {...sortByDefault}
			return parseSortQuery(raw, sortByDefault)
		},
		set(val: SortBy) {
			sortQuery.value = serializeSortBy(val, sortByDefault) || undefined
		},
	})

	const pendingQueryRestore = shallowRef<Promise<unknown>>()
	// Sidebar links omit the query, and project views are reused across navigation.
	const syncedViewId = shallowRef<number>()
	watch(
		[projectViewId, sortQuery, filter, s, page, includeSubprojectsParam],
		([viewId, sortValue, filterValue, sValue, pageValue, includeValue]) => {
			const viewIdChanged = viewId !== syncedViewId.value
			syncedViewId.value = viewId
			// Re-entering the open project via its link redirects without changing the view.
			const enteredViaLink = router.currentRoute.value.redirectedFrom !== undefined

			const urlIsEmpty = !sortValue && !filterValue && !sValue && pageValue === 1 && !includeValue
			if ((viewIdChanged || enteredViaLink) && urlIsEmpty) {
				const storedQuery = viewFiltersStore.getViewQuery(viewId)
				if (Object.keys(storedQuery).length > 0) {
					const restore = router.replace({query: {...router.currentRoute.value.query, ...storedQuery}})
					pendingQueryRestore.value = restore
					restore
						.catch(failure => {
							if (!isNavigationFailure(failure)) throw failure
						})
						.finally(() => {
							if (pendingQueryRestore.value === restore) {
								pendingQueryRestore.value = undefined
							}
						})
					return
				}
			}

			const query = buildStoredQuery({
				sort: sortValue as string | undefined,
				filter: filterValue as string | undefined,
				s: sValue as string | undefined,
				page: pageValue,
				includeSubprojects: includeValue,
			})
			if (Object.keys(query).length > 0) {
				viewFiltersStore.setViewQuery(viewId, query)
			} else {
				viewFiltersStore.clearViewQuery(viewId)
			}
		},
		{immediate: true},
	)

	const allParams = computed(() => {
		const loadParams = {...params.value}

		// Relevance ranking only engages when no sort is sent, so omit the default
		// sort while searching and let an explicit user sort still take precedence.
		if (loadParams.q && !sortQuery.value) {
			loadParams.sort_by = []
			loadParams.order_by = []
			return loadParams
		}

		return formatSortOrder(sortBy.value, loadParams)
	})

	watch(
		[params, sortBy, page, includeSubprojects],
		([, , newPage], [, , oldPage]) => {
			// A redundant page write can cancel the navigation restoring a saved sort.
			if (newPage === oldPage && newPage !== 1) {
				page.value = 1
			}
		},
		{deep: true},
	)
	
	const authStore = useAuthStore()
	
	const scope = computed(() => ({
		project: projectId.value,
		view: projectViewId.value,
		params: {
			...allParams.value,
			...(includeSubprojects.value ? {include_subprojects: true} : {}),
			filter_timezone: authStore.settings.timezone,
			expand: expandGetter(),
		},
	}))
	// Built from the same params as the list request, so it matches what the list shows.
	const selector = computed<BulkTaskSelector>(() => {
		const {filter, q, filter_include_nulls, include_subprojects, filter_timezone} = scope.value.params
		return {
			project_id: scope.value.project,
			project_view_id: scope.value.view,
			filter,
			s: q,
			filter_include_nulls,
			include_subprojects,
			filter_timezone,
		}
	})
	const query = useTasks(scope, {
		page,
		// Scope updates before the restore decision is made; hold the fetch until then.
		enabled: () => !pendingQueryRestore.value && projectViewId.value === syncedViewId.value,
	})
	const loading = query.isFetching
	const {tasks, totalPages} = query

	watch(query.error, cause => {
		if (cause && !isRequestContextAbort(cause)) error(cause)
	})

	async function loadTasks() {
		await query.refetch()
		return tasks.value
	}

	return {
		tasks,
		loading,
		totalPages,
		selector,
		currentPage: page,
		loadTasks,
		params,
		sortByParam: sortBy,
		includeSubprojects,
	}
}
