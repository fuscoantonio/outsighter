import { CATEGORY_ICON } from '../domain/categories'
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
