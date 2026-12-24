import type {Directive, DirectiveBinding} from 'vue'
import {vTooltip} from 'floating-vue'

// A <dialog> opened via showModal() and an open popover are in the browser's top
// layer. floating-vue teleports tooltips to <body> by default, so they render
// *below* it and are not visible. Teleporting them into it keeps them on top.
function buildBinding(el: Element, binding: DirectiveBinding): DirectiveBinding {
	const container = el.closest('dialog, [popover]')
	if (!container) {
		return binding
	}

	const value = binding.value
	let normalized: Record<string, unknown>
	if (typeof value === 'string') {
		normalized = {content: value}
	} else if (value && typeof value === 'object') {
		normalized = {...value as Record<string, unknown>}
	} else {
		return binding
	}

	if (normalized.container === undefined) {
		normalized.container = container
		// Popups scroll, which would clip an absolutely positioned tooltip.
		normalized.strategy = 'fixed'
	}

	return {...binding, value: normalized}
}

// Bind via `mounted` rather than `beforeMount` so the element is already
// attached to the DOM — otherwise `el.closest()` cannot find the ancestor.
const tooltip: Directive<Element, unknown> = {
	mounted(el, binding) {
		// eslint-disable-next-line @typescript-eslint/no-explicit-any
		;(vTooltip as any).beforeMount(el, buildBinding(el, binding))
	},
	updated(el, binding) {
		// eslint-disable-next-line @typescript-eslint/no-explicit-any
		;(vTooltip as any).updated(el, buildBinding(el, binding))
	},
	beforeUnmount(el) {
		// eslint-disable-next-line @typescript-eslint/no-explicit-any
		;(vTooltip as any).beforeUnmount(el)
	},
}

export default tooltip
