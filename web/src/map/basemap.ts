import { setWorkerUrl, type MapLibreMap } from 'maplibre-gl'

/*
	MapLibre 6 locates its worker at runtime with
	`new URL('./maplibre-gl-worker.mjs', import.meta.url)`, which survives neither
	bundling nor hashing - the file simply is not emitted, the worker 404s, and
	the map silently never fires `load`, so no layers are ever added and the map
	renders blank with no error in the console.

	`?worker&url` makes the bundler treat it as a real worker entry, so its
	sibling chunk is emitted with it and we get back a hashed URL to hand over.
	This has to run before any Map is constructed.
*/
import workerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?worker&url'

setWorkerUrl(workerUrl)

/*
	OpenFreeMap's Positron: free, keyless, and already quiet enough that our pins
	are the only saturated thing on screen. It is a development choice, not a
	permanent one - for production the same style can be served from a
	self-hosted Protomaps `.pmtiles` file, which is one static file and no tile
	server. Swapping it means changing this constant.
*/
export const BASEMAP_STYLE = 'https://tiles.openfreemap.org/styles/positron'

const WASH_SOURCE = 'paper-wash'
export const WASH_LAYER = 'paper-wash'

/*
	Positron is neutral grey; the rest of the app is warm bone. A low-opacity
	warm fill over the whole basemap pulls the map onto the same paper as the UI
	around it. Doing it as a layer rather than a CSS filter keeps it below our
	pins, so the pins stay their true colour.
*/
export function addPaperWash(map: MapLibreMap): void {
	if (map.getLayer(WASH_LAYER)) return

	map.addSource(WASH_SOURCE, {
		type: 'geojson',
		data: {
			type: 'Feature',
			properties: {},
			geometry: {
				type: 'Polygon',
				coordinates: [
					[
						[-180, -85],
						[180, -85],
						[180, 85],
						[-180, 85],
						[-180, -85],
					],
				],
			},
		},
	})

	map.addLayer({
		id: WASH_LAYER,
		type: 'fill',
		source: WASH_SOURCE,
		paint: {
			'fill-color': '#e0a25c',
			'fill-opacity': 0.14,
		},
	})
}
