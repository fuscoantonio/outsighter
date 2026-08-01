import { COPY, LOCALE } from '../copy'
import type { CategoryId, PreparedEvent, Event } from './event'

/*
	Times are always rendered in the scope's timezone, never the viewer's. An
	event in Trieste starts at 21:00 in Trieste whether you are reading from
	Trieste or from Tokyo, and showing a viewer-local time would silently
	misreport it. This mirrors `scope.timezone` in config/sources.yml.
*/
export const SCOPE_TIMEZONE = 'Europe/Rome'

export const MINUTE = 60_000
export const HOUR = 60 * MINUTE
export const DAY = 24 * HOUR

/*
	How long a thing lasts when nobody said. The analyzer is asked to infer an
	end time and often cannot, but an event with no end cannot be placed in a
	time window at all - so a category-shaped guess beats dropping it.
*/
const DEFAULT_DURATION: Partial<Record<CategoryId, number>> = {
	sport: 2 * HOUR,
	music: 3 * HOUR,
	nightlife: 5 * HOUR,
	food_and_drink: 2 * HOUR,
	arts_and_culture: 2 * HOUR,
	education: 2 * HOUR,
	outdoors: 3 * HOUR,
	markets: 6 * HOUR,
	community: 2 * HOUR,
	wellness: 90 * MINUTE,
	gaming: 3 * HOUR,
	social: 2 * HOUR,
}
const FALLBACK_DURATION = 2 * HOUR

export function prepareEvent(event: Event): PreparedEvent {
	const startMs = event.startTime ? Date.parse(event.startTime) : Number.NaN
	const primaryCategory = event.categories[0] ?? ('social' as CategoryId)

	let endMs = event.endTime ? Date.parse(event.endTime) : Number.NaN
	if (Number.isNaN(endMs) && !Number.isNaN(startMs)) {
		endMs =
			startMs + (DEFAULT_DURATION[primaryCategory] ?? FALLBACK_DURATION)
	}

	return {
		...event,
		startMs,
		endMs,
		primaryCategory,
		hasPoint: event.point !== null,
	}
}

/** An event is placeable only if we know when it starts. */
export function isPlaceable(event: PreparedEvent): boolean {
	return !Number.isNaN(event.startMs)
}

/** Half-open overlap: the event is under way at some point inside the window. */
export function overlapsWindow(
	event: PreparedEvent,
	from: number,
	to: number,
): boolean {
	return event.startMs <= to && event.endMs >= from
}

export function isLive(event: PreparedEvent, now: number): boolean {
	return event.startMs <= now && event.endMs > now
}

/*
	Formatters are built once. `Intl.DateTimeFormat` construction is genuinely
	expensive and these are called per row on every render of a virtualised list.
*/
const clockFormat = new Intl.DateTimeFormat(LOCALE, {
	hour: '2-digit',
	minute: '2-digit',
	timeZone: SCOPE_TIMEZONE,
})

const weekdayFormat = new Intl.DateTimeFormat(LOCALE, {
	weekday: 'long',
	timeZone: SCOPE_TIMEZONE,
})

const dateFormat = new Intl.DateTimeFormat(LOCALE, {
	weekday: 'short',
	day: 'numeric',
	month: 'short',
	timeZone: SCOPE_TIMEZONE,
})

const dayKeyFormat = new Intl.DateTimeFormat('en-CA', {
	year: 'numeric',
	month: '2-digit',
	day: '2-digit',
	timeZone: SCOPE_TIMEZONE,
})

export function clock(ms: number): string {
	return clockFormat.format(ms)
}

export function fullDate(ms: number): string {
	return dateFormat.format(ms)
}

function dayOffset(ms: number, now: number): number {
	// Comparing calendar days in the scope timezone, not elapsed hours: 23:50 and
	// 00:10 are a day apart even though they are twenty minutes apart.
	const a = dayKeyFormat.format(ms)
	const b = dayKeyFormat.format(now)
	if (a === b) return 0
	return Math.round(
		(Date.parse(`${a}T12:00:00Z`) - Date.parse(`${b}T12:00:00Z`)) / DAY,
	)
}

/**
 * How an event's start time is phrased, honouring what the source actually
 * knew. A source that said "sometime Saturday" must not be rendered as 00:00.
 */
export function describeStart(event: PreparedEvent, now: number): string {
	if (!isPlaceable(event)) return COPY.time.noDate

	const offset = dayOffset(event.startMs, now)
	const dayLabel =
		offset === 0
			? ''
			: offset === 1
				? COPY.time.tomorrow
				: offset === -1
					? COPY.time.yesterday
					: offset > 1 && offset < 7
						? weekdayFormat.format(event.startMs)
						: fullDate(event.startMs)

	if (event.startTimePrecision === 'date_only') {
		return offset === 0
			? COPY.time.sometimeToday
			: COPY.time.sometimeOn(dayLabel)
	}

	const time = clock(event.startMs)
	const timeLabel =
		event.startTimePrecision === 'rough' ? COPY.time.approximately(time) : time

	return dayLabel ? COPY.time.onDayAt(dayLabel, timeLabel) : timeLabel
}

/** The short relative line: "in 20 min", "ends in 1h", "3h ago". */
export function describeRelative(event: PreparedEvent, now: number): string {
	if (!isPlaceable(event)) return ''

	if (isLive(event, now)) {
		const remaining = event.endMs - now
		if (remaining < 90 * MINUTE) {
			return COPY.time.endsIn(
				COPY.time.minutes(Math.max(1, Math.round(remaining / MINUTE))),
			)
		}
		return COPY.time.endsAround(clock(event.endMs))
	}

	const delta = event.startMs - now
	if (delta < 0) return COPY.time.ago(humanGap(-delta))
	return COPY.time.startsIn(humanGap(delta))
}

function humanGap(ms: number): string {
	if (ms < HOUR) {
		return COPY.time.minutes(Math.max(1, Math.round(ms / MINUTE)))
	}
	if (ms < DAY) {
		const hours = ms / HOUR
		// "1.5h" is noise; "2h" is a decision. Round to the half only under 3h.
		const label =
			hours < 3
				? (Math.round(hours * 2) / 2).toString().replace('.5', '½')
				: String(Math.round(hours))
		return COPY.time.hours(label)
	}
	const days = Math.round(ms / DAY)
	return days === 1 ? COPY.time.oneDay : COPY.time.days(days)
}

/**
 * `undated` is never produced by `groupEvents` - events with no usable start
 * time can't be bucketed by time. The list appends it from its own selector,
 * and it lives in this union so collapsed-section state has one type.
 */
export type EventGroupId = 'live' | 'soon' | 'later' | 'past' | 'undated'

export interface EventGroup {
	id: EventGroupId
	label: string
	events: PreparedEvent[]
}



/**
 * Which section an event belongs to. The single definition of that rule -
 * grouping the list and re-opening a folded section when its event gets
 * selected both go through here, so the two can never drift apart.
 */
export function sectionFor(event: PreparedEvent, now: number): EventGroupId {
	if (!isPlaceable(event)) return 'undated'
	if (isLive(event, now)) return 'live'
	if (event.endMs <= now) return 'past'
	if (event.startMs - now <= HOUR) return 'soon'
	return 'later'
}

/**
 * Splits into the four time buckets the sidebar shows, preserving
 * chronological order inside each. Empty buckets are dropped so the list never
 * shows a heading with nothing under it.
 */
export function groupEvents(
	events: PreparedEvent[],
	now: number,
): EventGroup[] {
	// Everything except 'undated' - an event with no start time cannot be
	// bucketed by time, and the list appends that section itself.
	const buckets: Record<Exclude<EventGroupId, 'undated'>, PreparedEvent[]> = {
		live: [],
		soon: [],
		later: [],
		past: [],
	}

	for (const event of events) {
		const section = sectionFor(event, now)
		if (section !== 'undated') buckets[section].push(event)
	}

	const order: Exclude<EventGroupId, 'undated'>[] = [
		'live',
		'soon',
		'later',
		'past',
	]
	return order
		.filter((id) => buckets[id].length > 0)
		.map((id) => ({
			id,
			label: COPY.sections[id],
			events: buckets[id].sort((a, b) => a.startMs - b.startMs),
		}))
}
