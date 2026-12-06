import {describe, expect, it} from 'vitest'
import {faGithub} from '@fortawesome/free-brands-svg-icons'
import {faFilePdf, faLink} from '@fortawesome/free-solid-svg-icons'

import {isWebUrl, taskReferenceIcon, taskReferenceTone} from './taskReference'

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

describe('taskReferenceTone', () => {
	it('falls back to neutral for an unknown tone', () => {
		expect(taskReferenceTone({label: 'x', tone: 'success'})).toBe('success')
		expect(taskReferenceTone({label: 'x', tone: 'purple' as never})).toBe('neutral')
		expect(taskReferenceTone({label: 'x'})).toBe('neutral')
	})
})

describe('isWebUrl', () => {
	it('only accepts http and https', () => {
		expect(isWebUrl('https://example.com')).toBe(true)
		expect(isWebUrl('HTTP://example.com')).toBe(true)
		expect(isWebUrl('javascript:alert(1)')).toBe(false)
		expect(isWebUrl('data:text/html,x')).toBe(false)
	})
})
