import { useEffect, useRef, useState } from 'react'
import { MapView } from './map/MapView'
import { Panel } from './components/Panel'
import { BottomSheet } from './components/BottomSheet'
import { SNAP_FRACTION, type SnapPoint } from './components/snapPoints'
import { TimeWindowControl } from './components/TimeWindowControl'
import { useMediaQuery } from './hooks/useMediaQuery'
import { COPY } from './copy'
import { useAppStore } from './state/store'
import { useVisibleEvents } from './state/selectors'

const SIDEBAR_WIDTH = 384

export default function App() {
	const isDesktop = useMediaQuery('(min-width: 900px)')
	const setNow = useAppStore((state) => state.setNow)
	const selectedEventId = useAppStore((state) => state.selectedEventId)
	const sidebarOpen = useAppStore((state) => state.sidebarOpen)
	const setSidebarOpen = useAppStore((state) => state.setSidebarOpen)

	const [snap, setSnap] = useState<SnapPoint>('half')

	/*
		"Now" moves on its own, once every fifteen seconds. Everything downstream -
		which events are live, where the window sits, what the pins are doing - is
		derived from it, so this one interval is what makes the screen feel like it
		is watching something rather than showing a snapshot.
	*/
	useEffect(() => {
		const interval = window.setInterval(() => setNow(Date.now()), 15_000)
		return () => window.clearInterval(interval)
	}, [setNow])

	// Selecting a pin on a phone has to reveal the card, which is behind the
	// sheet while it is peeking.
	const previousSelection = useRef<string | null>(null)
	useEffect(() => {
		const isNewSelection =
			selectedEventId !== null && selectedEventId !== previousSelection.current
		previousSelection.current = selectedEventId
		if (!isNewSelection) return

		// Clicking a pin has to reveal the card, wherever it is hiding: behind a
		// peeking sheet on a phone, or inside a collapsed sidebar on a desktop.
		if (isDesktop) {
			if (!sidebarOpen) setSidebarOpen(true)
		} else if (snap === 'peek') {
			setSnap('half')
		}
	}, [selectedEventId, isDesktop, snap, sidebarOpen, setSidebarOpen])

	// How much of the map is covered, so a selected pin is never eased to a
	// point that sits under the sheet or the sidebar.
	const bottomInset = isDesktop
		? 128
		: Math.round(window.innerHeight * Math.min(SNAP_FRACTION[snap], 0.55))

	return (
		<div className="relative h-full w-full overflow-hidden bg-paper">
			<MapView
				bottomInset={bottomInset}
				leftInset={isDesktop && sidebarOpen ? SIDEBAR_WIDTH : 0}
			/>

			{isDesktop ? (
				<>
					<aside
						className="absolute top-0 bottom-0 left-0 z-20 flex flex-col border-r border-rule bg-paper-raised shadow-panel transition-transform duration-300 ease-[cubic-bezier(0.32,0.72,0,1)]"
						style={{
							width: SIDEBAR_WIDTH,
							transform: sidebarOpen
								? 'none'
								: `translateX(-${SIDEBAR_WIDTH}px)`,
						}}
					>
						{/*
							`inert` goes on the content, not on the <aside>: aria-hidden or
							inert on the whole panel would take the reopen button down with
							it, since neither can be undone by a descendant.
						*/}
						<div className="min-h-0 flex-1" inert={!sidebarOpen}>
							<Panel />
						</div>

						{/*
							The handle lives on the sidebar's outer edge and travels with it,
							so collapsing turns the same control into a tab at the screen
							edge. One element, one position to reason about, and it is always
							where the panel it belongs to last was.
						*/}
						<button
							type="button"
							onClick={() => setSidebarOpen(!sidebarOpen)}
							aria-expanded={sidebarOpen}
							aria-label={
								sidebarOpen ? COPY.sidebar.collapse : COPY.sidebar.expand
							}
							title={
								sidebarOpen ? COPY.sidebar.collapse : COPY.sidebar.expand
							}
							className="absolute top-1/2 -right-7 z-20 flex h-14 w-7 -translate-y-1/2 items-center justify-center rounded-r-lg border border-l-0 border-rule bg-paper-raised text-ink-soft shadow-panel transition-colors hover:text-ink"
						>
							<svg
								width="14"
								height="14"
								viewBox="0 0 16 16"
								fill="none"
								aria-hidden
								className="transition-transform duration-300"
								style={{
									transform: sidebarOpen ? 'none' : 'rotate(180deg)',
								}}
							>
								<path
									d="M10 3.5 5.5 8l4.5 4.5"
									stroke="currentColor"
									strokeWidth="1.6"
									strokeLinecap="round"
									strokeLinejoin="round"
								/>
							</svg>
						</button>
					</aside>

					<div
						className="pointer-events-none absolute right-0 bottom-0 left-0 z-10 flex justify-center p-4 transition-[padding] duration-300 ease-[cubic-bezier(0.32,0.72,0,1)]"
						style={{ paddingLeft: (sidebarOpen ? SIDEBAR_WIDTH : 0) + 16 }}
					>
						<div className="pointer-events-auto w-full max-w-md rounded-xl border border-rule bg-paper-veil px-4 py-3 shadow-panel backdrop-blur">
							<TimeWindowControl />
						</div>
					</div>

					<MapLegend />
				</>
			) : (
				<BottomSheet snap={snap} onSnapChange={setSnap}>
					<Panel variant="sheet" />
				</BottomSheet>
			)}
		</div>
	)
}

/** A count, top-right, so the map alone answers "is anything on?". */
function MapLegend() {
	const visibleEvents = useVisibleEvents()
	const placed = visibleEvents.filter((event) => event.point).length
	const hidden = visibleEvents.length - placed

	return (
		<div className="pointer-events-none absolute top-4 right-4 z-10 rounded-lg border border-rule bg-paper-veil px-3 py-2 text-right shadow-panel backdrop-blur">
			<div className="text-[19px] leading-none font-semibold tabular-nums text-ink">
				{visibleEvents.length}
			</div>
			<div className="mt-0.5 text-[10.5px] tracking-wide text-ink-faint uppercase">
				{COPY.legend.inWindow}
			</div>
			{hidden > 0 && (
				<div className="mt-1 max-w-[15ch] text-[10.5px] text-ink-faint italic">
					{COPY.legend.withoutAddress(hidden)}
				</div>
			)}
		</div>
	)
}
