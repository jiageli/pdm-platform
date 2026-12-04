import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor } from '@testing-library/svelte'
import App from '../App.svelte'
import { auth, clearSession } from '../stores/auth'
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
  getSsoAuthorizeUrl: vi.fn()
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

  it('未登录访问未知路由也先跳登录并保留 redirect', async () => {
    window.history.replaceState({}, '', '/not-in-p0a')
    render(App)

    await waitFor(() => expect(window.location.pathname).toBe('/login'))
    expect(window.location.search).toContain('redirect=%2Fnot-in-p0a')
  })
})
