/*
	The shape the UI needs from the backend.

	This mirrors the `event` table plus the two things the table cannot answer on
	its own, both marked below: where an event was reported (a join onto
	`event_mention`) and the subtitle (a column and an analyzer field that do not
	exist yet). Treat this file as the specification the read API has to satisfy,
	not as a description of what it currently returns.

	Nothing here is named for how it will read. Field names describe the slot,
	not the register the text is written in, so the same shape survives a change
	of voice.
*/

export type CategoryId =
	| 'sport'
	| 'music'
	| 'nightlife'
	| 'food_and_drink'
	| 'arts_and_culture'
	| 'education'
	| 'outdoors'
	| 'markets'
	| 'community'
	| 'wellness'
	| 'gaming'
	| 'social'

/** `start_time_precision` on the event table. Drives how a time is phrased. */
export type TimePrecision = 'exact' | 'rough' | 'date_only'

/** `duration_type` on the event table. */
export type DurationType =
	| 'single_instance'
	| 'multi_day_continuous'
	| 'recurring'

/** `mood` on the event table. */
export type Mood =
	| 'casual'
	| 'party'
	| 'competitive'
	| 'formal'
	| 'goliardic'
	| 'academic'
	| 'unknown'

/** `status` on the event table. Only 'confirmed' is ever written today. */
export type EventStatus = 'confirmed' | 'cancelled' | 'postponed' | 'rumoured'

/**
 * One place an event was reported. Lives on `event_mention`, so the read API
 * has to join and aggregate these - the `event` row alone cannot produce them,
 * and an event with no visible source is not credible to a reader.
 */
export interface EventSource {
	sourceName: string
	sourceUrl: string | null
	publishedDate: string | null
}

export interface Event {
	id: string
	title: string

	/**
	 * An optional second line of generated editorial text. Does not exist yet:
	 * it needs an analyzer field and a column.
	 *
	 * Deliberately structural rather than named for a tone - a one-line summary,
	 * a caveat about the source, or a joke can all occupy this slot without the
	 * data model having an opinion. Kept out of `title` so that `title` stays
	 * searchable and sortable, and so this can be switched off, swapped, or
	 * regenerated in a different register without touching anything else.
	 */
	subtitle: string | null

	/** RFC3339. Null when the source never stated a time. */
	startTime: string | null
	endTime: string | null
	startTimePrecision: TimePrecision | null
	durationType: DurationType | null

	locationText: string | null
	/** [longitude, latitude]. Null until geocoding resolves the location. */
	point: [number, number] | null

	categories: CategoryId[]
	tags: string[]
	organizer: string | null
	mood: Mood | null
	isFamilyFriendly: boolean | null
	status: EventStatus

	mentionCount: number
	sources: EventSource[]
}

/**
 * An event with the derived fields the map and list need on every frame.
 * Computed once when events arrive, never recomputed during interaction:
 * scrubbing the time window has to stay a comparison against numbers.
 */
export interface PreparedEvent extends Event {
	/** Epoch milliseconds. `NaN` when the event has no usable start time. */
	startMs: number
	/** Epoch milliseconds, falling back to an inferred end. See `resolveEnd`. */
	endMs: number
	/** Drives pin colour. Events carry several categories; a pin has one colour. */
	primaryCategory: CategoryId
	hasPoint: boolean
}

/** What the map draws. MapLibre consumes this natively, so it is the wire format. */
export interface EventFeatureProperties {
	id: string
	title: string
	primaryCategory: CategoryId
	categories: CategoryId[]
	startMs: number
	endMs: number
	status: EventStatus
}
