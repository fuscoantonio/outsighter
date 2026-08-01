import { useMemo } from 'react'
import { COPY } from '../copy'
import { HOUR, MINUTE, clock } from '../domain/time'
import { WINDOW_PRESETS, useAppStore } from '../state/store'

/*
	Two sliders meeting at a fixed NOW, the left one reversed. Reading outward
	from the centre in both directions is the mental model people already have
	for "a bit behind, a bit ahead", and it keeps NOW visually pinned rather than
	sliding around as the window changes.

	Dragging either handle only rewrites a MapLibre filter expression - no
	refetch, no re-render of the map - which is what lets this be a continuous
	control instead of a set of buttons.
*/

const STEPS = [
	15 * MINUTE,
	30 * MINUTE,
	HOUR,
	2 * HOUR,
	3 * HOUR,
	6 * HOUR,
	12 * HOUR,
	24 * HOUR,
	48 * HOUR,
	72 * HOUR,
]

function stepLabel(ms: number): string {
	if (ms < HOUR) return `${Math.round(ms / MINUTE)}m`
	if (ms < 24 * HOUR) return `${Math.round(ms / HOUR)}h`
	return `${Math.round(ms / (24 * HOUR))}d`
}

/** Nearest step index, so an arbitrary preset still lands on a handle position. */
function toIndex(ms: number): number {
	let best = 0
	let bestGap = Number.POSITIVE_INFINITY
	for (let index = 0; index < STEPS.length; index += 1) {
		const gap = Math.abs(STEPS[index] - ms)
		if (gap < bestGap) {
			bestGap = gap
			best = index
		}
	}
	return best
}

interface TimeWindowControlProps {
	compact?: boolean
}

export function TimeWindowControl({ compact = false }: TimeWindowControlProps) {
	const now = useAppStore((state) => state.now)
	const timeWindow = useAppStore((state) => state.window)
	const setWindow = useAppStore((state) => state.setWindow)

	const pastIndex = useMemo(() => toIndex(timeWindow.pastMs), [timeWindow.pastMs])
	const futureIndex = useMemo(
		() => toIndex(timeWindow.futureMs),
		[timeWindow.futureMs],
	)

	const activePreset = WINDOW_PRESETS.findIndex(
		(preset) =>
			preset.window.pastMs === timeWindow.pastMs &&
			preset.window.futureMs === timeWindow.futureMs,
	)

	return (
		<div className="flex flex-col gap-2">
			<div className="flex items-center gap-1">
				{WINDOW_PRESETS.map((preset, index) => (
					<button
						key={preset.label}
						type="button"
						onClick={() => setWindow(preset.window)}
						className={`rounded-full px-2.5 py-1 text-[11.5px] font-medium transition-colors ${
							index === activePreset
								? 'bg-ink text-paper'
								: 'text-ink-soft hover:bg-paper-sunk'
						}`}
					>
						{preset.label}
					</button>
				))}
			</div>

			<div className={compact ? 'px-0.5' : 'px-1'}>
				<div className="flex items-center gap-2">
					<span className="w-8 shrink-0 text-right text-[10.5px] tabular-nums text-ink-faint">
						−{stepLabel(timeWindow.pastMs)}
					</span>

					<div className="flex flex-1 items-center gap-1.5">
						<input
							className="scrubber scrubber-past flex-1"
							type="range"
							min={0}
							max={STEPS.length - 1}
							step={1}
							value={pastIndex}
							aria-label={COPY.timeWindow.lookBack}
							onChange={(changeEvent) =>
								setWindow({
									...timeWindow,
									pastMs: STEPS[Number(changeEvent.target.value)],
								})
							}
						/>

						<span className="flex shrink-0 flex-col items-center leading-none">
							<span className="h-3 w-px bg-ink-faint" aria-hidden />
							<span className="mt-1 text-[9.5px] font-semibold tracking-[0.08em] text-ink-soft uppercase">
								{COPY.timeWindow.now}
							</span>
						</span>

						<input
							className="scrubber flex-1"
							type="range"
							min={0}
							max={STEPS.length - 1}
							step={1}
							value={futureIndex}
							aria-label={COPY.timeWindow.lookAhead}
							onChange={(changeEvent) =>
								setWindow({
									...timeWindow,
									futureMs: STEPS[Number(changeEvent.target.value)],
								})
							}
						/>
					</div>

					<span className="w-8 shrink-0 text-[10.5px] tabular-nums text-ink-faint">
						+{stepLabel(timeWindow.futureMs)}
					</span>
				</div>

				{!compact && (
					<div className="mt-1 flex justify-between text-[10px] tabular-nums text-ink-faint">
						<span>{clock(now - timeWindow.pastMs)}</span>
						<span>{clock(now + timeWindow.futureMs)}</span>
					</div>
				)}
			</div>
		</div>
	)
}
