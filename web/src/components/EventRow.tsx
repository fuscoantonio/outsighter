import { memo } from 'react'
import { COPY } from '../copy'
import type { PreparedEvent } from '../domain/event'
import { categoryColor, categoryLabel } from '../domain/categories'
import { describeRelative, describeStart, isLive } from '../domain/time'

interface EventRowProps {
	event: PreparedEvent
	now: number
	selected: boolean
	onSelect: (eventId: string) => void
}

export const EventRow = memo(function EventRow({
	event,
	now,
	selected,
	onSelect,
}: EventRowProps) {
	const live = isLive(event, now)
	const color = categoryColor(event.primaryCategory)

	return (
		<button
			type="button"
			onClick={() => onSelect(event.id)}
			aria-current={selected}
			className={`group relative flex w-full gap-3 px-4 py-3 text-left transition-colors duration-150 ${
				selected ? 'bg-paper-sunk' : 'hover:bg-paper-sunk/55'
			}`}
		>
			<span
				aria-hidden
				className="absolute top-0 bottom-0 left-0 w-[3px] transition-opacity duration-150"
				style={{ background: color, opacity: selected ? 1 : 0 }}
			/>

			<span className="relative mt-[7px] h-2 w-2 shrink-0 self-start" aria-hidden>
				{live && (
					<span
						className="animate-live-breath absolute inset-0 rounded-full bg-live"
						style={{ transformOrigin: 'center' }}
					/>
				)}
				<span
					className="relative block h-2 w-2 rounded-full"
					style={{ background: live ? 'var(--color-live)' : color }}
				/>
			</span>

			<span className="min-w-0 flex-1">
				<span className="flex items-baseline gap-2">
					<span className="min-w-0 flex-1 text-[14.5px] leading-snug font-medium text-ink">
						{event.title}
					</span>
					{live && (
						<span className="shrink-0 text-[10px] font-semibold tracking-[0.09em] text-live uppercase">
							{COPY.row.live}
						</span>
					)}
				</span>

				{event.subtitle && (
					<span className="mt-0.5 block font-display text-[15px] leading-[1.32] text-ink-soft italic">
						{event.subtitle}
					</span>
				)}

				<span className="mt-1.5 flex flex-wrap items-center gap-x-1.5 gap-y-0.5 text-[11.5px] text-ink-faint">
					<span className="tabular-nums">{describeStart(event, now)}</span>
					<span aria-hidden>·</span>
					<span>{describeRelative(event, now)}</span>
					{event.locationText && (
						<>
							<span aria-hidden>·</span>
							<span className="truncate">{event.locationText}</span>
						</>
					)}
				</span>

				{!event.point && (
					<span className="mt-1 inline-block text-[11px] text-ink-faint italic">
						{COPY.row.notOnMap}
					</span>
				)}
			</span>

			<span
				aria-hidden
				className="mt-[3px] shrink-0 self-start rounded-full px-1.5 py-0.5 text-[10px] font-medium tracking-wide"
				style={{ background: `${color}1f`, color }}
			>
				{categoryLabel(event.primaryCategory)}
			</span>
		</button>
	)
})
