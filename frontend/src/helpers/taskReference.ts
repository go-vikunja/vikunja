import type {IconDefinition} from '@fortawesome/fontawesome-svg-core'
import {
	faBitbucket,
	faConfluence,
	faDropbox,
	faFigma,
	faGithub,
	faGitlab,
	faGoogleDrive,
	faJira,
	faSlack,
	faTrello,
} from '@fortawesome/free-brands-svg-icons'
import {
	faBug,
	faFile,
	faFileAudio,
	faFileImage,
	faFilePdf,
	faFileVideo,
	faFileZipper,
	faLink,
} from '@fortawesome/free-solid-svg-icons'

import type {TaskReferenceStatus} from '@/client/generated'

// A Map, so a provider like "constructor" can't hit Object.prototype.
const PROVIDER_ICONS = new Map<string, IconDefinition>([
	['github', faGithub],
	['gitlab', faGitlab],
	['bitbucket', faBitbucket],
	['google_drive', faGoogleDrive],
	['dropbox', faDropbox],
	['figma', faFigma],
	['jira', faJira],
	['confluence', faConfluence],
	['slack', faSlack],
	['trello', faTrello],
	['sentry', faBug],
])

const ARCHIVE_MIME_TYPES = new Set([
	'application/zip',
	'application/gzip',
	'application/x-tar',
	'application/x-7z-compressed',
	'application/vnd.rar',
])

function mimeTypeIcon(mimeType: string): IconDefinition | undefined {
	if (mimeType === '') return undefined
	if (mimeType === 'application/pdf') return faFilePdf
	if (ARCHIVE_MIME_TYPES.has(mimeType)) return faFileZipper
	if (mimeType.startsWith('image/')) return faFileImage
	if (mimeType.startsWith('video/')) return faFileVideo
	if (mimeType.startsWith('audio/')) return faFileAudio
	return faFile
}

// Icons only ever come from this built-in set, never from the pushed data.
export function taskReferenceIcon(ref: {provider: string, mime_type: string}): IconDefinition {
	return PROVIDER_ICONS.get(ref.provider) ?? mimeTypeIcon(ref.mime_type.toLowerCase()) ?? faLink
}

export type TaskReferenceTone = NonNullable<TaskReferenceStatus['tone']>

const TONES: readonly TaskReferenceTone[] = ['neutral', 'info', 'success', 'warning', 'danger']

export function taskReferenceTone(status: TaskReferenceStatus): TaskReferenceTone {
	return TONES.includes(status.tone as TaskReferenceTone) ? status.tone as TaskReferenceTone : 'neutral'
}

export function isWebUrl(url: string): boolean {
	return /^https?:\/\//i.test(url)
}
