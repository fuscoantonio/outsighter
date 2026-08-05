import { useEffect, useMemo, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import {
	MapLibreMap,
	Popup,
	type GeoJSONSource,
	type MapGeoJSONFeature,
	type MapLayerMouseEvent,
	type MapMouseEvent,
} from 'maplibre-gl'

import { useAppStore, windowBounds } from '../state/store'
import { useVisibleEvents } from '../state/selectors'
import { isLive } from '../domain/time'
import { mapBounds } from '../domain/config'
import { BASEMAP_STYLE, addPaperWash } from './basemap'
import { addCategoryIcons } from './icons'
import { HoverPreview } from '../components/HoverPreview'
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

const PREVIEW_DELAY = 320
const PREVIEW_GRACE = 140

interface MapViewProps {
	bottomInset: number
	leftInset: number
}

export function MapView({ bottomInset, leftInset }: MapViewProps) {
	const containerRef = useRef<HTMLDivElement>(null)
	const mapRef = useRef<MapLibreMap | null>(null)
	const readyRef = useRef(false)
	const popupRef = useRef<Popup | null>(null)

	const previewHost = useMemo(
		() => (typeof document === 'undefined' ? null : document.createElement('div')),
		[],
	)
	const [hoveredId, setHoveredId] = useState<string | null>(null)
	const showTimerRef = useRef(0)
	const hideTimerRef = useRef(0)
	const pendingRef = useRef<string | null>(null)

	const events = useAppStore((state) => state.events)
	const eventsById = useAppStore((state) => state.eventsById)
	const now = useAppStore((state) => state.now)
	const timeWindow = useAppStore((state) => state.window)
	const activeCategories = useAppStore((state) => state.activeCategories)
	const query = useAppStore((state) => state.query)
	const selectedEventId = useAppStore((state) => state.selectedEventId)
	const select = useAppStore((state) => state.select)

	const visibleEvents = useVisibleEvents()

	const liveIds = useMemo(
		() => visibleEvents.filter((event) => isLive(event, now)).map((e) => e.id),
		[visibleEvents, now],
	)
	const liveIdsRef = useRef<string[]>([])
	liveIdsRef.current = liveIds

	const hoveredEvent = useMemo(
		() => (hoveredId ? (eventsById.get(hoveredId) ?? null) : null),
		[hoveredId, eventsById],
	)

	const insetRef = useRef({ bottomInset, leftInset })
	insetRef.current = { bottomInset, leftInset }

	useEffect(() => {
		if (!containerRef.current || mapRef.current) return

		const map = new MapLibreMap({
			container: containerRef.current,
			style: BASEMAP_STYLE,
			bounds: mapBounds(),
			fitBoundsOptions: { padding: 48 },
			attributionControl: { compact: true },
			pitchWithRotate: false,
			dragRotate: false,
			touchZoomRotate: true,
		})
		map.touchZoomRotate.disableRotation()
		mapRef.current = map

		map.on('load', () => {
			const { bottomInset: bottom, leftInset: left } = insetRef.current
			map.fitBounds(mapBounds(), {
				padding: { top: 32, right: 32, bottom: bottom + 24, left: left + 32 },
				animate: false,
			})

			addPaperWash(map)

			map.addSource(EVENT_SOURCE, {
				type: 'geojson',
				data: toFeatureCollection(useAppStore.getState().events),
			})
			addCategoryIcons(map)
			addEventLayers(map, liveIdsRef.current)
			readyRef.current = true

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

		const showPreview = (id: string, at: [number, number]) => {
			if (!popupRef.current) {
				popupRef.current = new Popup({
					closeButton: false,
					closeOnClick: false,
					offset: 16,
					maxWidth: 'none',
					className: 'event-preview',
					anchor: undefined,
				})
				if (previewHost) popupRef.current.setDOMContent(previewHost)
			}
			popupRef.current.setLngLat(at).addTo(map)
			setHoveredId(id)
		}

		const onMove = (event: MapLayerMouseEvent) => {
			map.getCanvas().style.cursor = 'pointer'

			if (!window.matchMedia('(hover: hover)').matches) return

			const feature = event.features?.[0] as MapGeoJSONFeature | undefined
			const id = feature?.properties?.id
			if (!feature || !id) return
			if (String(id) === pendingRef.current) return

			pendingRef.current = String(id)
			window.clearTimeout(hideTimerRef.current)
			window.clearTimeout(showTimerRef.current)

			const at = (feature.geometry as { coordinates: [number, number] })
				.coordinates

			if (popupRef.current) showPreview(String(id), at)
			else {
				showTimerRef.current = window.setTimeout(
					() => showPreview(String(id), at),
					PREVIEW_DELAY,
				)
			}
		}

		const onLeave = () => {
			map.getCanvas().style.cursor = ''
			pendingRef.current = null
			window.clearTimeout(showTimerRef.current)
			hideTimerRef.current = window.setTimeout(() => {
				popupRef.current?.remove()
				popupRef.current = null
				setHoveredId(null)
			}, PREVIEW_GRACE)
		}

		const onClick = (event: MapLayerMouseEvent) => {
			const feature = event.features?.[0]
			if (feature?.properties?.id) select(String(feature.properties.id))
		}

		map.on('mousemove', DOT_LAYER, onMove)
		map.on('mouseleave', DOT_LAYER, onLeave)
		map.on('click', DOT_LAYER, onClick)

		map.on('click', (event: MapMouseEvent) => {
			const hits = map.queryRenderedFeatures(event.point, {
				layers: [DOT_LAYER],
			})
			if (hits.length === 0) select(null)
		})

		return () => {
			window.clearTimeout(showTimerRef.current)
			window.clearTimeout(hideTimerRef.current)
			popupRef.current?.remove()
			map.remove()
			mapRef.current = null
			readyRef.current = false
		}
	}, [select, previewHost])

	useEffect(() => {
		const map = mapRef.current
		if (!map || !readyRef.current) return
		const source = map.getSource(EVENT_SOURCE) as GeoJSONSource | undefined
		source?.setData(toFeatureCollection(events))
	}, [events])

	useEffect(() => {
		const map = mapRef.current
		if (!map || !readyRef.current) return

		const { from, to } = windowBounds(now, timeWindow)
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

	useEffect(() => {
		const map = mapRef.current
		if (!map || !readyRef.current) return
		refreshLiveState(map, liveIds)
	}, [liveIds])

	useEffect(() => {
		const map = mapRef.current
		if (!map) return

		let frame = 0
		const start = performance.now()

		const tick = (time: number) => {
			frame = requestAnimationFrame(tick)
			if (!readyRef.current || !map.getLayer(HALO_LAYER)) return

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

	useEffect(() => {
		const map = mapRef.current
		if (!map || !readyRef.current || !selectedEventId) return

		const event = eventsById.get(selectedEventId)
		if (!event?.point) return

		const { bottomInset: bottom, leftInset: left } = insetRef.current
		const projected = map.project(event.point)
		const bounds = map.getContainer().getBoundingClientRect()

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
	}, [selectedEventId, eventsById])

	return (
		<>
			<div ref={containerRef} className="absolute inset-0" />
			{hoveredEvent &&
				previewHost &&
				createPortal(<HoverPreview event={hoveredEvent} now={now} />, previewHost)}
		</>
	)
}
