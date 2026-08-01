import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
	plugins: [react(), tailwindcss()],
	// MapLibre constructs its worker with `{ type: 'module' }`, so the emitted
	// worker bundle has to be an ES module or the browser refuses to start it.
	worker: { format: 'es' },
	build: {
		rollupOptions: {
			output: {
				// MapLibre is by far the heaviest dependency and never changes between
				// deploys of our own code; splitting it keeps the app chunk small and
				// cacheable on its own.
				manualChunks(moduleId) {
					if (moduleId.includes('maplibre-gl')) return 'maplibre'
				},
			},
		},
	},
})
