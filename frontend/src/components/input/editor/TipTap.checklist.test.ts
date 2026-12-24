import {describe, it, expect} from 'vitest'
import {mount, flushPromises} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'

import TipTap from './TipTap.vue'
import en from '@/i18n/lang/en.json'

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

const checklist = `<ul data-type="taskList">
	<li data-type="taskItem" data-checked="false"><label><input type="checkbox"></label><div>
		<p>Parent</p>
		<ul><li><p>Bullet</p></li></ul>
		<ul data-type="taskList">
			<li data-type="taskItem" data-checked="false"><label><input type="checkbox"></label><div><p>Child</p></div></li>
		</ul>
	</div></li>
</ul>`

describe('TipTap checklist that arrives in preview mode', () => {
	it.each([
		['Parent', [true, false]],
		['Child', [false, true]],
		['Bullet', [false, false]],
	])('a click on the text %s checks %j', async (text, expected) => {
		const wrapper = mount(TipTap, {
			props: {modelValue: '<p>loading</p>'},
			global: {plugins: [i18n]},
			attachTo: document.body,
		})
		await flushPromises()
		await wrapper.setProps({modelValue: checklist})
		await flushPromises()

		await wrapper.findAll('p').find(p => p.text() === text)!.trigger('click')

		expect(wrapper.findAll<HTMLInputElement>('input[type=checkbox]').map(input => input.element.checked)).toEqual(expected)
		wrapper.unmount()
	})
})
