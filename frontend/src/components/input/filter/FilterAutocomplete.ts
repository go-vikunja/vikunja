import {Extension} from '@tiptap/core'
import type {ResolvedPos} from '@tiptap/pm/model'
import {PluginKey, type Transaction} from '@tiptap/pm/state'
import Suggestion from '@tiptap/suggestion'

import FilterCommandsList from './FilterCommandsList.vue'
import {suggestionPopup} from '@/components/input/editor/suggestionPopup'
import {
	AUTOCOMPLETE_FIELDS,
	FILTER_OPERATORS_REGEX,
	isMultiValueOperator,
	LABEL_FIELDS,
	PROJECT_FIELDS,
} from '@/helpers/filters'

import {useLabels} from '@/composables/useLabels'
import {useProjects} from '@/composables/useProjects'
import {searchProjectUsers, searchUsers} from '@/client/queries/userSearch'
import type {User as IUser} from '@/client/generated'
import type { Label } from '@/client/generated'
import type {ProjectResponse} from '@/client/queries/projects'

interface FilterAutocompleteOptions {
	projectId?: number
}

interface AutocompleteContext {
	keyword: string
	search: string
	operator: string
	startPos: number
	endPos: number
	quoteChar: string // The quote character surrounding the keyword ('"', "'", or '' if unquoted)
	fieldType: AutocompleteField
}

interface SuggestionItem {
	id: number
	title?: string
	username?: string
	name?: string
}

type AutocompleteField = 'labels' | 'users' | 'projects'

/**
 * Calculates the replacement range for autocomplete selection.
 * For single-value operators: replaces the entire keyword
 * For multi-value operators with commas: only replaces the text after the last comma
 * When inside quotes, extends the range to include the closing quote
 *
 * @param context - The autocomplete context containing position and keyword info
 * @param operator - The filter operator (e.g., 'in', '=', '?=')
 * @param hasClosingQuote - Whether there's a closing quote to include in replacement
 * @returns Object with replaceFrom and replaceTo positions
 */
export function calculateReplacementRange(
	context: { startPos: number; endPos: number; keyword: string },
	operator: string,
	hasClosingQuote: boolean = false,
): { replaceFrom: number; replaceTo: number } {
	// Add 1 to convert from string indices to ProseMirror positions
	// In ProseMirror, position 0 is before the document, text starts at position 1
	let replaceFrom = context.startPos + 1
	let replaceTo = context.endPos + 1

	// Handle multi-value operators - only replace the last value after comma
	if (isMultiValueOperator(operator) && context.keyword.includes(',')) {
		const lastCommaIndex = context.keyword.lastIndexOf(',')
		const textAfterComma = context.keyword.substring(lastCommaIndex + 1)
		const leadingSpaces = textAfterComma.length - textAfterComma.trimStart().length
		replaceFrom = context.startPos + lastCommaIndex + 1 + leadingSpaces + 1
	}

	// Extend range to include closing quote if present
	if (hasClosingQuote) {
		replaceTo += 1
	}

	return { replaceFrom, replaceTo }
}

export interface AutocompleteItem {
	id: number | string
	title: string
	item: Label | IUser | ProjectResponse
	fieldType: AutocompleteField
}

export default Extension.create<FilterAutocompleteOptions>({
	name: 'filterAutocomplete',

	addOptions() {
		return {
			projectId: undefined,
		}
	},

	addProseMirrorPlugins() {
		const {filterLabelsByQuery} = useLabels()
		const projectList = useProjects()

		const pluginKey = new PluginKey<{active: boolean}>('filterAutocomplete')
		let lastSelectionTime = 0

		const isFilterExpressionComplete = (textAfterExpression: string, keyword: string, operator: string): boolean => {
			// If the keyword is empty, it's definitely not complete
			if (!keyword.trim()) {
				return false
			}

			// Check if cursor is in the middle of a word/value
			// If the character immediately after the cursor is not whitespace, operator, or delimiter,
			// then we're in the middle of a value and shouldn't show autocomplete
			const firstCharAfter = textAfterExpression[0]
			if (firstCharAfter && !/[\s&|(),"']/.test(firstCharAfter)) {
				return true
			}

			// Check if we're immediately after a recent selection
			const timeSinceLastSelection = Date.now() - lastSelectionTime
			if (timeSinceLastSelection < 1000) { // 1 second grace period
				return true
			}

			// For multi-value operators, check if we're in the middle of typing multiple values
			if (isMultiValueOperator(operator) && keyword.includes(',')) {
				const lastValue = keyword.split(',').pop()?.trim() || ''
				// If the last value after comma is empty or very short, we're likely still typing
				return lastValue.length > 1
			}

			// Check what comes after the expression
			const trimmedAfter = textAfterExpression.trim()

			// If at end of expression (nothing after), keep autocomplete open to allow selection
			if (trimmedAfter === '') {
				return false
			}

			// If there's a logical operator after, expression is complete (user has moved on)
			if (trimmedAfter.startsWith('&&') || trimmedAfter.startsWith('||') || trimmedAfter.startsWith(')')) {
				return true
			}

			return false
		}

		const findContext = ({pos, doc}: ResolvedPos): AutocompleteContext | null => {
			const text = doc.textContent
			const textUpToCursor = text.substring(0, pos)

			for (const field of AUTOCOMPLETE_FIELDS) {
				const pattern = new RegExp(`(${field}\\s*${FILTER_OPERATORS_REGEX}\\s*)(["']?)([^"'&|()]*)?$`, 'ig')
				const match = pattern.exec(textUpToCursor)

				if (match && match.index !== undefined) {
					const [, prefix = '', , quoteChar = '', keyword = ''] = match

					let search = keyword.trim()
					const operator = match[0].match(new RegExp(FILTER_OPERATORS_REGEX))?.[0] || ''
					if (operator === 'in' || operator === '?=') {
						const keywords = keyword.split(',')
						search = keywords[keywords.length - 1]?.trim() ?? ''
					}

					const textAfterExpression = text.substring(pos)
					if (isFilterExpressionComplete(textAfterExpression, keyword, operator)) {
						return null
					}

					let fieldType: AutocompleteField = 'users'
					if (LABEL_FIELDS.includes(field)) {
						fieldType = 'labels'
					} else if (PROJECT_FIELDS.includes(field)) {
						fieldType = 'projects'
					}

					return {
						keyword,
						search,
						operator,
						startPos: match.index + prefix.length,
						endPos: match.index + prefix.length + keyword.length,
						quoteChar,
						fieldType,
					}
				}
			}

			return null
		}

		const fetchSuggestions = async ({search, fieldType}: AutocompleteContext, signal: AbortSignal): Promise<SuggestionItem[]> => {
			if (fieldType === 'labels') {
				return filterLabelsByQuery([], search) as SuggestionItem[]
			}

			if (fieldType === 'projects') {
				return this.options.projectId ? [] : projectList.searchProject(search) as SuggestionItem[]
			}

			// The debounce of the plugin would delay labels and projects as well.
			await new Promise(resolve => setTimeout(resolve, 300))
			if (signal.aborted) {
				return []
			}

			const users = await (this.options.projectId
				? searchProjectUsers(this.options.projectId, search)
				: searchUsers(search)) as SuggestionItem[]

			// Show suggestions even with empty search, but limit if we have many
			return search === '' ? users.slice(0, 10) : users
		}

		// Focus changes are transactions too, but must not open the popup.
		const hasChanges = ({docChanged, selection}: Transaction) => docChanged || !selection.eq(this.editor.state.selection)

		return [
			Suggestion<AutocompleteItem>({
				...suggestionPopup(FilterCommandsList),
				editor: this.editor,
				pluginKey,

				findSuggestionMatch({$position}) {
					const context = findContext($position)
					if (context === null) {
						return null
					}

					// Check if there's a closing quote immediately after the keyword
					const charAfterKeyword = $position.doc.textContent[context.endPos] || ''
					const hasClosingQuote = context.quoteChar !== '' && charAfterKeyword === context.quoteChar
					const {replaceFrom, replaceTo} = calculateReplacementRange(context, context.operator, hasClosingQuote)

					return {
						range: {from: replaceFrom, to: replaceTo},
						query: context.search,
						text: context.keyword,
					}
				},

				shouldShow: ({editor, transaction}) => hasChanges(transaction) || pluginKey.getState(editor.state)?.active === true,
				shouldResetDismissed: ({transaction}) => hasChanges(transaction),

				async items({editor, signal}) {
					const context = findContext(editor.state.selection.$from)
					if (context === null) {
						return []
					}

					const {fieldType, search} = context
					try {
						const items = (await fetchSuggestions(context, signal)).map(item => ({
							id: item.id,
							title: (fieldType === 'users' ? item.username : item.title) ?? '',
							item: item as AutocompleteItem['item'],
							fieldType,
						}))

						// If there's only one suggestion and it exactly matches the search term,
						// don't show autocomplete - the user has already typed/selected the complete value
						return items.length === 1 && items[0].title.toLowerCase() === search.toLowerCase() ? [] : items
					} catch (error) {
						console.error('Error fetching suggestions:', error)
						return []
					}
				},

				command({editor, range, props}) {
					lastSelectionTime = Date.now()
					editor.chain().focus().insertContentAt(range, {type: 'text', text: props.title}).run()
				},
			}),
		]
	},
})
