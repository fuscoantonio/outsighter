import { TEXT } from '../text'
import { CATEGORY_GLYPH } from './icons'
export { CATEGORY_GLYPH }
import type { CategoryId } from './event'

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
	return (id && TEXT.categories[id]) ?? TEXT.categoryFallback
}

export const CATEGORY_COLOR_MATCH: string[] = CATEGORY_ORDER.flatMap(
	(id) => [id, CATEGORY_COLOR[id]],
)

export const CATEGORY_COLOR_FALLBACK = FALLBACK_COLOR
