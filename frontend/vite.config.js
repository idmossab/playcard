import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [react()],

  // npm run dev: calls to /api/... go to the Go server, so the page and the API share one address.
  server: {
    proxy: {
      '/api': 'http://localhost:8000',
    },
  },

  // npm run build: the Go server embeds this folder.
  build: {
    outDir: '../backend/web/dist',
    emptyOutDir: true, // remove the old build first (Vite does not do it alone: the folder is outside frontend/)
  },
})
