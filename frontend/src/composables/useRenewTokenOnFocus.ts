import {watch} from 'vue'
import {useEventListener} from '@vueuse/core'

import {useAuthStore} from '@/stores/auth'
import {MILLISECONDS_A_SECOND} from '@/constants/date'
import {serverNowSeconds} from '@/helpers/serverClock'

// Refresh the token 60 seconds before it expires to avoid API calls hitting 401.
const REFRESH_BUFFER_SECONDS = 60

export function useRenewTokenOnFocus() {
	const authStore = useAuthStore()
	let refreshTimer: ReturnType<typeof setTimeout> | undefined

	// Schedule a proactive refresh based on the JWT's exp claim.
	// Logging out clears the session, which cancels it.
	watch(() => authStore.session?.exp, exp => {
		clearTimeout(refreshTimer)

		if (!authStore.authenticated || exp === undefined) {
			return
		}

		const refreshIn = Math.max(exp - serverNowSeconds() - REFRESH_BUFFER_SECONDS, 0)
		refreshTimer = setTimeout(() => authStore.renewToken(), refreshIn * MILLISECONDS_A_SECOND)
	}, {immediate: true})

	// Try renewing the token every time vikunja is loaded initially
	// (When opening the browser the focus event is not fired)
	authStore.renewToken()

	// Check if the token is still valid if the window gets focus again to maybe renew it.
	// This handles the case where the laptop was suspended and the timer didn't fire.
	useEventListener('focus', () => {
		if (!authStore.authenticated) {
			return
		}

		const expiresIn = authStore.session
			? authStore.session.exp - serverNowSeconds()
			: 0

		// If the token expires within the buffer window, refresh now.
		if (expiresIn < REFRESH_BUFFER_SECONDS) {
			authStore.renewToken()
		}
	})
}
