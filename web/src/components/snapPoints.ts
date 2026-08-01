/**
 * Shared by the sheet that uses these heights and by the map, which needs the
 * same numbers to pad its camera so a selected pin never eases to a point
 * hidden underneath the sheet.
 *
 * Kept out of BottomSheet.tsx so that file exports only its component and fast
 * refresh keeps working.
 */
export type SnapPoint = 'peek' | 'half' | 'full'

export const SNAP_FRACTION: Record<SnapPoint, number> = {
	peek: 0.12,
	half: 0.52,
	full: 0.92,
}

export const SNAP_ORDER: SnapPoint[] = ['peek', 'half', 'full']
