import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor } from '@testing-library/svelte'
import { AxiosError } from 'axios'
import App from '../App.svelte'
import { auth, clearSession } from '../stores/auth'
import { api } from '../api/client'
import { clearNotifications } from '../stores/notifications'
import { setTestAuth } from './helpers'

vi.mock('../api/auth', () => ({
  login: vi.fn(),
  logout: vi.fn(),
  getMe: vi.fn(async () => ({
    user: {
      id: '1',
      username: 'viewer',
      displayName: '访客',
      orgId: '2',
      orgName: '华东工厂',
      roles: ['VIEWER']
    },
    permissions: ['equipment:read', 'stats:read'],
    menus: []
  })),
  getSsoAuthorizeUrl: vi.fn(),
  exchangeSsoTicket: vi.fn(),
  breakGlassLogin: vi.fn()
}))

vi.mock('../api/equipments', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../api/equipments')>()
  return {
    ...actual,
    listEquipments: vi.fn(async () => ({ items: [], total: 0, page: 1, size: 20 }))
  }
})

describe('应用路由守卫（真实 App 组件）', () => {
  beforeEach(() => {
    clearSession()
    clearNotifications()
    window.history.replaceState({}, '', '/')
  })

  it('未登录访问受保护页 → /login?redirect=当前地址', async () => {
    window.history.replaceState({}, '', '/equipments?page=2')
    render(App)

    await waitFor(() => expect(window.location.pathname).toBe('/login'))
    expect(window.location.search).toContain('redirect=%2Fequipments%3Fpage%3D2')
    expect(await screen.findByTestId('login-username')).toBeInTheDocument()
    expect(auth).toBeTruthy()
  })

  it('已登录但无 audit:read → 403 页面提示无权限，不渲染审计表格', async () => {
    window.history.replaceState({}, '', '/audits')
    setTestAuth({ roles: ['VIEWER'], permissions: ['equipment:read', 'stats:read'] })
    render(App)

    const forbidden = await screen.findByTestId('forbidden-page')
    expect(forbidden).toHaveTextContent('无权限访问')
    expect(forbidden).toHaveTextContent('audit:read')
    expect(screen.queryByTestId('audit-table')).not.toBeInTheDocument()
    expect(window.location.pathname).toBe('/audits')
  })


  it('受保护页面 API 返回 401 → 清 token 并跳 /login，保留 redirect', async () => {
    window.history.replaceState({}, '', '/equipments?page=2')
    setTestAuth({ roles: ['VIEWER'], permissions: ['equipment:read'] })
    render(App)
    await screen.findByText('当前条件下没有设备')

    const failure = (config: any) => {
      const response = { status: 401, statusText: 'UNAUTHORIZED', headers: {}, config, data: { code: 'UNAUTHORIZED', message: '登录已失效', requestId: 'req-app-401' } }
      return Promise.reject(new AxiosError('Request failed', AxiosError.ERR_BAD_REQUEST, config, undefined, response as never))
    }
    await expect(api.get('/api/v1/expired', { adapter: failure })).rejects.toMatchObject({
      status: 401,
      requestId: 'req-app-401'
    })

    await waitFor(() => expect(window.location.pathname).toBe('/login'))
    expect(window.location.search).toContain('redirect=%2Fequipments%3Fpage%3D2')
    expect(window.localStorage.getItem('pdm_token')).toBeNull()
  })

  it('已登录但无 integration:read → /integration 显示 403，不触发集成查询', async () => {
    window.history.replaceState({}, '', '/integration')
    setTestAuth({ roles: ['VIEWER'], permissions: ['equipment:read', 'stats:read'] })
    render(App)

    const forbidden = await screen.findByTestId('forbidden-page')
    expect(forbidden).toHaveTextContent('integration:read')
    expect(screen.queryByTestId('integration-summary')).not.toBeInTheDocument()
  })

  it('公开 /sso/callback 不套用 AppShell；缺 ticket 显示错误而非 404', async () => {
    window.history.replaceState({}, '', '/sso/callback')
    render(App)

    const callback = await screen.findByTestId('sso-callback')
    expect(callback).toBeInTheDocument()
    expect(await screen.findByTestId('sso-error')).toHaveTextContent('缺少 ticket')
    expect(screen.queryByLabelText('主导航')).not.toBeInTheDocument()
  })

  it('未登录访问未知路由也先跳登录并保留 redirect', async () => {
    window.history.replaceState({}, '', '/not-in-p0a')
    render(App)

    await waitFor(() => expect(window.location.pathname).toBe('/login'))
    expect(window.location.search).toContain('redirect=%2Fnot-in-p0a')
  })
})
