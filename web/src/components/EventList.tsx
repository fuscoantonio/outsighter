import { useEffect, useMemo } from 'react'
import { useVirtualizer } from '@tanstack/react-virtual'
import type { PreparedEvent } from '../domain/event'
import { TEXT } from '../text'
import {
	groupEvents,
	type EventGroup,
	type EventGroupId,
} from '../domain/time'
import { useAppStore } from '../state/store'
import { useUndatedEvents, useVisibleEvents } from '../state/selectors'
import { EventRow } from './EventRow'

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
	scrollElement: HTMLDivElement | null
	scrollMargin: number
}

export function EventList({ scrollElement, scrollMargin }: EventListProps) {
	const now = useAppStore((state) => state.now)
	const selectedEventId = useAppStore((state) => state.selectedEventId)
	const select = useAppStore((state) => state.select)
	const collapsedSections = useAppStore((state) => state.collapsedSections)
	const loadState = useAppStore((state) => state.loadState)
	const loadError = useAppStore((state) => state.loadError)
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
				label: TEXT.sections.undated,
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
		getScrollElement: () => scrollElement,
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
		const [title, body] =
			loadState === 'loading'
				? [TEXT.list.loadingTitle, TEXT.list.loadingBody]
				: loadState === 'error'
					? [TEXT.list.errorTitle, loadError ?? TEXT.list.errorBody]
					: [TEXT.list.emptyTitle, TEXT.list.emptyBody]

		return (
			<div className="flex flex-col items-center justify-center gap-2 px-8 py-20 text-center">
				<p className="font-display text-[22px] leading-tight text-ink">
					{title}
				</p>
				<p className="max-w-[28ch] text-[13px] text-ink-faint">{body}</p>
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
				{TEXT.sections[section]}
			</h2>
			<span className="text-[11px] tabular-nums text-ink-faint">{count}</span>
		</button>
	)
}
