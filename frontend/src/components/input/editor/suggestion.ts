import type {ChainedCommands, Editor, Range} from '@tiptap/core'
import type {SuggestionProps, SuggestionKeyDownProps} from '@tiptap/suggestion'
import type {CommandProps} from './commands'
import {VueRenderer} from '@tiptap/vue-3'

import CommandsList from './CommandsList.vue'
import {getPopupContainer} from './popupContainer'
import {createSuggestionPopup, type SuggestionPopup} from './suggestionPopup'

type TranslateFunction = (key: string) => string

function slashCommand(run: (chain: ChainedCommands) => ChainedCommands) {
	return ({editor, range}: {editor: Editor, range: Range}) => {
		run(editor.chain().focus().deleteRange(range)).run()
	}
}

export default function suggestionSetup(t: TranslateFunction) {
	return {
		items: ({query}: { query: string }) => {
			return [
				{
					title: t('input.editor.text'),
					description: t('input.editor.textTooltip'),
					icon: 'fa-font',
					command: slashCommand(chain => chain.setNode('paragraph', {level: 1})),
				},
				{
					title: t('input.editor.heading1'),
					description: t('input.editor.heading1Tooltip'),
					icon: 'fa-header',
					command: slashCommand(chain => chain.setNode('heading', {level: 1})),
				},
				{
					title: t('input.editor.heading2'),
					description: t('input.editor.heading2Tooltip'),
					icon: 'fa-header',
					command: slashCommand(chain => chain.setNode('heading', {level: 2})),
				},
				{
					title: t('input.editor.heading3'),
					description: t('input.editor.heading3Tooltip'),
					icon: 'fa-header',
					command: slashCommand(chain => chain.setNode('heading', {level: 3})),
				},
				{
					title: t('input.editor.bulletList'),
					description: t('input.editor.bulletListTooltip'),
					icon: 'fa-list-ul',
					command: slashCommand(chain => chain.toggleBulletList()),
				},
				{
					title: t('input.editor.orderedList'),
					description: t('input.editor.orderedListTooltip'),
					icon: 'fa-list-ol',
					command: slashCommand(chain => chain.toggleOrderedList()),
				},
				{
					title: t('input.editor.taskList'),
					description: t('input.editor.taskListTooltip'),
					icon: 'fa-list-check',
					command: slashCommand(chain => chain.toggleTaskList()),
				},
				{
					title: t('input.editor.quote'),
					description: t('input.editor.quoteTooltip'),
					icon: 'fa-quote-right',
					command: slashCommand(chain => chain.toggleBlockquote()),
				},
				{
					title: t('input.editor.code'),
					description: t('input.editor.codeTooltip'),
					icon: 'fa-code',
					command: slashCommand(chain => chain.toggleCodeBlock()),
				},
				{
					title: t('input.editor.image'),
					description: t('input.editor.imageTooltip'),
					icon: 'fa-image',
					command: ({editor, range}: {editor: Editor, range: Range}) => {
						editor.chain().focus().deleteRange(range).run()
						document.getElementById('tiptap__image-upload')?.click()
					},
				},
				{
					title: t('input.editor.horizontalRule'),
					description: t('input.editor.horizontalRuleTooltip'),
					icon: 'fa-ruler-horizontal',
					command: slashCommand(chain => chain.setHorizontalRule()),
				},
			].filter(item => item.title.toLowerCase().startsWith(query.toLowerCase()))
		},

		render: () => {
			let component: VueRenderer
			let popup: SuggestionPopup | null = null

			return {
				onStart: (props: SuggestionProps<CommandProps>) => {
					component = new VueRenderer(CommandsList, {
						// using vue 2:
						// parent: this,
						// propsData: props,
						props,
						editor: props.editor,
					})

					if (!props.clientRect) {
						return
					}

					popup = createSuggestionPopup(
						getPopupContainer(props.editor),
						component.element!,
						props.clientRect,
						props.editor.view.dom,
					)
				},

				onUpdate(props: SuggestionProps<CommandProps>) {
					component.updateProps(props)
					popup?.reposition()
				},

				onKeyDown(props: SuggestionKeyDownProps) {
					if (props.event && props.event.key === 'Escape') {
						if (props.event.isComposing) {
							return false
						}

						if (popup) {
							popup.element.style.display = 'none'
						}

						return true
					}

					return component.ref?.onKeyDown(props)
				},

				onExit() {
					popup?.destroy()
					popup = null
					component.destroy()
				},
			}
		},
	}
}
