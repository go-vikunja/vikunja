import {queryOptions, useMutation} from '@tanstack/vue-query'
import {
	taskAttachmentsDelete,
	taskAttachmentsDownload,
	taskAttachmentsPreview,
	taskAttachmentsUpload,
} from '@/client/generated'
import type {
	TaskAttachment,
	TaskAttachmentsPreviewData,
} from '@/client/generated'
import {i18n} from '@/i18n'
import {expectBlob} from './blobResponse'
import {contextMutationOptions} from './contextMutation'
import {
	invalidateTaskMembership,
	mapTaskEverywhere,
} from './taskCache'

// The task detail and every list response already carry `attachments`, so there is no list query.
export const attachmentKeys = {
	blobs: ['attachments', 'blob'] as const,
	blobsFor: (taskId: number, id: number) => [...attachmentKeys.blobs, taskId, id] as const,
	blob: (taskId: number, id: number, size?: PreviewSize) => [...attachmentKeys.blobsFor(taskId, id), size] as const,
}

export type PreviewSize = TaskAttachmentsPreviewData['query']['size']
export type AttachmentIdentity = Required<Pick<TaskAttachment, 'id' | 'task_id'>>

async function attachmentBlob(attachment: AttachmentIdentity, size?: PreviewSize) {
	const path = {
		task: attachment.task_id,
		attachment: attachment.id,
	}
	const {data} = size === undefined
		? await taskAttachmentsDownload({
			path,
			parseAs: 'blob',
		})
		: await taskAttachmentsPreview({
			path,
			query: {size},
			parseAs: 'blob',
		})
	return expectBlob(data, 'Attachment')
}

export function attachmentBlobQuery(attachment: AttachmentIdentity, size?: PreviewSize) {
	return queryOptions({
		queryKey: attachmentKeys.blob(attachment.task_id, attachment.id, size),
		// No abort signal: closing a preview would cancel a download or editor image waiting for the same bytes.
		queryFn: () => attachmentBlob(attachment, size),
		staleTime: Infinity,
		retry: false,
		// Whoever asks for the bytes reports the failure.
		meta: {handlesError: true},
	})
}

export function uploadAttachmentsMutationOptions(shouldNotify: () => boolean = () => true) {
	return contextMutationOptions({
		mutationFn: async ({taskId, files}: {
			taskId: number,
			files: File[],
		}) =>
			(await taskAttachmentsUpload({
				path: {task: taskId},
				body: {files},
			})).data,
		onSuccess: (result, {taskId}, client) => {
			const uploaded = result.success ?? []
			mapTaskEverywhere(client, taskId, task => ({
				...task,
				attachments: [
					...task.attachments.filter(item => !uploaded.some(attachment => attachment.id === item.id)),
					...uploaded,
				],
			}))
		},
		onSettled: ({taskId}, client) => invalidateTaskMembership(client, taskId),
		toastError: shouldNotify,
	})
}

export function deleteAttachmentMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({taskId, id}: {
			taskId: number,
			id: number,
		}) =>
			(await taskAttachmentsDelete({path: {
				task: taskId,
				attachment: id,
			}})).data,
		onSuccess: (_data, {taskId, id}, client) => {
			mapTaskEverywhere(client, taskId, task => ({
				...task,
				attachments: task.attachments.filter(a => a.id !== id),
				cover_image_attachment_id: task.cover_image_attachment_id === id ? 0 : task.cover_image_attachment_id,
			}))
			client.removeQueries({queryKey: attachmentKeys.blobsFor(taskId, id)})
		},
		onSettled: ({taskId}, client) => invalidateTaskMembership(client, taskId),
		successMessage: () => i18n.global.t('task.attachment.deleteSuccess'),
	})
}

export function useUploadAttachmentsMutation(shouldNotify?: () => boolean) {
	return useMutation(uploadAttachmentsMutationOptions(shouldNotify))
}

export function useDeleteAttachmentMutation() {
	return useMutation(deleteAttachmentMutationOptions())
}
