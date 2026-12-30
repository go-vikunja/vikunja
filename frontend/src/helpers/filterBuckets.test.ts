import {describe, expect, it} from 'vitest'
import {filterBucketChanges, parseBucketFilter} from './filterBuckets'

const parse = (filter: string) => parseBucketFilter({filter})!

describe('filter buckets', () => {
	it.each([
		['assignees = alice', 'assignees ?= bob', ['bob'], ['alice']],
		['assignees in alice', 'assignees not in bob, inga', [], ['alice', 'bob', 'inga']],
		['assignees in alice', 'assignees != bob', [], ['alice', 'bob']],
		['assignees in alice', 'assignees ?!= bob', [], ['alice', 'bob']],
		['assignees in alice', 'labels in 5 && assignees in alice', ['alice'], []],
		['assignees not in alice', 'assignees in "alice"', ['alice'], []],
		['labels in 5', 'assignees in o\'brien', ['o\'brien'], []],
	])('moves assignees from %s to %s', (from, to, add, remove) => {
		expect(filterBucketChanges('assignees', parse(from), parse(to))).toEqual({add, remove})
	})

	it.each([
		'',
		'priority > 3',
		'assignees in alice, bob',
		'assignees in alice || labels in 5',
		'(assignees in alice)',
		'labels in urgent',
		'labels in 5 && done = false',
	])('refuses "%s"', filter => {
		expect(parseBucketFilter({filter})).toBeNull()
	})

	it('refuses a bucket with a search', () => {
		expect(parseBucketFilter({filter: 'labels in 5', s: 'report'})).toBeNull()
	})
})
