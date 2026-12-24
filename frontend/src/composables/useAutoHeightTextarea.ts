import {ref, toValue, watch, type MaybeRefOrGetter} from 'vue'
import {debouncedWatch, tryOnMounted, useWindowSize} from '@vueuse/core'

// TODO: replace with field-sizing: content when all supported browsers have it
export function useAutoHeightTextarea(value: MaybeRefOrGetter<string>) {
	const textarea = ref<HTMLTextAreaElement | null>(null)

	function resize() {
		if (!textarea.value) return

		textarea.value.style.height = '0'
		textarea.value.style.height = textarea.value.scrollHeight + 'px'
	}

	tryOnMounted(() => {
		if (textarea.value) {
			// we don't want scrollbars
			textarea.value.style.overflowY = 'hidden'
		}
	})

	const {width: windowWidth} = useWindowSize()

	debouncedWatch(
		windowWidth,
		resize,
		{debounce: 200},
	)

	// It is not possible to get notified of a change of the value attribute of a textarea without workarounds (setTimeout) 
	// So instead we watch the value that we bound to it.
	watch(
		() => [textarea.value, toValue(value)],
		resize,
		{
			immediate: true, // calculate initial size
			flush: 'post', // resize after value change is rendered to DOM
		},
	)

	return {textarea}
}
