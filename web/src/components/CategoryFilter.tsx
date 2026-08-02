import { COPY } from '../copy'
import {
	CATEGORY_COLOR,
	CATEGORY_ORDER,
	categoryLabel,
} from '../domain/categories'
import { useAppStore } from '../state/store'
import { CategoryIcon } from './CategoryIcon'

interface CategoryFilterProps {
	scrollable?: boolean
}

export function CategoryFilter({ scrollable = false }: CategoryFilterProps) {
	const activeCategories = useAppStore((state) => state.activeCategories)
	const toggleCategory = useAppStore((state) => state.toggleCategory)
	const clearCategories = useAppStore((state) => state.clearCategories)

	const filtering = activeCategories.length > 0

	return (
		<div
			className={
				scrollable
					? 'flex items-center gap-1 overflow-x-auto pb-0.5 [-ms-overflow-style:none] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden'
					: 'flex flex-wrap items-center gap-1'
			}
		>
			{CATEGORY_ORDER.map((id) => {
				const active = activeCategories.includes(id)
				const color = CATEGORY_COLOR[id]
				return (
					<button
						key={id}
						type="button"
						onClick={() => toggleCategory(id)}
						aria-pressed={active}
						className="flex shrink-0 items-center gap-1.5 rounded-full border px-2 py-[3px] text-[11px] font-medium whitespace-nowrap transition-all duration-150"
						style={{
							borderColor: active ? color : 'var(--color-rule)',
							background: active ? `${color}1c` : 'transparent',
							color: active ? color : 'var(--color-ink-soft)',
							opacity: filtering && !active ? 0.55 : 1,
						}}
					>
						<CategoryIcon
							category={id}
							size={11}
							className="shrink-0"
							color={color}
						/>
						{categoryLabel(id)}
					</button>
				)
			})}

			{filtering && (
				<button
					type="button"
					onClick={clearCategories}
					className="ml-0.5 shrink-0 rounded-full px-2 py-[3px] text-[11px] text-ink-faint underline decoration-rule-strong underline-offset-2 transition-colors hover:text-ink"
				>
					{COPY.filters.clear}
				</button>
			)}
		</div>
	)
}
