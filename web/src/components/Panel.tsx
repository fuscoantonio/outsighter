import { useLayoutEffect, useRef, useState } from 'react'
import { TEXT } from '../text'
import { useAppStore } from '../state/store'
import { useSelectedEvent, useVisibleEvents } from '../state/selectors'
import { isLive } from '../domain/time'

import { CategoryFilter } from './CategoryFilter'
import { EventCard } from './EventCard'
import { EventList } from './EventList'
import { TimeWindowControl } from './TimeWindowControl'

interface PanelProps {
	variant?: 'sidebar' | 'sheet'
}

export function Panel({ variant = 'sidebar' }: PanelProps) {
	const isSheet = variant === 'sheet'
	const now = useAppStore((state) => state.now)
	const query = useAppStore((state) => state.query)
	const setQuery = useAppStore((state) => state.setQuery)
	const select = useAppStore((state) => state.select)

	const selectedEvent = useSelectedEvent()
	const visibleEvents = useVisibleEvents()
	const liveCount = visibleEvents.filter((event) => isLive(event, now)).length

	const [scrollElement, setScrollElement] = useState<HTMLDivElement | null>(
		null,
	)
	const mastheadRef = useRef<HTMLDivElement>(null)
	const controlsRef = useRef<HTMLDivElement>(null)
	const [listOffset, setListOffset] = useState(0)

	useLayoutEffect(() => {
		const masthead = mastheadRef.current
		const controls = controlsRef.current
		if (!masthead || !controls) return

		const measure = () =>
			setListOffset(masthead.offsetHeight + controls.offsetHeight)
		measure()

		const observer = new ResizeObserver(measure)
		observer.observe(masthead)
		observer.observe(controls)
		return () => observer.disconnect()
	}, [selectedEvent])

	if (selectedEvent) {
		return (
			<EventCard event={selectedEvent} now={now} onClose={() => select(null)} />
		)
	}

	return (
		<div
			ref={setScrollElement}
			className="h-full overflow-y-auto overscroll-contain"
			style={{ WebkitOverflowScrolling: 'touch' }}
		>
			<div ref={mastheadRef}>
				<Masthead liveCount={liveCount} />
			</div>

			<div
				ref={controlsRef}
				className={`space-y-2.5 border-b border-rule/70 bg-paper-raised px-4 pt-3 pb-3 ${
					isSheet ? '' : 'sticky top-0 z-10'
				}`}
			>
				{isSheet && <TimeWindowControl compact />}

				<label className="relative block">
					<svg
						className="absolute top-1/2 left-2.5 -translate-y-1/2 text-ink-faint"
						width="13"
						height="13"
						viewBox="0 0 16 16"
						fill="none"
						aria-hidden
					>
						<circle
							cx="7"
							cy="7"
							r="4.6"
							stroke="currentColor"
							strokeWidth="1.5"
						/>
						<path
							d="m10.6 10.6 3 3"
							stroke="currentColor"
							strokeWidth="1.5"
							strokeLinecap="round"
						/>
					</svg>
					<input
						type="search"
						value={query}
						onChange={(changeEvent) => setQuery(changeEvent.target.value)}
						placeholder={TEXT.search.placeholder}
						className="w-full rounded-md border border-rule bg-paper py-1.5 pr-2.5 pl-8 text-[13px] text-ink placeholder:text-ink-faint focus:border-rule-strong focus:outline-none"
					/>
				</label>

				<CategoryFilter scrollable={isSheet} />
			</div>

			<EventList scrollElement={scrollElement} scrollMargin={listOffset} />
		</div>
	)
}

function Masthead({ liveCount }: { liveCount: number }) {
	return (
		<div className="px-4 pt-4">
			<div className="flex items-baseline justify-between gap-3">
				<h1 className="font-display text-[30px] leading-none text-ink">
					{TEXT.app.scope}
				</h1>
				{liveCount > 0 && (
					<span className="flex items-center gap-1.5 text-[11px] font-semibold tracking-[0.06em] text-live uppercase">
						<span className="relative flex h-1.5 w-1.5">
							<span className="animate-live-breath absolute inset-0 rounded-full bg-live" />
							<span className="relative h-1.5 w-1.5 rounded-full bg-live" />
						</span>
						{TEXT.app.liveCount(liveCount)}
					</span>
				)}
			</div>
			<p className="mt-1 font-display text-[15px] leading-snug text-ink-faint italic">
				{TEXT.app.tagline}
			</p>
		</div>
	)
}
