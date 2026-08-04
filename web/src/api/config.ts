export interface AppConfig {
	map: {
		bounds: [number, number, number, number]
	}
}

export async function fetchConfig(signal?: AbortSignal): Promise<AppConfig> {
	const response = await fetch('/api/config', { signal })
	if (!response.ok) {
		throw new Error(`the server answered ${response.status}`)
	}
	return (await response.json()) as AppConfig
}
