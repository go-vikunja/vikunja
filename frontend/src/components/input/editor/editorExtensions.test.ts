// @vitest-environment jsdom
// happy-dom doesn't parse svg tr/td as foreign elements.
import {describe, it, expect, afterEach, beforeEach, vi} from 'vitest'
import {createPinia, setActivePinia} from 'pinia'
import {nextTick, ref} from 'vue'
import {Editor} from '@tiptap/core'
import {createEditorExtensions, parseEditorHTML, type EditorExtensionDeps} from './editorExtensions'
import {queryClient} from '@/client/queryClient'
import {attachmentKeys} from '@/client/queries/attachments'

const {getBlobUrl} = vi.hoisted(() => ({getBlobUrl: vi.fn(async () => ({data: new Blob(['bytes'], {type: 'image/png'})}))}))

vi.mock('@/client/generated', () => ({taskAttachmentsDownload: getBlobUrl}))

const API_URL = 'http://localhost:3456'
window.API_URL = API_URL

const ATTACHMENT_URL = `${API_URL}/api/v2/tasks/5/attachments/9`

// Undestroyed views flush their DOM observer on a timer after the environment is gone.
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

	editor = new Editor({
		element: holder,
		extensions: createEditorExtensions(deps),
		content,
	})
	editors.push(editor)

	return {editor, holder}
}

async function settle() {
	await nextTick()
	await new Promise(resolve => setTimeout(resolve, 0))
	await nextTick()
}

beforeEach(() => {
	window.API_URL = API_URL
	URL.createObjectURL = vi.fn(blob => (blob as Blob & {testUrl?: string}).testUrl ?? 'blob:real-attachment')
	setActivePinia(createPinia())
	queryClient.removeQueries({queryKey: attachmentKeys.blobs})
	getBlobUrl.mockClear()
})

afterEach(() => {
	editors.splice(0).forEach(editor => editor.destroy())
	document.body.innerHTML = ''
})

describe('CustomImage attachment id', () => {
	it('keeps the placeholder for a non-image attachment', async () => {
		getBlobUrl.mockResolvedValueOnce({data: new Blob(['content'], {type: 'text/html'})})
		const {editor} = createEditor(`<p><img src="${ATTACHMENT_URL}"></p>`)
		await settle()
		expect(editor.view.dom.querySelector('img')!.getAttribute('src')).toBe('#')
		expect(URL.createObjectURL).not.toHaveBeenCalled()
	})

	it('resolves the blob url for a freshly inserted image', async () => {
		const {editor} = createEditor('<p>hi</p>')

		editor.chain().setImage({src: ATTACHMENT_URL}).run()
		await settle()

		const img = editor.view.dom.querySelector('img')!
		expect(img.getAttribute('data-src')).toBe(ATTACHMENT_URL)
		expect(img.id).toBe('tiptap-image-5-9')
		expect(img.src).toBe('blob:real-attachment')
	})

	it('resolves the blob url for a reloaded stored description', async () => {
		const stored = `<p><img src="#" data-src="${ATTACHMENT_URL}" id="tiptap-image-5-9"></p>`
		const {editor} = createEditor(stored)
		await settle()

		const img = editor.view.dom.querySelector('img')!
		expect(img.id).toBe('tiptap-image-5-9')
		expect(img.src).toBe('blob:real-attachment')
	})

	it('resolves the blob url for a legacy stored description without data-src', async () => {
		const {editor} = createEditor(`<p><img src="${ATTACHMENT_URL}"></p>`)
		await settle()

		const img = editor.view.dom.querySelector('img')!
		expect(img.id).toBe('tiptap-image-5-9')
		expect(img.src).toBe('blob:real-attachment')
	})

	it.each([
		`${API_URL}/api/v1/tasks/5/attachments/9`,
		`${API_URL}/tasks/5/attachments/9`,
	])('resolves the older stored src %s', async src => {
		const {editor} = createEditor(`<p><img src="${src}"></p>`)
		await settle()

		const img = editor.view.dom.querySelector('img')!
		expect(img.id).toBe('tiptap-image-5-9')
		expect(img.src).toBe('blob:real-attachment')
	})

	it('leaves an image on another host alone', async () => {
		const {editor} = createEditor('<p><img src="https://attacker.example/tasks/5/attachments/9"></p>')
		await settle()

		const img = editor.view.dom.querySelector('img')!
		expect(img.src).toBe('https://attacker.example/tasks/5/attachments/9')
		expect(getBlobUrl).not.toHaveBeenCalled()
	})

	it('does not let a planted id hijack another image\'s blob url', async () => {
		const stored = '<p><img src="https://attacker.example/x.png" id="tiptap-image-5-9">' +
			`<img src="#" data-src="${ATTACHMENT_URL}" id="tiptap-image-5-9"></p>`
		const {editor} = createEditor(stored)
		await settle()

		const [planted, real] = Array.from(editor.view.dom.querySelectorAll('img'))
		expect(planted.id).toBe('')
		expect(planted.src).toBe('https://attacker.example/x.png')
		expect(real.src).toBe('blob:real-attachment')
	})

	it('fetches the attachment once for two editors showing the same image', async () => {
		const stored = `<p><img src="#" data-src="${ATTACHMENT_URL}" id="tiptap-image-5-9"></p>`
		const first = createEditor(stored)
		const second = createEditor(stored)
		await settle()

		expect(first.editor.view.dom.querySelector('img')!.src).toBe('blob:real-attachment')
		expect(second.editor.view.dom.querySelector('img')!.src).toBe('blob:real-attachment')
		expect(getBlobUrl).toHaveBeenCalledTimes(1)
	})

	it('round trips the rendered html', async () => {
		const {editor} = createEditor(`<p><img src="${ATTACHMENT_URL}"></p>`)
		await settle()

		const html = editor.getHTML()
		expect(html).toContain(`data-src="${ATTACHMENT_URL}"`)
		expect(html).toContain('id="tiptap-image-5-9"')

		const reloaded = createEditor(html)
		await settle()
		expect(reloaded.editor.view.dom.querySelector('img')!.src).toBe('blob:real-attachment')
	})
})

describe('CustomTableCell backgroundColor', () => {
	const cell = (color: string) => `<table><tbody><tr><td data-background-color="${color}">x</td></tr></tbody></table>`

	it.each([
		'#fff',
		'#a1b2c3',
		'#a1b2c3d4',
		'rgb(1, 2, 3)',
		'rgba(1, 2, 3, 0.5)',
		'red',
	])('keeps %s', color => {
		const {editor} = createEditor(cell(color))

		const td = editor.view.dom.querySelector('td')!
		expect(td.getAttribute('data-background-color')).toBe(color)
		expect(td.style.backgroundColor).not.toBe('')
		expect(editor.getHTML()).toContain(`data-background-color="${color}"`)
	})

	it.each([
		'red;position:fixed;top:0;left:0;width:100vw;height:100vh;z-index:9999',
		'url(https://attacker.example/x.png)',
		'red !important',
		'expression(alert(1))',
	])('drops %s', color => {
		const {editor} = createEditor(cell(color))

		const td = editor.view.dom.querySelector('td')!
		expect(td.hasAttribute('data-background-color')).toBe(false)
		expect(td.getAttribute('style') ?? '').not.toContain('position')
		expect(editor.getHTML()).not.toContain('data-background-color')
	})

	it('drops an unsafe value set programmatically', () => {
		const {editor} = createEditor(cell('red'))

		editor.chain().setTextSelection(3).setCellAttribute('backgroundColor', 'red;position:fixed').run()

		expect(editor.getHTML()).not.toContain('position')
		expect(editor.view.dom.querySelector('td')!.getAttribute('style') ?? '').not.toContain('position')
	})
})

describe('table cell spans', () => {
	function spans(html: string) {
		const {editor} = createEditor(html)
		const attrs: {colspan: number, rowspan: number}[] = []
		editor.state.doc.descendants(node => {
			if (node.type.name === 'tableCell' || node.type.name === 'tableHeader') {
				attrs.push({colspan: node.attrs.colspan, rowspan: node.attrs.rowspan})
			}
		})
		return attrs
	}

	function firstColspanPerTable(editor: Editor) {
		const colspans: number[] = []
		editor.state.doc.descendants(node => {
			if (node.type.name === 'table') {
				colspans.push(node.firstChild!.firstChild!.attrs.colspan)
			}
		})
		return colspans
	}

	it('keeps a normal span', () => {
		expect(spans('<table><tr><td colspan="2" rowspan="3">x</td></tr></table>'))
			.toEqual([{colspan: 2, rowspan: 3}])
	})

	it('keeps tables within the cell budget and drops the grid of later ones', () => {
		// 6000 implied cells each, the second overruns the remaining budget
		const table = `<table><tr>${'<td colspan="100">x</td>'.repeat(30)}</tr></table>`
		const {editor} = createEditor('')
		editor.commands.setContent(parseEditorHTML(editor, table + table))

		expect(firstColspanPerTable(editor)).toEqual([100])
	})

	it.each([
		['a rowspan', '<table><tr><td rowspan="100000000">x</td></tr></table>'],
		['svg table parts', '<svg><tr><td colspan="20000">x</td></tr></svg>'],
	])('drops the grid implied by %s', (_name, html) => {
		const {editor} = createEditor('')
		editor.commands.setContent(parseEditorHTML(editor, html))

		expect(firstColspanPerTable(editor)).toEqual([])
		expect(editor.getText()).toContain('x')
	})
})

describe('markdown link input rule', () => {
	function type(editor: Editor, text: string) {
		for (const char of text) {
			const {from, to} = editor.state.selection
			const handled = editor.view.someProp('handleTextInput', f => f(editor.view, from, to, char, () => editor.state.tr.insertText(char, from, to)))
			if (!handled) {
				editor.view.dispatch(editor.state.tr.insertText(char, from, to))
			}
		}
	}

	it('turns typed [text](url) into a link', () => {
		const {editor} = createEditor('')
		editor.commands.focus()
		type(editor, 'see [example link](https://example.org)')

		expect(editor.getHTML()).toContain('<a')
		expect(editor.getHTML()).toContain('href="https://example.org"')
		expect(editor.getText()).toBe('see example link')
	})

	it('leaves a disallowed protocol as text', () => {
		const {editor} = createEditor('')
		editor.commands.focus()
		type(editor, '[x](javascript:alert(1))')

		expect(editor.getHTML()).not.toContain('<a')
	})
})

describe('bare web links in preview', () => {
	it('displays links without adding them to the editor document', () => {
		const source = [
			'<p>Read https://example.org/docs and https://example.org/a_(b)?x=1&amp;y=2.</p>',
			'<p>[Literal](https://example.org/literal)</p>',
			'<p><a href="https://example.org/named">Named</a> <code>https://example.org/inline-code</code></p>',
			'<pre><code>https://example.org/code-block</code></pre>',
			'<p>ftp://example.org/file www.example.org user@example.org</p>',
		].join('')
		const {editor, holder} = createEditor('')
		editor.chain().setMeta('preventAutolink', true).setContent(parseEditorHTML(editor, source)).run()
		const stored = editor.getHTML()
		const hrefs = () => [...holder.querySelectorAll('a')].map(link => link.getAttribute('href'))

		editor.setEditable(false, false)
		expect(hrefs()).toEqual(['https://example.org/docs', 'https://example.org/a_(b)?x=1&y=2', 'https://example.org/named'])
		expect(holder.querySelector('p')?.innerHTML).toContain('</a>.')
		expect(editor.getHTML()).toBe(stored)
		expect(stored).toContain('<p>Read https://example.org/docs and https://example.org/a_(b)?x=1&amp;y=2.</p>')

		editor.setEditable(true, false)
		expect(hrefs()).toEqual(['https://example.org/named'])
		expect(editor.getHTML()).toBe(stored)

		editor.chain().setMeta('preventAutolink', true).setContent(parseEditorHTML(editor, stored)).run()
		editor.setEditable(false, false)
		expect(hrefs()).toEqual(['https://example.org/docs', 'https://example.org/a_(b)?x=1&y=2', 'https://example.org/named'])
		expect(editor.getHTML()).toBe(stored)
	})
})
