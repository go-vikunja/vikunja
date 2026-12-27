import {EditorState, Plugin, PluginKey, Transaction} from '@tiptap/pm/state'
import {Decoration, DecorationSet, type DecorationAttrs} from '@tiptap/pm/view'
import {
	AVAILABLE_FILTER_FIELDS,
	DATE_FIELDS,
	FILTER_JOIN_OPERATOR,
	FILTER_OPERATORS,
	FILTER_OPERATORS_REGEX,
	getFilterFieldRegexPattern,
	isMultiValueOperator,
	LABEL_FIELDS,
	PROJECT_FIELDS,
} from '@/helpers/filters'
import {getLabelByExactTitle} from '@/client/queries/labels'
import type {Label} from '@/client/generated'
import {getLabelColor} from '@/composables/useLabelStyles'
import {getTextColor} from '@/helpers/color/getTextColor'
import {Node} from '@tiptap/pm/model'

export const filterHighlighterKey = new PluginKey<DecorationSet>('filterHighlighter')

export function createFilterHighlighter(getLabels: () => Label[]) {
	return new Plugin({
		key: filterHighlighterKey,
		state: {
			init(_, state: EditorState) {
				return decorateDocument(state.doc, getLabels())
			},
			apply(tr: Transaction, oldState) {
				if (!tr.docChanged && !tr.getMeta(filterHighlighterKey)) return oldState

				return decorateDocument(tr.doc, getLabels())
			},
		},
		props: {
			decorations(state) {
				return this.getState(state)
			},
		},
	})
}

function toAlternation(operators: readonly string[]) {
	return operators.map(op => op.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('|')
}

export function decorateDocument(doc: Node, labels: Label[]) {
	const decorations: Decoration[] = []

	const text = doc.textContent

	const fieldRegex = new RegExp(`\\b(${AVAILABLE_FILTER_FIELDS.join('|')})\\b`, 'g')
	const operatorRegex = new RegExp(FILTER_OPERATORS_REGEX, 'g')
	const logicalRegex = new RegExp(`(${toAlternation(FILTER_JOIN_OPERATOR)})`, 'g')
	const fieldValueRegex = new RegExp(
		`(${AVAILABLE_FILTER_FIELDS.join('|')})\\s*(${toAlternation(FILTER_OPERATORS)})\\s*([^\\s&|()]+)`,
		'gi',
	)

	let match

	const valueRanges: Array<{ start: number, end: number }> = []

	DATE_FIELDS.forEach(dateField => {
		const pattern = getFilterFieldRegexPattern(dateField)
		let dateMatch
		while ((dateMatch = pattern.exec(text)) !== null) {
			// Group 4 is a quoted value, group 5 an unquoted one (now/w+1w).
			const rawValue = dateMatch[4] || dateMatch[5]
			if (rawValue) {
				const valueText = rawValue.trim()
				const valueStart = dateMatch.index + dateMatch[0].lastIndexOf(rawValue)
				const valueEnd = valueStart + rawValue.length

				const from = findPosForIndex(doc, valueStart)
				const to = findPosForIndex(doc, valueEnd)

				if (from !== null && to !== null) {
					decorations.push(
						Decoration.inline(from, to, {
							class: 'date-value',
							'data-date-value': valueText,
						}),
					)
					valueRanges.push({start: valueStart, end: valueEnd})
				}
			}
		}
	})

	const decorateValues = (fields: string[], getAttributes: (value: string) => DecorationAttrs) => {
		fields.forEach(field => {
			const pattern = getFilterFieldRegexPattern(field)
			let fieldMatch
			while ((fieldMatch = pattern.exec(text)) !== null) {
				const value = (fieldMatch[4] || fieldMatch[5])?.trim()
				const operator = fieldMatch[2]?.trim()

				if (!value) {
					continue
				}

				const valueStart = fieldMatch.index + fieldMatch[0].lastIndexOf(value)
				const parts = isMultiValueOperator(operator) && value.includes(',')
					? value.split(',').map(part => part.trim()).filter(part => part.length > 0)
					: [value]
				let currentOffset = 0

				parts.forEach(part => {
					const partIndex = value.indexOf(part, currentOffset)
					currentOffset = partIndex + part.length

					const start = valueStart + partIndex
					const end = start + part.length
					const from = findPosForIndex(doc, start)
					const to = findPosForIndex(doc, end)

					if (from === null || to === null) {
						return
					}

					valueRanges.push({start, end})
					decorations.push(Decoration.inline(from, to, getAttributes(part)))
				})
			}
		})
	}

	decorateValues(LABEL_FIELDS, value => {
		const label = getLabelByExactTitle(labels, value)
		if (!label) {
			return {class: 'value'}
		}

		const color = getLabelColor(label)
		return {
			class: 'label-value',
			style: `background-color: ${color}; color: ${getTextColor(color)};`,
		}
	})

	decorateValues(PROJECT_FIELDS, () => ({class: 'value'}))

	// Match other values - anything coming after an operator (excluding labels, dates, and projects)
	while ((match = fieldValueRegex.exec(text)) !== null) {
		const [fullMatch, field, operator, value] = match

		if (LABEL_FIELDS.includes(field) || DATE_FIELDS.includes(field) || PROJECT_FIELDS.includes(field)) {
			continue
		}

		if (value && value.trim()) {
			// Calculate the actual position of the value by finding where it starts after the operator
			const fieldLength = field.length
			const operatorIndex = fullMatch.indexOf(operator, fieldLength)
			const operatorEnd = operatorIndex + operator.length
			const valueIndex = fullMatch.indexOf(value, operatorEnd)

			const valueStart = match.index + valueIndex
			const valueEnd = valueStart + value.length

			const from = findPosForIndex(doc, valueStart)
			const to = findPosForIndex(doc, valueEnd)

			if (from !== null && to !== null) {
				decorations.push(
					Decoration.inline(from, to, {class: 'value'}),
				)
				valueRanges.push({start: valueStart, end: valueEnd})
			}
		}
	}

	// Helper function to check if a range overlaps with any value range
	const overlapsWithValue = (start: number, end: number): boolean => {
		return valueRanges.some(range =>
			(start >= range.start && start < range.end) ||
			(end > range.start && end <= range.end) ||
			(start <= range.start && end >= range.end),
		)
	}

	// Match fields (excluding those within value ranges)
	while ((match = fieldRegex.exec(text)) !== null) {
		const start = match.index
		const end = start + match[0].length

		// Skip if this field match is within a value range
		if (overlapsWithValue(start, end)) {
			continue
		}

		const from = findPosForIndex(doc, start)
		const to = findPosForIndex(doc, end)

		if (from !== null && to !== null) {
			decorations.push(
				Decoration.inline(from, to, {class: 'field'}),
			)
		}
	}

	// Match operators
	while ((match = operatorRegex.exec(text)) !== null) {
		const start = match.index
		const end = start + match[0].length

		const from = findPosForIndex(doc, start)
		const to = findPosForIndex(doc, end)

		if (from !== null && to !== null) {
			decorations.push(
				Decoration.inline(from, to, {class: 'operator'}),
			)
		}
	}

	// Match logical operators
	while ((match = logicalRegex.exec(text)) !== null) {
		const start = match.index
		const end = start + match[0].length

		const from = findPosForIndex(doc, start)
		const to = findPosForIndex(doc, end)

		if (from !== null && to !== null) {
			decorations.push(
				Decoration.inline(from, to, {class: 'logical'}),
			)
		}
	}

	return DecorationSet.create(doc, decorations)
}

// Helper function to find the position in the document for a given text index
function findPosForIndex(doc: Node, index: number): number | null {
	let pos = 0
	let found = false
	let textIndex = 0

	doc.descendants((node, nodePos) => {
		if (found) return false

		if (node.isText && node.text) {
			const endIndex = textIndex + node.text.length

			if (textIndex <= index && index <= endIndex) {
				pos = nodePos + (index - textIndex)
				found = true
				return false
			}

			textIndex = endIndex
		}
	})

	return found ? pos : null
}
