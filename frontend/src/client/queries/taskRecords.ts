import type {QueryClient, QueryKey} from '@tanstack/vue-query'
import type {Task, TaskPosition} from '@/client/generated'
import {mergeTask} from '@/helpers/task'
import {placeCard, repositionCard} from './boardPlacement'
import {kanbanKeys, type BoardData} from './kanban'
import {isId, isObject, type RecordHandler, type RecordOperation} from './recordHandler'
import {scheduleRefresh} from './refreshScheduler'
import {
	cachedTaskBucketId,
	findCachedTask,
	keepFetchState,
	replaceTaskEverywhere,
	repositionInLists,
	setTaskBucket,
} from './taskCache'
import {queriesAffectedBy} from './taskChangeImpact'
import {evictTasks} from './taskEviction'
import {boardScope, scopeRules} from './taskScopes'
import {normalizeTask, taskKeys, type TaskResponse} from './tasks'

const TASK_RECORD_FIELDS = [
	'id',
	'title',
	'description',
	'project_id',
	'done',
	'done_at',
	'due_date',
	'start_date',
	'end_date',
	'reminders',
	'repeat_after',
	'repeat_mode',
	'priority',
	'percent_done',
	'hex_color',
	'cover_image_attachment_id',
	'identifier',
	'index',
	'labels',
	'assignees',
	'attachments',
	'created_by',
	'created',
	'updated',
] as const satisfies readonly (keyof Task)[]
const TASK_RECORD_COLLECTIONS = ['reminders', 'labels', 'assignees', 'attachments'] as const

export type TaskRecord = Pick<Task, typeof TASK_RECORD_FIELDS[number]> & {
	id: number
	project_id: number
}

export type TaskPlacement = Required<Pick<TaskPosition, 'project_view_id' | 'position'>> & {
	bucket_id: number
}

export type TaskChange = {
	resource: 'task'
	operation: 'created' | 'updated'
	id: number
	record: TaskRecord
	placements: TaskPlacement[]
	changed_fields: string[]
}

type TaskDeletion = {
	resource: 'task'
	operation: 'deleted'
	id: number
	// The project the task is gone from. null: any
	project_id: number | null
}

export type TaskRecordMessage = TaskChange | TaskDeletion

function isPlacement(value: unknown): value is TaskPlacement {
	return isObject(value)
		&& isId(value.project_view_id)
		&& typeof value.bucket_id === 'number'
		&& typeof value.position === 'number'
}

function parseTaskMessage(operation: RecordOperation, data: Record<string, unknown>): TaskRecordMessage | null {
	const {id, project_id, record} = data
	// The server leaves out empty lists.
	const placements = data.placements ?? []
	const changed_fields = data.changed_fields ?? []
	if (!isId(id) || !isId(project_id)) return null
	if (operation === 'deleted') return {
		resource: 'task',
		operation,
		id,
		project_id,
	}
	if (operation === 'invalidated') return null
	if (!isObject(record) || record.id !== id || record.project_id !== project_id) return null
	if (typeof record.title !== 'string') return null
	if (!TASK_RECORD_COLLECTIONS.every(field => Array.isArray(record[field]))) return null
	if (!Array.isArray(placements) || !placements.every(isPlacement)) return null
	if (!Array.isArray(changed_fields) || !changed_fields.every(field => typeof field === 'string')) return null
	return {
		resource: 'task',
		operation,
		id,
		// Picking keeps out viewer-specific fields. An absent field is unset, so it still overwrites the cached value.
		record: Object.fromEntries(
			TASK_RECORD_FIELDS.map(field => [field, record[field] ?? undefined]),
		) as TaskRecord,
		placements,
		changed_fields,
	}
}

function mergeTaskMessages(held: TaskRecordMessage, next: TaskRecordMessage): TaskRecordMessage {
	if (next.operation === 'deleted') {
		const heldProject = held.operation === 'deleted' ? held.project_id : held.record.project_id
		const hasMoved = held.operation !== 'deleted' && held.changed_fields.includes('project_id')
		return {
			...next,
			project_id: heldProject === next.project_id && !hasMoved ? next.project_id : null,
		}
	}
	// Cached copies may still sit in the project the held deletion was about.
	const heldFields = held.operation === 'deleted' ? ['project_id'] : held.changed_fields
	return {
		...next,
		operation: held.operation === 'updated' ? next.operation : 'created',
		changed_fields: [...new Set([...heldFields, ...next.changed_fields])],
	}
}

// A restored or moved task can be a favorite or have comments, which the message does not say.
const NEW_TASK_AGE_MS = 5000
function isNewTask({created, updated}: TaskRecord): boolean {
	return Date.parse(updated ?? '') - Date.parse(created ?? '') < NEW_TASK_AGE_MS
}

function placeOnBoard(
	client: QueryClient,
	[key, board]: [QueryKey, BoardData],
	placement: TaskPlacement,
	{change, known}: {change: TaskChange, known: TaskResponse | undefined},
): 'done' | 'uncertain' {
	const {bucket_id, position} = placement
	const source = board.buckets.find(bucket => bucket.tasks.some(task => task.id === change.id))
	const held = source?.tasks.find(task => task.id === change.id)
	if (held && source?.id === bucket_id && held.position === position) return 'done'
	// Only the server knows whether the task matches; queriesAffectedBy covers that.
	if (!held && scopeRules(client, boardScope(key))?.filterFields.size !== 0) return 'done'

	const next = placeCard(board, {
		...held ?? normalizeTask(known ? mergeTask(known, change.record) : change.record),
		bucket_id,
		position,
	}, {
		hasEntered: change.operation === 'created' || change.changed_fields.includes('project_id'),
		hasChangedBucket: change.changed_fields.includes('bucket_id'),
	})
	if (!next) return 'uncertain'
	client.setQueryData(key, next)
	return held || known || next === board || isNewTask(change.record) ? 'done' : 'uncertain'
}

// Returns the boards only the server can place the task on.
function placeOnBoards(client: QueryClient, change: TaskChange, known: TaskResponse | undefined): QueryKey[] {
	const uncertain: QueryKey[] = []
	for (const placement of change.placements) {
		const queryKey = kanbanKeys.view(change.record.project_id, placement.project_view_id)
		for (const [key, board] of client.getQueriesData<BoardData>({queryKey})) {
			if (!board) continue
			// The server decides the buckets of a filter view.
			if (placement.bucket_id === 0) {
				client.setQueryData(key, repositionCard(board, change.id, placement.position))
				continue
			}
			const outcome = placeOnBoard(client, [key, board], placement, {
				change,
				known,
			})
			if (outcome === 'uncertain') uncertain.push(key)
		}
	}
	return uncertain
}

// Returns false if a detail shows a bucket that is not cached.
function followBuckets(client: QueryClient, {id, record, placements}: TaskChange): boolean {
	const details = client.getQueriesData<TaskResponse>({queryKey: [...taskKeys.details, id]})
	if (!details.some(([, detail]) => detail?.buckets)) return true
	return placements
		.filter(({bucket_id}) => bucket_id !== 0)
		.map(({project_view_id: view, bucket_id: bucket}) => {
			const current = cachedTaskBucketId(client, id, view)
			if (current === undefined || current === bucket) return current === bucket
			return setTaskBucket(client, {
				project: record.project_id,
				view,
				bucket,
				task: id,
			})
		})
		.every(Boolean)
}

function detailKeys(client: QueryClient, id: number): QueryKey[] {
	return client.getQueriesData({queryKey: [...taskKeys.details, id]}).map(([key]) => key)
}

function applyTaskChange(client: QueryClient, change: TaskChange) {
	const affected = queriesAffectedBy(client, change)
	const known = findCachedTask(client, change.id)
	keepFetchState(client, () => {
		replaceTaskEverywhere(client, change.record)
		for (const {project_view_id, position} of change.placements) {
			repositionInLists(client, change.id, project_view_id, position)
		}
		affected.push(...placeOnBoards(client, change, known))
		if (!followBuckets(client, change)) affected.push(...detailKeys(client, change.id))
	})
	affected.forEach(queryKey => scheduleRefresh(client, queryKey, {exact: true}))
}

export const taskRecordHandler: RecordHandler<TaskRecordMessage> = {
	parse: parseTaskMessage,
	merge: mergeTaskMessages,
	apply: (client, message) => {
		if (message.operation !== 'deleted') {
			applyTaskChange(client, message)
			return
		}
		const {id, project_id} = message
		// A copy in another project is newer than this message: the task was moved there.
		evictTasks(client, {
			matches: task => task.id === id
				&& (project_id === null || !task.project_id || task.project_id === project_id),
			project: project_id,
			task: id,
		})
	},
}
