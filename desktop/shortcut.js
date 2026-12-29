// Shift alone is no protection: the shortcut is system-wide, so a bare letter would be swallowed everywhere.
const STRONG_MODIFIERS = new Set([
	'cmdorctrl', 'commandorcontrol', 'ctrl', 'control', 'cmd', 'command',
	'alt', 'option', 'super', 'meta',
])

// Accepts only: one or more modifiers (at least one strong) plus exactly one other key.
function isValidQuickEntryShortcut(accelerator) {
	if (typeof accelerator !== 'string') {
		return false
	}
	const parts = accelerator.split('+')
	if (parts.some(part => part.trim() === '')) {
		return false
	}
	const lower = parts.map(part => part.trim().toLowerCase())
	const modifiers = lower.filter(part => STRONG_MODIFIERS.has(part) || part === 'shift')
	const keys = lower.length - modifiers.length
	return keys === 1 && modifiers.some(part => STRONG_MODIFIERS.has(part))
}

module.exports = {isValidQuickEntryShortcut}
