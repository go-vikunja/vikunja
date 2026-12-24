import {bucketHasMore, type BoardData, type BucketResponse} from './kanban'
import type {TaskResponse} from './tasks'

function holds(bucket: BucketResponse, id: number): boolean {
	return bucket.tasks.some(task => task.id === id)
}

function withoutCard(bucket: BucketResponse, id: number): BucketResponse {
	return holds(bucket, id)
		? {...bucket, tasks: bucket.tasks.filter(task => task.id !== id)}
		: bucket
}

function withCard(bucket: BucketResponse, card: TaskResponse): BucketResponse {
	const next = bucket.tasks.findIndex(task => task.position > card.position)
	const index = next === -1 ? bucket.tasks.length : next
	return {
		...bucket,
		tasks: [...bucket.tasks.slice(0, index), card, ...bucket.tasks.slice(index)],
	}
}

export function repositionCard(board: BoardData, id: number, position: number): BoardData {
	if (!board.buckets.some(({tasks}) => tasks.some(task => task.id === id && task.position !== position))) return board
	return {
		...board,
		buckets: board.buckets.map(bucket => {
			const card = bucket.tasks.find(task => task.id === id)
			return card ? withCard(withoutCard(bucket, id), {...card, position}) : bucket
		}),
	}
}

// Puts the card at its bucket_id and position. undefined: the loaded pages cannot tell the outcome.
export function placeCard(
	board: BoardData,
	card: TaskResponse,
	{hasEntered, hasChangedBucket}: {hasEntered: boolean, hasChangedBucket: boolean},
): BoardData | undefined {
	const source = board.buckets.find(bucket => holds(bucket, card.id))
	const target = board.buckets.find(bucket => bucket.id === card.bucket_id)
	if (!target) return undefined
	const last = withoutCard(target, card.id).tasks.slice(-1)[0]
	// Buckets load in the order of position, so a card after the last one belongs to a later page.
	const isInLoadedPages = !bucketHasMore(target) || (last !== undefined && card.position < last.position)
	if (!source) {
		if (!isInLoadedPages) return hasEntered || hasChangedBucket ? undefined : board
		// It comes from a page that is not loaded, so the counts may be off.
		if (!hasEntered && board.buckets.some(bucketHasMore)) return undefined
	}
	return {
		...board,
		buckets: board.buckets.map(bucket => {
			const rest = {
				...withoutCard(bucket, card.id),
				count: Math.max(0, bucket.count + Number(bucket === target) - Number(bucket === source)),
			}
			return bucket === target && isInLoadedPages ? withCard(rest, card) : rest
		}),
	}
}
