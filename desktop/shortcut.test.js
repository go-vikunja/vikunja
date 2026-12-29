const test = require('node:test')
const assert = require('node:assert')
const {isValidQuickEntryShortcut} = require('./shortcut.js')

test('accepts modifier plus one key', () => {
	for (const s of ['CmdOrCtrl+Shift+A', 'Ctrl+Alt+Space', 'Alt+F1', 'Super+1', 'Command+,', 'Option+Plus', 'cmdorctrl+a']) {
		assert.ok(isValidQuickEntryShortcut(s), s)
	}
})

test('refuses anything else', () => {
	for (const s of ['A', 'Enter', 'F1', 'Shift+A', 'CmdOrCtrl', 'Ctrl+Shift', 'Ctrl+A+B', 'bogus string', 'Ctrl+', '+A', 'Ctrl++', '', null, undefined, 42]) {
		assert.ok(!isValidQuickEntryShortcut(s), String(s))
	}
})
