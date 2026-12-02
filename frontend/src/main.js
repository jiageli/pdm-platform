// PDM 前端骨架入口（零依赖 ESM）。
import { getHealth } from './api.js'

export async function bootstrap() {
  const el = document.getElementById('app')
  if (!el) return
  el.textContent = 'PDM 前端骨架已加载，等待 P0-A 接入。'
  try {
    const health = await getHealth()
    el.dataset.health = String(health.status ?? 'UNKNOWN')
  } catch (err) {
    el.dataset.health = 'UNREACHABLE'
    console.error('health check failed:', err)
  }
}

if (typeof document !== 'undefined') {
  bootstrap()
}
