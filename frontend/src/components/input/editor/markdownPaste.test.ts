import {describe, it, expect, afterEach, beforeEach} from 'vitest'
import {createPinia, setActivePinia} from 'pinia'
import {ref} from 'vue'
import {Editor} from '@tiptap/core'
import {Slice} from '@tiptap/pm/model'
import {TextSelection} from '@tiptap/pm/state'

import {createEditorExtensions, type EditorExtensionDeps} from './editorExtensions'

window.API_URL = 'http://localhost:3456'

const editors: Editor[] = []

function createEditor(content: string) {
	const holder = document.createElement('div')
	document.body.appendChild(holder)

	let editor: Editor
	const deps: EditorExtensionDeps = {
		t: key => key,
		isEditing: ref(true),
		isEditEnabled: () => true,
		placeholder: '',
		contentHasChanged: ref(false),
		bubbleSave: () => {},
		getEditor: () => editor,
		uploadCallback: undefined,
		uploadAndInsertFiles: () => {},
	}

	editor = new Editor({element: holder, extensions: createEditorExtensions(deps), content})
	editors.push(editor)

	return editor
}

function paste(editor: Editor, text: string, html = '') {
	const event = {
		clipboardData: {
			items: [],
			getData: (type: string) => {
				if (type === 'text/plain') {
					return text
				}
				return type === 'text/html' ? html : ''
			},
		},
	} as unknown as ClipboardEvent

	return editor.view.someProp('handlePaste', handler => handler(editor.view, event, Slice.empty))
}

beforeEach(() => {
	setActivePinia(createPinia())
})

afterEach(() => {
	editors.splice(0).forEach(editor => editor.destroy())
	document.body.innerHTML = ''
})

describe('pasting markdown', () => {
	// list items the markdown parser leaves without a paragraph, see FRONTEND-OSS-2JY
	it.each([
		['an empty list item', '- ', '<ul><li><p></p></li></ul>'],
		['an empty list item after a paragraph', 'foo\n\n- \n', '<p>foo</p><ul><li><p></p></li></ul>'],
		['a list item starting with a nested list', '- \n  - x', '<ul><li><p></p><ul><li><p>x</p></li></ul></li></ul>'],
		['a list item starting with a heading', '- foo\n  - \n', '<ul><li><p></p><h2>foo</h2></li></ul>'],
	])('inserts %s', (_name, text, expected) => {
		const editor = createEditor('<p></p>')

		expect(() => paste(editor, text)).not.toThrow()
		expect(() => editor.state.doc.check()).not.toThrow()
		expect(editor.getHTML()).toContain(expected)
	})

	it('converts markdown to nodes', () => {
		const editor = createEditor('<p></p>')

		paste(editor, '# Heading\n\ntext with *em*\n\n- a\n- b\n')

		expect(editor.getHTML()).toBe('<h1>Heading</h1><p>text with <em>em</em></p><ul><li><p>a</p></li><li><p>b</p></li></ul><p></p>')
	})

	it('inserts markdown at the cursor', () => {
		const editor = createEditor('<p>hello world</p>')
		editor.view.dispatch(editor.state.tr.setSelection(TextSelection.create(editor.state.doc, 7)))

		paste(editor, '- a\n- b\n')

		expect(editor.getHTML()).toBe('<p>hello </p><ul><li><p>a</p></li><li><p>b</p></li></ul><p>world</p>')
	})
})

// Pasting rich text whose plain text happens to contain markdown characters used to
// throw the formatting away, see #4019.
describe('pasting html alongside markdown characters', () => {
	it.each([
		['a link', '<meta charset="utf-8"><p>see <a href="https://vikunja.io">the docs</a> - now</p>'],
		['bold text', '<b>bold</b> text - here'],
		['a list', '<ul><li>a - b</li></ul>'],
	])('leaves %s to the clipboard parser', (_name, html) => {
		const editor = createEditor('<p></p>')

		expect(paste(editor, 'text - with markdown chars', html)).toBeFalsy()
	})

	it.each([
		['plain span soup from a code editor', '<div style="color: #d4d4d4"><span># Heading</span></div>'],
		['no html at all', ''],
	])('still converts markdown when the clipboard holds %s', (_name, html) => {
		const editor = createEditor('<p></p>')

		paste(editor, '# Heading\n', html)

		expect(editor.getHTML()).toContain('<h1>Heading</h1>')
	})
})

describe('pasting markdown with tables', () => {
	it('drops the grid of a table whose spans imply too many cells', () => {
		const editor = createEditor('<p></p>')

		paste(editor, '# Heading\n\n<table><tr><td colspan="100000000">x</td></tr></table>\n')

		expect(editor.getHTML()).not.toContain('<table')
		expect(editor.getText()).toContain('x')
	})
})
