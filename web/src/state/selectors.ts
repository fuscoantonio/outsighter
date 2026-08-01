import { useMemo } from 'react'
import type { CategoryId, PreparedEvent } from '../domain/event'
import { isPlaceable, overlapsWindow } from '../domain/time'
import { useAppStore, windowBounds } from './store'

/*
	The list is filtered in JS; the map is not. The map receives every event once
	and narrows with a MapLibre filter expression, so dragging the time scrubber
	costs a uniform update on the GPU instead of a React render. Keeping the two
	paths in sync is the job of `matchesFilters` and `buildMapFilter`, which have
	to agree - they are deliberately next to each other for that reason.
*/

function matchesQuery(event: PreparedEvent, needle: string): boolean {
	if (!needle) return true
	return (
		event.title.toLowerCase().includes(needle) ||
		event.locationText?.toLowerCase().includes(needle) === true ||
		event.organizer?.toLowerCase().includes(needle) === true ||
		event.tags.some((tag) => tag.toLowerCase().includes(needle))
	)
}

function matchesCategories(
	event: PreparedEvent,
	active: CategoryId[],
): boolean {
	if (active.length === 0) return true
	return event.categories.some((category) => active.includes(category))
}

/** Events inside the window, matching filters, sorted by start time. */
export function useVisibleEvents(): PreparedEvent[] {
	const events = useAppStore((state) => state.events)
	const now = useAppStore((state) => state.now)
	const window = useAppStore((state) => state.window)
	const activeCategories = useAppStore((state) => state.activeCategories)
	const query = useAppStore((state) => state.query)

	return useMemo(() => {
		const { from, to } = windowBounds(now, window)
		const needle = query.trim().toLowerCase()

		return events
			.filter(
				(event) =>
					isPlaceable(event) &&
					overlapsWindow(event, from, to) &&
					matchesCategories(event, activeCategories) &&
					matchesQuery(event, needle),
			)
			.sort((a, b) => a.startMs - b.startMs)
	}, [events, now, window, activeCategories, query])
}

/**
 * Events the window can never show because no source gave them a time. They
 * are real and often interesting (ongoing works, permanent changes), so they
 * get their own quiet shelf rather than being silently dropped.
 */
export function useUndatedEvents(): PreparedEvent[] {
	const events = useAppStore((state) => state.events)
	const activeCategories = useAppStore((state) => state.activeCategories)
	const query = useAppStore((state) => state.query)

	return useMemo(() => {
		const needle = query.trim().toLowerCase()
		return events.filter(
			(event) =>
				!isPlaceable(event) &&
				matchesCategories(event, activeCategories) &&
				matchesQuery(event, needle),
		)
	}, [events, activeCategories, query])
}

export function useSelectedEvent(): PreparedEvent | null {
	const events = useAppStore((state) => state.events)
	const selectedEventId = useAppStore((state) => state.selectedEventId)

	return useMemo(
		() => events.find((event) => event.id === selectedEventId) ?? null,
		[events, selectedEventId],
	)
}
