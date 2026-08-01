import { useLayoutEffect, useRef, useState } from 'react'
import { COPY } from '../copy'
import { useAppStore } from '../state/store'
import { useSelectedEvent, useVisibleEvents } from '../state/selectors'
import { isLive } from '../domain/time'

import { CategoryFilter } from './CategoryFilter'
import { EventCard } from './EventCard'
import { EventList } from './EventList'
import { TimeWindowControl } from './TimeWindowControl'

/*
	One panel, two shells. The desktop sidebar and the mobile sheet render the
	same thing, so there is no second implementation of the list to keep in step -
	the only difference between the two form factors is the box it sits in.

	The panel owns a single scroll container, and what is pinned inside it is
	split by role rather than by position:

	- Search and the category chips are *controls*. Scrolling twenty events down,
		deciding to narrow by category and having to scroll back up to reach the
		chips is the failure this avoids, so they stick.
	- The masthead is identity, read once on arrival. Pinning it would
		permanently spend ninety pixels of a laptop-height column on something
		nobody needs twice, so it scrolls away.

	The sheet does not pin anything: at its half snap there is only about six
	rows' worth of height to begin with, and a sticky toolbar would take most of
	it.
*/

interface PanelProps {
	/**
	 * The sidebar has the time control docked over the map beside it; the sheet
	 * has nowhere else to put it, so it carries its own.
	 */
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

	const scrollRef = useRef<HTMLDivElement>(null)
	const mastheadRef = useRef<HTMLDivElement>(null)
	const controlsRef = useRef<HTMLDivElement>(null)
	const [listOffset, setListOffset] = useState(0)

	/*
		The virtualiser needs to know how far down the scrolled content the rows
		begin, and that distance changes whenever either block reflows - chips
		wrapping onto another line, the "clear" button appearing, the sheet's time
		control showing up. A ResizeObserver is the only thing that catches all of
		those without guessing at dependencies.

		Measured as two separate elements rather than one wrapper on purpose: a
		sticky element can only stick within its parent's box, so wrapping the
		controls in a measuring div would make them scroll away the moment that
		wrapper did - which is precisely the bug this layout exists to avoid.
		Sticky keeps its place in normal flow, so these heights stay correct once
		it is pinned.
	*/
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
			ref={scrollRef}
			className="h-full overflow-y-auto overscroll-contain"
			// Momentum scrolling inside the sheet on iOS.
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
						placeholder={COPY.search.placeholder}
						className="w-full rounded-md border border-rule bg-paper py-1.5 pr-2.5 pl-8 text-[13px] text-ink placeholder:text-ink-faint focus:border-rule-strong focus:outline-none"
					/>
				</label>

				<CategoryFilter scrollable={isSheet} />
			</div>

			<EventList scrollRef={scrollRef} scrollMargin={listOffset} />
		</div>
	)
}

function Masthead({ liveCount }: { liveCount: number }) {
	return (
		<div className="px-4 pt-4">
			<div className="flex items-baseline justify-between gap-3">
				<h1 className="font-display text-[30px] leading-none text-ink">
					{COPY.app.scope}
				</h1>
				{liveCount > 0 && (
					<span className="flex items-center gap-1.5 text-[11px] font-semibold tracking-[0.06em] text-live uppercase">
						<span className="relative flex h-1.5 w-1.5">
							<span className="animate-live-breath absolute inset-0 rounded-full bg-live" />
							<span className="relative h-1.5 w-1.5 rounded-full bg-live" />
						</span>
						{COPY.app.liveCount(liveCount)}
					</span>
				)}
			</div>
			<p className="mt-1 font-display text-[15px] leading-snug text-ink-faint italic">
				{COPY.app.tagline}
			</p>
		</div>
	)
}
