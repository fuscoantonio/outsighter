import type { Map as MapLibreMap } from 'maplibre-gl'
import type { CategoryId } from '../domain/event'
import { CATEGORY_ICON, CATEGORY_ORDER } from '../domain/categories'

/*
	Category glyphs, rasterised once into MapLibre images.

	The paths are filled with `Path2D` straight onto a canvas rather than parsed
	from SVG markup - the glyphs in domain/categories.ts are single path strings
	precisely so this can be three lines and synchronous. Synchronous matters:
	the images have to exist before the symbol layer that names them is added, or
	MapLibre logs a missing-image warning per feature per frame.

	The fill colour is baked in rather than tinted at draw time. MapLibre can
	recolour an icon with `icon-color`, but only for SDF images, and an SDF built
	from a plain alpha mask smears at anything but its native size. Every glyph is
	knocked out in paper colour on a filled disc, so one colour is all we need.
*/

const PAPER = '#fbf9f5'

/** Device pixels per glyph. Rendered at 2x so it stays crisp when scaled up. */
const ICON_PIXELS = 44
const VIEWBOX = 24

export const iconImageId = (category: CategoryId) => `category-${category}`

function rasterise(path: string): ImageData | null {
	const canvas = document.createElement('canvas')
	canvas.width = ICON_PIXELS
	canvas.height = ICON_PIXELS

	const context = canvas.getContext('2d')
	if (!context) return null

	const scale = ICON_PIXELS / VIEWBOX
	context.scale(scale, scale)
	context.fillStyle = PAPER
	// even-odd so inner subpaths punch holes: the pips on the die are absences,
	// not additions.
	context.fill(new Path2D(path), 'evenodd')

	return context.getImageData(0, 0, ICON_PIXELS, ICON_PIXELS)
}

export function addCategoryIcons(map: MapLibreMap): void {
	for (const category of CATEGORY_ORDER) {
		const id = iconImageId(category)
		if (map.hasImage(id)) continue

		const image = rasterise(CATEGORY_ICON[category])
		if (!image) continue

		// pixelRatio 2 means the 44px bitmap presents as a 22px icon at size 1.
		map.addImage(id, image, { pixelRatio: 2 })
	}
}
