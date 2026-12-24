import {test, expect} from 'vitest'

import {needsDarkText} from './needsDarkText'

test('dark color', () => {
	const color = '#111111'
	expect(needsDarkText(color)).toBe(false)
})

test('light color', () => {
	const color = '#DDDDDD'
	expect(needsDarkText(color)).toBe(true)
})

test('default dark', () => {
	const color = ''
	expect(needsDarkText(color)).toBe(true)
})
