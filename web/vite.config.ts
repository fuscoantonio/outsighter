import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
	plugins: [react(), tailwindcss()],

	worker: { format: 'es' },

	server: {
		proxy: { '/api': 'http://localhost:8080' },
	},
	build: {
		outDir: '../internal/ui/assets/dist',
		emptyOutDir: true,
		rollupOptions: {
			output: {
				manualChunks(moduleId) {
					if (moduleId.includes('maplibre-gl')) return 'maplibre'
				},
			},
		},
	},
})
