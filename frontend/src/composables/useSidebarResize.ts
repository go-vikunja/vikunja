import {useUpdateFrontendSettingsMutation} from '@/client/queries/account'
import {ref, computed, onUnmounted} from 'vue'
import {useAuthStore} from '@/stores/auth'

import {useIsMobile} from '@/composables/useIsMobile'
const DEFAULT_SIDEBAR_WIDTH = 300
const MIN_SIDEBAR_WIDTH = 200
const MAX_SIDEBAR_WIDTH = 500

function clampWidth(width: number): number {
	return Math.max(MIN_SIDEBAR_WIDTH, Math.min(MAX_SIDEBAR_WIDTH, width))
}

// Shared state across all component instances
const isResizing = ref(false)
// Set while dragging and until the new width is saved
const dragWidth = ref<number | null>(null)

// Captured body styles to restore after resize
let previousUserSelect: string | undefined
let previousCursor: string | undefined

export function useSidebarResize() {
	const authStore = useAuthStore()
	const updateFrontendSettings = useUpdateFrontendSettingsMutation()
	const isMobile = useIsMobile()

	const sidebarWidthStyle = computed(() => {
		if (isMobile.value) {
			return '70vw'
		}
		const {sidebar_width} = authStore.settings.frontend_settings
		return `${dragWidth.value ?? clampWidth(sidebar_width ?? DEFAULT_SIDEBAR_WIDTH)}px`
	})

	function startResize(event: MouseEvent | TouchEvent) {
		if (isMobile.value) return

		event.preventDefault()
		isResizing.value = true

		document.addEventListener('mousemove', handleResize)
		document.addEventListener('mouseup', stopResize)
		document.addEventListener('touchmove', handleResize)
		document.addEventListener('touchend', stopResize)

		// Capture current styles and set new values
		previousUserSelect = document.body.style.userSelect
		previousCursor = document.body.style.cursor
		document.body.style.userSelect = 'none'
		document.body.style.cursor = 'ew-resize'
	}

	function handleResize(event: MouseEvent | TouchEvent) {
		if (!isResizing.value) return

		const clientX = 'touches' in event ? event.touches[0].clientX : event.clientX

		// Handle RTL direction
		const isRtl = document.dir === 'rtl'
		let newWidth: number

		if (isRtl) {
			newWidth = window.innerWidth - clientX
		} else {
			newWidth = clientX
		}

		dragWidth.value = clampWidth(newWidth)
	}

	function stopResize() {
		if (!isResizing.value) return

		isResizing.value = false

		document.removeEventListener('mousemove', handleResize)
		document.removeEventListener('mouseup', stopResize)
		document.removeEventListener('touchmove', handleResize)
		document.removeEventListener('touchend', stopResize)

		// Restore previous styles
		if (previousUserSelect !== undefined) {
			document.body.style.userSelect = previousUserSelect
			previousUserSelect = undefined
		}
		if (previousCursor !== undefined) {
			document.body.style.cursor = previousCursor
			previousCursor = undefined
		}

		// Save width to user settings
		saveWidth()
	}

	async function saveWidth() {
		const width = dragWidth.value
		const session = authStore.session
		// Only save if width actually changed
		if (width !== null && session && width !== authStore.settings.frontend_settings.sidebar_width) {
			await updateFrontendSettings.mutateAsync({
				id: session.id,
				type: session.type,
				frontendSettings: {sidebar_width: width},
			}).catch(() => {})
		}
		// Another drag may have started meanwhile.
		if (dragWidth.value === width) dragWidth.value = null
	}

	// Cleanup on unmount
	onUnmounted(stopResize)

	return {
		sidebarWidthStyle,
		isResizing,
		startResize,
		isMobile,
	}
}
