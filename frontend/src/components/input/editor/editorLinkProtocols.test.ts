import {afterEach, beforeEach, describe, expect, it} from 'vitest'
import {createPinia, setActivePinia} from 'pinia'
import {ref} from 'vue'
import {Editor} from '@tiptap/core'

import {createEditorExtensions, getAdditionalLinkProtocols, type EditorExtensionDeps} from './editorExtensions'

const CODEX_URL = 'codex://threads/01234567-89ab-4cde-8fab-0123456789ab'
const defaults = ['ftp', 'git', 'obsidian', 'notion', 'message']

const deps: EditorExtensionDeps = {
	t: key => key,
	isEditing: ref(true),
	isEditEnabled: () => true,
	placeholder: '',
	contentHasChanged: ref(false),
	bubbleSave: () => {},
	getEditor: () => undefined,
	uploadCallback: undefined,
	uploadAndInsertFiles: () => {},
}

const editors: Editor[] = []

function createEditor(content: string, editable = true) {
	const editor = new Editor({extensions: createEditorExtensions(deps), content, editable})
	editors.push(editor)
	return editor
}

beforeEach(() => {
	setActivePinia(createPinia())
	delete window.ADDITIONAL_LINK_PROTOCOLS
})

afterEach(() => {
	for (const editor of editors.splice(0)) {
		editor.destroy()
	}
	delete window.ADDITIONAL_LINK_PROTOCOLS
})

describe('configured editor link protocols', () => {
	it('keeps the existing defaults when not configured', () => {
		expect(getAdditionalLinkProtocols(undefined)).toEqual(defaults)
		expect(getAdditionalLinkProtocols(null)).toEqual(defaults)
		expect(getAdditionalLinkProtocols('codex')).toEqual(defaults)
	})

	it('normalizes names, removes duplicates and rejects malformed schemes', () => {
		expect(getAdditionalLinkProtocols([
			'Codex', 'codex', 'vscode', 'git', 'file', 'custom-app',
			'codex://', '.*', 'co.dex', 'co+dex', 'bad|scheme', ' codex',
			'bad\n', 'custom-', 'custom--app', '3rd', null, 42, true,
		])).toEqual([...defaults, 'codex', 'vscode', 'file', 'custom-app'])
	})

	it('does not preserve a Codex href by default', () => {
		const editor = createEditor(`<p><a href="${CODEX_URL}">Codex</a></p>`)
		expect(editor.getHTML()).not.toContain(`href="${CODEX_URL}"`)
		editor.commands.selectAll()
		expect(editor.commands.setLink({href: CODEX_URL})).toBe(false)
	})

	it('creates and preserves a configured Codex link through HTML round trips', () => {
		window.ADDITIONAL_LINK_PROTOCOLS = ['codex']
		const editor = createEditor('<p>Codex</p>')
		editor.commands.setTextSelection({from: 1, to: 6})
		expect(editor.commands.setLink({href: CODEX_URL})).toBe(true)
		const html = editor.getHTML()
		expect(html).toContain(`href="${CODEX_URL}"`)
		const preview = createEditor(html, false)
		expect(preview.view.dom.querySelector('a')?.getAttribute('href')).toBe(CODEX_URL)
		expect(preview.getHTML()).toContain(`href="${CODEX_URL}"`)
	})

	it('pastes a configured link and drops unsupported HTML attributes', () => {
		window.ADDITIONAL_LINK_PROTOCOLS = ['codex']
		const editor = createEditor('<p></p>')
		editor.view.pasteHTML(`<p><a href="${CODEX_URL}" onclick="ignored()" ping="https://example.com">Codex</a></p>`)
		const link = editor.view.dom.querySelector('a')
		expect(link?.getAttribute('href')).toBe(CODEX_URL)
		expect(link?.getAttributeNames()).not.toContain('onclick')
		expect(link?.getAttributeNames()).not.toContain('ping')
	})

	it('recognizes a configured URL pasted over selected text', async () => {
		window.ADDITIONAL_LINK_PROTOCOLS = ['codex']
		const editor = createEditor('<p>Codex</p>')
		await new Promise<void>(resolve => editor.on('create', () => resolve()))
		editor.commands.setTextSelection({from: 1, to: 6})
		editor.view.pasteText(CODEX_URL)
		expect(editor.view.dom.querySelector('a')?.getAttribute('href')).toBe(CODEX_URL)
		expect(editor.getText()).toBe('Codex')
	})

	it.each(['https://example.com', 'http://example.com', 'ftp://example.com', 'git://example.com', 'obsidian://open', 'notion://open', 'message://example'])('keeps %s available by default', href => {
		const editor = createEditor('<p>Link</p>')
		editor.commands.setTextSelection({from: 1, to: 5})
		expect(editor.commands.setLink({href})).toBe(true)
		const preview = createEditor(editor.getHTML(), false)
		expect(preview.view.dom.querySelector('a')?.getAttribute('href')).toBe(href)
	})

	it('does not enable unconfigured active-content schemes', () => {
		window.ADDITIONAL_LINK_PROTOCOLS = ['codex']
		const editor = createEditor('<p><a href="javascript://example">Unsafe</a></p>')
		expect(editor.getHTML()).not.toContain('href="javascript:')
	})

	it('requires opt-in for schemes containing digits', () => {
		const href = 'custom2://example.com'
		const html = `<p><a href="${href}">Custom</a></p>`
		expect(createEditor(html, false).view.dom.querySelector('a')).toBeNull()

		window.ADDITIONAL_LINK_PROTOCOLS = ['custom2']
		expect(createEditor(html, false).view.dom.querySelector('a')?.getAttribute('href')).toBe(href)
	})
})
