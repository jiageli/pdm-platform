// 真实后端 E2E：只在显式设置 PDM_E2E_BASE_URL 时执行（A-23）。
// mock API 不属于集成证据；未设置环境变量时整个文件 skip，UI 单测仍由其它文件覆盖。
import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest'
import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import App from '../App.svelte'
import { api, clearToken, setApiBaseURL, setToken } from '../api/client'
import { auth, clearSession, setSession } from '../stores/auth'
import { clearNotifications } from '../stores/notifications'
import type { Session } from '../api/types'

const baseURL = (process.env.PDM_E2E_BASE_URL || '').replace(/\/$/, '')
const seedPassword = process.env.PDM_SEED_PASSWORD || ''
const enabled = Boolean(baseURL && seedPassword)
const suffix = `${Date.now().toString(36).toUpperCase()}-${Math.random().toString(36).slice(2, 6).toUpperCase()}`
const listCode = `E2E-LIST-${suffix}`
const org3Code = `E2E-ORG3-${suffix}`
const uiCode = `E2E-UI-${suffix}`
let adminSession: Session | null = null
let adminToken = ''
let listEquipmentId = ''
let org3EquipmentId = ''
let uiEquipmentId = ''

async function rawLogin(username: string, password: string): Promise<Session> {
  const response = await fetch(`${baseURL}/api/v1/auth/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password })
  })
  if (!response.ok) throw new Error(`E2E login ${username} failed: HTTP ${response.status}`)
  return (await response.json()) as Session
}

async function rawCreateEquipment(token: string, payload: Record<string, unknown>): Promise<{ id: string }> {
  const response = await fetch(`${baseURL}/api/v1/equipments`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
    body: JSON.stringify(payload)
  })
  if (!response.ok) throw new Error(`E2E create equipment ${String(payload.code)} failed: HTTP ${response.status}`)
  return (await response.json()) as { id: string }
}

async function rawDeleteEquipment(token: string, id: string): Promise<void> {
  if (!id) return
  await fetch(`${baseURL}/api/v1/equipments/${id}`, {
    method: 'DELETE',
    headers: { Authorization: `Bearer ${token}` }
  }).catch(() => undefined)
}

describe.skipIf(!enabled)('真实后端 E2E（PDM_E2E_BASE_URL）', () => {
  beforeAll(async () => {
    setApiBaseURL(baseURL)
    api.defaults.adapter = 'fetch'
    const admin = await rawLogin('admin', seedPassword)
    adminSession = admin
    adminToken = admin.token
    const listEquipment = await rawCreateEquipment(adminToken, {
      code: listCode,
      name: 'E2E 列表设备',
      type: 'PUMP',
      orgId: '1',
      status: 'RUNNING'
    })
    listEquipmentId = listEquipment.id
    const org3Equipment = await rawCreateEquipment(adminToken, {
      code: org3Code,
      name: 'E2E 跨组织设备',
      type: 'MOTOR',
      orgId: '3',
      status: 'STOPPED'
    })
    org3EquipmentId = org3Equipment.id
  })

  afterAll(async () => {
    if (!adminToken) return
    await rawDeleteEquipment(adminToken, listEquipmentId)
    await rawDeleteEquipment(adminToken, org3EquipmentId)
    await rawDeleteEquipment(adminToken, uiEquipmentId)
    clearSession()
    clearToken()
  })

  beforeEach(() => {
    setApiBaseURL(baseURL)
    api.defaults.adapter = 'fetch'
    clearSession()
    clearToken()
    clearNotifications()
    window.history.replaceState({}, '', '/')
  })

  it('登录 → 组织范围内设备列表（真实 HTTP）', async () => {
    window.history.replaceState({}, '', '/login?redirect=%2Fequipments')
    const user = userEvent.setup()
    render(App)

    const username = await screen.findByTestId('login-username', {}, { timeout: 8000 })
    await user.type(username, 'admin')
    await user.type(screen.getByTestId('login-password'), seedPassword)
    await user.click(screen.getByTestId('login-submit'))

    await waitFor(() => expect(window.location.pathname).toBe('/equipments'), { timeout: 10000 })
    const table = await screen.findByTestId('equipment-table', {}, { timeout: 10000 })
    expect(within(table).getByText(listCode)).toBeInTheDocument()
    expect(within(table).getByText('E2E 列表设备')).toBeInTheDocument()
  })

  it('无效 token 请求真实后端：401 清会话并跳登录', async () => {
    setToken('invalid-e2e-token')
    auth.set({
      token: 'invalid-e2e-token',
      user: {
        id: '1',
        username: 'admin',
        displayName: '系统管理员',
        orgId: '1',
        roles: ['ADMIN']
      },
      permissions: ['*'],
      menus: [],
      ready: false,
      loading: false
    })
    window.history.replaceState({}, '', '/equipments')
    render(App)

    await waitFor(() => expect(window.location.pathname).toBe('/login'), { timeout: 10000 })
    expect(window.location.search).toContain('redirect=%2Fequipments')
    expect(await screen.findByTestId('login-username')).toBeInTheDocument()
    expect(window.localStorage.getItem('pdm_token')).toBeNull()
  })

  it('新增设备表单 → 真实后端创建 → 详情页', async () => {
    if (!adminSession) throw new Error('E2E admin session 未初始化')
    setSession(adminSession)
    window.history.replaceState({}, '', '/equipments/new')
    const user = userEvent.setup()
    render(App)

    const codeInput = await screen.findByTestId('equipment-code', {}, { timeout: 10000 })
    await user.type(codeInput, uiCode)
    await user.type(screen.getByTestId('equipment-name'), 'E2E UI 设备')
    const orgSelect = screen.getByLabelText(/所属组织/) as HTMLSelectElement
    await waitFor(() => expect(orgSelect.value).toBe('1'))
    await user.click(screen.getByTestId('equipment-save'))

    await waitFor(() => expect(window.location.pathname).toMatch(/^\/equipments\/\d+$/), { timeout: 10000 })
    await waitFor(() => expect(screen.getAllByText(uiCode).length).toBeGreaterThan(0), { timeout: 10000 })
    expect(screen.getByText('生命周期')).toBeInTheDocument()
    expect(screen.getByTestId('health-trend-empty')).toBeInTheDocument()
    uiEquipmentId = window.location.pathname.split('/').pop() || ''
    expect(uiEquipmentId).toMatch(/^\d+$/)
  })

  it('mgr-a 访问 org3 设备详情：真实后端 403 + 错误态展示 requestId', async () => {
    const manager = await rawLogin('mgr-a', seedPassword)
    expect(manager.user.roles).toContain('DEVICE_MANAGER')
    setSession(manager)

    window.history.replaceState({}, '', `/equipments/${org3EquipmentId}`)
    render(App)

    const errorState = await screen.findByTestId('error-state', {}, { timeout: 10000 })
    expect(errorState).toHaveTextContent('FORBIDDEN')
    expect(errorState).toHaveTextContent('requestId')
  })
})
