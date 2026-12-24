import {afterEach, beforeEach, describe, it, expect, vi} from 'vitest'
import {defineComponent, h} from 'vue'
import {flushPromises} from '@vue/test-utils'
import {Editor, Extension} from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'
import {PluginKey} from '@tiptap/pm/state'
import Suggestion from '@tiptap/suggestion'

import {suggestionPopup} from './suggestionPopup'

const onKeyDown = vi.fn(() => true)

const List = defineComponent({
	props: {
		items: {type: Array<string>, required: true},
		command: {type: Function, required: true},
	},
	setup(props, {expose}) {
		expose({onKeyDown})
		return () => h('ul', {class: 'list'}, props.items.join())
	},
})

describe('suggestionPopup', () => {
	let editor: Editor

	function createEditor(container: HTMLElement, items: () => string[] | Promise<string[]> = () => ['one']) {
		editor = new Editor({
			element: container.appendChild(document.createElement('div')),
			extensions: [
				StarterKit,
				Extension.create({
					addProseMirrorPlugins() {
						return [Suggestion({
							...suggestionPopup(List),
							editor: this.editor,
							pluginKey: new PluginKey('test'),
							items,
						})]
					},
				}),
			],
		})
	}

	async function type(text: string) {
		editor.commands.insertContent(text)
		await flushPromises()
	}

	const lists = () => Array.from(document.querySelectorAll<HTMLElement>('.list'))

	beforeEach(() => {
		document.body.innerHTML = ''
		onKeyDown.mockClear()
	})

	afterEach(() => editor?.destroy())

	it('shows the current items next to the text and removes them on exit', async () => {
		let items = ['one']
		createEditor(document.body, () => items)

		await type('@')
		expect(lists().map(list => list.textContent)).toEqual(['one'])
		expect(lists()[0].parentElement).toBe(document.body)

		items = ['two', 'three']
		await type('t')
		expect(lists().map(list => list.textContent)).toEqual(['two,three'])

		await type(' ')
		expect(lists()).toEqual([])
	})

	it('opens inside an open dialog', async () => {
		const dialog = document.body.appendChild(document.createElement('dialog'))
		dialog.setAttribute('open', '')
		createEditor(dialog)

		await type('@')

		expect(lists()[0].parentElement).toBe(dialog)
	})

	it('hands keys to the list only while it is open', async () => {
		createEditor(document.body)
		const press = () => editor.view.someProp('handleKeyDown', handle => handle(
			editor.view,
			new KeyboardEvent('keydown', {key: 'ArrowDown'}),
		) || undefined)

		press()
		expect(onKeyDown).not.toHaveBeenCalled()

		await type('@')
		expect(press()).toBe(true)
		expect(onKeyDown).toHaveBeenCalledOnce()
	})

	it('survives an exit without a start', () => {
		expect(() => suggestionPopup(List).render().onExit()).not.toThrow()
	})
})
