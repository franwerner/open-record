import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// `npm run dev` serves the UI with reload on 127.0.0.1:5173 and sends /api to `eval ui` (port 4319).
export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: { alias: { '@': new URL('./src', import.meta.url).pathname } },
  // A local tool served from disk, never shipped: one bundle is fine.
  build: { chunkSizeWarningLimit: 1500 },
  server: {
    host: '127.0.0.1',
    proxy: { '/api': 'http://127.0.0.1:4319' },
  },
})
