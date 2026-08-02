import { useMemo } from 'react'
import type { CategoryId, PreparedEvent } from '../domain/event'
import { isPlaceable, overlapsWindow } from '../domain/time'
import { useAppStore, windowBounds } from './store'

function matchesQuery(event: PreparedEvent, needle: string): boolean {
	return needle === '' || event.searchText.includes(needle)
}

function matchesCategories(
	event: PreparedEvent,
	active: Set<CategoryId>,
): boolean {
	if (active.size === 0) return true
	for (const category of event.categories) {
		if (active.has(category)) return true
	}
	return false
}

export function useVisibleEvents(): PreparedEvent[] {
	const events = useAppStore((state) => state.events)
	const now = useAppStore((state) => state.now)
	const window = useAppStore((state) => state.window)
	const activeCategories = useAppStore((state) => state.activeCategories)
	const query = useAppStore((state) => state.query)

	return useMemo(() => {
		const { from, to } = windowBounds(now, window)
		const needle = query.trim().toLowerCase()
		const active = new Set(activeCategories)

		return events
			.filter(
				(event) =>
					isPlaceable(event) &&
					overlapsWindow(event, from, to) &&
					matchesCategories(event, active) &&
					matchesQuery(event, needle),
			)
			.sort((a, b) => a.startMs - b.startMs)
	}, [events, now, window, activeCategories, query])
}

export function useUndatedEvents(): PreparedEvent[] {
	const events = useAppStore((state) => state.events)
	const activeCategories = useAppStore((state) => state.activeCategories)
	const query = useAppStore((state) => state.query)

	return useMemo(() => {
		const needle = query.trim().toLowerCase()
		const active = new Set(activeCategories)
		return events.filter(
			(event) =>
				!isPlaceable(event) &&
				matchesCategories(event, active) &&
				matchesQuery(event, needle),
		)
	}, [events, activeCategories, query])
}

export function useSelectedEvent(): PreparedEvent | null {
	const eventsById = useAppStore((state) => state.eventsById)
	const selectedEventId = useAppStore((state) => state.selectedEventId)

	return useMemo(
		() => (selectedEventId ? (eventsById.get(selectedEventId) ?? null) : null),
		[eventsById, selectedEventId],
	)
}
