import {Extension} from '@tiptap/core'
import type {Node} from '@tiptap/pm/model'
import {Plugin} from '@tiptap/pm/state'
import {Decoration, DecorationSet} from '@tiptap/pm/view'
import {Lexer} from 'marked'

import {LINK_HTML_ATTRIBUTES} from './taskLink'

const webUrl = /^https?:\/\//i
const containsWebUrl = /https?:\/\//i

function decorateWebLinks(doc: Node) {
	const decorations: Decoration[] = []
	doc.descendants((node, pos) => {
		if (node.type.spec.code || node.isAtom && !node.isText) {
			return false
		}
		if (!node.text || !containsWebUrl.test(node.text) || node.marks.some(mark => mark.type.name === 'link' || mark.type.spec.code)) {
			return
		}

		let start = pos
		for (const token of Lexer.lexInline(node.text, {gfm: true})) {
			const end = start + token.raw.length
			if (token.type === 'link' && token.autolink && webUrl.test(token.raw) && webUrl.test(token.href)) {
				decorations.push(Decoration.inline(start, end, {
					nodeName: 'a',
					href: token.href,
					...LINK_HTML_ATTRIBUTES,
				}))
			}
			start = end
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
