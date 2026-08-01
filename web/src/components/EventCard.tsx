import { COPY } from '../copy'
import type { PreparedEvent } from '../domain/event'
import { categoryColor, categoryLabel } from '../domain/categories'
import { CategoryIcon } from './CategoryIcon'
import {
	clock,
	describeRelative,
	describeStart,
	fullDate,
	isLive,
	isPlaceable,
} from '../domain/time'

interface EventCardProps {
	event: PreparedEvent
	now: number
	onClose: () => void
}

export function EventCard({ event, now, onClose }: EventCardProps) {
	const live = isLive(event, now)
	const cancelled = event.status === 'cancelled'
	const accent = categoryColor(event.primaryCategory)

	return (
		<div className="animate-rise flex h-full flex-col overflow-y-auto overscroll-contain">
			<div className="flex items-center justify-between gap-2 border-b border-rule/70 px-4 py-2.5">
				<button
					type="button"
					onClick={onClose}
					className="-ml-1 flex items-center gap-1.5 rounded px-1 py-0.5 text-[12px] text-ink-soft transition-colors hover:text-ink"
				>
					<svg width="14" height="14" viewBox="0 0 16 16" fill="none" aria-hidden>
						<path
							d="M10 3.5 5.5 8l4.5 4.5"
							stroke="currentColor"
							strokeWidth="1.6"
							strokeLinecap="round"
							strokeLinejoin="round"
						/>
					</svg>
					{COPY.card.back}
				</button>

				{live && !cancelled && (
					<span className="flex items-center gap-1.5 text-[10px] font-semibold tracking-[0.09em] text-live uppercase">
						<span className="relative flex h-1.5 w-1.5">
							<span className="animate-live-breath absolute inset-0 rounded-full bg-live" />
							<span className="relative h-1.5 w-1.5 rounded-full bg-live" />
						</span>
						{COPY.card.liveBadge}
					</span>
				)}
			</div>

			<div className="px-4 pt-4 pb-6">
				<div className="mb-2.5 flex flex-wrap gap-1.5">
					{event.categories.map((category) => (
						<span
							key={category}
							className="flex items-center gap-1 rounded-full px-2 py-0.5 text-[10.5px] font-medium tracking-wide"
							style={{
								background: `${categoryColor(category)}1f`,
								color: categoryColor(category),
							}}
						>
							<CategoryIcon category={category} size={10} />
							{categoryLabel(category)}
						</span>
					))}
				</div>

				<h2
					className={`text-[19px] leading-[1.25] font-semibold text-ink ${
						cancelled ? 'text-ink-faint line-through' : ''
					}`}
				>
					{event.title}
				</h2>

				{cancelled && (
					<p className="mt-1.5 text-[11.5px] font-semibold tracking-[0.08em] text-live uppercase">
						{COPY.card.cancelled}
					</p>
				)}

				{/* The second line gets room to breathe, in the display face, clearly
						distinct from the title. If the analyzer produced nothing, nothing
						is shown - no placeholder, no empty space. */}
				{event.subtitle && (
					<p className="mt-2.5 font-display text-[20px] leading-[1.3] text-ink-soft italic">
						{event.subtitle}
					</p>
				)}

				<div
					className="mt-5 space-y-3 border-l-2 pl-3.5"
					style={{ borderColor: `${accent}66` }}
				>
					<Field label={COPY.card.when}>
						<span className="text-ink">{describeStart(event, now)}</span>
						{isPlaceable(event) && (
							<>
								<span className="text-ink-faint"> · {describeRelative(event, now)}</span>
								<span className="mt-0.5 block text-[12px] text-ink-faint tabular-nums">
									{fullDate(event.startMs)}, {clock(event.startMs)}–
									{clock(event.endMs)}
									{!event.endTime && COPY.card.estimatedEnd}
								</span>
							</>
						)}
					</Field>

					{event.locationText && (
						<Field label={COPY.card.where}>
							<span className="text-ink">{event.locationText}</span>
							{!event.point && (
								<span className="mt-0.5 block text-[12px] text-ink-faint italic">
									{COPY.card.notPlaced}
								</span>
							)}
						</Field>
					)}

					{event.organizer && (
						<Field label={COPY.card.who}>
							<span className="text-ink">{event.organizer}</span>
						</Field>
					)}

					{event.mood && event.mood !== 'unknown' && (
						<Field label={COPY.card.mood}>
							<span className="text-ink">{COPY.moods[event.mood]}</span>
						</Field>
					)}
				</div>

				{event.tags.length > 0 && (
					<div className="mt-5 flex flex-wrap gap-1.5">
						{event.tags.map((tag) => (
							<span
								key={tag}
								className="rounded border border-rule bg-paper-raised px-1.5 py-0.5 text-[11px] text-ink-soft"
							>
								{tag}
							</span>
						))}
					</div>
				)}

				<div className="mt-6 border-t border-rule/70 pt-3.5">
					<h3 className="text-[10.5px] font-semibold tracking-[0.1em] text-ink-faint uppercase">
						{event.mentionCount === 1
							? COPY.card.reportedOnce
							: COPY.card.reportedTimes(event.mentionCount)}
					</h3>
					<ul className="mt-2 space-y-1.5">
						{event.sources.map((source, index) => (
							<li key={`${source.sourceName}-${index}`} className="text-[12.5px]">
								{source.sourceUrl ? (
									<a
										href={source.sourceUrl}
										target="_blank"
										rel="noreferrer noopener"
										className="text-ink-soft underline decoration-rule-strong underline-offset-2 transition-colors hover:text-ink"
									>
										{source.sourceName}
									</a>
								) : (
									<span className="text-ink-soft">{source.sourceName}</span>
								)}
								{source.publishedDate && (
									<span className="text-ink-faint">
										{' '}
										· {fullDate(Date.parse(source.publishedDate))}
									</span>
								)}
							</li>
						))}
					</ul>
					{event.isFamilyFriendly === false && (
						<p className="mt-3 text-[11.5px] text-ink-faint italic">
							{COPY.card.notFamilyFriendly}
						</p>
					)}
				</div>
			</div>
		</div>
	)
}

function Field({
	label,
	children,
}: {
	label: string
	children: React.ReactNode
}) {
	return (
		<div>
			<div className="text-[10.5px] font-semibold tracking-[0.1em] text-ink-faint uppercase">
				{label}
			</div>
			<div className="mt-0.5 text-[13.5px] leading-snug">{children}</div>
		</div>
	)
}
