import { CATEGORY_GLYPH } from '../domain/categories'
import type { CategoryId } from '../domain/event'

interface CategoryIconProps {
	category: CategoryId
	size?: number
	className?: string
	color?: string
}

export function CategoryIcon({
	category,
	size = 11,
	className,
	color,
}: CategoryIconProps) {
	const glyph = CATEGORY_GLYPH[category]
	return (
		<svg
			width={size}
			height={size}
			viewBox={glyph.viewBox}
			fill="currentColor"
			aria-hidden
			className={className}
			style={color ? { color } : undefined}
		>
			<path d={glyph.path} />
		</svg>
	)
}
