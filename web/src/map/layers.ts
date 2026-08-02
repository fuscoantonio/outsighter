import type {
	CircleLayerSpecification,
	SymbolLayerSpecification,
	ExpressionSpecification,
	FilterSpecification,
	Map as MapLibreMap,
} from 'maplibre-gl'
import type { CategoryId, PreparedEvent } from '../domain/event'
import {
	CATEGORY_COLOR_FALLBACK,
	CATEGORY_COLOR_MATCH,
} from '../domain/categories'
import { ICON_IMAGE_PREFIX } from './icons'
import { isPlaceable } from '../domain/time'

export const EVENT_SOURCE = 'events'
export const HALO_LAYER = 'event-halo'
export const DOT_LAYER = 'event-dot'
export const ICON_LAYER = 'event-icon'
export const SELECTED_LAYER = 'event-selected'

const ICON_FADE_START = 11.2
const ICON_FADE_END = 12.2

const LIVE_COLOR = '#e2593a'
const INK = '#2a2724'
const PAPER = '#fbf9f5'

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

	if (matchedIds) {
		clauses.push([
			'in',
			['get', 'id'],
			['literal', matchedIds],
		] as ExpressionSpecification)
	}

	return ['all', ...clauses] as ExpressionSpecification
}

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
			'circle-opacity': 0.92,
			'circle-stroke-width': 1.5,
			'circle-stroke-color': PAPER,
			'circle-stroke-opacity': 0.95,
		},
	}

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

	const icon: SymbolLayerSpecification = {
		id: ICON_LAYER,
		type: 'symbol',
		source: EVENT_SOURCE,
		layout: {
			'icon-image': [
				'concat',
				ICON_IMAGE_PREFIX,
				['get', 'primaryCategory'],
			] as ExpressionSpecification,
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
			'icon-opacity': [
				'interpolate',
				['linear'],
				['zoom'],
				ICON_FADE_START,
				0,
				ICON_FADE_END,
				1,
			] as ExpressionSpecification,
		},
	}

	map.addLayer(halo)
	map.addLayer(dot)
	map.addLayer(icon)
	map.addLayer(selected)
}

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
