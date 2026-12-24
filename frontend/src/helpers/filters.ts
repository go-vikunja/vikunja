import {snakeCase} from 'change-case'

function trimQuotes(str: string): string {

	str = str.trim()

	if ((str.startsWith('"') && str.endsWith('"')) || 
		(str.startsWith('\'') && str.endsWith('\''))) {
		return str.slice(1, -1)
	}
	return str
}

export const DATE_FIELDS = [
	'dueDate',
	'startDate',
	'endDate',
	'doneAt',
	'reminders',
	'created',
	'updated',
]

export const ASSIGNEE_FIELDS = [
	'assignees',
]

export const CREATED_BY_FIELDS = [
	'createdBy',
]

export const LABEL_FIELDS = [
	'labels',
]

export const PROJECT_FIELDS = [
	'project',
]

export const AUTOCOMPLETE_FIELDS = [
	...LABEL_FIELDS,
	...ASSIGNEE_FIELDS,
	...CREATED_BY_FIELDS,
	...PROJECT_FIELDS,
]

export const AVAILABLE_FILTER_FIELDS = [
	...DATE_FIELDS,
	...ASSIGNEE_FIELDS,
	...CREATED_BY_FIELDS,
	...LABEL_FIELDS,
	...PROJECT_FIELDS,
	'done',
	'priority',
	'percentDone',
]

export const FILTER_OPERATORS = [
	'!=',
	'=',
	'>',
	'>=',
	'<',
	'<=',
	'like',
	'not in',
	'in',
	'?=',
]

export const FILTER_JOIN_OPERATOR = [
	'&&',
	'||',
	'(',
	')',
]

export const FILTER_OPERATORS_REGEX = '('+FILTER_OPERATORS.map(op => {
	// Only add word boundaries for operators that are words (like 'in', 'like', 'not in')
	const needsWordBoundary = /^[a-zA-Z]/.test(op) || /[a-zA-Z]$/.test(op)
	const escaped = op.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
	return needsWordBoundary ? '\\b' + escaped + '\\b' : escaped
}).join('|')+')'

// Filterable on the API but not offered for autocompletion.
const API_ONLY_FILTER_FIELDS = [
	'id',
	'title',
	'description',
	'project_id',
	'created_by_id',
	'repeat_after',
	'hex_color',
	'uid',
	'position',
	'bucket_id',
	'index',
]

const FILTER_QUERY_REGEX = new RegExp('\\b(' + [
	...AVAILABLE_FILTER_FIELDS,
	...AVAILABLE_FILTER_FIELDS.map(f => snakeCase(f)),
	...API_ONLY_FILTER_FIELDS,
].join('|') + ')\\s*' + FILTER_OPERATORS_REGEX, 'i')

// A bare operator is not enough: search terms like "testing" contain "in".
export function hasFilterQuery(filter: string): boolean {
	return FILTER_QUERY_REGEX.test(filter)
}

export function getFilterFieldRegexPattern(field: string): RegExp {
	return new RegExp('\\b(' + field + ')\\s*' + FILTER_OPERATORS_REGEX + '\\s*(?:(["\'])((?:\\\\.|(?!\\3)[^\\\\])*?)\\3|([^&|()<]+?))(?=\\s*(?:&&|\\||\\)|$))', 'g')
}

export function transformFilterStringForApi(
	filter: string,
	labelResolver: (title: string) => number | null,
	projectResolver: (title: string) => number | null,
): string {

	filter = filter.trim()

	if (filter === '') {
		return ''
	}

	AVAILABLE_FILTER_FIELDS.forEach(f => {
		const fieldPattern = new RegExp('\\b(' + f + ')\\b(?=\\s*' + FILTER_OPERATORS_REGEX + ')', 'gi')
		filter = filter.replace(fieldPattern, f)
	})

	// Transform labels and projects to ids
	function transformFieldToIds(
		fields: string[],
		resolver: (title: string) => number | null,
		filter: string,
	): string {
		fields.forEach(field => {
			const pattern = getFilterFieldRegexPattern(field)

			let match: RegExpExecArray | null
			const replacements: { start: number, length: number, replacement: string }[] = []

			while ((match = pattern.exec(filter)) !== null) {
				const [matched, fieldName, operator, _quotes, quotedContent, unquotedContent] = match
				const keyword = quotedContent || unquotedContent
				if (!keyword) {
					continue
				}

				let keywords = [keyword.trim()]
				if (isMultiValueOperator(operator)) {
					keywords = keyword.trim().split(',').map(k => trimQuotes(k))
				}

				const transformedKeywords: string[] = []
				keywords.forEach(k => {
					let id = resolver(k)
					if (id === null && k.includes('\\')) {
						id = resolver(k.replaceAll('\\', ''))
					}
					if (id === null) {
						transformedKeywords.push(k)
						return
					}
				
					transformedKeywords.push(String(id))
				})
				
				// Join the transformed keywords back together
				let replaced = isMultiValueOperator(operator)
					? transformedKeywords.join(', ')
					: transformedKeywords[0] || keyword

				replaced = replaced.replaceAll('"', '').replaceAll('\'', '')

				// Reconstruct the entire match with the replaced value
				const reconstructedMatch = `${fieldName} ${operator} ${replaced}`

				replacements.push({
					start: match.index!,
					length: matched.length,
					replacement: reconstructedMatch,
				})
			}

			// We're collecting the results first and then replacing the filter string in the end
			// to avoid modifying the input string as we iterate over it.
			let offset = 0
			replacements.forEach(({start, length, replacement}) => {
				filter = filter.substring(0, start + offset) +
					replacement +
					filter.substring(start + offset + length)
				offset += replacement.length - length
			})
		})
		return filter
	}

	// Transform labels to ids
	filter = transformFieldToIds(LABEL_FIELDS, labelResolver, filter)

	// Transform projects to ids
	filter = transformFieldToIds(PROJECT_FIELDS, projectResolver, filter)

	// Transform all field names (not values) to snake case
	AVAILABLE_FILTER_FIELDS.forEach(f => {
		const fieldPattern = new RegExp('\\b' + f + '\\b(?=\\s*' + FILTER_OPERATORS_REGEX + ')', 'gi')
		filter = filter.replace(fieldPattern, snakeCase(f))
	})

	return filter
}

export function transformFilterStringFromApi(
	filter: string,
	labelResolver: (id: number) => string | null | undefined,
	projectResolver: (id: number) => string | null | undefined,
): string {

	if (filter.trim() === '') {
		return ''
	}

	// Rewrite field names only where a field actually appears (whole word,
	// followed by an operator), so values and longer identifiers like
	// created_by_id are left untouched.
	AVAILABLE_FILTER_FIELDS.forEach(f => {
		const fieldPattern = new RegExp('\\b' + snakeCase(f) + '\\b(?=\\s*' + FILTER_OPERATORS_REGEX + ')', 'gi')
		filter = filter.replace(fieldPattern, f)
	})

	// Function to transform fields to their titles
	function transformFieldsToTitles(
		fields: string[],
		resolver: (id: number) => string | null | undefined,
	) {
		fields.forEach(field => {
			const pattern = getFilterFieldRegexPattern(field)

			let match: RegExpExecArray | null
			const replacements: { start: number, length: number, replacement: string }[] = []

			while ((match = pattern.exec(filter)) !== null) {
				const [matched, fieldName, operator, _quotes, quotedContent, unquotedContent] = match
				const keyword = quotedContent || unquotedContent
				if (!keyword) {
					continue
				}

				let keywords = [keyword.trim()]
				if (isMultiValueOperator(operator)) {
					keywords = keyword.trim().split(',').map(k => {
						let trimmed = k.trim()
						// Strip quotes from individual values in multi-value scenarios
						trimmed = trimQuotes(trimmed)
						return trimmed
					})
				}

				const transformedKeywords: string[] = []
				keywords.forEach(k => {
					const title = resolver(parseInt(k))
					if (title) {
						transformedKeywords.push(title)
					} else {
						// Keep original value if resolver returns null
						transformedKeywords.push(k)
					}
				})

				// Reconstruct the entire match with the replaced values
				const replaced = isMultiValueOperator(operator)
					? transformedKeywords.join(', ')
					: transformedKeywords[0] || keyword

				const reconstructedMatch = `${fieldName} ${operator} ${replaced}`

				replacements.push({
					start: match.index!,
					length: matched.length,
					replacement: reconstructedMatch,
				})
			}

			// Apply replacements using position-based replacement to avoid
			// incorrectly replacing values that appear elsewhere in the string
			let offset = 0
			replacements.forEach(({start, length, replacement}) => {
				filter = filter.substring(0, start + offset) +
					replacement +
					filter.substring(start + offset + length)
				offset += replacement.length - length
			})
		})
	}

	// Transform labels to their titles
	transformFieldsToTitles(LABEL_FIELDS, labelResolver)

	// Transform projects to their titles
	transformFieldsToTitles(PROJECT_FIELDS, projectResolver)

	return filter
}

export function isMultiValueOperator(operator: string): boolean {
	return ['in', '?=', 'not in', '?!='].includes(operator)
}
