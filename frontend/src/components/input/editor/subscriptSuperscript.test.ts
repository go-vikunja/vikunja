import {describe, it, expect, beforeEach} from 'vitest'
import {createPinia, setActivePinia} from 'pinia'
import {Editor} from '@tiptap/core'

import {createTestEditor} from './createTestEditor'

beforeEach(() => {
	setActivePinia(createPinia())
})

describe('Subscript and superscript support', () => {
	const pasteHtml = (editor: Editor, html: string, text: string) => {
		const event = new Event('paste', {bubbles: true, cancelable: true}) as ClipboardEvent
		Object.defineProperty(event, 'clipboardData', {
			value: {
				getData: (type: string) => {
					if (type === 'text/html') {
						return html
					}

					if (type === 'text/plain') {
						return text
					}

					return ''
				},
				items: [],
			},
		})

		editor.view.dom.dispatchEvent(event)
	}

	it('preserves subscript and superscript through the HTML round-trip', () => {
		const html = '<p>H<sub>2</sub>O and x<sup>2</sup></p>'
		const editor = createTestEditor(html)

		expect(editor.getHTML()).toBe(html)
	})

	it('preserves subscript and superscript when pasting clipboard html', () => {
		const html = '<p>H<sub>2</sub>O and x<sup>2</sup></p>'
		const editor = createTestEditor('<p></p>')
		editor.commands.focus('end')

		pasteHtml(editor, html, 'H2O and x2')

		expect(editor.getHTML()).toBe(html)
	})
})
