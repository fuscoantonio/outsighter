export type SnapPoint = 'peek' | 'half' | 'full'

export const SNAP_FRACTION: Record<SnapPoint, number> = {
	peek: 0.12,
	half: 0.52,
	full: 0.92,
}

export const SNAP_ORDER: SnapPoint[] = ['peek', 'half', 'full']
