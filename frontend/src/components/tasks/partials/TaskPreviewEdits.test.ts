import {flushPromises, mount} from '@vue/test-utils'
import {defineComponent, ref} from 'vue'
import {beforeEach, expect, it, vi} from 'vitest'
import {normalizeTask} from '@/client/queries/tasks'
import TaskPreviewEdits from './TaskPreviewEdits.vue'

const task = normalizeTask({id: 10, project_id: 7, priority: 1, due_date: '2026-12-15T07:46:13Z'})
const mutation = vi.hoisted(() => ({mutateAsync: vi.fn()}))
vi.mock('@/client/queries/taskMutations', () => ({
	useUpdateTaskMutation: () => ({mutateAsync: mutation.mutateAsync, isPending: ref(false)}),
}))

beforeEach(() => {
	mutation.mutateAsync.mockReset()
})

function preview() {
	return mount(TaskPreviewEdits, {
		props: {task},
		global: {
			mocks: {$t: (key: string) => key},
			stubs: {
				EditAssignees: true,
				XButton: defineComponent({template: '<button><slot /></button>'}),
			},
		},
	})
}

it('saves only the edited field so changing priority cannot round the task date', async () => {
	const view = preview()
	mutation.mutateAsync.mockResolvedValue({})
	await view.get('select').setValue('3')
	await view.get('form').trigger('submit')
	await flushPromises()
	expect(mutation.mutateAsync).toHaveBeenCalledExactlyOnceWith({id: 10, priority: 3})
	expect(view.get('[role=status]').text()).toContain('已保存')
	view.unmount()
})

it('sends an explicit cleared date and retains the draft when the server rejects it', async () => {
	const view = preview()
	mutation.mutateAsync.mockRejectedValue(new Error('forbidden'))
	await view.get('input[type=datetime-local]').setValue('')
	await view.get('form').trigger('submit')
	await flushPromises()
	expect(mutation.mutateAsync).toHaveBeenCalledExactlyOnceWith({id: 10, due_date: ''})
	expect(view.get('[role=alert]').text()).toContain('未保存')
	expect(view.get<HTMLInputElement>('input[type=datetime-local]').element.value).toBe('')
	view.unmount()
})
