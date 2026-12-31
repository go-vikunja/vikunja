import type {TaskCollection} from '@/client/generated'
import {trimQuotes} from '@/helpers/filters'

type Field = 'assignees' | 'labels'
export type BucketFilterClause = {
	field: Field
	negated: boolean
	values: string[]
}

const CLAUSE = /^(assignees|labels)\s*(\??!?=|(?:not\s+)?in\b)\s*([^|()\\]+)$/

export function parseBucketFilter(bucket?: TaskCollection): BucketFilterClause[] | null {
	if (!/\b(assignees|labels)\b/.test(bucket?.filter ?? '')) return []
	if (!bucket?.filter || bucket.s) return null
	const clauses: BucketFilterClause[] = []
	for (const part of bucket.filter.split('&&')) {
		const match = part.trim().match(CLAUSE)
		if (!match) return null
		const field = match[1] as Field
		const negated = /!|not/.test(match[2])
		const values = trimQuotes(match[3]).split(',').map(value => value.trim())
		if (!negated && values.length > 1) return null
		if (!values.every(value => field === 'labels' ? /^[1-9]\d*$/.test(value) : value)) return null
		clauses.push({
			field,
			negated,
			values,
		})
	}
	return clauses
}

export function filterBucketChanges(field: Field, from: BucketFilterClause[], to: BucketFilterClause[]) {
	const values = (clauses: BucketFilterClause[], negated: boolean) => clauses
		.filter(clause => clause.field === field && clause.negated === negated)
		.flatMap(clause => clause.values)
	const add = [...new Set(values(to, false))]
	const remove = [...values(from, false), ...values(to, true)].filter(value => !add.includes(value))
	return {
		add,
		remove,
	}
}

export function isMisspelledUsername(name: string, username: string) {
	return name !== username && name.localeCompare(username, 'en', {sensitivity: 'base'}) === 0
}
