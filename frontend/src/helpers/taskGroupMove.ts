import type {BucketResponse} from '@/client/queries/kanban'
import type {TaskResponse} from '@/client/queries/tasks'

export type TaskGroupTarget = {
	bucket: number
	afterTaskId?: number
}

export type MovedTask = {
	id: number
	bucket: number
	position?: number
}

export function bucketAcceptsTasks(bucket: BucketResponse, taskIds: readonly number[]): boolean {
	const present = new Set(bucket.tasks.map(({id}) => id))
	const incoming = taskIds.filter(id => !present.has(id)).length
	return bucket.limit === 0 || incoming === 0 || bucket.count + incoming <= bucket.limit
}

export function findAfterTaskId(
	tasks: readonly TaskResponse[],
	draggedId: number,
	taskIds: readonly number[],
): number | undefined {
	const dropIndex = tasks.findIndex(({id}) => id === draggedId)
	return tasks
		.slice(0, Math.max(0, dropIndex))
		.reverse()
		.find(({id}) => !taskIds.includes(id))
		?.id
}

// The group ends up in the order of `taskIds`, like on the server.
export function placeTaskGroup(
	buckets: BucketResponse[],
	taskIds: readonly number[],
	target: TaskGroupTarget,
): BucketResponse[] {
	const cards = new Map(buckets.flatMap(({tasks}) => tasks).map(task => [task.id, task]))
	const group = taskIds.flatMap(id => cards.get(id) ?? [])
	if (group.length === 0 || !buckets.some(({id}) => id === target.bucket)) return buckets
	const moving = new Set(taskIds)
	return buckets.map(bucket => {
		const tasks = bucket.tasks.filter(({id}) => !moving.has(id))
		const count = Math.max(0, bucket.count - (bucket.tasks.length - tasks.length))
		if (bucket.id !== target.bucket) {
			return tasks.length === bucket.tasks.length ? bucket : {...bucket, tasks, count}
		}
		const start = tasks.findIndex(({id}) => id === target.afterTaskId) + 1
		tasks.splice(start, 0, ...group.map(task => ({...task, bucket_id: bucket.id})))
		return {...bucket, tasks, count: count + group.length}
	})
}

function insertByPosition(tasks: readonly TaskResponse[], card: TaskResponse): TaskResponse[] {
	const index = tasks.findIndex(({position}) => position > card.position)
	return index === -1 ? [...tasks, card] : [...tasks.slice(0, index), card, ...tasks.slice(index)]
}

// Applies the server's answer, whether or not the board still has the optimistic arrangement.
export function settleTaskGroup(
	buckets: BucketResponse[],
	moved: readonly MovedTask[],
	target: TaskGroupTarget,
): BucketResponse[] {
	const known = new Set(buckets.map(({id}) => id))
	const results = new Map(moved.filter(({bucket}) => known.has(bucket)).map(task => [task.id, task]))
	const landed = moved.filter(({bucket}) => bucket === target.bucket).map(({id}) => id)
	const isAnchored = !target.afterTaskId || buckets.some(({id, tasks}) =>
		id === target.bucket && tasks.some(task => task.id === target.afterTaskId))
	// Placed by neighbour, not position: after a recalculation the neighbours' cached positions are stale.
	const arranged = isAnchored ? placeTaskGroup(buckets, landed, target) : buckets
	const displaced: TaskResponse[] = []
	const remaining = arranged.map(bucket => {
		const tasks = bucket.tasks.flatMap(task => {
			const result = results.get(task.id)
			if (!result) return [task]
			const card = {...task, bucket_id: result.bucket, position: result.position ?? task.position}
			if (result.bucket === bucket.id && isAnchored) return [card]
			displaced.push(card)
			return []
		})
		return {...bucket, tasks, count: Math.max(0, bucket.count - (bucket.tasks.length - tasks.length))}
	})
	return remaining.map(bucket => {
		const incoming = displaced.filter(({bucket_id}) => bucket_id === bucket.id)
		return {
			...bucket,
			tasks: incoming.reduce(insertByPosition, bucket.tasks),
			count: bucket.count + incoming.length,
		}
	})
}
