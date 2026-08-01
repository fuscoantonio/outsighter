import { useEffect, useMemo, type RefObject } from 'react'
import { useVirtualizer } from '@tanstack/react-virtual'
import type { PreparedEvent } from '../domain/event'
import { COPY } from '../copy'
import {
	groupEvents,
	type EventGroup,
	type EventGroupId,
} from '../domain/time'
import { useAppStore } from '../state/store'
import { useUndatedEvents, useVisibleEvents } from '../state/selectors'
import { EventRow } from './EventRow'

/*
	Virtualised from the start. A city's worth of events inside a wide window is
	hundreds of rows, and each row carries a live check and three formatted
	timestamps - rendering all of them is the one thing on this screen that would
	actually make React the bottleneck.

	Collapsing a section simply omits its rows when the flat row list is built,
	so the virtualiser needs no special handling: fewer rows, smaller total size,
	same code path.

	The scroll container belongs to the panel, not to this list, so that the
	masthead scrolls away with the rows while search and filters stay pinned.
	`scrollMargin` is what keeps virtualisation honest about that: it tells the
	virtualiser how far down the scrolled content the rows actually begin.
*/

type ListRow =
	| {
			kind: 'header'
			id: string
			section: EventGroupId
			count: number
			collapsed: boolean
		}
	| { kind: 'event'; id: string; event: PreparedEvent }

const HEADER_HEIGHT = 38
const ROW_HEIGHT = 92

interface EventListProps {
	scrollRef: RefObject<HTMLDivElement | null>
	scrollMargin: number
}

export function EventList({ scrollRef, scrollMargin }: EventListProps) {
	const now = useAppStore((state) => state.now)
	const selectedEventId = useAppStore((state) => state.selectedEventId)
	const select = useAppStore((state) => state.select)
	const collapsedSections = useAppStore((state) => state.collapsedSections)
	const toggleSection = useAppStore((state) => state.toggleSection)

	const visibleEvents = useVisibleEvents()
	const undatedEvents = useUndatedEvents()

	const sections = useMemo<EventGroup[]>(() => {
		const grouped = groupEvents(visibleEvents, now)
		if (undatedEvents.length === 0) return grouped
		return [
			...grouped,
			{
				id: 'undated',
				label: COPY.sections.undated,
				events: undatedEvents,
			},
		]
	}, [visibleEvents, undatedEvents, now])

	const rows = useMemo<ListRow[]>(() => {
		const flattened: ListRow[] = []

		for (const section of sections) {
			const collapsed = collapsedSections.includes(section.id)
			flattened.push({
				kind: 'header',
				id: `header-${section.id}`,
				section: section.id,
				count: section.events.length,
				collapsed,
			})
			if (collapsed) continue
			for (const event of section.events) {
				flattened.push({ kind: 'event', id: event.id, event })
			}
		}

		return flattened
	}, [sections, collapsedSections])

	const virtualizer = useVirtualizer({
		count: rows.length,
		getScrollElement: () => scrollRef.current,
		estimateSize: (index) =>
			rows[index].kind === 'header' ? HEADER_HEIGHT : ROW_HEIGHT,
		getItemKey: (index) => rows[index].id,
		scrollMargin,
		overscan: 6,
	})

	useEffect(() => {
		if (!selectedEventId) return
		const index = rows.findIndex(
			(row) => row.kind === 'event' && row.id === selectedEventId,
		)
		if (index >= 0) virtualizer.scrollToIndex(index, { align: 'center' })
	}, [selectedEventId, rows, virtualizer])

	if (rows.length === 0) {
		return (
			<div className="flex flex-col items-center justify-center gap-2 px-8 py-20 text-center">
				<p className="font-display text-[22px] leading-tight text-ink">
					{COPY.list.emptyTitle}
				</p>
				<p className="max-w-[24ch] text-[13px] text-ink-faint">
					{COPY.list.emptyBody}
				</p>
			</div>
		)
	}

	return (
		<div
			className="relative w-full"
			style={{ height: virtualizer.getTotalSize() }}
		>
			{virtualizer.getVirtualItems().map((item) => {
				const row = rows[item.index]
				return (
					<div
						key={item.key}
						ref={virtualizer.measureElement}
						data-index={item.index}
						className="absolute top-0 left-0 w-full"
						// Offsets are absolute within the whole scrolled document, so the
						// margin has to come back off to place rows inside this box.
						style={{ transform: `translateY(${item.start - scrollMargin}px)` }}
					>
						{row.kind === 'header' ? (
							<SectionHeader
								section={row.section}
								count={row.count}
								collapsed={row.collapsed}
								onToggle={toggleSection}
							/>
						) : (
							<EventRow
								event={row.event}
								now={now}
								selected={row.id === selectedEventId}
								onSelect={select}
							/>
						)}
					</div>
				)
			})}
		</div>
	)
}

function SectionHeader({
	section,
	count,
	collapsed,
	onToggle,
}: {
	section: EventGroupId
	count: number
	collapsed: boolean
	onToggle: (section: EventGroupId) => void
}) {
	return (
		<button
			type="button"
			onClick={() => onToggle(section)}
			aria-expanded={!collapsed}
			className="flex w-full items-baseline gap-1.5 border-b border-rule/70 bg-paper-veil px-4 pt-3.5 pb-2 text-left transition-colors hover:bg-paper-sunk/60"
		>
			<svg
				width="11"
				height="11"
				viewBox="0 0 16 16"
				fill="none"
				aria-hidden
				className="mr-0.5 shrink-0 self-center text-ink-faint transition-transform duration-200"
				style={{ transform: collapsed ? 'rotate(-90deg)' : 'none' }}
			>
				<path
					d="M3.5 6 8 10.5 12.5 6"
					stroke="currentColor"
					strokeWidth="1.8"
					strokeLinecap="round"
					strokeLinejoin="round"
				/>
			</svg>
			<h2 className="text-[11px] font-semibold tracking-[0.1em] text-ink-soft uppercase">
				{COPY.sections[section]}
			</h2>
			<span className="text-[11px] tabular-nums text-ink-faint">{count}</span>
		</button>
	)
}
