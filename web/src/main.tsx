import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './App.tsx'
import { TEXT } from './text'
import { fetchConfig } from './api/config'
import { setConfig } from './domain/config'

const root = createRoot(document.getElementById('root')!)

fetchConfig()
	.then((config) => {
		setConfig(config)
		root.render(
			<StrictMode>
				<App />
			</StrictMode>,
		)
	})
	.catch(() => {
		root.render(
			<StrictMode>
				<div className="p-6">
					<p className="font-display text-ink">{TEXT.list.errorTitle}</p>
					<p className="mt-1 text-ink-faint">{TEXT.list.errorBody}</p>
				</div>
			</StrictMode>,
		)
	})
