import {expect, it} from 'vitest'

import {kanbanBucketTitle} from './kanbanBucketTitle'

const view = {default_bucket_id: 10, done_bucket_id: 12, bucket_configuration_mode: 'manual'}
const translations: Record<string, string> = {todo: '待办', doing: '进行中', done: '已完成'}
const translate = (key: string) => translations[key.split('.').at(-1) ?? ''] ?? key

it('translates the three original default bucket labels', () => {
	expect(kanbanBucketTitle({id: 10, title: 'To-Do'}, view, translate)).toBe('待办')
	expect(kanbanBucketTitle({id: 11, title: 'Doing'}, view, translate)).toBe('进行中')
	expect(kanbanBucketTitle({id: 12, title: 'Done'}, view, translate)).toBe('已完成')
})

it('preserves renamed buckets, custom buckets and filter-derived groups', () => {
	expect(kanbanBucketTitle({id: 10, title: '待排任务'}, view, translate)).toBe('待排任务')
	expect(kanbanBucketTitle({id: 14, title: 'Doing'}, view, translate)).toBe('Doing')
	expect(kanbanBucketTitle({id: 12, title: 'Done'}, {...view, bucket_configuration_mode: 'filter'}, translate)).toBe('Done')
})
