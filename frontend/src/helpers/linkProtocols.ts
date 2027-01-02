export function getConfiguredLinkProtocols(configured: unknown): string[] {
	if (!Array.isArray(configured)) {
		return []
	}

	const protocols = new Set<string>()
	for (const candidate of configured) {
		// Linkify rejects repeated or trailing hyphens when TipTap registers a scheme.
		if (typeof candidate !== 'string' || candidate.trim() !== candidate || !/^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$/i.test(candidate)) {
			continue
		}

		protocols.add(candidate.toLowerCase())
	}

	return [...protocols]
}
