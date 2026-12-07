import { defineConfig } from 'vitest/config'
import { svelte } from '@sveltejs/vite-plugin-svelte'

const devPort = Number(process.env.PDM_FRONTEND_DEV_PORT || process.env.VITE_DEV_PORT || 5173)
const previewPort = Number(process.env.PDM_FRONTEND_PORT || 30030)
const proxyTarget = process.env.PDM_API_PROXY || process.env.VITE_API_PROXY || 'http://127.0.0.1:8080'

export default defineConfig({
  plugins: [svelte()],
  resolve: {
    conditions: ['browser'],
    alias: {
      // tslib 2.x 的 exports.import 指向 modules/index.js，Vite 开发预构建会丢失
      // 具名导出（ECharts 报 __extends undefined）；显式指向 ESM 构建。
      tslib: 'tslib/tslib.es6.js'
    }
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
  optimizeDeps: {
    include: ['echarts', 'zrender', 'tslib']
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
