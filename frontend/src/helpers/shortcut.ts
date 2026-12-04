import {isAppleDevice} from '@/helpers/isAppleDevice'

// --- Types ---

export interface ParsedKey {
	code: string
	ctrl: boolean
	alt: boolean
	shift: boolean
	meta: boolean
	mod: boolean
}

// --- Core functions ---

export function parseKey(keyStr: string): ParsedKey {
	const parts = keyStr.split('+')
	const code = parts.pop() || ''
	const modifiers = new Set(parts.map(m => m.toLowerCase()))

	return {
		code,
		ctrl: modifiers.has('control'),
		alt: modifiers.has('alt'),
		shift: modifiers.has('shift'),
		meta: modifiers.has('meta'),
		mod: modifiers.has('mod'),
	}
}

export function matchesKey(event: Event, parsed: ParsedKey): boolean {
	const shortcut = eventToShortcutString(event)
	if (!shortcut) return false
	const actual = parseKey(shortcut)
	if (actual.code !== parsed.code) return false

	const isMac = isAppleDevice()

	const wantCtrl = parsed.ctrl || (!isMac && parsed.mod)
	const wantMeta = parsed.meta || (isMac && parsed.mod)

	if (actual.ctrl !== wantCtrl) return false
	if (actual.alt !== parsed.alt) return false
	if (actual.shift !== parsed.shift) return false
	if (actual.meta !== wantMeta) return false

	return true
}

// Typed as Event: autofill and password managers dispatch plain Events with type keydown.
export function eventToShortcutString(event: Event): string {
	if (!(event instanceof KeyboardEvent)) return ''
	if (event.isComposing || event.keyCode === 229 || event.getModifierState('AltGraph')) return ''
	if (['', 'Dead', 'Process', 'Compose', 'Unidentified', 'Control', 'Alt', 'Shift', 'Meta', 'AltGraph'].includes(event.key)) {
		return ''
	}

	let key = event.key
	if (/^[a-z]$/i.test(key)) {
		key = `Key${key.toUpperCase()}`
	} else if (/^\p{L}$/u.test(key) && !/\p{Script=Latin}/u.test(key) && /^Key[A-Z]$/.test(event.code)) {
		// Preserve letter shortcuts when switching to a non-Latin input layout.
		key = event.code
	} else if (key === '.') {
		key = 'Period'
	} else if (key === '/') {
		key = 'Slash'
	}

	const parts: string[] = []

	if (event.ctrlKey) parts.push('Control')
	if (event.altKey) parts.push('Alt')
	// Punctuation includes the Shift used to produce it (e.g. Danish Shift++ → ?).
	if (event.shiftKey && !/^[\p{P}\p{S}]$/u.test(event.key)) parts.push('Shift')
	if (event.metaKey) parts.push('Meta')

	parts.push(key)

	return parts.join('+')
}

export interface ShortcutDisplay {
	keys: string[]
	combination?: 'then'
}

function modifierToDisplayKey(modifier: string): string {
	switch (modifier) {
		case 'Control':
			return 'ctrl'
		case 'Meta':
			return '⌘'
		case 'Alt':
			return 'alt'
		case 'Shift':
			return 'shift'
		case 'Mod':
			return isAppleDevice() ? '⌘' : 'ctrl'
		default:
			return modifier.toLowerCase()
	}
}

function codeToDisplayKey(code: string): string {
	if (/^Key[A-Z]$/.test(code)) {
		return code.slice(3).toLowerCase()
	}

	switch (code) {
		case 'Slash':
			return '/'
		case 'Period':
			return '.'
		case 'Backspace':
			return 'backspace'
		case 'Delete':
			return 'delete'
		case 'Enter':
			return 'enter'
		case 'ArrowLeft':
			return '←'
		case 'ArrowRight':
			return '→'
		case 'ArrowUp':
			return '↑'
		case 'ArrowDown':
			return '↓'
		default:
			return code.toLowerCase()
	}
}

function bindingStepToDisplayKeys(step: string): string[] {
	const parts = step.split('+')
	const code = parts.pop() || ''

	return [
		...parts.map(modifierToDisplayKey),
		codeToDisplayKey(code),
	]
}

export function shortcutBindingToDisplay(binding: string): ShortcutDisplay {
	const steps = binding.split(' ')

	if (steps.length > 1) {
		return {
			keys: steps.flatMap(bindingStepToDisplayKeys),
			combination: 'then',
		}
	}

	return {
		keys: bindingStepToDisplayKeys(binding),
	}
}

// --- Form field detection ---

export function isFormField(target: EventTarget | null): boolean {
	if (!(target instanceof HTMLElement)) return false

	const tagName = target.tagName.toLowerCase()
	if (tagName === 'input' || tagName === 'textarea' || tagName === 'select') return true
	if (target.contentEditable === 'true') return true

	return false
}

export function isTypingTarget(event: Event): boolean {
	const target = (event as Event & {explicitOriginalTarget?: EventTarget}).explicitOriginalTarget || event.target
	if (target instanceof Element && target.shadowRoot) return true
	return isFormField(target)
}

export function isInteractiveTarget(event: Event) {
	return event.target instanceof Element
		&& event.target.closest('a, button, label, input, select, textarea, .favorite, [role="button"]') !== null
}

// --- Install / Uninstall ---

const SEQUENCE_TIMEOUT = 1500

interface Binding {
	keys: ParsedKey[][]
	el: HTMLElement
}

const bindings = new Set<Binding>()
const elementBindings = new WeakMap<HTMLElement, Binding>()

interface ActiveSequence {
	binding: Binding
	sequenceIndex: number
	step: number
}

let activeSequences: ActiveSequence[] = []
let sequenceTimer: ReturnType<typeof setTimeout> | null = null

function resetSequence() {
	activeSequences = []
	if (sequenceTimer !== null) {
		clearTimeout(sequenceTimer)
		sequenceTimer = null
	}
}

function globalKeydownHandler(event: KeyboardEvent) {
	if (event.defaultPrevented) return
	if (event.isComposing) return
	if (event.repeat) return

	if (isTypingTarget(event)) return

	// If sequences are in progress, only advance those — skip single-key shortcuts
	if (activeSequences.length > 0) {
		const stillActive: ActiveSequence[] = []

		for (const active of activeSequences) {
			const sequence = active.binding.keys[active.sequenceIndex]
			if (matchesKey(event, sequence[active.step])) {
				if (active.step + 1 === sequence.length) {
					// Sequence complete
					event.preventDefault()
					active.binding.el.click()
					resetSequence()
					return
				}
				stillActive.push({...active, step: active.step + 1})
			}
		}

		if (stillActive.length > 0) {
			activeSequences = stillActive
			if (sequenceTimer !== null) clearTimeout(sequenceTimer)
			sequenceTimer = setTimeout(resetSequence, SEQUENCE_TIMEOUT)
			event.preventDefault()
			return
		}

		// No active sequences matched this key — reset and fall through
		resetSequence()
	}

	// Check single-key shortcuts
	for (const binding of bindings) {
		for (const sequence of binding.keys) {
			if (sequence.length === 1 && matchesKey(event, sequence[0])) {
				event.preventDefault()
				binding.el.click()
				return
			}
		}
	}

	// Try to start new sequences
	const newActive: ActiveSequence[] = []
	for (const binding of bindings) {
		for (let i = 0; i < binding.keys.length; i++) {
			const sequence = binding.keys[i]
			if (sequence.length > 1 && matchesKey(event, sequence[0])) {
				newActive.push({binding, sequenceIndex: i, step: 1})
			}
		}
	}

	if (newActive.length > 0) {
		activeSequences = newActive
		sequenceTimer = setTimeout(resetSequence, SEQUENCE_TIMEOUT)
		event.preventDefault()
	}
}

let listenerInstalled = false

function ensureListener() {
	if (!listenerInstalled) {
		document.addEventListener('keydown', globalKeydownHandler)
		listenerInstalled = true
	}
}

function maybeRemoveListener() {
	if (bindings.size === 0 && listenerInstalled) {
		document.removeEventListener('keydown', globalKeydownHandler)
		listenerInstalled = false
	}
}

/**
 * Install a shortcut on an element -- clicking it when shortcut fires.
 * Handles sequences (space-separated keys like 'KeyG KeyO').
 */
export function install(el: HTMLElement, shortcut: string): void {
	const sequences = shortcut.split(' ').reduce<string[][]>((acc, part) => {
		// Each space-separated token is a step in the sequence
		if (acc.length === 0) acc.push([])
		acc[0].push(part)
		return acc
	}, [])

	const keys = sequences.map(seq => seq.map(parseKey))

	const binding: Binding = {keys, el}
	bindings.add(binding)
	elementBindings.set(el, binding)

	ensureListener()
}

/**
 * Remove an element's shortcut binding.
 */
export function uninstall(el: HTMLElement): void {
	const binding = elementBindings.get(el)
	if (binding) {
		bindings.delete(binding)
		elementBindings.delete(el)
	}

	maybeRemoveListener()
}
