import {afterEach, describe, it, expect, vi} from 'vitest'
import {createApp} from 'vue'
import {flushPromises} from '@vue/test-utils'
import {Editor} from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'

import {i18n} from '@/i18n'
import {EmojiExtension} from './emojiExtension'

vi.mock('./emojiData', () => ({
	loadEmojis: async () => [],
	filterEmojis: () => [{emoji: '😄', shortcode: 'smile', annotation: 'smiling face', tags: []}],
}))

describe('emoji suggestions', () => {
	let editor: Editor

	afterEach(() => editor.destroy())

	it('shows the popup only while there is a query', async () => {
		editor = new Editor({
			element: document.body.appendChild(document.createElement('div')),
			extensions: [StarterKit, EmojiExtension],
		})
		editor.appContext = createApp({}).use(i18n)._context

		const popupAfter = async (change: () => void) => {
			change()
			await flushPromises()
			return document.querySelector('.emoji-items') !== null
		}

		expect(await popupAfter(() => editor.commands.insertContent(':'))).toBe(false)
		expect(await popupAfter(() => editor.commands.insertContent('s'))).toBe(true)
		expect(await popupAfter(() => editor.commands.deleteRange({from: 2, to: 3}))).toBe(false)
	})
})
