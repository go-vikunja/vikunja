import {flushPromises, mount} from '@vue/test-utils'
import type {Editor} from '@tiptap/core'
import {EditorView} from '@tiptap/pm/view'
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {ref} from 'vue'
import {createI18n} from 'vue-i18n'

import FilterInput from './FilterInput.vue'
import en from '@/i18n/lang/en.json'

vi.mock('@/composables/useLabels', () => ({
	useLabels: () => ({
		labels: ref([]),
		isPending: ref(false),
		getLabelByExactTitle: () => undefined,
		filterLabelsByQuery: () => [{id: 1, title: 'foo'}, {id: 2, title: 'foo bar'}],
	}),
}))
vi.mock('@/composables/useProjects', () => ({useProjects: () => ({})}))

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

async function mountInput() {
	const wrapper = mount(FilterInput, {
		attachTo: document.body,
		global: {plugins: [i18n], stubs: {DatepickerWithValues: true}},
	})
	await flushPromises()
	const dom = wrapper.find('.ProseMirror').element as HTMLElement & {editor: Editor}

	return {
		wrapper,
		text: () => dom.editor.getText(),
		press: (key: string) => dom.dispatchEvent(new KeyboardEvent('keydown', {key, bubbles: true, cancelable: true})),
		async type(text: string) {
			dom.editor.commands.insertContent(text)
			await new Promise(resolve => setTimeout(resolve))
			await flushPromises()
		},
	}
}

describe('Enter in the filter input', () => {
	let inputs: Awaited<ReturnType<typeof mountInput>>[]

	beforeEach(async () => {
		vi.spyOn(EditorView.prototype, 'coordsAtPos').mockReturnValue({top: 0, bottom: 0, left: 0, right: 0})
		inputs = [await mountInput(), await mountInput()]
	})

	afterEach(() => {
		inputs.forEach(({wrapper}) => wrapper.unmount())
		vi.restoreAllMocks()
	})

	it('accepts a suggestion in every input on the page', async () => {
		for (const {type, press, text} of inputs) {
			await type('labels = fo')
			press('ArrowDown')
			press('Enter')
			expect(text()).toBe('labels = foo bar')
		}
	})

	it('does not add a line without suggestions', async () => {
		const [{type, press, text}] = inputs
		await type('done = false')
		press('Enter')
		expect(text()).toBe('done = false')
	})
})
