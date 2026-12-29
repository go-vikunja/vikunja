import {describe, expect, it, vi} from 'vitest'
import {mergeRecordMessages, parseRecordMessage, type RecordMessage} from './recordMessages'

vi.mock('@/message', () => ({error: vi.fn(), success: vi.fn()}))

const RECORD = {
	id: 42,
	project_id: 12,
	title: 'Renamed',
	labels: [],
	assignees: [],
	reminders: [],
	attachments: [],
}
const TASK = {
	resource: 'task',
	id: 42,
	project_id: 12,
	record: RECORD,
	placements: [{
		project_view_id: 3,
		bucket_id: 7,
		position: 1024,
	}],
}

function parse(event: string, data: unknown): RecordMessage {
	const message = parseRecordMessage(event, data)
	if (!message) throw new Error('Message was rejected')
	return message
}

describe('parseRecordMessage', () => {
	it('reads every message of the contract', () => {
		expect(parse('record.created', TASK)).toMatchObject({operation: 'created', id: 42, changed_fields: []})
		expect(parse('record.updated', {...TASK, changed_fields: ['title']}))
			.toMatchObject({operation: 'updated', placements: TASK.placements, changed_fields: ['title']})
		expect(parse('record.deleted', {resource: 'task', id: 42, project_id: 12}))
			.toEqual({resource: 'task', operation: 'deleted', id: 42, project_id: 12})
		expect(parse('record.deleted', {resource: 'project', id: 12}))
			.toEqual({resource: 'project', operation: 'deleted', id: 12})
		expect(parse('record.invalidated', {resource: 'project', id: 12}))
			.toEqual({resource: 'project', operation: 'invalidated', id: 12})
	})

	it('drops viewer-specific fields a server should not have sent', () => {
		const message = parse('record.updated', {
			...TASK,
			record: {
				...RECORD,
				is_favorite: false,
				bucket_id: 0,
				position: 0,
				related_tasks: {},
			},
		})
		expect(message).toMatchObject({record: {title: 'Renamed'}})
		expect(Object.keys((message as {record: object}).record))
			.not.toEqual(expect.arrayContaining([expect.stringMatching(/is_favorite|bucket_id|position|related_tasks/)]))
	})

	it.each([
		['another event', 'timer.created', TASK],
		['an unknown resource', 'record.updated', {...TASK, resource: 'label'}],
		['an inherited property as resource', 'record.updated', {...TASK, resource: 'toString'}],
		['no object', 'record.updated', null],
		['an invalid id', 'record.updated', {...TASK, id: '42'}],
		['no project', 'record.deleted', {resource: 'task', id: 42}],
		['an invalidated task', 'record.invalidated', TASK],
		['an updated project', 'record.updated', {resource: 'project', id: 12}],
		['no record', 'record.updated', {...TASK, record: undefined}],
		['a record of another task', 'record.updated', {...TASK, record: {...RECORD, id: 43}}],
		['a record of another project', 'record.updated', {...TASK, record: {...RECORD, project_id: 13}}],
		['a null collection', 'record.updated', {...TASK, record: {...RECORD, labels: null}}],
		['a malformed placement', 'record.updated', {...TASK, placements: [{project_view_id: 3}]}],
		['malformed changed fields', 'record.updated', {...TASK, changed_fields: 'title'}],
	])('ignores %s', (_reason, event, data) => {
		expect(parseRecordMessage(event, data)).toBeNull()
	})
})

describe('mergeRecordMessages', () => {
	const update = (changed_fields: string[], record = {}) => parse('record.updated', {
		...TASK,
		record: {...RECORD, ...record},
		changed_fields,
	})
	const deletion = (project_id: number) => parse('record.deleted', {resource: 'task', id: 42, project_id})

	it('keeps the latest record and every changed field', () => {
		expect(mergeRecordMessages(update(['title', 'done']), update(['done', 'position'], {title: 'Again'})))
			.toMatchObject({
				operation: 'updated',
				record: {title: 'Again'},
				changed_fields: ['title', 'done', 'position'],
			})
	})

	it('keeps an updated creation a creation', () => {
		expect(mergeRecordMessages(parse('record.created', TASK), update(['title'], {title: 'Again'})))
			.toMatchObject({operation: 'created', record: {title: 'Again'}})
	})

	it('treats a task that came back after a deletion as entering its project', () => {
		expect(mergeRecordMessages(deletion(11), update([])))
			.toMatchObject({operation: 'created', changed_fields: ['project_id']})
	})

	it('removes copies in every project when the held move was never applied', () => {
		expect(mergeRecordMessages(update(['project_id']), deletion(12))).toMatchObject({project_id: null})
		expect(mergeRecordMessages(deletion(11), deletion(12))).toMatchObject({project_id: null})
		expect(mergeRecordMessages(update(['title']), deletion(12))).toMatchObject({project_id: 12})
	})
})
