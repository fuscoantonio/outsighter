import { setWorkerUrl, type MapLibreMap } from 'maplibre-gl'

import workerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?worker&url'

setWorkerUrl(workerUrl)

export const BASEMAP_STYLE = 'https://tiles.openfreemap.org/styles/positron'

const WASH_SOURCE = 'paper-wash'
export const WASH_LAYER = 'paper-wash'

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
