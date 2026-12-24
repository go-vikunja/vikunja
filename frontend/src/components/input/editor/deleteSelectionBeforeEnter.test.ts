import {describe, it, expect, afterEach, beforeEach} from 'vitest'
import {createPinia, setActivePinia} from 'pinia'
import {Editor} from '@tiptap/core'
import {TextSelection} from '@tiptap/pm/state'

import {createTestEditor} from './createTestEditor'

window.API_URL = 'http://localhost:3456'

function select(editor: Editor, from: number, to: number) {
	editor.view.dispatch(editor.state.tr.setSelection(
		TextSelection.create(editor.state.doc, from, to),
	))
}

function pressEnter(editor: Editor) {
	editor.view.someProp('handleKeyDown', handler => handler(
		editor.view,
		new KeyboardEvent('keydown', {key: 'Enter', keyCode: 13}),
	))
}

function nodeTypes(editor: Editor) {
	return editor.state.doc.content.content.map(node => node.type.name)
}

beforeEach(() => {
	setActivePinia(createPinia())
})

afterEach(() => {
	document.body.innerHTML = ''
})

describe('Enter on a selection that starts at the beginning of a block', () => {
	it('does not throw when the selection ends in another paragraph', () => {
		const editor = createTestEditor('<p>abc</p><p>def</p>')
		// From the start of "abc" to the start of "def".
		select(editor, 1, 6)

		expect(() => pressEnter(editor)).not.toThrow()

		expect(nodeTypes(editor)).toEqual(['paragraph', 'paragraph'])
		expect(editor.getText()).toBe('\n\ndef')
	})

	it('does not throw when the selection ends inside a list', () => {
		const editor = createTestEditor('<p>abc</p><ul><li>def</li></ul>')
		// From the start of "abc" to the start of "def".
		select(editor, 1, 8)

		expect(() => pressEnter(editor)).not.toThrow()

		expect(editor.getText()).toContain('def')
	})

	it('leaves a selection inside a single block to the regular split', () => {
		const editor = createTestEditor('<p>abcdef</p>')
		select(editor, 2, 4)

		pressEnter(editor)

		expect(nodeTypes(editor)).toEqual(['paragraph', 'paragraph'])
		expect(editor.getText()).toBe('a\n\ndef')
	})
})
