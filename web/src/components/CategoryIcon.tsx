import { CATEGORY_ICON } from '../domain/categories'
import type { CategoryId } from '../domain/event'

interface CategoryIconProps {
	category: CategoryId
	size?: number
	className?: string
	/** Overrides `currentColor`. The glyph is the legend, so it usually wants
	 *  the category's own colour even when its surroundings are muted. */
	color?: string
}

/**
 * The same glyph the map draws, as inline SVG. Sharing the path data with
 * map/icons.ts is what makes the filter chips a real legend: a symbol can
 * never mean one thing on the map and another in the sidebar.
 */
export function CategoryIcon({
	category,
	size = 11,
	className,
	color,
}: CategoryIconProps) {
	return (
		<svg
			width={size}
			height={size}
			viewBox="0 0 24 24"
			fill="currentColor"
			fillRule="evenodd"
			aria-hidden
			className={className}
			style={color ? { color } : undefined}
		>
			<path d={CATEGORY_ICON[category]} />
		</svg>
	)
}
