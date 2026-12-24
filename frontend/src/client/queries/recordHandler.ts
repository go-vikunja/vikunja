import type {QueryClient} from '@tanstack/vue-query'

export type RecordOperation = 'created' | 'updated' | 'deleted' | 'invalidated'

export type RecordHandler<TMessage> = {
	// null: not a message this client understands
	parse: (operation: RecordOperation, data: Record<string, unknown>) => TMessage | null
	// Combines a message that is still held back with the next one for the same record.
	merge: (held: TMessage, next: TMessage) => TMessage
	apply: (client: QueryClient, message: TMessage) => void
}

export function isObject(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null && !Array.isArray(value)
}

export function isId(value: unknown): value is number {
	return typeof value === 'number' && Number.isInteger(value) && value > 0
}
