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

/*
	Memoised because the whole list re-renders every time `now` ticks and every
	time the window moves. Without this, scrubbing would re-render every visible
	row on every frame for output that is almost always identical.
*/
export const EventRow = memo(function EventRow({
	event,
	now,
	selected,
	onSelect,
}: EventRowProps) {
	const live = isLive(event, now)
	const cancelled = event.status === 'cancelled'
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
			{/* Selection is shown as a spine in the event's own colour, so the list
					echoes the pin the map just highlighted. */}
			<span
				aria-hidden
				className="absolute top-0 bottom-0 left-0 w-[3px] transition-opacity duration-150"
				style={{ background: color, opacity: selected ? 1 : 0 }}
			/>

			{/* h-2 w-2 and self-start are load-bearing: as a flex child this span
					would otherwise stretch to the row height, and the pulse inside it
					(inset-0) would render as a tall bar rather than a dot. */}
			<span className="relative mt-[7px] h-2 w-2 shrink-0 self-start" aria-hidden>
				{live && (
					<span
						className="animate-live-breath absolute inset-0 rounded-full bg-live"
						style={{ transformOrigin: 'center' }}
					/>
				)}
				<span
					className="relative block h-2 w-2 rounded-full"
					style={{
						background: live ? 'var(--color-live)' : color,
						opacity: cancelled ? 0.4 : 1,
					}}
				/>
			</span>

			<span className="min-w-0 flex-1">
				<span className="flex items-baseline gap-2">
					<span
						className={`min-w-0 flex-1 text-[14.5px] leading-snug font-medium text-ink ${
							cancelled ? 'text-ink-faint line-through' : ''
						}`}
					>
						{event.title}
					</span>
					{live && !cancelled && (
						<span className="shrink-0 text-[10px] font-semibold tracking-[0.09em] text-live uppercase">
							{COPY.row.live}
						</span>
					)}
				</span>

				{event.subtitle && !cancelled && (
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

				{cancelled && (
					<span className="mt-1 inline-block text-[11px] font-medium tracking-wide text-live uppercase">
						{COPY.row.cancelled}
					</span>
				)}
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
