import {Extension} from '@tiptap/core'
import type {Node} from '@tiptap/pm/model'
import {Plugin} from '@tiptap/pm/state'
import {Decoration, DecorationSet} from '@tiptap/pm/view'
import {find} from 'linkifyjs'

import {LINK_HTML_ATTRIBUTES} from './taskLink'

const webUrl = /^https?:\/\//i

function decorateWebLinks(doc: Node) {
	const decorations: Decoration[] = []
	doc.descendants((node, pos) => {
		if (node.type.spec.code || node.isAtom && !node.isText) {
			return false
		}
		if (!node.isText || node.marks.some(mark => mark.type.name === 'link' || mark.type.spec.code)) {
			return
		}

		for (const {start, end, value, href} of find(node.text ?? '', 'url')) {
			if (webUrl.test(value) && webUrl.test(href)) {
				decorations.push(Decoration.inline(pos + start, pos + end, {
					nodeName: 'a',
					href,
					...LINK_HTML_ATTRIBUTES,
				}))
			}
		}
	})
	return DecorationSet.create(doc, decorations)
}

export const PreviewWebLinks = Extension.create({
	name: 'previewWebLinks',

	addProseMirrorPlugins() {
		const editor = this.editor
		const cache = new WeakMap<Node, DecorationSet>()
		return [
			new Plugin({
				props: {
					decorations({doc}) {
						if (editor.isEditable) {
							return null
						}

						const cached = cache.get(doc)
						if (cached) {
							return cached
						}

						const decorations = decorateWebLinks(doc)
						cache.set(doc, decorations)
						return decorations
					},
				},
			}),
		]
	},
})
