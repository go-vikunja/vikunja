import {mount} from '@vue/test-utils'
import {defineComponent, h} from 'vue'
import {afterEach, expect, it, vi} from 'vitest'

import {i18n} from '@/i18n'
import {useTaskDetailShortcuts} from './useTaskDetailShortcuts'

const TaskDetail = defineComponent({
	setup() {
		useTaskDetailShortcuts({
			task: () => ({}),
			taskTitle: () => '',
			onSave: vi.fn(),
			onDoneAndBack: vi.fn(),
		})
		return () => h('div')
	},
})

afterEach(() => {
	Reflect.deleteProperty(navigator, 'clipboard')
	Reflect.deleteProperty(document, 'execCommand')
})

it('copies the link of the task without HTTPS', () => {
	Object.defineProperty(navigator, 'clipboard', {
		configurable: true,
		value: undefined,
	})
	let copied = ''
	document.execCommand = () => {
		copied = (document.activeElement as HTMLTextAreaElement).value
		return true
	}
	const wrapper = mount(TaskDetail, {global: {plugins: [i18n]}})

	document.body.dispatchEvent(new KeyboardEvent('keydown', {
		key: '.',
		ctrlKey: true,
		bubbles: true,
	}))

	expect(copied).toBe(window.location.href)
	wrapper.unmount()
})
