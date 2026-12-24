import type {TaskRelation} from '@/client/generated'

export type IRelationKind = NonNullable<TaskRelation['relation_kind']>

export const RELATION_KIND = {
	SUBTASK: 'subtask',
	PARENTTASK: 'parenttask',
	RELATED: 'related',
	DUPLICATES: 'duplicates',
	BLOCKING: 'blocking',
	BLOCKED: 'blocked',
	PRECEDES: 'precedes',
	FOLLOWS: 'follows',
	COPIEDFROM: 'copiedfrom',
	COPIEDTO: 'copiedto',
} as const satisfies Record<string, IRelationKind>

export const RELATION_KINDS = Object.values(RELATION_KIND)
