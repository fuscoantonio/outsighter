import type { Event } from '../domain/event'
import { safeExternalUrl } from '../domain/url'

export const FETCH_MARGIN_MS = 48 * 60 * 60 * 1000

interface EventsResponse {
	events: Event[]
}

export interface EventQuery {
	from: number
	to: number
	bbox?: [number, number, number, number]
	categories?: string[]
}

export async function fetchEvents(
	query: EventQuery,
	signal?: AbortSignal,
): Promise<Event[]> {
	const params = new URLSearchParams({
		from: new Date(query.from - FETCH_MARGIN_MS).toISOString(),
		to: new Date(query.to + FETCH_MARGIN_MS).toISOString(),
	})
	if (query.bbox) params.set('bbox', query.bbox.join(','))
	if (query.categories?.length) {
		params.set('categories', query.categories.join(','))
	}

	const response = await fetch(`/api/events?${params}`, { signal })
	if (!response.ok) {
		const detail = await response.json().catch(() => null)
		throw new Error(
			detail?.error ?? `the server answered ${response.status}`,
		)
	}

	const body = (await response.json()) as EventsResponse

	return body.events.map((event) => ({
		...event,
		sources: event.sources.map((source) => ({
			...source,
			sourceUrl: safeExternalUrl(source.sourceUrl),
		})),
	}))
}
