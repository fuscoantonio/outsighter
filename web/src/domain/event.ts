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

export type TimePrecision = 'exact' | 'rough' | 'date_only'

export type DurationType =
	| 'single_instance'
	| 'multi_day_continuous'
	| 'recurring'

export interface EventSource {
	sourceName: string
	sourceUrl: string | null
	publishedDate: string | null
}

export interface Event {
	id: string
	title: string

	subtitle: string | null

	startTime: string | null
	endTime: string | null
	startTimePrecision: TimePrecision | null
	durationType: DurationType | null

	locationText: string | null
	point: [number, number] | null

	categories: CategoryId[]
	tags: string[]
	organizer: string | null
	isFamilyFriendly: boolean | null

	mentionCount: number
	sources: EventSource[]
}

export interface PreparedEvent extends Event {
	startMs: number
	endMs: number
	primaryCategory: CategoryId
	hasPoint: boolean
	searchText: string
}
