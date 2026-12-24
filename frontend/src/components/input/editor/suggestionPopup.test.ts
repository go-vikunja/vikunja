import {afterEach, beforeEach, describe, it, expect, vi} from 'vitest'
import {defineComponent, h} from 'vue'
import {flushPromises} from '@vue/test-utils'
import {Editor, Extension} from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'
import {PluginKey} from '@tiptap/pm/state'
import Suggestion from '@tiptap/suggestion'

import {suggestionPopup} from './suggestionPopup'

const onKeyDown = vi.fn(() => true)
const accept = vi.fn()

const List = defineComponent({
	props: {
		items: {type: Array<string>, required: true},
		command: {type: Function, required: true},
		loading: Boolean,
	},
	setup(props, {expose}) {
		expose({onKeyDown})
		return () => h('ul', {
			class: ['list', {loading: props.loading}],
			onClick: () => props.command(props.items[0]),
		}, props.items.join())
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
							command: ({range, props}) => accept(props, range),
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
	const texts = () => lists().map(list => list.textContent)

	beforeEach(() => {
		document.body.innerHTML = ''
		onKeyDown.mockClear()
		accept.mockClear()
	})

	afterEach(() => editor?.destroy())

	it('shows the current items next to the text and removes them on exit', async () => {
		let items = ['one']
		createEditor(document.body, () => items)

		await type('@')
		expect(texts()).toEqual(['one'])
		expect(lists()[0].parentElement).toBe(document.body)

		items = ['two', 'three']
		await type('t')
		expect(texts()).toEqual(['two,three'])

		await type(' ')
		expect(lists()).toEqual([])
	})

	it('keeps the last result while searching', async () => {
		let search = Promise.withResolvers<string[]>()
		createEditor(document.body, () => search.promise)

		await type('@')
		expect(texts()).toEqual([])

		search.resolve(['one'])
		await flushPromises()
		expect(texts()).toEqual(['one'])
		expect(lists()[0].classList).not.toContain('loading')

		search = Promise.withResolvers()
		await type('t')
		expect(texts()).toEqual(['one'])
		expect(lists()[0].classList).toContain('loading')
		lists()[0].click()
		expect(accept).toHaveBeenCalledExactlyOnceWith('one', {from: 1, to: 3})

		search.resolve(['two'])
		await flushPromises()
		expect(texts()).toEqual(['two'])
		expect(lists()[0].classList).not.toContain('loading')
	})

	it('closes on a click outside', async () => {
		createEditor(document.body)
		await type('@')

		lists()[0].dispatchEvent(new PointerEvent('pointerdown', {bubbles: true}))
		expect(texts()).toEqual(['one'])

		document.body.dispatchEvent(new PointerEvent('pointerdown', {bubbles: true}))
		expect(texts()).toEqual([])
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
