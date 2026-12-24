import {describe, it, expect, vi} from 'vitest'
import {mount} from '@vue/test-utils'
import {nextTick, type Component} from 'vue'

import CommandsList from './CommandsList.vue'
import EmojiList from './emoji/EmojiList.vue'
import MentionList from './mention/MentionList.vue'
import FilterCommandsList from '@/components/input/filter/FilterCommandsList.vue'

const names = ['one', 'two', 'three']

describe.each([
	['slash command', CommandsList, names.map(name => ({title: name, description: name, icon: 'font'}))],
	['mention', MentionList, names.map(name => ({id: name, label: name, username: name}))],
	['emoji', EmojiList, names.map(name => ({emoji: name, shortcode: name, annotation: name}))],
	['filter', FilterCommandsList, names.map(name => ({id: name, title: name, fieldType: 'projects'}))],
])('%s list', (_, list, items) => {
	function mountList(rows: unknown[], loading = false) {
		const command = vi.fn()
		const wrapper = mount(list as Component, {
			props: {items: rows, command, loading},
			global: {stubs: {Icon: true, UserAvatar: true}, mocks: {$t: (key: string) => key}},
		})
		const press = (key: string, options = {}) => (wrapper.vm as unknown as {
			onKeyDown: (props: {event: KeyboardEvent}) => boolean
		}).onKeyDown({event: new KeyboardEvent('keydown', {key, ...options})})
		return {command, press, wrapper}
	}

	it.each([
		[[], 0],
		[['ArrowDown'], 1],
		[['ArrowDown', 'ArrowDown', 'ArrowDown'], 0],
		[['ArrowUp'], 2],
	])('accepts the selected row after %j', (keys, index) => {
		const {command, press} = mountList(items)

		for (const key of [...keys, 'Enter']) {
			expect(press(key)).toBe(true)
		}

		expect(command).toHaveBeenCalledExactlyOnceWith(items[index])
	})

	it('keeps the selected row in view', async () => {
		const scrollIntoView = vi.spyOn(Element.prototype, 'scrollIntoView')

		mountList(items).press('ArrowDown')
		await nextTick()

		expect(scrollIntoView.mock.contexts).toEqual([expect.objectContaining({
			className: expect.stringContaining('is-selected'),
			textContent: expect.stringContaining('two'),
		})])
		scrollIntoView.mockRestore()
	})

	it('waits for the result of a running search with Enter, but not with a click', async () => {
		const {command, press, wrapper} = mountList(items, true)

		expect(press('Enter')).toBe(true)
		expect(command).not.toHaveBeenCalled()

		await wrapper.findAll('button')[1].trigger('click')
		expect(command).toHaveBeenCalledExactlyOnceWith(items[1])
	})

	it('leaves Enter alone while an input method is composing', () => {
		const {command, press} = mountList(items)

		expect(press('Enter', {isComposing: true})).toBe(false)
		expect(command).not.toHaveBeenCalled()
	})

	it('accepts with Tab only in the emoji list', () => {
		expect(mountList(items).press('Tab')).toBe(list === EmojiList)
	})

	it.each(['Enter', 'ArrowUp', 'ArrowDown'])('leaves %s to the editor without suggestions', key => {
		expect(mountList([]).press(key)).toBe(false)
	})
})
