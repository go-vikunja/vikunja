import {ref} from 'vue'
import {Editor} from '@tiptap/core'
import {onTestFinished} from 'vitest'

import {createEditorExtensions, type EditorExtensionDeps} from './editorExtensions'

export function createTestEditor(content = '') {
	const holder = document.body.appendChild(document.createElement('div'))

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

	const editor: Editor = new Editor({
		element: holder,
		extensions: createEditorExtensions(deps),
		content,
	})

	// Undestroyed views flush their DOM observer on a timer after the environment is gone.
	onTestFinished(() => {
		editor.destroy()
		holder.remove()
	})

	return editor
}
