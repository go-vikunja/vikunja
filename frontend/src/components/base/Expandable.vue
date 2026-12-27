<template>
	<transition
		name="expandable-slide"
		@beforeEnter="beforeEnter"
		@enter="enter"
		@afterEnter="afterEnter"
		@enterCancelled="enterCancelled"
		@beforeLeave="beforeLeave"
		@leave="leave"
		@afterLeave="afterLeave"
		@leaveCancelled="leaveCancelled"
	>
		<div
			v-if="open"
			class="expandable"
		>
			<slot />
		</div>
	</transition>
</template>

<script setup lang="ts">
// the logic of this component is loosely based on this article
// https://gomakethings.com/how-to-add-transition-animations-to-vanilla-javascript-show-and-hide-methods/#putting-it-all-together

defineProps<{
	/** Whether the Expandable is open or not */
	open?: boolean,
}>()

/**
 * Get the natural height of the element
 */
function getHeight(el: HTMLElement) {
	const { display } = el.style // save display property
	el.style.display = 'block' // Make it visible
	const height = `${el.scrollHeight}px` // Get its height
	el.style.display = display // revert to original display property
	return height
}

/**
 * force layout of element changes
 * https://gist.github.com/paulirish/5d52fb081b3570c81e3a
 */
function forceLayout(el: HTMLElement) {
	// eslint-disable-next-line @typescript-eslint/no-unused-expressions
	el.offsetTop
}

/* ######################################################################
# The following functions are called by the js hooks of the transitions.
# They follow the original hook order of the vue transition component
# see: https://vuejs.org/guide/built-ins/transition.html#javascript-hooks
###################################################################### */

function beforeEnter(el: Element) {
	const htmlEl = el as HTMLElement
	htmlEl.style.height = '0'
	htmlEl.style.willChange = 'height'
	htmlEl.style.backfaceVisibility = 'hidden'
	forceLayout(htmlEl)
}

// the done callback is optional when
// used in combination with CSS
function enter(el: Element) {
	const htmlEl = el as HTMLElement
	const height = getHeight(htmlEl) // Get the natural height
	htmlEl.style.height = height // Update the height
}

function afterEnter(el: Element) {
	removeHeight(el as HTMLElement)
}

function enterCancelled(el: Element) {
	removeHeight(el as HTMLElement)
}

function beforeLeave(el: Element) {
	const htmlEl = el as HTMLElement
	// Give the element a height to change from
	htmlEl.style.height = `${htmlEl.scrollHeight}px`
	forceLayout(htmlEl)
}

function leave(el: Element) {
	const htmlEl = el as HTMLElement
	// Set the height back to 0
	htmlEl.style.height = '0'
	htmlEl.style.willChange = ''
	htmlEl.style.backfaceVisibility = ''
}

function afterLeave(el: Element) {
	removeHeight(el as HTMLElement)
}

function leaveCancelled(el: Element) {
	removeHeight(el as HTMLElement)
}

function removeHeight(el: HTMLElement) {
	el.style.height = ''
}
</script>

<style lang="scss" scoped>
$transition-time: 300ms;

// https://easings.net/#easeInQuint
$ease-in-quint: cubic-bezier(0.64, 0, 0.78, 0);
// https://easings.net/#easeInOutQuint
$ease-in-out-quint: cubic-bezier(0.83, 0, 0.17, 1);

.expandable-slide-enter-active,
.expandable-slide-leave-active {
  transition:
    opacity $transition-time $ease-in-quint,
    height $transition-time $ease-in-out-quint;
  overflow: hidden;
}

.expandable-slide-leave-to {
  opacity: 0;
}
</style>
