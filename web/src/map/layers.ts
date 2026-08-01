import type {
	CircleLayerSpecification,
	SymbolLayerSpecification,
	ExpressionSpecification,
	FilterSpecification,
	GeoJSONSource,
	Map as MapLibreMap,
} from 'maplibre-gl'
import type { CategoryId, PreparedEvent } from '../domain/event'
import {
	CATEGORY_COLOR_FALLBACK,
	CATEGORY_COLOR_MATCH,
} from '../domain/categories'
import { isPlaceable } from '../domain/time'

export const EVENT_SOURCE = 'events'
export const HALO_LAYER = 'event-halo'
export const DOT_LAYER = 'event-dot'
export const ICON_LAYER = 'event-icon'
export const SELECTED_LAYER = 'event-selected'

/*
	Icons appear as soon as a pin is big enough to hold one, which is earlier
	than instinct suggests: "looking at a city" sits around z13-14, and that is
	exactly when you want to know what the dots are. Only the regional view above
	the whole province falls back to colour alone, where the dots really are a
	few pixels across and a glyph inside them would be mush.
*/
const ICON_FADE_START = 11.2
const ICON_FADE_END = 12.2

const LIVE_COLOR = '#e2593a'
const INK = '#2a2724'
const PAPER = '#fbf9f5'

/*
	Clustering is deliberately off.

	MapLibre applies layer filters *after* a source has clustered, so a clustered
	source with a time-window filter shows cluster counts that include events the
	window excludes - the number under your cursor would be a lie precisely while
	you are scrubbing, which is the interaction this whole screen is built
	around. Event density inside any one window is low enough that overlap is
	manageable, so exactness wins. Revisit with `clusterProperties` only if real
	data proves it necessary.
*/

/** Every event with a location, regardless of filters. Built once. */
export function toFeatureCollection(events: PreparedEvent[]) {
	const features = []

	for (const event of events) {
		if (!event.point || !isPlaceable(event)) continue
		features.push({
			type: 'Feature' as const,
			id: event.id,
			geometry: { type: 'Point' as const, coordinates: event.point },
			properties: {
				id: event.id,
				title: event.title,
				primaryCategory: event.primaryCategory,
				categories: event.categories,
				startMs: event.startMs,
				endMs: event.endMs,
				status: event.status,
			},
		})
	}

	return { type: 'FeatureCollection' as const, features }
}

const liveTest = (now: number): ExpressionSpecification => [
	'all',
	['<=', ['get', 'startMs'], now],
	['>', ['get', 'endMs'], now],
]

/**
 * The window + category + search filter, as a MapLibre expression.
 *
 * This is the reason scrubbing the timeline is smooth: nothing re-renders and
 * no data is rebuilt, a uniform changes and the GPU redraws. It must stay
 * behaviourally identical to the JS filtering in state/selectors.ts.
 */
export function buildFilter(
	from: number,
	to: number,
	activeCategories: CategoryId[],
	matchedIds: string[] | null,
): ExpressionSpecification {
	const clauses: ExpressionSpecification[] = [
		['<=', ['get', 'startMs'], to],
		['>=', ['get', 'endMs'], from],
	]

	if (activeCategories.length > 0) {
		clauses.push([
			'any',
			...activeCategories.map(
				(category): ExpressionSpecification => [
					'in',
					category,
					['get', 'categories'],
				],
			),
		] as ExpressionSpecification)
	}

	// Free-text search stays in JS - substring matching is not expressible as a
	// filter - so the map is narrowed by the ids the JS pass already matched.
	if (matchedIds) {
		clauses.push([
			'in',
			['get', 'id'],
			['literal', matchedIds],
		] as ExpressionSpecification)
	}

	return ['all', ...clauses] as ExpressionSpecification
}

// Pins grow with zoom so they stay tappable when zoomed in without turning the
// city into a solid mass of dots when zoomed out.
const radiusByZoom = (
	scale: number,
): ExpressionSpecification => [
	'interpolate',
	['linear'],
	['zoom'],
	10,
	4 * scale,
	12,
	7.5 * scale,
	14,
	10 * scale,
	16,
	12.5 * scale,
	18,
	16 * scale,
]

export function addEventLayers(map: MapLibreMap, now: number): void {
	const isLive = liveTest(now)

	const categoryColor: ExpressionSpecification = [
		'match',
		['get', 'primaryCategory'],
		...(CATEGORY_COLOR_MATCH as [string, string, ...string[]]),
		CATEGORY_COLOR_FALLBACK,
	] as ExpressionSpecification

	// The breathing ring behind anything under way right now. Radius and opacity
	// are driven per frame from MapView; these are just the starting values.
	const halo: CircleLayerSpecification = {
		id: HALO_LAYER,
		type: 'circle',
		source: EVENT_SOURCE,
		filter: isLive,
		paint: {
			'circle-radius': radiusByZoom(2.1),
			'circle-color': LIVE_COLOR,
			'circle-opacity': 0.22,
			'circle-blur': 0.35,
		},
	}

	const dot: CircleLayerSpecification = {
		id: DOT_LAYER,
		type: 'circle',
		source: EVENT_SOURCE,
		paint: {
			'circle-radius': radiusByZoom(1),
			'circle-color': [
				'case',
				isLive,
				LIVE_COLOR,
				categoryColor,
			] as ExpressionSpecification,
			// A cancelled event is still information; it just stops asserting itself.
			'circle-opacity': [
				'case',
				['==', ['get', 'status'], 'cancelled'],
				0.32,
				0.92,
			] as ExpressionSpecification,
			'circle-stroke-width': 1.5,
			'circle-stroke-color': PAPER,
			'circle-stroke-opacity': 0.95,
		},
	}

	// A separate layer rather than feature-state: only one event is ever
	// selected, so a filter on its id is both simpler and cheaper than
	// maintaining state on every feature.
	const selected: CircleLayerSpecification = {
		id: SELECTED_LAYER,
		type: 'circle',
		source: EVENT_SOURCE,
		filter: ['==', ['get', 'id'], ''],
		paint: {
			'circle-radius': radiusByZoom(1.9),
			'circle-color': 'transparent',
			'circle-stroke-width': 1.5,
			'circle-stroke-color': INK,
			'circle-stroke-opacity': 0.55,
		},
	}

	/*
		Overlap is forced on. MapLibre's collision detection would otherwise drop
		icons whose dots overlap - which, in a dense city centre, is most of them -
		and it would drop a different set on every frame as the camera moves. A
		glyph belongs to its dot; if the dots overlap, so should the glyphs.
	*/
	const icon: SymbolLayerSpecification = {
		id: ICON_LAYER,
		type: 'symbol',
		source: EVENT_SOURCE,
		layout: {
			'icon-image': [
				'concat',
				'category-',
				['get', 'primaryCategory'],
			] as ExpressionSpecification,
			// Tracks the dot ramp above at roughly 55% of its diameter: big enough
			// to read, small enough to leave a ring of category colour around it.
			'icon-size': [
				'interpolate',
				['linear'],
				['zoom'],
				12,
				0.37,
				14,
				0.5,
				16,
				0.62,
				18,
				0.78,
			] as ExpressionSpecification,
			'icon-allow-overlap': true,
			'icon-ignore-placement': true,
			'icon-optional': false,
		},
		paint: {
			/*
				A `zoom` expression has to be the direct input of a top-level
				`interpolate` - MapLibre rejects it anywhere deeper, so the cancelled
				dimming cannot multiply the fade from outside. It rides in as the
				fade's end value instead, which reaches the same place: invisible below
				the threshold, then up to full or dimmed depending on the feature.
			*/
			'icon-opacity': [
				'interpolate',
				['linear'],
				['zoom'],
				ICON_FADE_START,
				0,
				ICON_FADE_END,
				['case', ['==', ['get', 'status'], 'cancelled'], 0.4, 1],
			] as ExpressionSpecification,
		},
	}

	map.addLayer(halo)
	map.addLayer(dot)
	map.addLayer(icon)
	map.addLayer(selected)
}

/** Recomputes the live test after `now` moves. */
export function refreshLiveState(map: MapLibreMap, now: number): void {
	if (!map.getLayer(DOT_LAYER)) return
	const isLive = liveTest(now)

	map.setFilter(HALO_LAYER, isLive as FilterSpecification)
	map.setPaintProperty(DOT_LAYER, 'circle-color', [
		'case',
		isLive,
		LIVE_COLOR,
		[
			'match',
			['get', 'primaryCategory'],
			...(CATEGORY_COLOR_MATCH as [string, string, ...string[]]),
			CATEGORY_COLOR_FALLBACK,
		],
	] as ExpressionSpecification)
}

export function setEventData(
	map: MapLibreMap,
	events: PreparedEvent[],
): void {
	const source = map.getSource(EVENT_SOURCE) as GeoJSONSource | undefined
	source?.setData(toFeatureCollection(events))
}
