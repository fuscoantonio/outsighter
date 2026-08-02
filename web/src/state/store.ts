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
import { FETCH_MARGIN_MS, fetchEvents } from '../api/events'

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

export type LoadState = 'loading' | 'ready' | 'error'

interface AppState {
	events: PreparedEvent[]
	eventsById: Map<string, PreparedEvent>
	loadState: LoadState
	loadError: string | null
	now: number

	window: TimeWindow
	activeCategories: CategoryId[]
	query: string

	selectedEventId: string | null
	hoveredEventId: string | null
	sidebarOpen: boolean
	collapsedSections: EventGroupId[]

	loadedFrom: number
	loadedTo: number
	load: () => Promise<void>
	ensureCovered: () => Promise<void>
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

export const useAppStore = create<AppState>((set, get) => ({
	events: [],
	eventsById: new Map(),
	loadState: 'loading',
	loadError: null,
	loadedFrom: 0,
	loadedTo: 0,
	now: Date.now(),

	window: WINDOW_PRESETS[2].window,
	activeCategories: [],
	query: '',

	selectedEventId: null,
	hoveredEventId: null,
	sidebarOpen: true,
	collapsedSections: ['past'],

	load: async () => {
		const { now, window: timeWindow } = get()
		set({ loadState: 'loading', loadError: null })
		try {
			const events = await fetchEvents({
				from: now - timeWindow.pastMs,
				to: now + timeWindow.futureMs,
			})
			const prepared = events.map(prepareEvent)
			set({
				events: prepared,
				eventsById: new Map(prepared.map((event) => [event.id, event])),
				loadedFrom: now - timeWindow.pastMs - FETCH_MARGIN_MS,
				loadedTo: now + timeWindow.futureMs + FETCH_MARGIN_MS,
				loadState: 'ready',
				loadError: null,
			})
		} catch (error) {
			set({
				loadState: 'error',
				loadError: error instanceof Error ? error.message : String(error),
			})
		}
	},

	setNow: (now) => {
		set({ now })
		void get().ensureCovered()
	},

	setWindow: (window) => {
		set({ window })
		void get().ensureCovered()
	},

	ensureCovered: async () => {
		const { now, window: timeWindow, loadedFrom, loadedTo, loadState } = get()
		if (loadState === 'loading') return
		const from = now - timeWindow.pastMs
		const to = now + timeWindow.futureMs
		if (from >= loadedFrom && to <= loadedTo) return
		await get().load()
	},

	toggleCategory: (category) =>
		set((state) => ({
			activeCategories: state.activeCategories.includes(category)
				? state.activeCategories.filter((c) => c !== category)
				: [...state.activeCategories, category],
		})),

	clearCategories: () => set({ activeCategories: [] }),
	setQuery: (query) => set({ query }),

	select: (eventId) =>
		set((state) => {
			if (!eventId) return { selectedEventId: null }

			const event = state.eventsById.get(eventId)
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

export function windowBounds(
	now: number,
	window: TimeWindow,
): { from: number; to: number } {
	return { from: now - window.pastMs, to: now + window.futureMs }
}
