import { TEXT, LOCALE } from '../text'
import { CATEGORY_COLOR } from './categories'
import type { CategoryId, PreparedEvent, Event } from './event'

export const MINUTE = 60_000
export const HOUR = 60 * MINUTE
export const DAY = 24 * HOUR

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

const FALLBACK_CATEGORY: CategoryId = 'social'

export function prepareEvent(event: Event): PreparedEvent {
	const startMs = event.startTime ? Date.parse(event.startTime) : Number.NaN

	const first = event.categories[0]
	const primaryCategory =
		first && first in CATEGORY_COLOR ? first : FALLBACK_CATEGORY

	let endMs = event.endTime ? Date.parse(event.endTime) : Number.NaN
	if (Number.isNaN(endMs) && !Number.isNaN(startMs)) {
		endMs =
			startMs + (DEFAULT_DURATION[primaryCategory] ?? FALLBACK_DURATION)
	}

	const searchText = [
		event.title,
		event.subtitle ?? '',
		event.locationText ?? '',
		event.organizer ?? '',
		event.tags.join(' '),
	]
		.join(' ')
		.toLowerCase()

	return {
		...event,
		startMs,
		endMs,
		primaryCategory,
		hasPoint: event.point !== null,
		searchText,
	}
}

export function isPlaceable(event: PreparedEvent): boolean {
	return !Number.isNaN(event.startMs)
}

export function overlapsWindow(
	event: PreparedEvent,
	from: number,
	to: number,
): boolean {
	return event.startMs <= to && event.endMs >= from
}

export function isLive(event: PreparedEvent, now: number): boolean {
	if (Number.isNaN(event.startMs) || event.startMs > now) return false
	if (event.endMs <= now) return false

	if (dayOffset(event.endMs, event.startMs) === 0) return true

	if (event.durationType === 'recurring') {
		return false
	}

	return withinDailyHours(event, now)
}

function withinDailyHours(event: PreparedEvent, now: number): boolean {
	const opens = minutesIntoDay(event.startMs)
	const closes = minutesIntoDay(event.endMs)
	const current = minutesIntoDay(now)

	if (opens === closes) return true

	return closes > opens
		? current >= opens && current < closes
		: current >= opens || current < closes
}

function minutesIntoDay(ms: number): number {
	const [hours, minutes] = clockFormat.format(ms).split(':')
	return Number(hours) * 60 + Number(minutes)
}

const clockFormat = new Intl.DateTimeFormat(LOCALE, {
	hour: '2-digit',
	minute: '2-digit',
})

const weekdayFormat = new Intl.DateTimeFormat(LOCALE, {
	weekday: 'long',
})

const dateFormat = new Intl.DateTimeFormat(LOCALE, {
	weekday: 'short',
	day: 'numeric',
	month: 'short',
})

const dayKeyFormat = new Intl.DateTimeFormat('en-CA', {
	year: 'numeric',
	month: '2-digit',
	day: '2-digit',
})

export function clock(ms: number): string {
	return clockFormat.format(ms)
}

export function fullDate(ms: number): string {
	return dateFormat.format(ms)
}

function clockOnDay(ms: number, now: number): string {
	const time = clock(ms)
	return dayOffset(ms, now) === 0 ? time : TEXT.time.onDayAt(fullDate(ms), time)
}

function dayOffset(ms: number, now: number): number {
	const a = dayKeyFormat.format(ms)
	const b = dayKeyFormat.format(now)
	if (a === b) return 0
	return Math.round(
		(Date.parse(`${a}T12:00:00Z`) - Date.parse(`${b}T12:00:00Z`)) / DAY,
	)
}

export function spansDays(event: PreparedEvent): boolean {
	return (
		isPlaceable(event) &&
		!Number.isNaN(event.endMs) &&
		dayOffset(event.endMs, event.startMs) !== 0
	)
}

export function describeStart(event: PreparedEvent, now: number): string {
	if (!isPlaceable(event)) return TEXT.time.noDate

	if (spansDays(event)) {
		return dayOffset(event.startMs, now) > 0
			? TEXT.time.runsFrom(fullDate(event.startMs), fullDate(event.endMs))
			: TEXT.time.runsUntil(fullDate(event.endMs))
	}

	const offset = dayOffset(event.startMs, now)
	const dayLabel =
		offset === 0
			? ''
			: offset === 1
				? TEXT.time.tomorrow
				: offset === -1
					? TEXT.time.yesterday
					: offset > 1 && offset < 7
						? weekdayFormat.format(event.startMs)
						: fullDate(event.startMs)

	if (event.startTimePrecision === 'date_only') {
		return offset === 0
			? TEXT.time.sometimeToday
			: TEXT.time.sometimeOn(dayLabel)
	}

	const time = clock(event.startMs)
	const timeLabel =
		event.startTimePrecision === 'rough' ? TEXT.time.approximately(time) : time

	return dayLabel ? TEXT.time.onDayAt(dayLabel, timeLabel) : timeLabel
}

function openingToday(event: PreparedEvent, now: number): string {
	if (event.durationType === 'recurring') return ''

	const opens = minutesIntoDay(event.startMs)
	const closes = minutesIntoDay(event.endMs)
	if (opens === closes || closes <= opens) return ''

	if (minutesIntoDay(now) < opens) return TEXT.time.opensAt(clock(event.startMs))

	return dayOffset(event.endMs, now) > 0
		? TEXT.time.opensAgainAt(clock(event.startMs))
		: ''
}

export function describeRelative(event: PreparedEvent, now: number): string {
	if (!isPlaceable(event)) return ''

	if (isLive(event, now)) {
		const remaining = event.endMs - now
		if (remaining < 90 * MINUTE) {
			return TEXT.time.endsIn(
				TEXT.time.minutes(Math.max(1, Math.round(remaining / MINUTE))),
			)
		}
		return TEXT.time.endsAround(clockOnDay(event.endMs, now))
	}

	if (spansDays(event) && event.startMs <= now) {
		return openingToday(event, now)
	}

	const delta = event.startMs - now
	if (delta < 0) return TEXT.time.ago(humanGap(-delta))
	return TEXT.time.startsIn(humanGap(delta))
}

function humanGap(ms: number): string {
	if (ms < HOUR) {
		return TEXT.time.minutes(Math.max(1, Math.round(ms / MINUTE)))
	}
	if (ms < DAY) {
		const hours = ms / HOUR
		const label =
			hours < 3
				? (Math.round(hours * 2) / 2).toString().replace('.5', '½')
				: String(Math.round(hours))
		return TEXT.time.hours(label)
	}
	const days = Math.round(ms / DAY)
	return days === 1 ? TEXT.time.oneDay : TEXT.time.days(days)
}

export type EventGroupId = 'live' | 'soon' | 'later' | 'past' | 'undated'

export interface EventGroup {
	id: EventGroupId
	label: string
	events: PreparedEvent[]
}

export function sectionFor(event: PreparedEvent, now: number): EventGroupId {
	if (!isPlaceable(event)) return 'undated'
	if (isLive(event, now)) return 'live'
	if (event.endMs <= now) return 'past'
	if (event.startMs <= now) return 'later'
	if (event.startMs - now <= HOUR) return 'soon'
	return 'later'
}

export function groupEvents(
	events: PreparedEvent[],
	now: number,
): EventGroup[] {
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
			label: TEXT.sections[id],
			events: buckets[id].sort((a, b) => a.startMs - b.startMs),
		}))
}
