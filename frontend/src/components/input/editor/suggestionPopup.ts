import type {Component} from 'vue'
import {shift} from '@floating-ui/dom'
import {VueRenderer} from '@tiptap/vue-3'
import type {SuggestionKeyDownProps, SuggestionProps} from '@tiptap/suggestion'

import {getPopupContainer} from './popupContainer'

export function suggestionPopup(list: Component) {
	return {
		offset: {mainAxis: 8},
		floatingUi: {middleware: [shift({padding: 8})]},

		render: () => {
			// tiptap recreates the plugin view while a suggestion is active, so onUpdate
			// and onExit can run without a matching onStart.
			let renderer: VueRenderer | null = null
			let unmount: (() => void) | null = null

			function close() {
				unmount?.()
				unmount = null
				renderer?.destroy()
				renderer = null
			}

			function show({editor, items, command, loading, mount}: SuggestionProps) {
				if (loading) {
					// Keep the last result, but don't accept rows of the previous query.
					renderer?.updateProps({command: () => {}})
					return
				}

				close()

				renderer = new VueRenderer(list, {editor, props: {items, command}})
				const element = renderer.element as HTMLElement | null
				if (element === null) {
					return
				}
				Object.assign(element.style, {
					position: 'absolute',
					top: '0',
					left: '0',
					zIndex: '4700',
					maxWidth: 'calc(100vw - 1rem)',
				})
				getPopupContainer(editor).append(element)
				unmount = mount(element)
			}

			return {
				onStart: show,
				onUpdate: show,
				onKeyDown: (props: SuggestionKeyDownProps): boolean => renderer?.ref?.onKeyDown(props) ?? false,
				onExit: close,
			}
		},
	}
}
