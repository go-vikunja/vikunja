import {expect, it} from 'vitest'

import {isValidHttpUrl} from './isValidHttpUrl'

it.each([
	['https://example.com', true],
	['HTTP://example.com', true],
	['javascript:alert(1)', false],
	['data:text/html,x', false],
	['/relative', false],
])('checks that %s is an absolute http or https url', (url, expected) => {
	expect(isValidHttpUrl(url)).toBe(expected)
})
