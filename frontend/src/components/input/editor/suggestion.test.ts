import {describe, it, expect} from 'vitest'
import {Editor} from '@tiptap/core'
import StarterKit from '@tiptap/starter-kit'
import {TaskList} from '@tiptap/extension-list'

import {TaskItemWithId} from './taskItemWithId'
import suggestionSetup from './suggestion'

describe('slash commands', () => {
	it.each([
		['text', '<p></p>'],
		['heading1', '<h1></h1>'],
		['heading2', '<h2></h2>'],
		['heading3', '<h3></h3>'],
		['bulletList', '<ul><li><p></p></li></ul>'],
		['orderedList', '<ol><li><p></p></li></ol>'],
		['taskList', '<ul data-type="taskList">'],
		['quote', '<blockquote><p></p></blockquote>'],
		['code', '<pre><code></code></pre>'],
		['image', '<p></p>'],
		['horizontalRule', '<hr>'],
	])('replaces the typed command with %s', (name, html) => {
		const editor = new Editor({
			extensions: [StarterKit, TaskList, TaskItemWithId],
			content: '<p>/</p>',
		})
		const item = suggestionSetup(key => key)
			.items({query: ''})
			.find(({title}) => title === `input.editor.${name}`)!

		item.command({editor, range: {from: 1, to: 2}})

		expect(editor.getHTML()).toContain(html)
		editor.destroy()
	})
})
