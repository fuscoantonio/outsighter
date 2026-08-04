import type { AppConfig } from '../api/config'

let current: AppConfig | null = null

export function setConfig(config: AppConfig): void {
	current = config
}

export function mapBounds(): [number, number, number, number] {
	if (!current) {
		throw new Error('the config was read before it was loaded')
	}
	return current.map.bounds
}
