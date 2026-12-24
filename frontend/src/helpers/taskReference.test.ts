import {describe, expect, it} from 'vitest'
import {faGithub} from '@fortawesome/free-brands-svg-icons'
import {faFilePdf, faLink} from '@fortawesome/free-solid-svg-icons'

import {taskReferenceIcon} from './taskReference'

describe('taskReferenceIcon', () => {
	it('picks the provider icon, then the file type, then a generic link', () => {
		expect(taskReferenceIcon({provider: 'github', mime_type: 'application/pdf'})).toBe(faGithub)
		expect(taskReferenceIcon({provider: 'unknown', mime_type: 'application/pdf'})).toBe(faFilePdf)
		expect(taskReferenceIcon({provider: '', mime_type: ''})).toBe(faLink)
	})

	it('ignores providers that name Object.prototype members', () => {
		expect(taskReferenceIcon({provider: 'constructor', mime_type: ''})).toBe(faLink)
		expect(taskReferenceIcon({provider: '__proto__', mime_type: ''})).toBe(faLink)
	})
})
