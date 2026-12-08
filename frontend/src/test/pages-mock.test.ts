import { afterAll, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import App from '../App.svelte'
import { clearToken, setApiBaseURL } from '../api/client'
import type { Session } from '../api/types'
import { clearSession, setSession } from '../stores/auth'
import { clearNotifications } from '../stores/notifications'
vi.mock('echarts', () => ({
  init: vi.fn(() => ({ setOption: vi.fn(), resize: vi.fn(), dispose: vi.fn() }))
}))

// 与 scripts/mock-api.mjs 共用同一份 mock；本文件是页面级联调，不替代真实后端 E2E。
// @ts-expect-error mock-api 是零依赖 Node ESM，没有类型声明
import { createMockServer } from '../../scripts/mock-api.mjs'

type Json = Record<string, unknown>
let server: { listen: (port: number, host: string, cb: () => void) => void; close: (cb: () => void) => void; address: () => { port: number } }
let base = ''
let session: Session
let equipmentId = ''
let alarmId = ''
let equipmentCode = ''

async function call(
  method: string,
  path: string,
  options: { token?: string; json?: Json; headers?: Record<string, string> } = {}
): Promise<{ status: number; body: any }> {
  const headers: Record<string, string> = { ...(options.headers || {}) }
  if (options.token) headers.Authorization = `Bearer ${options.token}`
  if (options.json) headers['Content-Type'] = 'application/json'
  const response = await fetch(base + path, {
    method,
    headers,
    body: options.json ? JSON.stringify(options.json) : undefined
  })
  const contentType = response.headers.get('content-type') || ''
  return {
    status: response.status,
    body: contentType.includes('application/json') ? await response.json() : await response.text()
  }
}

beforeAll(async () => {
  server = createMockServer()
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
  base = `http://127.0.0.1:${server.address().port}`
  setApiBaseURL(base)

  const login = await call('POST', '/api/v1/auth/login', {
    json: { username: 'admin', password: 'password123' }
  })
  session = login.body as Session
  const suffix = Date.now().toString(36).toUpperCase()
  equipmentCode = `PAGE-${suffix}`
  const paramCode = `PAGE_VIB_${suffix}`

  const equipment = await call('POST', '/api/v1/equipments', {
    token: session.token,
    json: { code: equipmentCode, name: '页面联调泵', type: 'PUMP', orgId: '1' }
  })
  equipmentId = equipment.body.id

  await call('POST', '/api/v1/parameters', {
    token: session.token,
    json: { paramCode, name: '页面振动', unit: 'mm/s', valueType: 'FLOAT', rangeMin: 0, rangeMax: 200 }
  })
  const sensor = await call('POST', '/api/v1/sensors', {
    token: session.token,
    json: { sensorSn: `PAGE-SN-${suffix}`, type: 'VIBRATION', equipmentId, paramCodes: [paramCode] }
  })
  const point = await call('POST', '/api/v1/points', {
    token: session.token,
    json: {
      equipmentId,
      pointCode: `PAGE-PT-${suffix}`,
      name: '页面测点',
      sensorId: sensor.body.id,
      paramCode,
      unit: 'mm/s',
      speedHz: 20
    }
  })
  await call('PUT', `/api/v1/points/${point.body.id}/thresholds`, {
    token: session.token,
    json: {
      version: 1,
      levels: [
        { level: 'WARNING', direction: 'HIGH', op: 'GT', value: 70, durationPoints: 3 },
        { level: 'ALARM', direction: 'HIGH', op: 'GT', value: 80, durationPoints: 3 },
        { level: 'CRITICAL', direction: 'HIGH', op: 'GT', value: 90, durationPoints: 3 },
        { level: 'STOP', direction: 'HIGH', op: 'GT', value: 95, durationPoints: 3 }
      ]
    }
  })
  const token = await call('POST', `/api/v1/equipments/${equipmentId}/tokens`, {
    token: session.token,
    json: { name: '页面联调 Token', ttlDays: 1 }
  })
  const now = Date.now() - 10_000
  for (let index = 1; index <= 3; index += 1) {
    await call('POST', '/api/v1/telemetry/points', {
      headers: { 'X-Device-Token': token.body.token },
      json: {
        batchId: `page-b06-${index}-${now}`,
        mode: 'REALTIME',
        deviceId: equipmentId,
        points: [
          { pointId: point.body.id, ts: new Date(now + index * 1000).toISOString(), value: 85, quality: 'GOOD' }
        ]
      }
    })
  }
  const alarms = await call('GET', `/api/v1/alarms?deviceId=${equipmentId}&type=THRESHOLD`, {
    token: session.token
  })
  alarmId = alarms.body.items?.[0]?.id || ''
})

afterAll(async () => {
  clearSession()
  clearToken()
  setApiBaseURL('')
  await new Promise<void>((resolve) => server.close(resolve))
})

beforeEach(() => {
  clearSession()
  clearToken()
  clearNotifications()
  window.history.replaceState({}, '', '/')
  setSession(session)
})

describe('mock API 页面流程（真实 HTTP + axios + Svelte 页面）', () => {
  it('流程 1：登录态 → /monitor 在线监测列表展示设备/健康分/告警标识', async () => {
    window.history.replaceState({}, '', '/monitor')
    render(App)

    expect(await screen.findByTestId('monitor-table', {}, { timeout: 8000 })).toBeInTheDocument()
    expect(await screen.findByText(equipmentCode)).toBeInTheDocument()
    expect(screen.getByTestId('monitor-row')).toHaveTextContent('报警')
  })

  it('流程 2：/alarms 告警列表 → 详情 → 处理说明 → HANDLED 状态', async () => {
    expect(alarmId).not.toBe('')
    const user = userEvent.setup()
    window.history.replaceState({}, '', `/alarms?deviceId=${equipmentId}`)
    render(App)

    expect(await screen.findByTestId('alarm-table', {}, { timeout: 8000 })).toBeInTheDocument()
    await user.click(screen.getAllByText('查看')[0])
    const dialog = await screen.findByTestId('modal')
    await waitFor(() => expect(dialog).toHaveTextContent('阈值告警'), { timeout: 8000 })
    await user.type(screen.getByLabelText(/处理说明/), '页面联调已处理')
    await user.click(screen.getByTestId('alarm-handle-submit'))

    await waitFor(() => expect(screen.getByTestId('alarm-table')).toHaveTextContent('已处理'), { timeout: 8000 })
  })

  it('流程 3：/equipments/:id 详情 → 3 s 最新值 + 趋势切换 24h', async () => {
    const user = userEvent.setup()
    window.history.replaceState({}, '', `/equipments/${equipmentId}`)
    render(App)

    const latest = await screen.findByTestId('latest-table', {}, { timeout: 8000 })
    expect(latest).toHaveTextContent('85 mm/s')
    expect(await screen.findByTestId('equipment-trend')).toBeInTheDocument()
    await user.click(await screen.findByTestId('trend-range-24h'))
    await waitFor(() => expect(screen.getByTestId('equipment-trend')).toHaveTextContent('1m 桶'), { timeout: 8000 })
  })
})
