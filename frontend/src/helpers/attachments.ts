import type {TaskAttachment} from '@/client/generated'
import {queryClient} from '@/client/queryClient'
import {
	attachmentBlob,
	attachmentKeys,
	type AttachmentIdentity,
	type PreviewSize,
	type useUploadAttachmentsMutation,
} from '@/client/queries/attachments'
import {captureClientRequestContext, assertClientRequestContext} from '@/client/requestContext'
import {downloadBlob} from '@/helpers/downloadBlob'
import {getApiBaseUrl} from '@/helpers/apiUrl'

// A blob: url for an svg inherits our origin and can script; a data: url cannot.
const SCRIPTABLE_MIME_TYPE = 'image/svg+xml'
const RASTER_IMAGE = /^image\/(?:png|apng|jpeg|gif|webp|avif|bmp|tiff|x-icon|vnd\.microsoft\.icon|heic|heif)$/
const MEDIA = /^(?:audio|video)\/[a-z0-9.+-]+$/

// The cache holds the bytes; a url belongs to the caller that asked for it and nobody else may revoke it.
export function fetchAttachmentBlob(attachment: AttachmentIdentity, size?: PreviewSize): Promise<Blob> {
	return queryClient.fetchQuery({
		queryKey: attachmentKeys.blob(attachment.task_id, attachment.id, size),
		queryFn: ({signal}) => attachmentBlob(attachment, size, signal),
		staleTime: Infinity,
		retry: false,
		// Every caller reports the failure itself, together with the data-url step that follows.
		meta: {handlesError: true},
	})
}

export async function fetchAttachmentUrl(attachment: AttachmentIdentity, size?: PreviewSize): Promise<string> {
	const context = captureClientRequestContext()
	const blob = await fetchAttachmentBlob(attachment, size)
	assertClientRequestContext(context)
	return attachmentUrl(blob, context)
}

export async function fetchAttachmentImageUrl(attachment: AttachmentIdentity): Promise<string | null> {
	const context = captureClientRequestContext()
	const blob = await fetchAttachmentBlob(attachment)
	assertClientRequestContext(context)
	const type = attachmentMime(blob)
	if (!RASTER_IMAGE.test(type) && type !== SCRIPTABLE_MIME_TYPE) return null
	return attachmentUrl(blob, context)
}

function attachmentMime(blob: Blob) {
	return blob.type.split(';')[0].trim().toLowerCase()
}

function attachmentUrl(blob: Blob, context: ReturnType<typeof captureClientRequestContext>) {
	const mimeType = attachmentMime(blob)
	// FileReader is absent in iOS Lockdown Mode and some webviews, fall back to a blob url there.
	if (mimeType !== SCRIPTABLE_MIME_TYPE || typeof FileReader === 'undefined') {
		const safe = RASTER_IMAGE.test(mimeType) || MEDIA.test(mimeType) || mimeType === 'application/pdf'
		return URL.createObjectURL(safe ? blob : new Blob([blob], {type: 'application/octet-stream'}))
	}

	return new Promise<string>((resolve, reject) => {
		const reader = new FileReader()
		reader.onload = () => {
			// the identity can change while the read runs, so the pre-read fence has to be repeated
			try {
				assertClientRequestContext(context)
			} catch (fenced) {
				reject(fenced)
				return
			}
			if (typeof reader.result === 'string') {
				resolve(reader.result)
				return
			}
			reject(new Error('Attachment could not be read as a data url'))
		}
		reader.onerror = () => reject(reader.error ?? new Error('Attachment could not be read as a data url'))
		reader.readAsDataURL(blob)
	})
}

// The svg defence hands out inert data: urls, which own nothing.
export function releaseAttachmentUrl(url: string | null | undefined) {
	if (url?.startsWith('blob:')) URL.revokeObjectURL(url)
}

export async function downloadAttachment(attachment: TaskAttachment) {
	const url = await fetchAttachmentUrl({id: attachment.id!, task_id: attachment.task_id!})
	downloadBlob(url, attachment.file?.name ?? '')
}

export function generateAttachmentUrl(taskId: number, attachmentId: number) {
	return `${getApiBaseUrl()}/tasks/${taskId}/attachments/${attachmentId}`
}

export function uploadTaskFiles(
	upload: ReturnType<typeof useUploadAttachmentsMutation>['mutateAsync'],
	taskId: number,
	files: File[] | FileList,
): Promise<string[]> {
	return Promise.all(Array.from(files).map(async file => {
		const result = await upload({
			taskId,
			files: [file],
		})
		const [uploaded] = result.success ?? []
		// forwarded verbatim: the editor's toast translates the error code, which a rewrapped message would lose
		if (uploaded?.id === undefined) throw result.errors?.[0] ?? new Error('Attachment upload returned no file')
		return generateAttachmentUrl(taskId, uploaded.id)
	}))
}
