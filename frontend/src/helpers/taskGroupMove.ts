import type {BucketResponse} from '@/client/queries/kanban'
import type {TaskResponse} from '@/client/queries/tasks'

export type TaskGroupTarget = {
	bucket: number
	afterTaskId?: number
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

// Applies the server's answer, whether or not the board still has the optimistic arrangement.
export function settleTaskGroup(
	buckets: BucketResponse[],
	moved: readonly TaskResponse[],
	target: TaskGroupTarget,
): BucketResponse[] {
	const positions = new Map(moved.map(({id, position}) => [id, position]))
	const positioned = buckets.map(bucket => ({
		...bucket,
		tasks: bucket.tasks.map(task => ({...task, position: positions.get(task.id) ?? task.position})),
	}))
	const landed = moved.filter(({bucket_id}) => bucket_id === target.bucket).map(({id}) => id)
	// Placed by neighbour, not position: after a recalculation the neighbours' cached positions are stale.
	let settled = placeTaskGroup(positioned, landed, target)
	for (const {id, bucket_id, position} of moved.filter(task => task.bucket_id !== target.bucket)) {
		const above = settled
			.find(bucket => bucket.id === bucket_id)
			?.tasks
			.filter(task => task.id !== id && task.position < position)
			.at(-1)
		settled = placeTaskGroup(settled, [id], {
			bucket: bucket_id,
			afterTaskId: above?.id,
		})
	}
	return settled
}
