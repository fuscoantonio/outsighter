import { create } from 'zustand'
import type { CategoryId, PreparedEvent } from '../domain/event'
import {
	HOUR,
	MINUTE,
	prepareEvent,
	sectionFor,
	type EventGroupId,
} from '../domain/time'
import { COPY } from '../copy'
import { FIXTURE_EVENTS } from '../fixtures/events'

/*
	One selection atom, read and written by both the map and the list. That is
	the whole reason clicking a pin and clicking a row are the same interaction:
	neither surface owns selection, both just reflect it.

	The time window is stored as two offsets rather than two timestamps so it
	stays anchored to a moving "now" - the window should drift forward on its own
	while the user watches, which is what makes the thing feel live.
*/

export interface TimeWindow {
	pastMs: number
	futureMs: number
}

export const WINDOW_PRESETS: { label: string; window: TimeWindow }[] = [
	{
		label: COPY.timeWindow.presets.now,
		window: { pastMs: 30 * MINUTE, futureMs: HOUR },
	},
	{
		label: COPY.timeWindow.presets.hours3,
		window: { pastMs: 3 * HOUR, futureMs: 3 * HOUR },
	},
	{
		label: COPY.timeWindow.presets.today,
		window: { pastMs: 6 * HOUR, futureMs: 12 * HOUR },
	},
	{
		label: COPY.timeWindow.presets.days2,
		window: { pastMs: 12 * HOUR, futureMs: 48 * HOUR },
	},
]

interface AppState {
	events: PreparedEvent[]
	now: number

	window: TimeWindow
	activeCategories: CategoryId[]
	query: string

	selectedEventId: string | null
	hoveredEventId: string | null
	sidebarOpen: boolean
	/**
	 * Lives here rather than in the list so it survives the card: selecting an
	 * event unmounts the list entirely, and having your folded sections spring
	 * back open every time you look at something would be maddening.
	 */
	collapsedSections: EventGroupId[]

	setNow: (now: number) => void
	setWindow: (window: TimeWindow) => void
	toggleCategory: (category: CategoryId) => void
	clearCategories: () => void
	setQuery: (query: string) => void
	select: (eventId: string | null) => void
	hover: (eventId: string | null) => void
	setSidebarOpen: (open: boolean) => void
	toggleSection: (section: EventGroupId) => void
}

export const useAppStore = create<AppState>((set) => ({
	events: FIXTURE_EVENTS.map(prepareEvent),
	now: Date.now(),

	window: WINDOW_PRESETS[2].window,
	activeCategories: [],
	query: '',

	selectedEventId: null,
	hoveredEventId: null,
	sidebarOpen: true,
	// Things that already finished are the one section nobody opens the app for.
	collapsedSections: ['past'],

	setNow: (now) => set({ now }),
	setWindow: (window) => set({ window }),

	toggleCategory: (category) =>
		set((state) => ({
			activeCategories: state.activeCategories.includes(category)
				? state.activeCategories.filter((c) => c !== category)
				: [...state.activeCategories, category],
		})),

	clearCategories: () => set({ activeCategories: [] }),
	setQuery: (query) => set({ query }),
	/*
		Selecting also unfolds whatever section the event lives in.

		This has to happen here rather than in an effect on the list, because
		selecting an event swaps the list out for the detail card - the list is
		unmounted at exactly the moment such an effect would need to run. Making it
		part of the selection itself means the invariant holds no matter which
		surface did the selecting.
	*/
	select: (eventId) =>
		set((state) => {
			if (!eventId) return { selectedEventId: null }

			const event = state.events.find(
				(candidate) => candidate.id === eventId,
			)
			if (!event) return { selectedEventId: eventId }

			const section = sectionFor(event, state.now)
			return {
				selectedEventId: eventId,
				collapsedSections: state.collapsedSections.filter(
					(id) => id !== section,
				),
			}
		}),
	hover: (eventId) => set({ hoveredEventId: eventId }),
	setSidebarOpen: (open) => set({ sidebarOpen: open }),

	toggleSection: (section) =>
		set((state) => ({
			collapsedSections: state.collapsedSections.includes(section)
				? state.collapsedSections.filter((id) => id !== section)
				: [...state.collapsedSections, section],
		})),
}))

/**
 * Absolute bounds of the current window. Derived rather than stored so the
 * window follows `now` forward without anything having to rewrite it.
 */
export function windowBounds(
	now: number,
	window: TimeWindow,
): { from: number; to: number } {
	return { from: now - window.pastMs, to: now + window.futureMs }
}
