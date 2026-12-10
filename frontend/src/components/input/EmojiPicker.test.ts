import {readFile} from 'node:fs/promises'
import {resolve} from 'node:path'
import {afterEach, beforeEach, expect, it, vi} from 'vitest'
import {flushPromises, mount} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import catalog from 'emoji-picker-element-data/en/emojibase/data.json?raw'
import en from '@/i18n/lang/en.json'
import {__resetEmojiCacheForTest} from './editor/emoji/emojiData'
import * as semanticSearch from './editor/emoji/emojiSemanticSearch'
import EmojiPicker from './EmojiPicker.vue'

vi.mock('./editor/emoji/emojiSupport', () => ({maxSupportedEmojiVersion: () => Infinity}))

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})
const mountPicker = () => mount(EmojiPicker, {global: {plugins: [i18n], stubs: {XButton: true}}})

beforeEach(() => {
	__resetEmojiCacheForTest()
	localStorage.clear()
})

afterEach(() => {
	vi.unstubAllGlobals()
	vi.restoreAllMocks()
})

it('keeps shortcode results usable while loading, then searches the current phrase by meaning', async () => {
	let finishLoading!: (response: Response) => void
	const pending = new Promise<Response>(resolve => { finishLoading = resolve })
	const fetch = vi.fn((url: string) => url.includes('.bin') ? pending : Promise.resolve(new Response(catalog)))
	vi.stubGlobal('fetch', fetch)

	const picker = mountPicker()
	await flushPromises()
	expect(fetch).toHaveBeenCalledTimes(1)
	const search = picker.get('input')
	await search.setValue(':rocket:')
	expect(picker.get('.emoji-button').text()).toBe('🚀')
	await search.setValue('visiting the dentist')
	expect(picker.findAll('.emoji-button')).toHaveLength(0)
	expect(picker.get('[role=group]').attributes('aria-busy')).toBe('true')
	expect(fetch).toHaveBeenCalledTimes(2)
	const bytes = await readFile(resolve('src/assets/emoji-search/index.bin'))
	finishLoading(new Response(new Uint8Array(bytes)))
	await flushPromises()
	const teeth = picker.findAll('.emoji-button').slice(0, 5).find(button => button.text() === '🦷')
	expect(teeth).toBeDefined()
	await teeth!.trigger('click')
	expect(picker.emitted('select')).toEqual([['🦷']])

	await search.setValue('happy')
	expect(picker.get('.emoji-button').text()).toBe('😀')
	await search.setValue('travel')
	expect(picker.findAll('.emoji-button').slice(0, 8).map(button => button.text())).toContain('🛫')

	await search.setValue('zzzzqwerty')
	expect(picker.findAll('.emoji-button')).toHaveLength(0)
	await search.setValue('rocket')
	const glyphs = picker.findAll('.emoji-button').map(button => button.text())
	expect(glyphs[0]).toBe('🚀')
	expect(new Set(glyphs).size).toBe(glyphs.length)
	picker.unmount()
})

it('falls back to literal search when the semantic index is unavailable', async () => {
	const loader = vi.spyOn(semanticSearch, 'loadEmojiSemanticSearch').mockRejectedValue(new Error('Offline'))
	vi.stubGlobal('fetch', vi.fn(async () => new Response(catalog)))
	const picker = mountPicker()
	await flushPromises()
	await picker.get('input').setValue('visiting the dentist')
	await flushPromises()
	expect(picker.get('[role=status]').text()).toBe(i18n.global.t('input.editor.emoji.empty'))
	await picker.get('input').setValue(':rocket:')
	expect(picker.get('.emoji-button').text()).toBe('🚀')
	expect(loader).toHaveBeenCalledTimes(1)
	picker.unmount()
})

it('keeps the focused reaction active when semantic results reorder the grid', async () => {
	const {promise, resolve} = Promise.withResolvers<semanticSearch.EmojiSemanticSearch>()
	vi.spyOn(semanticSearch, 'loadEmojiSemanticSearch').mockReturnValue(promise)
	vi.stubGlobal('fetch', vi.fn(async () => new Response(catalog)))
	const picker = mount(EmojiPicker, {attachTo: document.body, global: {plugins: [i18n], stubs: {XButton: true}}})
	try {
		await flushPromises()
		await picker.get('input').setValue('happy')
		const [first, second] = picker.findAll<HTMLButtonElement>('.emoji-button')
		first.element.focus()
		resolve(() => [second.text()])
		await flushPromises()
		expect(picker.get('.emoji-button').text()).toBe(second.text())
		expect(document.activeElement).toBe(first.element)
		expect(first.attributes('tabindex')).toBe('0')
	} finally {
		picker.unmount()
	}
})
