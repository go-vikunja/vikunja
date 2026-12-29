import {mutationOptions, notifyManager, useMutation, type QueryClient} from '@tanstack/vue-query'
import {commentRecordHandler, type CommentRecordMessage} from './commentRecords'
import {contextMutationOptions} from './contextMutation'
import {projectRecordHandler, type ProjectRecordMessage} from './projectRecords'
import {isObject, type RecordHandler, type RecordOperation} from './recordHandler'
import {taskRecordHandler, type TaskRecordMessage} from './taskRecords'

export type RecordMessage = TaskRecordMessage | ProjectRecordMessage | CommentRecordMessage

const recordHandlers: {
	[TResource in RecordMessage['resource']]: RecordHandler<Extract<RecordMessage, {resource: TResource}>>
} = {
	task: taskRecordHandler,
	project: projectRecordHandler,
	comment: commentRecordHandler,
}

const RECORD_EVENTS: Record<string, RecordOperation> = {
	'record.created': 'created',
	'record.updated': 'updated',
	'record.deleted': 'deleted',
	'record.invalidated': 'invalidated',
}

function handlerOf(resource: string) {
	return Object.hasOwn(recordHandlers, resource)
		? recordHandlers[resource as RecordMessage['resource']] as unknown as RecordHandler<RecordMessage>
		: undefined
}

export function parseRecordMessage(event: string, data: unknown): RecordMessage | null {
	const operation = RECORD_EVENTS[event]
	if (!operation || !isObject(data) || typeof data.resource !== 'string') return null
	return handlerOf(data.resource)?.parse(operation, data) ?? null
}

export function recordKey({resource, id}: RecordMessage): string {
	return `${resource}:${id}`
}

export function mergeRecordMessages(held: RecordMessage, next: RecordMessage): RecordMessage {
	return handlerOf(next.resource)!.merge(held, next)
}

export function applyRecordMessage(client: QueryClient, message: RecordMessage) {
	handlerOf(message.resource)!.apply(client, message)
}

export const applyRecordsKey = ['apply-records'] as const

// Takes the messages when it writes, not when it is called: a local mutation may start in between.
export function applyRecordMessagesMutationOptions() {
	return mutationOptions({
		...contextMutationOptions({
			mutationFn: async (take: () => RecordMessage[]) => take,
			onSuccess: (take, _input, client) => notifyManager.batch(() =>
				take().forEach(message => applyRecordMessage(client, message))),
			toastError: () => false,
		}),
		mutationKey: applyRecordsKey,
		gcTime: 0,
	})
}

export function useApplyRecordMessagesMutation() {
	return useMutation(applyRecordMessagesMutationOptions())
}
