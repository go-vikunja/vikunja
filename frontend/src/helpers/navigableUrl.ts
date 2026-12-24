// For values that reach window.location.href or :href, where a javascript: URL would run on our own origin.
export function isNavigableUrl(url: string): boolean {
	try {
		const {protocol} = new URL(url, window.location.origin)
		return protocol === 'http:' || protocol === 'https:'
	} catch {
		return false
	}
}

export function navigableUrl(url: string | undefined): string {
	return url && isNavigableUrl(url) ? url : ''
}
