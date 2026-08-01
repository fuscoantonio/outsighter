import { useEffect, useState } from 'react'

/**
 * Layout switching happens here rather than in CSS because the map needs the
 * answer too - camera padding differs by a sidebar or a sheet, and CSS cannot
 * tell MapLibre about it.
 */
export function useMediaQuery(query: string): boolean {
	const [matches, setMatches] = useState(() =>
		typeof window === 'undefined' ? false : window.matchMedia(query).matches,
	)

	useEffect(() => {
		const list = window.matchMedia(query)
		const onChange = (event: MediaQueryListEvent) => setMatches(event.matches)
		setMatches(list.matches)
		list.addEventListener('change', onChange)
		return () => list.removeEventListener('change', onChange)
	}, [query])

	return matches
}
