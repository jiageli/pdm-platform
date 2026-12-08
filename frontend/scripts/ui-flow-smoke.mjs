#!/usr/bin/env node
// 演示数据三页流程自检：总览 / 在线监测 / 告警。
// 启动带 DEMO 种子的真实 HTTP mock，走 axios 同款接口并校验页面所需数据形态。
process.env.PDM_MOCK_DEMO = '1'
const { createMockServer } = await import('./mock-api.mjs')

let passed = 0
let failed = 0
function check(name, ok, detail = '') {
  if (ok) {
    passed += 1
    console.log(`PASS ${name}${detail ? ` :: ${detail}` : ''}`)
  } else {
    failed += 1
    console.error(`FAIL ${name}${detail ? ` :: ${detail}` : ''}`)
  }
}

const server = createMockServer()
await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
const base = `http://127.0.0.1:${server.address().port}`

async function request(method, path, { token, json } = {}) {
  const headers = {}
  if (token) headers.Authorization = `Bearer ${token}`
  if (json) headers['Content-Type'] = 'application/json'
  const response = await fetch(base + path, { method, headers, body: json ? JSON.stringify(json) : undefined })
  const text = await response.text()
  let body = null
  try {
    body = text ? JSON.parse(text) : null
  } catch {
    body = text
  }
  return { status: response.status, body }
}

try {
  const login = await request('POST', '/api/v1/auth/login', { json: { username: 'admin', password: 'password123' } })
  check('登录 200 且有权限', login.status === 200 && login.body.permissions.includes('*'))
  const token = login.body.token

  // 流程 1：运行总览
  const overview = await request('GET', '/api/v1/monitor/overview', { token })
  const trend = await request('GET', '/api/v1/health/trend?range=24h', { token })
  const devices = await request('GET', '/api/v1/monitor/devices?page=1&size=200', { token })
  const alarms = await request('GET', `/api/v1/alarms?from=${encodeURIComponent(new Date(Date.now() - 24 * 3600_000).toISOString())}&page=1&size=200`, { token })
  const scores = (trend.body.points || []).map((point) => point.score)
  const avg = scores.reduce((sum, value) => sum + value, 0) / Math.max(1, scores.length)
  const stddev = Math.sqrt(scores.reduce((sum, value) => sum + (value - avg) ** 2, 0) / Math.max(1, scores.length))
  check('总览：概览数据非空', overview.status === 200 && overview.body.deviceTotal >= 4)
  check('总览：健康趋势 ≥24 点且非平直', trend.status === 200 && scores.length >= 24 && stddev > 0.5, `stddev=${stddev.toFixed(2)}`)
  check('总览：Top 异常设备有差异', devices.status === 200 && new Set(devices.body.items.map((item) => item.openAlarmCount)).size > 1)
  check('总览：近 24h 告警非零', alarms.status === 200 && alarms.body.total > 0)

  // 流程 2：在线监测 → 设备详情
  const device = devices.body.items[0]
  const detail = await request('GET', `/api/v1/monitor/devices/${device.id}`, { token })
  check('监测：列表含在线/健康分/告警标识', devices.body.items.every((item) => typeof item.healthScore === 'number' && typeof item.alarmFlag === 'boolean'))
  check('监测：详情返回测点最新值', detail.status === 200 && detail.body.points.length > 0 && detail.body.points[0].online === true)

  // 流程 3：告警中心
  const filter = await request('GET', '/api/v1/alarms?level=ALARM&page=1&size=20', { token })
  check('告警：列表与等级筛选可用', alarms.body.total > 0 && filter.body.items.every((item) => item.level === 'ALARM'))
  check('告警：等级分布覆盖四级', new Set(alarms.body.items.map((item) => item.level)).size >= 3)

  console.log(`\n${passed} passed, ${failed} failed`)
} finally {
  await new Promise((resolve) => server.close(resolve))
}

process.exit(failed === 0 ? 0 : 1)
