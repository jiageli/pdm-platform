import { afterAll, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import App from '../App.svelte'
import { setApiBaseURL } from '../api/client'
import type { Session } from '../api/types'
import { clearSession, setSession } from '../stores/auth'
import { clearNotifications } from '../stores/notifications'

vi.mock('echarts', () => ({
  init: vi.fn(() => ({ setOption: vi.fn(), resize: vi.fn(), dispose: vi.fn() }))
}))

// 页面级 P2 联调：真实 Node HTTP mock（脚本与后端契约同源）+ axios + Svelte 页面。
// mock 响应头 X-PDM-Mock: true；本文件不替代真实后端 E2E。
// @ts-expect-error mock-api 是零依赖 Node ESM，没有类型声明
import { createMockServer } from '../../scripts/mock-api.mjs'

let server: {
  listen: (port: number, host: string, cb: () => void) => void
  close: (cb: () => void) => void
  address: () => { port: number }
}
let base = ''
let admin: Session

async function call(method: string, path: string, body?: Record<string, unknown>): Promise<{ status: number; body: any }> {
  const response = await fetch(base + path, {
    method,
    headers: body ? { 'Content-Type': 'application/json' } : {},
    body: body ? JSON.stringify(body) : undefined
  })
  const contentType = response.headers.get('content-type') || ''
  return {
    status: response.status,
    body: contentType.includes('application/json') ? await response.json() : await response.text()
  }
}

async function hop(path: string): Promise<{ status: number; location: string }> {
  const response = await fetch(new URL(path, base), { redirect: 'manual' })
  return { status: response.status, location: response.headers.get('location') || '' }
}

async function injectCircuitOpen(): Promise<void> {
  const result = await call('POST', '/api/v1/_mock/model/failures', { count: 3 })
  expect(result.status).toBe(200)
  expect(result.body.circuit).toBe('OPEN')
}

beforeAll(async () => {
  server = createMockServer()
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
  base = `http://127.0.0.1:${server.address().port}`
  setApiBaseURL(base)
  const login = await call('POST', '/api/v1/auth/login', { username: 'admin', password: 'password123' })
  expect(login.status).toBe(200)
  admin = login.body as Session
})

afterAll(async () => {
  await new Promise<void>((resolve) => server.close(() => resolve()))
})

beforeEach(() => {
  clearSession()
  clearNotifications()
  setApiBaseURL(base)
})

describe('P2 页面流程（真实 HTTP mock）', () => {
  it('流程 1：SSO authorize → mock 302 → callback ticket → /sso/callback 兑换并进入 dashboard', async () => {
    const authorize = await call('GET', '/api/v1/auth/sso/authorize?redirect=/dashboard')
    expect(authorize.status).toBe(200)
    expect(authorize.body.mock).toBe(true)
    expect(authorize.body.state).toMatch(/^[0-9a-f]{32}$/)
    expect(authorize.body.nonce).toMatch(/^[0-9a-f]{32}$/)

    const first = await hop(authorize.body.authorizeUrl)
    expect(first.status).toBe(302)
    expect(first.location).toContain('/api/v1/auth/sso/callback')

    const second = await hop(first.location)
    expect(second.status).toBe(302)
    const ticket = new URL(second.location, base).searchParams.get('ticket') || ''
    expect(ticket).toMatch(/^[0-9a-f]{64}$/)

    window.history.replaceState({}, '', `/sso/callback?ticket=${ticket}`)
    render(App)

    await waitFor(() => expect(window.location.pathname).toBe('/dashboard'), { timeout: 8000 })
    expect(window.localStorage.getItem('pdm_token')).toBeTruthy()
  })

  it('流程 2：/integration 展示演示模式 → 手动探活恢复 → 熔断关闭', async () => {
    await injectCircuitOpen()
    setSession(admin)
    window.history.replaceState({}, '', '/integration')
    render(App)

    const banner = await screen.findByTestId('integration-mock-banner')
    expect(banner).toHaveTextContent('演示模式：尚未接入真实系统')
    await waitFor(() => expect(screen.getByTestId('integration-circuit')).toHaveTextContent('熔断中'))

    const user = userEvent.setup()
    await user.click(screen.getByTestId('integration-probe'))
    await waitFor(() => expect(screen.getByTestId('integration-circuit')).toHaveTextContent('正常'))
    expect(screen.getByTestId('integration-digest')).toHaveTextContent(/^sha256:[0-9a-f]{64}$/)
  })

  it('流程 3：/ai/qa 智能建议熔断提示 → 跳转系统管理页', async () => {
    await injectCircuitOpen()
    setSession(admin)
    window.history.replaceState({}, '', '/ai/qa')
    render(App)

    const banner = await screen.findByTestId('model-circuit-banner')
    expect(banner).toHaveTextContent('熔断中')
    expect(banner).toHaveTextContent('任务保留待处理')

    const user = userEvent.setup()
    await user.click(screen.getByTestId('model-circuit-detail'))

    await waitFor(() => expect(window.location.pathname).toBe('/integration'))
    expect(await screen.findByTestId('integration-summary')).toBeInTheDocument()
  })

  it('流程 4：/monitor 对 VIEWER 展示模型熔断 banner（模型状态全员可读）', async () => {
    await injectCircuitOpen()
    const login = await call('POST', '/api/v1/auth/login', { username: 'viewer', password: 'password123' })
    expect(login.status).toBe(200)
    setSession(login.body as Session)
    window.history.replaceState({}, '', '/monitor')
    render(App)

    const banner = await screen.findByTestId('model-circuit-banner')
    expect(banner).toHaveTextContent('熔断中')
    expect(banner).toHaveTextContent('任务保留待处理')
    expect(banner).not.toHaveTextContent('OPEN')
    expect(screen.queryByTestId('model-circuit-detail')).not.toBeInTheDocument()
    // 等 Monitor 首次拉取完成再结束，避免卸载后仍有在途 XHR 触发 teardown ECONNRESET。
    expect(await screen.findByTestId('empty-state')).toBeInTheDocument()
  })
})
