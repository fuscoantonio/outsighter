import { useCallback, useEffect, useRef, useState } from 'react'
import { TEXT } from '../text'
import {
	SNAP_FRACTION,
	SNAP_ORDER as ORDER,
	type SnapPoint,
} from './snapPoints'

interface BottomSheetProps {
	snap: SnapPoint
	onSnapChange: (snap: SnapPoint) => void
	children: React.ReactNode
}

export function BottomSheet({ snap, onSnapChange, children }: BottomSheetProps) {
	const [viewportHeight, setViewportHeight] = useState(() =>
		typeof window === 'undefined' ? 800 : window.innerHeight,
	)
	const [dragOffset, setDragOffset] = useState<number | null>(null)
	const dragStartRef = useRef(0)

	useEffect(() => {
		const onResize = () => setViewportHeight(window.innerHeight)
		window.addEventListener('resize', onResize)
		return () => window.removeEventListener('resize', onResize)
	}, [])

	const heightFor = useCallback(
		(point: SnapPoint) => viewportHeight * SNAP_FRACTION[point],
		[viewportHeight],
	)

	const height = dragOffset ?? heightFor(snap)

	const onPointerDown = (event: React.PointerEvent) => {
		event.currentTarget.setPointerCapture(event.pointerId)
		dragStartRef.current = event.clientY + height
		setDragOffset(height)
	}

	const onPointerMove = (event: React.PointerEvent) => {
		if (dragOffset === null) return
		const next = dragStartRef.current - event.clientY
		setDragOffset(
			Math.min(
				heightFor('full'),
				Math.max(heightFor('peek') * 0.6, next),
			),
		)
	}

	const onPointerUp = () => {
		if (dragOffset === null) return
		let nearest: SnapPoint = 'peek'
		let bestGap = Number.POSITIVE_INFINITY
		for (const point of ORDER) {
			const gap = Math.abs(heightFor(point) - dragOffset)
			if (gap < bestGap) {
				bestGap = gap
				nearest = point
			}
		}
		setDragOffset(null)
		onSnapChange(nearest)
	}

	const cycle = () => {
		const index = ORDER.indexOf(snap)
		onSnapChange(ORDER[(index + 1) % ORDER.length])
	}

	return (
		<div
			className="pointer-events-auto absolute right-0 bottom-0 left-0 z-20 flex flex-col rounded-t-2xl border-t border-rule bg-paper-raised shadow-sheet"
			style={{
				height,
				transition: dragOffset === null ? 'height 260ms cubic-bezier(0.32, 0.72, 0, 1)' : 'none',
				paddingBottom: 'env(safe-area-inset-bottom)',
			}}
		>
			<div
				role="button"
				tabIndex={0}
				aria-label={TEXT.sidebar.resizeSheet}
				onPointerDown={onPointerDown}
				onPointerMove={onPointerMove}
				onPointerUp={onPointerUp}
				onPointerCancel={onPointerUp}
				onClick={cycle}
				onKeyDown={(event) => {
					if (event.key === 'Enter' || event.key === ' ') {
						event.preventDefault()
						cycle()
					}
				}}
				className="flex shrink-0 cursor-grab touch-none justify-center py-2.5 active:cursor-grabbing"
			>
				<span className="h-1 w-9 rounded-full bg-rule-strong" />
			</div>

			<div className="min-h-0 flex-1">{children}</div>
		</div>
	)
}
