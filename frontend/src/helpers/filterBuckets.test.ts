import {describe, expect, it} from 'vitest'
import {filterBucketChanges, isMisspelledUsername, parseBucketFilter} from './filterBuckets'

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
		['labels in 5', 'assignees in bob && assignees = bob', ['bob'], []],
	])('moves assignees from %s to %s', (from, to, add, remove) => {
		expect(filterBucketChanges('assignees', parse(from), parse(to))).toEqual({add, remove})
	})

	it.each([
		'assignees in alice, bob',
		'assignees in alice || labels in 5',
		'(assignees in alice)',
		'labels in urgent',
		'labels in 5 && done = false',
		'labels not in 0',
		'labels in 05',
		'assignees in "o\\"brien"',
	])('refuses "%s"', filter => {
		expect(parseBucketFilter({filter})).toBeNull()
	})

	it('has nothing to apply for filters without assignees or labels', () => {
		expect(parse('priority > 3')).toEqual([])
	})

	it('refuses a bucket with a search', () => {
		expect(parseBucketFilter({filter: 'labels in 5', s: 'report'})).toBeNull()
	})

	it.each([
		['Alice', 'alice', true],
		['jose', 'josé', true],
		['alice', 'alice', false],
		['alice', 'alicia', false],
	])('treats "%s" as a misspelling of "%s": %s', (name, username, expected) => {
		expect(isMisspelledUsername(name, username)).toBe(expected)
	})
})
