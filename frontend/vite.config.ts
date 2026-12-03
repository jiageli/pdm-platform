import { defineConfig } from 'vitest/config'
import { svelte } from '@sveltejs/vite-plugin-svelte'

const devPort = Number(process.env.PDM_FRONTEND_DEV_PORT || process.env.VITE_DEV_PORT || 5173)
const previewPort = Number(process.env.PDM_FRONTEND_PORT || 30030)
const proxyTarget = process.env.PDM_API_PROXY || process.env.VITE_API_PROXY || 'http://127.0.0.1:8080'

export default defineConfig({
  plugins: [svelte()],
  resolve: {
    conditions: ['browser']
  },
  server: {
    port: devPort,
    strictPort: true,
    proxy: {
      '/api': {
        target: proxyTarget,
        changeOrigin: true
      }
    }
  },
  preview: {
    port: previewPort,
    strictPort: true
  },
  build: {
    outDir: 'dist',
    sourcemap: false,
    chunkSizeWarningLimit: 1200
  },
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./src/test/setup.ts'],
    include: ['src/**/*.{test,spec}.{js,ts}'],
    css: false,
    restoreMocks: true,
    clearMocks: true,
    testTimeout: 15000
  }
})
