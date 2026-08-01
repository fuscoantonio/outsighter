import { useEffect, useRef } from 'react'
import {
	MapLibreMap,
	Popup,
	type GeoJSONSource,
	type MapGeoJSONFeature,
	type MapLayerMouseEvent,
	type MapMouseEvent,
} from 'maplibre-gl'
// The stylesheet is imported in index.css, into a cascade layer - see the note
// there. Importing it here instead would put it back above every utility.

import { useAppStore, windowBounds } from '../state/store'
import { useVisibleEvents } from '../state/selectors'
import { SCOPE_BOUNDS } from '../fixtures/events'
import { BASEMAP_STYLE, addPaperWash } from './basemap'
import { addCategoryIcons } from './icons'
import {
	DOT_LAYER,
	EVENT_SOURCE,
	HALO_LAYER,
	SELECTED_LAYER,
	addEventLayers,
	buildFilter,
	refreshLiveState,
	toFeatureCollection,
} from './layers'

/*
	React never renders a marker here. It creates the map once, then pushes
	scalars into it - a filter expression, a paint property, a camera target.
	Every pin lives in a GeoJSON source and is drawn by the GPU, which is why the
	cost of showing five hundred events is the same as showing five.
*/

interface MapViewProps {
	/** Bottom padding for the mobile sheet, so a selected pin is never under it. */
	bottomInset: number
	/** Left padding for the desktop sidebar. */
	leftInset: number
}

export function MapView({ bottomInset, leftInset }: MapViewProps) {
	const containerRef = useRef<HTMLDivElement>(null)
	const mapRef = useRef<MapLibreMap | null>(null)
	const readyRef = useRef(false)
	const popupRef = useRef<Popup | null>(null)

	const events = useAppStore((state) => state.events)
	const now = useAppStore((state) => state.now)
	const timeWindow = useAppStore((state) => state.window)
	const activeCategories = useAppStore((state) => state.activeCategories)
	const query = useAppStore((state) => state.query)
	const selectedEventId = useAppStore((state) => state.selectedEventId)
	const select = useAppStore((state) => state.select)

	const visibleEvents = useVisibleEvents()

	// Insets are read inside map callbacks that must not be re-registered on
	// every layout change, so they travel through a ref rather than a closure.
	const insetRef = useRef({ bottomInset, leftInset })
	insetRef.current = { bottomInset, leftInset }

	// ---- create once ----------------------------------------------------
	useEffect(() => {
		if (!containerRef.current || mapRef.current) return

		const map = new MapLibreMap({
			container: containerRef.current,
			style: BASEMAP_STYLE,
			bounds: SCOPE_BOUNDS,
			fitBoundsOptions: { padding: 48 },
			attributionControl: { compact: true },
			// The basemap is a backdrop; tilting and rotating it only ever loses
			// people on a screen whose whole job is "where is this".
			pitchWithRotate: false,
			dragRotate: false,
			touchZoomRotate: true,
		})
		map.touchZoomRotate.disableRotation()
		mapRef.current = map

		map.on('load', () => {
			// Re-fit now that the panels are laid out. The constructor fits to the
			// whole container, which on a phone puts the entire city underneath the
			// bottom sheet. Done once, on load - the camera must not jump every time
			// the sheet is dragged.
			const { bottomInset: bottom, leftInset: left } = insetRef.current
			map.fitBounds(SCOPE_BOUNDS, {
				padding: { top: 32, right: 32, bottom: bottom + 24, left: left + 32 },
				animate: false,
			})

			addPaperWash(map)

			map.addSource(EVENT_SOURCE, {
				type: 'geojson',
				data: toFeatureCollection(useAppStore.getState().events),
			})
			// Images must exist before the symbol layer names them, or MapLibre
			// warns once per feature per frame about the missing image.
			addCategoryIcons(map)
			addEventLayers(map, useAppStore.getState().now)
			readyRef.current = true

			// Force a first filter/selection pass now that the layers exist.
			const state = useAppStore.getState()
			const { from, to } = windowBounds(state.now, state.window)
			const filter = buildFilter(from, to, state.activeCategories, null)
			map.setFilter(DOT_LAYER, filter)
			map.setFilter(SELECTED_LAYER, [
				'all',
				filter,
				['==', ['get', 'id'], state.selectedEventId ?? ''],
			])
		})

		const onEnter = (event: MapLayerMouseEvent) => {
			map.getCanvas().style.cursor = 'pointer'
			const feature = event.features?.[0] as MapGeoJSONFeature | undefined
			if (!feature) return

			// Hover affordance only; touch devices go straight to the card.
			if (!window.matchMedia('(hover: hover)').matches) return

			const geometry = feature.geometry as {
				type: 'Point'
				coordinates: [number, number]
			}

			popupRef.current?.remove()
			popupRef.current = new Popup({
				closeButton: false,
				closeOnClick: false,
				offset: 14,
				className: 'event-tip',
			})
				.setLngLat(geometry.coordinates)
				.setText(String(feature.properties.title ?? ''))
				.addTo(map)
		}

		const onLeave = () => {
			map.getCanvas().style.cursor = ''
			popupRef.current?.remove()
			popupRef.current = null
		}

		const onClick = (event: MapLayerMouseEvent) => {
			const feature = event.features?.[0]
			if (feature?.properties?.id) select(String(feature.properties.id))
		}

		map.on('mouseenter', DOT_LAYER, onEnter)
		map.on('mouseleave', DOT_LAYER, onLeave)
		map.on('click', DOT_LAYER, onClick)

		// Clicking empty map is the natural "never mind".
		map.on('click', (event: MapMouseEvent) => {
			const hits = map.queryRenderedFeatures(event.point, {
				layers: [DOT_LAYER],
			})
			if (hits.length === 0) select(null)
		})

		return () => {
			popupRef.current?.remove()
			map.remove()
			mapRef.current = null
			readyRef.current = false
		}
	}, [select])

	// ---- data changes (rare) --------------------------------------------
	useEffect(() => {
		const map = mapRef.current
		if (!map || !readyRef.current) return
		const source = map.getSource(EVENT_SOURCE) as GeoJSONSource | undefined
		source?.setData(toFeatureCollection(events))
	}, [events])

	// ---- filter changes (continuous, during scrubbing) -------------------
	useEffect(() => {
		const map = mapRef.current
		if (!map || !readyRef.current) return

		const { from, to } = windowBounds(now, timeWindow)
		// Only pay for id-matching when a search is actually active; otherwise the
		// filter stays a pure numeric comparison the GPU handles on its own.
		const matchedIds = query.trim()
			? visibleEvents.map((event) => event.id)
			: null

		const filter = buildFilter(from, to, activeCategories, matchedIds)
		map.setFilter(DOT_LAYER, filter)
		map.setFilter(HALO_LAYER, [
			'all',
			filter,
			['<=', ['get', 'startMs'], now],
			['>', ['get', 'endMs'], now],
		])
		map.setFilter(SELECTED_LAYER, [
			'all',
			filter,
			['==', ['get', 'id'], selectedEventId ?? ''],
		])
	}, [now, timeWindow, activeCategories, query, visibleEvents, selectedEventId])

	// ---- "live" recolouring as now moves --------------------------------
	useEffect(() => {
		const map = mapRef.current
		if (!map || !readyRef.current) return
		refreshLiveState(map, now)
	}, [now])

	// ---- the breath -----------------------------------------------------
	useEffect(() => {
		const map = mapRef.current
		if (!map) return

		let frame = 0
		const start = performance.now()

		const tick = (time: number) => {
			frame = requestAnimationFrame(tick)
			if (!readyRef.current || !map.getLayer(HALO_LAYER)) return

			// 2.4s period, matching the CSS pulse on the list rows so the two
			// surfaces breathe together rather than beating against each other.
			const phase = ((time - start) % 2400) / 2400
			const wave = (1 - Math.cos(phase * Math.PI * 2)) / 2

			map.setPaintProperty(HALO_LAYER, 'circle-opacity', 0.3 - wave * 0.22)
			map.setPaintProperty(HALO_LAYER, 'circle-radius', [
				'interpolate',
				['linear'],
				['zoom'],
				10,
				3.5 * (1.8 + wave * 1.1),
				13,
				6 * (1.8 + wave * 1.1),
				16,
				9.5 * (1.8 + wave * 1.1),
				18,
				13 * (1.8 + wave * 1.1),
			])
		}

		if (!window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
			frame = requestAnimationFrame(tick)
		}
		return () => cancelAnimationFrame(frame)
	}, [])

	// ---- follow the selection -------------------------------------------
	useEffect(() => {
		const map = mapRef.current
		if (!map || !readyRef.current || !selectedEventId) return

		const event = events.find((candidate) => candidate.id === selectedEventId)
		if (!event?.point) return

		const { bottomInset: bottom, leftInset: left } = insetRef.current
		const projected = map.project(event.point)
		const bounds = map.getContainer().getBoundingClientRect()

		// Only move the camera when the pin is actually hidden - behind the sheet,
		// behind the sidebar, or off screen. Recentring a pin the user can already
		// see is disorienting, and they usually clicked it *because* they see it.
		const obscured =
			projected.x < left + 24 ||
			projected.x > bounds.width - 24 ||
			projected.y < 24 ||
			projected.y > bounds.height - bottom - 24

		if (!obscured) return

		map.easeTo({
			center: event.point,
			duration: 520,
			padding: { top: 24, right: 24, bottom, left },
		})
	}, [selectedEventId, events])

	return <div ref={containerRef} className="absolute inset-0" />
}
