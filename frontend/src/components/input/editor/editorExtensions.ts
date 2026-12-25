import {nextTick, toValue, type MaybeRefOrGetter, type Ref} from 'vue'

import StarterKit from '@tiptap/starter-kit'
import {Extension, mergeAttributes, type Editor, type Extensions} from '@tiptap/core'
import {Plugin, PluginKey} from '@tiptap/pm/state'
import {DOMParser as ProseMirrorDOMParser, type Node as ProseMirrorNode} from '@tiptap/pm/model'
import {marked} from 'marked'

import Link from '@tiptap/extension-link'
import CodeBlockLowlight from '@tiptap/extension-code-block-lowlight'
import {VueNodeViewRenderer} from '@tiptap/vue-3'
import {Table, TableRow, TableCell, TableHeader} from '@tiptap/extension-table'
import Typography from '@tiptap/extension-typography'
import Image from '@tiptap/extension-image'
import Subscript from '@tiptap/extension-subscript'
import Superscript from '@tiptap/extension-superscript'
import Underline from '@tiptap/extension-underline'
import {Placeholder} from '@tiptap/extensions'
import HardBreak from '@tiptap/extension-hard-break'

import {TaskList} from '@tiptap/extension-list'
import {TaskItemWithId} from './taskItemWithId'
import {ListKeymapWithJoin} from './listKeymapWithJoin'
import {DeleteSelectionBeforeEnter} from './deleteSelectionBeforeEnter'
import {BlockquoteWithCommentId} from './blockquoteWithCommentId'
import {TaskLink, LINK_HTML_ATTRIBUTES} from './taskLink'
import {createClipboardParser, fillRequiredContent, repairSliceContent} from './contentRepair'
import {htmlHasFormatting} from './clipboardHtml'
import {parseSpan, tableLimitedElementFromString} from './tableBudget'
import {PreviewWebLinks} from './previewWebLinks'
import {serializeClipboardText} from './clipboardText'
import CodeBlockView from './CodeBlockView.vue'

import Commands from './commands'
import suggestionSetup from './suggestion'
import {EmojiExtension} from './emoji/emojiExtension'

import {common, createLowlight} from 'lowlight'

import type {UploadCallback} from './types'
import type {Task as ITask} from '@/client/generated'
import type {TaskAttachment as IAttachment} from '@/client/generated'
import {fetchAttachmentImageUrl, releaseAttachmentUrl} from '@/helpers/attachments'
import {getApiRootUrl} from '@/helpers/apiUrl'
import {getConfiguredLinkProtocols} from '@/helpers/linkProtocols'

const lowlight = createLowlight(common)

type ImageNodeKey = `${ITask['id']}-${IAttachment['id']}`

// stored srcs predate the v2 flip, so the version segment is matched, not compared
const ATTACHMENT_URL = /^(.*?)(?:\/api\/v[12])?\/tasks\/(\d+)\/attachments\/(\d+)$/

interface AttachmentRef {
	taskId: number
	attachmentId: number
}

function parseAttachmentUrl(url: unknown): AttachmentRef | null {
	if (typeof url !== 'string') {
		return null
	}

	const match = ATTACHMENT_URL.exec(url)
	if (match === null) {
		return null
	}

	if (match[1] !== getApiRootUrl()) {
		return null
	}

	return {
		taskId: Number(match[2]),
		attachmentId: Number(match[3]),
	}
}

export interface EditorExtensionDeps {
	t: (key: string) => string
	isEditing: Ref<boolean>
	isEditEnabled: () => boolean
	placeholder: MaybeRefOrGetter<string>
	contentHasChanged: Ref<boolean>
	bubbleSave: () => void
	getEditor: () => Editor | undefined
	uploadCallback: MaybeRefOrGetter<UploadCallback | undefined>
	uploadAndInsertFiles: (files: File[] | FileList) => void
}

// the value lands in a style attribute, anything beyond a plain color allows CSS injection
const SAFE_CSS_COLOR = /^(#[0-9a-f]{3,4}|#[0-9a-f]{6}|#[0-9a-f]{8}|rgba?\([\d\s.,%]+\)|[a-z]+)$/i

function safeCssColor(value: unknown): string | null {
	return typeof value === 'string' && SAFE_CSS_COLOR.test(value.trim()) ? value.trim() : null
}

function spanAttribute(name: 'colspan' | 'rowspan') {
	return {
		default: 1,
		parseHTML: (element: HTMLElement) => parseSpan(element, name),
	}
}

export function parseEditorHTML(editor: Editor, html: string): ProseMirrorNode {
	return ProseMirrorDOMParser.fromSchema(editor.schema).parse(tableLimitedElementFromString(html), editor.options.parseOptions)
}

const CustomTableHeader = TableHeader.extend({
	addAttributes() {
		return {
			...this.parent?.(),
			colspan: spanAttribute('colspan'),
			rowspan: spanAttribute('rowspan'),
		}
	},
})

const CustomTableCell = TableCell.extend({
	addAttributes() {
		return {
			// extend the existing attributes …
			...this.parent?.(),
			colspan: spanAttribute('colspan'),
			rowspan: spanAttribute('rowspan'),

			// and add a new one …
			backgroundColor: {
				default: null,
				parseHTML: (element: HTMLElement) => safeCssColor(element.getAttribute('data-background-color')),
				renderHTML: (attributes) => {
					const color = safeCssColor(attributes.backgroundColor)
					if (color === null) {
						return {}
					}
					return {
						'data-background-color': color,
						style: `background-color: ${color}`,
					}
				},
			},
		}
	},
})

// prevent links from extending after space
const NonInclusiveLink = Link.extend({
	addAttributes() {
		return {
			...this.parent?.(),
			rel: {
				default: LINK_HTML_ATTRIBUTES.rel,
				parseHTML: () => LINK_HTML_ATTRIBUTES.rel,
				renderHTML: () => ({rel: LINK_HTML_ATTRIBUTES.rel}),
			},
		}
	},
	inclusive() {
		return false
	},
})

const defaultAdditionalLinkProtocols = [
	'ftp',
	'git',
	'obsidian',
	'notion',
	'message',
]

export function getAdditionalLinkProtocols(configured: unknown): string[] {
	return [...new Set([...defaultAdditionalLinkProtocols, ...getConfiguredLinkProtocols(configured)])]
}

export function createEditorExtensions(deps: EditorExtensionDeps): Extensions {
	const additionalLinkProtocols = getAdditionalLinkProtocols(window.ADDITIONAL_LINK_PROTOCOLS)
	const {
		t,
		isEditing,
		isEditEnabled,
		placeholder,
		contentHasChanged,
		bubbleSave,
		getEditor,
		uploadCallback,
		uploadAndInsertFiles,
	} = deps

	// One url per image node, reused across re-renders and released with the editor that handed it out.
	const imageUrls = new Map<ImageNodeKey, string>()

	async function resolveImageUrl(nodeKey: ImageNodeKey, taskId: number, attachmentId: number): Promise<string | null> {
		const cached = imageUrls.get(nodeKey)
		if (cached !== undefined) {
			return cached
		}

		const url = await fetchAttachmentImageUrl({task_id: taskId, id: attachmentId})
		if (!url) return null
		const won = imageUrls.get(nodeKey)
		if (won !== undefined) {
			releaseAttachmentUrl(url)
			return won
		}
		imageUrls.set(nodeKey, url)
		return url
	}

	const CustomImage = Image.extend({
		onDestroy() {
			imageUrls.forEach(releaseAttachmentUrl)
			imageUrls.clear()
		},
		addAttributes() {
			return {
				src: {
					default: null,
				},
				alt: {
					default: null,
				},
				title: {
					default: null,
				},
				id: {
					default: null,
					// never trust stored ids: a planted one would hijack the blob lookup
					parseHTML: () => null,
				},
				'data-src': {
					default: null,
				},
			}
		},
		renderHTML({HTMLAttributes}) {
			const imageUrl = HTMLAttributes['data-src'] ?? HTMLAttributes.src
			const attachment = parseAttachmentUrl(imageUrl)
			if (attachment !== null) {
				const {taskId, attachmentId} = attachment
				const nodeKey: ImageNodeKey = `${taskId}-${attachmentId}`
				const id = 'tiptap-image-' + nodeKey

				nextTick(async () => {

					// no live view: fail closed, never fall back to document
					const root = getEditor()?.view?.dom
					if (!root) return

					const img = root.querySelector(`[id="${id}"]`)

					if (!img || !(img instanceof HTMLImageElement)) return

					try {
						const url = await resolveImageUrl(nodeKey, taskId, attachmentId)
						if (url) img.src = url
					} catch {
						// leave the placeholder src in place
					}
				})

				return ['img', mergeAttributes(this.options.HTMLAttributes, {
					'data-src': imageUrl,
					src: '#',
					alt: HTMLAttributes.alt,
					title: HTMLAttributes.title,
					id,
				})]
			}

			return ['img', mergeAttributes(this.options.HTMLAttributes, HTMLAttributes)]
		},
	})

	const PasteHandler = Extension.create({
		name: 'pasteHandler',

		addProseMirrorPlugins() {
			return [
				new Plugin({
					key: new PluginKey('pasteHandler'),
					props: {
						clipboardParser: createClipboardParser(this.editor.schema),
						transformPasted: slice => repairSliceContent(slice),
						clipboardTextSerializer: slice => serializeClipboardText(slice.content, this.editor.schema),

						handlePaste: (view, event) => {

							// Handle images pasted from clipboard
							if (typeof toValue(uploadCallback) !== 'undefined' && event.clipboardData?.items?.length) {

								for (const item of event.clipboardData.items) {
									if (item.kind === 'file' && item.type.startsWith('image/')) {
										const file = item.getAsFile()
										if (file) {
											uploadAndInsertFiles([file])
											return true
										}
									}
								}
							}

							const text = event.clipboardData?.getData('text/plain') || ''
							if (!text) {
								return false
							}

							// Don't convert markdown when pasting inside a code block
							const $from = view.state.selection.$from
							if ($from.parent.type.name === 'codeBlock') {
								return false
							}

							// Rich clipboard content was never markdown source, converting it
							// would drop the formatting the browser already gave us.
							if (htmlHasFormatting(event.clipboardData?.getData('text/html') || '')) {
								return false
							}

							const hasMarkdownSyntax = new RegExp('[*`_\\[\\]#-]').test(text)
							if (!hasMarkdownSyntax) {
								return false
							}

							const parsed = ProseMirrorDOMParser.fromSchema(this.editor.schema).parseSlice(
								tableLimitedElementFromString(marked.parse(text) as string),
								{preserveWhitespace: 'full', ...this.editor.options.parseOptions},
							)

							this.editor.commands.insertContent(fillRequiredContent(parsed.content))
							return true
						},
					},
				}),
			]
		},
	})

	return [
		// Starterkit:
		StarterKit.configure({
			codeBlock: false,
			hardBreak: false,
			blockquote: false,
			listKeymap: false,
			// Registered separately below with custom options; the StarterKit copies
			// would otherwise also run (e.g. link's openOnClick opening tabs in edit mode).
			link: false,
			underline: false,
		}),
		ListKeymapWithJoin,
		DeleteSelectionBeforeEnter,
		BlockquoteWithCommentId,

		CodeBlockLowlight.configure({
			lowlight,
		}).extend({
			addNodeView() {
				return VueNodeViewRenderer(CodeBlockView)
			},
		}),
		HardBreak.extend({
			addKeyboardShortcuts() {
				return {
					'Shift-Enter': () => this.editor.commands.setHardBreak(),
					'Mod-Enter': () => {
						if (contentHasChanged.value) {
							bubbleSave()
						}
						return true
					},
				}
			},
		}),

		Placeholder.configure({
			placeholder({editor}) {
				if (!isEditing.value || editor.getText() !== '' && !editor.isFocused) {
					return ''
				}

				return toValue(placeholder) || t('input.editor.placeholder')
			},
		}),
		Typography,
		Subscript,
		Superscript,
		Underline,
		NonInclusiveLink.configure({
			openOnClick: false,
			markdownLinks: true,
			protocols: additionalLinkProtocols,
			isAllowedUri: (href, {defaultValidate}) => {
				if (!defaultValidate(href)) {
					return false
				}
				let protocol: string
				try {
					protocol = new URL(href).protocol.slice(0, -1)
				} catch {
					return true
				}
				// TipTap's relative URL fallback can match a digit inside an unknown scheme.
				return !/[0-9]/.test(protocol) || additionalLinkProtocols.includes(protocol)
			},
			HTMLAttributes: LINK_HTML_ATTRIBUTES,
		}),
		TaskLink,
		PreviewWebLinks,
		Table.configure({
			resizable: true,
		}),
		TableRow,
		CustomTableHeader,
		// Custom TableCell with backgroundColor attribute
		CustomTableCell,

		CustomImage,

		TaskList,
		TaskItemWithId.configure({
			nested: true,
			onReadOnlyChecked(node, checked) {
				if (!isEditEnabled()) {
					return false
				}

				// Use taskId attribute to reliably find the correct node
				// This fixes GitHub issues #293 and #563
				const targetTaskId = node.attrs.taskId

				if (!targetTaskId) {
					// Fallback to original behavior if no ID (shouldn't happen)
					console.warn('TaskItem missing taskId, falling back to node comparison')
					getEditor()!.state.doc.descendants((subnode, pos) => {
						if (subnode === node) {
							const {tr} = getEditor()!.state
							tr.setNodeMarkup(pos, undefined, {
								...node.attrs,
								checked,
							})
							getEditor()!.view.dispatch(tr)
							bubbleSave()
						}
					})
					return true
				}

				// Find node by taskId for reliable matching
				getEditor()!.state.doc.descendants((subnode, pos) => {
					if (subnode.type.name === 'taskItem' && subnode.attrs.taskId === targetTaskId) {
						const {tr} = getEditor()!.state
						tr.setNodeMarkup(pos, undefined, {
							...subnode.attrs,
							checked,
						})
						getEditor()!.view.dispatch(tr)
						bubbleSave()
						return false // Stop iteration once found
					}
				})

				return true
			},
		}),

		Commands.configure({
			suggestion: suggestionSetup(t),
		}),

		EmojiExtension,

		PasteHandler,
	]
}
