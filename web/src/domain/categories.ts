import { COPY } from '../copy'
import type { CategoryId } from './event'

/*
	Colour only. Labels live in copy.ts, because what a category is called is
	presentation and what it is drawn as is not.

	Twelve categories is more than any palette can keep perceptually distinct, so
	colour is a grouping hint here, not an identifier - the label always travels
	with it. The hues are spaced around the wheel but pinned to one
	saturation/lightness band, which is what stops any single category from
	optically dominating the map. The two catch-alls (gaming, social) take the
	most neutral hues on purpose.
*/
export const CATEGORY_COLOR: Record<CategoryId, string> = {
	sport: '#c2705a',
	food_and_drink: '#c89355',
	markets: '#bfa152',
	community: '#8da05c',
	outdoors: '#6d9b72',
	wellness: '#4f94a0',
	education: '#5c82a8',
	nightlife: '#6f63a6',
	music: '#9a6ba8',
	arts_and_culture: '#b8607e',
	gaming: '#8a7f9b',
	social: '#a8836e',
}

/*
	Icon glyphs, as filled paths on a 24x24 viewBox.

	Deliberately blunt geometry rather than detailed pictograms: these are drawn
	around twelve screen pixels on the map, where a recognisable silhouette beats
	an accurate drawing every time. Filled shapes, not strokes - hairlines
	disappear at that size.

	Everything is a single path string so the same data can be rasterised to a
	MapLibre image (map/icons.ts) and rendered as inline SVG in the UI
	(components/CategoryIcon.tsx). One definition, so the map legend and the
	filter chips can never show different symbols for the same thing.
*/
export const CATEGORY_ICON: Record<CategoryId, string> = {
	// pennant
	sport: 'M5 2h2.4v20H5z M8.8 3.2 20 7.8 8.8 12.4z',
	// mug
	food_and_drink:
		'M4 4h12v9a4.5 4.5 0 0 1-4.5 4.5h-3A4.5 4.5 0 0 1 4 13z M17 6h1.2a3.4 3.4 0 0 1 0 6.8H17z M3 19.5h14V22H3z',
	// shopping bag
	markets: 'M5.5 7.5h13L17.2 22H6.8z M8.8 7.5V6a3.2 3.2 0 0 1 6.4 0v1.5h-2.3V6a.9.9 0 0 0-1.8 0v1.5z',
	// two figures
	community:
		'M9 3.2a3.2 3.2 0 1 1 0 6.4 3.2 3.2 0 0 1 0-6.4z M2.5 20.4c0-3.6 2.9-6 6.5-6s6.5 2.4 6.5 6V22h-13z M16.6 4.6a2.7 2.7 0 1 1 0 5.4 2.7 2.7 0 0 1 0-5.4z M16.2 12.6c3.1 0 5.3 2.2 5.3 5.2V22h-4.1v-1.6c0-2.2-.7-4.2-2-5.7z',
	// pine
	outdoors: 'M12 1.6 6 10.4h3.1L4.6 17h14.8l-4.5-6.6H18z M10.7 17h2.6v5h-2.6z',
	// heart
	wellness:
		'M12 21.4S3.4 15.9 3.4 10.2A4.9 4.9 0 0 1 12 6.9a4.9 4.9 0 0 1 8.6 3.3c0 5.7-8.6 11.2-8.6 11.2z',
	// mortarboard
	education:
		'M12 2.6 23 8.1l-11 5.5-11-5.5z M5.4 11.9 12 15.2l6.6-3.3v4.6c0 2.1-3 3.6-6.6 3.6s-6.6-1.5-6.6-3.6z',
	// cocktail glass
	nightlife: 'M2.4 3h19.2L13.2 13.4V19h4.2v2.4H6.6V19h4.2v-5.6z',
	// eighth note
	music: 'M11 2.6h8.4v3.2h-5.9v12.4H11z M8.4 14.6a3.7 3.7 0 1 1 0 7.4 3.7 3.7 0 0 1 0-7.4z',
	// brush
	arts_and_culture:
		'M17.4 2.2 21.8 6.6 11.4 17 7 12.6z M5.8 14.2 9.8 18.2 7.1 20.9a2.8 2.8 0 0 1-4-4z',
	// die (dots are holes, filled even-odd)
	gaming:
		'M3.6 3.6h16.8v16.8H3.6z M8.2 6.6a1.9 1.9 0 1 0 0 3.8 1.9 1.9 0 0 0 0-3.8z M15.8 13.6a1.9 1.9 0 1 0 0 3.8 1.9 1.9 0 0 0 0-3.8z',
	// speech bubble
	social: 'M2.6 3.4h18.8v13.2h-8.9l-5.6 4.4v-4.4H2.6z',
}

/** Display order of the filter chips. Not alphabetical - it walks the wheel. */
export const CATEGORY_ORDER: readonly CategoryId[] = [
	'sport',
	'food_and_drink',
	'markets',
	'community',
	'outdoors',
	'wellness',
	'education',
	'nightlife',
	'music',
	'arts_and_culture',
	'gaming',
	'social',
]

const FALLBACK_COLOR = '#9c948a'

export function categoryColor(id: CategoryId | undefined): string {
	return (id && CATEGORY_COLOR[id]) ?? FALLBACK_COLOR
}

export function categoryLabel(id: CategoryId | undefined): string {
	return (id && COPY.categories[id]) ?? COPY.categoryFallback
}

/**
 * Flattened `[categoryId, color, ...]` pairs for a MapLibre `match`
 * expression, so pin colour is resolved on the GPU rather than in JS.
 */
export const CATEGORY_COLOR_MATCH: string[] = CATEGORY_ORDER.flatMap(
	(id) => [id, CATEGORY_COLOR[id]],
)

export const CATEGORY_COLOR_FALLBACK = FALLBACK_COLOR
