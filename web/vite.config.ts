import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    port: 5173,
    proxy: {
      // In dev, the React app runs on :5173 and the Go API on :8080.
      // Proxying /api keeps everything same-origin so session cookies work.
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
  build: {
    // Output goes to web/dist, which the Go binary embeds (see web/embed.go).
    outDir: 'dist',
    emptyOutDir: true,
  },
})
