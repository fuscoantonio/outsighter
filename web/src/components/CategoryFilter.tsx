import { COPY } from '../copy'
import {
	CATEGORY_COLOR,
	CATEGORY_ORDER,
	categoryLabel,
} from '../domain/categories'
import { useAppStore } from '../state/store'
import { CategoryIcon } from './CategoryIcon'

/*
	No "all" checkbox: an empty selection means everything, which is both the
	default and the thing people expect a cleared filter to do.

	The chips carry the same glyph and the same colour the map draws its pins
	with, which makes the legend and the filter one object - there is no separate
	map key to keep in sync, and no way for the two to disagree about what a
	symbol means.
*/
interface CategoryFilterProps {
	/**
	 * On a phone, twelve wrapped chips cost four rows of a sheet that only has
	 * about six to give - the list ends up entirely below the fold. One
	 * swipeable row costs a little discoverability and buys back the list.
	 */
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
							// Only the label and frame stay quiet when unselected - the
							// glyph keeps its colour, so the row reads as a key rather than
							// as twelve competing buttons.
							opacity: filtering && !active ? 0.55 : 1,
						}}
					>
						{/* Always the category's colour, selected or not: an unselected
								chip is still the key to what that glyph means on the map, and
								a row of grey symbols is not a legend. */}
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
