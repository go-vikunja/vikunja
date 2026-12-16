import {nextTick, watch} from 'vue'

type FocusTarget = () => HTMLElement | null | undefined

// Lost: dropped to <body> with a removed element, or still on what started the action.
export function focusIsLost(trigger: Element | null) {
	const active = document.activeElement
	return !active || active === document.body || active === trigger
}

function focusFirst(targets: FocusTarget[]) {
	for (const target of targets) {
		const element = target()
		if (element?.isConnected) {
			element.focus()
			return
		}
	}
}

// Call when the action starts; the returned function never steals focus the user moved elsewhere.
export function captureFocus() {
	const trigger = document.activeElement
	return async (...targets: FocusTarget[]) => {
		await nextTick()
		await Promise.all([...document.querySelectorAll('dialog[open][data-closing]')].map(dialog =>
			new Promise<void>(resolve => dialog.addEventListener('close', () => resolve(), {once: true})),
		))
		if (focusIsLost(trigger)) {
			focusFirst(targets)
		}
	}
}

export function useFocusAfterRemoval(isShown: () => boolean, target: FocusTarget) {
	watch(isShown, async (shown, wasShown) => {
		if (!wasShown || shown) {
			return
		}
		await nextTick()
		if (focusIsLost(null)) {
			focusFirst([target])
		}
	})
}
