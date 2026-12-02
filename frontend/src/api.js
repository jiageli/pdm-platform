// 统一 API 出口。地址来自 window.__PDM_ENV__.apiBase，缺省同源。
const base = () => {
  if (typeof window !== 'undefined' && window.__PDM_ENV__?.apiBase) {
    return String(window.__PDM_ENV__.apiBase).replace(/\/$/, '')
  }
  return ''
}

export async function request(path, options = {}) {
  const res = await fetch(base() + path, {
    headers: { 'Content-Type': 'application/json', ...(options.headers || {}) },
    ...options
  })
  if (!res.ok) throw new Error(`${path} -> HTTP ${res.status}`)
  return res.json()
}

export const getHealth = () => request('/api/v1/health')
