import { COPY } from '../copy'
import type { PreparedEvent } from '../domain/event'
import { categoryColor, categoryLabel } from '../domain/categories'
import { describeRelative, describeStart, isLive } from '../domain/time'
import { CategoryIcon } from './CategoryIcon'

interface HoverPreviewProps {
	event: PreparedEvent
	now: number
}

export function HoverPreview({ event, now }: HoverPreviewProps) {
	const live = isLive(event, now)
	const accent = categoryColor(event.primaryCategory)

	return (
		<div className="w-[16rem] overflow-hidden rounded-lg border border-rule bg-paper-raised shadow-panel">
			<span
				aria-hidden
				className="block h-[3px] w-full"
				style={{ background: live ? 'var(--color-live)' : accent }}
			/>

			<div className="px-3 py-2.5">
				<div className="mb-1.5 flex items-center gap-1.5">
					<span
						className="flex items-center gap-1 rounded-full px-1.5 py-0.5 text-[10px] font-medium tracking-wide"
						style={{ background: `${accent}1f`, color: accent }}
					>
						<CategoryIcon category={event.primaryCategory} size={9} />
						{categoryLabel(event.primaryCategory)}
					</span>

					{live && (
						<span className="flex items-center gap-1 text-[9.5px] font-semibold tracking-[0.09em] text-live uppercase">
							<span className="relative flex h-1.5 w-1.5">
								<span className="animate-live-breath absolute inset-0 rounded-full bg-live" />
								<span className="relative h-1.5 w-1.5 rounded-full bg-live" />
							</span>
							{COPY.row.live}
						</span>
					)}
				</div>

				<p className="text-[13px] leading-snug font-semibold text-ink">
					{event.title}
				</p>

				{event.subtitle && (
					<p className="mt-1 font-display text-[14.5px] leading-[1.3] text-ink-soft italic">
						{event.subtitle}
					</p>
				)}

				<p className="mt-1.5 flex flex-wrap items-center gap-x-1.5 text-[11px] text-ink-faint">
					<span className="tabular-nums">{describeStart(event, now)}</span>
					<span aria-hidden>·</span>
					<span>{describeRelative(event, now)}</span>
				</p>

				{event.locationText && (
					<p className="mt-0.5 truncate text-[11px] text-ink-faint">
						{event.locationText}
					</p>
				)}
			</div>
		</div>
	)
}
