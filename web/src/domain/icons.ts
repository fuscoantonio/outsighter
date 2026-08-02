import sport from '@phosphor-icons/core/assets/fill/basketball-fill.svg?raw'
import food from '@phosphor-icons/core/assets/fill/fork-knife-fill.svg?raw'
import markets from '@phosphor-icons/core/assets/fill/storefront-fill.svg?raw'
import community from '@phosphor-icons/core/assets/fill/users-three-fill.svg?raw'
import outdoors from '@phosphor-icons/core/assets/fill/tree-fill.svg?raw'
import wellness from '@phosphor-icons/core/assets/fill/flower-lotus-fill.svg?raw'
import education from '@phosphor-icons/core/assets/fill/graduation-cap-fill.svg?raw'
import nightlife from '@phosphor-icons/core/assets/fill/martini-fill.svg?raw'
import music from '@phosphor-icons/core/assets/fill/music-notes-fill.svg?raw'
import arts from '@phosphor-icons/core/assets/fill/paint-brush-fill.svg?raw'
import gaming from '@phosphor-icons/core/assets/fill/game-controller-fill.svg?raw'
import social from '@phosphor-icons/core/assets/fill/chats-circle-fill.svg?raw'

import type { CategoryId } from './event'

export interface Glyph {
	viewBox: string
	path: string
}

function parse(svg: string): Glyph {
	const viewBox = /viewBox="([^"]+)"/.exec(svg)?.[1] ?? '0 0 256 256'
	const path = [...svg.matchAll(/\sd="([^"]+)"/g)].map((m) => m[1]).join(' ')
	return { viewBox, path }
}

const SOURCE: Record<CategoryId, string> = {
	sport,
	food_and_drink: food,
	markets,
	community,
	outdoors,
	wellness,
	education,
	nightlife,
	music,
	arts_and_culture: arts,
	gaming,
	social,
}

export const CATEGORY_GLYPH = Object.fromEntries(
	Object.entries(SOURCE).map(([id, svg]) => [id, parse(svg)]),
) as Record<CategoryId, Glyph>
