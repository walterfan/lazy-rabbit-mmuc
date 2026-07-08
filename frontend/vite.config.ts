import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// During dev, proxy the WebSocket and API to the Go backend on :8750.
export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5173,
    proxy: {
      '/ws': { target: 'ws://localhost:8750', ws: true },
      '/api': 'http://localhost:8750',
      '/healthz': 'http://localhost:8750',
      '/metrics': 'http://localhost:8750',
    },
  },
  test: {
    environment: 'jsdom',
    globals: true,
    // Playwright specs live under tests/e2e and must not be run by Vitest.
    include: ['tests/**/*.test.ts'],
    exclude: ['tests/e2e/**', 'node_modules/**'],
  },
})
