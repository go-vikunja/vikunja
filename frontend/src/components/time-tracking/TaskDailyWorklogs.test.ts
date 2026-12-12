import {flushPromises, mount} from '@vue/test-utils'
import {QueryClient, VueQueryPlugin} from '@tanstack/vue-query'
import {defineComponent} from 'vue'
import {createI18n} from 'vue-i18n'
import zhCN from '@/i18n/lang/zh-CN.json'
import {expect, it, vi} from 'vitest'

import TaskDailyWorklogs from './TaskDailyWorklogs.vue'

const sdk = vi.hoisted(() => ({
	worklogsList: vi.fn(async () => ({data: {items: [
		{id: 1, user_id: 1, username: 'author', minutes: 45, work_date: '2026-10-19', can_edit: false},
		{id: 2, user_id: 2, username: 'teammate', minutes: 60, work_date: '2026-10-19', can_edit: true},
		{id: 3, user_id: 42, username: 'my-account', minutes: 90, work_date: '2026-10-19', can_edit: true},
	]}})),
	worklogsSummary: vi.fn(async () => ({data: {total_minutes: 195, record_count: 3}})),
	worklogsHistory: vi.fn(async () => ({data: {items: [{
		id: 1,
		editor_id: 2,
		editor_username: 'editor',
		created: '2026-10-20T00:00:00Z',
		previous_minutes: 30,
		minutes: 45,
		previous_comment: 'old note',
		comment: 'new note',
	}]}})),
}))

vi.mock('vue-router', async importOriginal => ({
	...await importOriginal<typeof import('vue-router')>(),
	useRoute: () => ({hash: ''}),
}))
vi.mock('@/client/generated', () => sdk)
vi.mock('@/stores/auth', () => ({
	useAuthStore: () => ({info: {id: 42}, settings: {frontend_settings: {}}}),
}))
vi.mock('@/message', () => ({
	error: vi.fn(),
	success: vi.fn(),
}))

it('shows all returned authors, uses API edit permissions, and loads history on demand', async () => {
	const wrapper = mount(TaskDailyWorklogs, {
		props: {taskId: 32, projectId: 3},
		global: {
			plugins: [
				[VueQueryPlugin, {queryClient: new QueryClient({defaultOptions: {queries: {retry: false}}})}],
				createI18n({legacy: false, locale: 'zh-CN', messages: {'zh-CN': zhCN}}),
			],
			stubs: {
				XButton: defineComponent({template: '<button><slot /></button>'}),
				RouterLink: true,
			},
		},
	})
	await flushPromises()

	expect(sdk.worklogsList).toHaveBeenCalledWith(expect.objectContaining({
		query: expect.objectContaining({task_id: 32, project_id: 3, user_id: 0}),
	}))
	const [readonly, editable, own] = wrapper.findAll('.task-worklogs__entry')
	expect(readonly!.text()).toContain('author')
	expect(readonly!.text()).not.toContain('编辑')
	expect(editable!.text()).toContain('编辑')
	expect(editable!.text()).not.toContain('删除')
	expect(own!.text()).toContain('删除')
	expect(sdk.worklogsHistory).not.toHaveBeenCalled()
	const historyButton = readonly!.get('button')
	expect(historyButton.text()).toBe('修改历史')
	await historyButton.trigger('click')
	await flushPromises()
	expect(sdk.worklogsHistory).toHaveBeenCalledWith(expect.objectContaining({path: {id: 1}}))
	expect(wrapper.text()).toContain('editor')
	expect(wrapper.text()).toContain('备注：old note → new note')
	expect(wrapper.text()).toContain('时长（分钟）：30 → 45')
	wrapper.unmount()
})
