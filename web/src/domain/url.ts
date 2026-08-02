const SAFE_PROTOCOLS = new Set(['http:', 'https:'])

export function safeExternalUrl(raw: string | null): string | null {
	if (!raw) return null
	try {
		const parsed = new URL(raw, window.location.origin)
		return SAFE_PROTOCOLS.has(parsed.protocol) ? parsed.href : null
	} catch {
		return null
	}
}
