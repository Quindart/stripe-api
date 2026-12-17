import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// /api được chuyển tiếp sang backend Go, nên không cần CORS.
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: { '/api': 'http://localhost:8080' },
  },
})
