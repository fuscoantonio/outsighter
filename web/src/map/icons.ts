import type { Map as MapLibreMap } from 'maplibre-gl'
import type { CategoryId } from '../domain/event'
import { CATEGORY_GLYPH, CATEGORY_ORDER } from '../domain/categories'

const PAPER = '#fbf9f5'

const ICON_PIXELS = 44

export const ICON_IMAGE_PREFIX = 'category-'

export const iconImageId = (category: CategoryId) =>
	`${ICON_IMAGE_PREFIX}${category}`

function rasterise(path: string, viewBox: string): ImageData | null {
	const canvas = document.createElement('canvas')
	canvas.width = ICON_PIXELS
	canvas.height = ICON_PIXELS

	const context = canvas.getContext('2d')
	if (!context) return null

	const extent = Number(viewBox.split(/\s+/)[2]) || 24
	const scale = ICON_PIXELS / extent
	context.scale(scale, scale)
	context.fillStyle = PAPER
	context.fill(new Path2D(path), 'evenodd')

	return context.getImageData(0, 0, ICON_PIXELS, ICON_PIXELS)
}

export function addCategoryIcons(map: MapLibreMap): void {
	for (const category of CATEGORY_ORDER) {
		const id = iconImageId(category)
		if (map.hasImage(id)) continue

		const glyph = CATEGORY_GLYPH[category]
		const image = rasterise(glyph.path, glyph.viewBox)
		if (!image) continue

		map.addImage(id, image, { pixelRatio: 2 })
	}
}
