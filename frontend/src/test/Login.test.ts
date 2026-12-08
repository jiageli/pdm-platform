import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { ApiError } from '../api/client'
import { breakGlassLogin, getSsoAuthorizeUrl, login } from '../api/auth'
import Login from '../views/Login.svelte'
import { auth, clearSession } from '../stores/auth'
import { setTestAuth } from './helpers'
import { assignLocation } from '../utils/navigation'

vi.mock('../utils/navigation', () => ({ assignLocation: vi.fn() }))

vi.mock('../api/auth', () => ({
  login: vi.fn(),
  logout: vi.fn(),
  getMe: vi.fn(),
  getSsoAuthorizeUrl: vi.fn(),
  exchangeSsoTicket: vi.fn(),
  breakGlassLogin: vi.fn()
}))

const session = {
  token: 'login-token',
  expiresAt: '2026-01-01T08:00:00Z',
  user: {
    id: '1',
    username: 'admin',
    displayName: '平台管理员',
    orgId: '1',
    orgName: '华东能源公司',
    roles: ['ADMIN'] as const
  },
  permissions: ['*'],
  menus: []
}

describe('登录表单', () => {
  beforeEach(() => {
    clearSession()
    window.history.replaceState({}, '', '/login')
    vi.mocked(login).mockReset()
    vi.mocked(getSsoAuthorizeUrl).mockReset()
    vi.mocked(breakGlassLogin).mockReset()
    vi.mocked(assignLocation).mockReset()
  })

  it('提交账号密码成功后写入会话并跳转 dashboard', async () => {
    vi.mocked(login).mockResolvedValue({ ...session, user: { ...session.user, roles: ['ADMIN'] } })
    const user = userEvent.setup()
    render(Login)

    await user.type(screen.getByTestId('login-username'), 'admin')
    await user.type(screen.getByTestId('login-password'), 'password123')
    await user.click(screen.getByTestId('login-submit'))

    await waitFor(() => expect(window.location.pathname).toBe('/dashboard'))
    expect(vi.mocked(login)).toHaveBeenCalledWith('admin', 'password123', undefined)
    expect(window.localStorage.getItem('pdm_token')).toBe('login-token')
  })

  it('登录后回到 redirect 指定页面', async () => {
    window.history.replaceState({}, '', '/login?redirect=%2Fequipments%3Fpage%3D2')
    vi.mocked(login).mockResolvedValue({ ...session, user: { ...session.user, roles: ['ADMIN'] } })
    const user = userEvent.setup()
    render(Login)

    await user.type(screen.getByTestId('login-username'), 'admin')
    await user.type(screen.getByTestId('login-password'), 'password123')
    await user.click(screen.getByTestId('login-submit'))

    await waitFor(() => expect(window.location.pathname + window.location.search).toBe('/equipments?page=2'))
  })

  it('密码少于 8 位时本地拦截，不发请求', async () => {
    const user = userEvent.setup()
    render(Login)

    await user.type(screen.getByTestId('login-username'), 'admin')
    await user.type(screen.getByTestId('login-password'), 'short')
    await user.click(screen.getByTestId('login-submit'))

    expect(await screen.findByText('密码至少 8 位')).toBeInTheDocument()
    expect(vi.mocked(login)).not.toHaveBeenCalled()
  })

  it('401 展示中文错误信息，不展示请求追踪号', async () => {
    vi.mocked(login).mockRejectedValue(
      new ApiError({ code: 'INVALID_CREDENTIALS', message: '用户名或密码错误', requestId: 'req-login-1' }, 401)
    )
    const user = userEvent.setup()
    render(Login)

    await user.type(screen.getByTestId('login-username'), 'admin')
    await user.type(screen.getByTestId('login-password'), 'password123')
    await user.click(screen.getByTestId('login-submit'))

    const alert = await screen.findByTestId('login-error')
    expect(alert).toHaveTextContent('用户名或密码错误')
    expect(alert).not.toHaveTextContent('req-login-1')
    expect(alert).not.toHaveTextContent('requestId')
    expect(window.localStorage.getItem('pdm_token')).toBeNull()
  })

  it('种子账号快捷填入用户名', async () => {
    const user = userEvent.setup()
    render(Login)
    await user.click(screen.getByText('viewer · 访客'))
    expect(screen.getByTestId('login-username')).toHaveValue('viewer')
  })

  it('已登录访问 /login 自动回 dashboard', async () => {
    setTestAuth({ token: 'existing', ready: true })
    render(Login)
    await waitFor(() => expect(window.location.pathname).toBe('/dashboard'))
    expect(auth).toBeTruthy()
  })

  it('SSO：服务端返回 state/nonce 后整页跳转授权入口，页面不暴露实现模式', async () => {
    vi.mocked(getSsoAuthorizeUrl).mockResolvedValue({
      mode: 'mock',
      authorizeUrl: '/api/v1/_mock/sso/authorize?state=0123456789abcdef0123456789abcdef&nonce=fedcba9876543210fedcba9876543210',
      state: '0123456789abcdef0123456789abcdef',
      nonce: 'fedcba9876543210fedcba9876543210',
      expiresAt: '2026-12-06T00:00:00Z',
      mock: true,
      mockVersion: 'mock-sso-v1'
    })
    const user = userEvent.setup()
    render(Login)

    await user.click(screen.getByTestId('login-sso'))

    await waitFor(() =>
      expect(assignLocation).toHaveBeenCalledWith(
        '/api/v1/_mock/sso/authorize?state=0123456789abcdef0123456789abcdef&nonce=fedcba9876543210fedcba9876543210'
      )
    )
    expect(vi.mocked(getSsoAuthorizeUrl)).toHaveBeenCalledWith('/dashboard')
    expect(screen.getByTestId('login-sso-mode')).toHaveTextContent('统一认证入口')
  })

  it('SSO 错误显示中文原因，不写入 token', async () => {
    vi.mocked(getSsoAuthorizeUrl).mockRejectedValue(
      new ApiError({ code: 'SSO_UNAVAILABLE', message: 'SSO 服务不可用', requestId: 'req-sso-1' }, 503)
    )
    const user = userEvent.setup()
    render(Login)

    await user.click(screen.getByTestId('login-sso'))

    const alert = await screen.findByTestId('login-error')
    expect(alert).toHaveTextContent('SSO 服务不可用')
    expect(alert).not.toHaveTextContent('req-sso-1')
    expect(alert).not.toHaveTextContent('requestId')
    expect(window.localStorage.getItem('pdm_token')).toBeNull()
    expect(assignLocation).not.toHaveBeenCalled()
  })

  it('break-glass 默认关闭：显示原因，不展示请求追踪号', async () => {
    vi.mocked(breakGlassLogin).mockRejectedValue(
      new ApiError({ code: 'BREAK_GLASS_DISABLED', message: 'break-glass 未启用', requestId: 'req-bg-1' }, 403)
    )
    const user = userEvent.setup()
    render(Login)

    await user.type(screen.getByTestId('login-username'), 'admin')
    await user.type(screen.getByTestId('login-password'), 'password1234')
    await user.click(screen.getByTestId('break-glass-toggle'))
    await user.type(screen.getByTestId('break-glass-reason'), '生产事故应急排查')
    await user.click(screen.getByTestId('break-glass-submit'))

    const alert = await screen.findByTestId('break-glass-error')
    expect(alert).toHaveTextContent('break-glass 未启用')
    expect(alert).not.toHaveTextContent('req-bg-1')
    expect(alert).not.toHaveTextContent('requestId')
    expect(vi.mocked(breakGlassLogin)).toHaveBeenCalledWith({
      username: 'admin',
      password: 'password1234',
      reason: '生产事故应急排查'
    })
    expect(window.localStorage.getItem('pdm_token')).toBeNull()
  })

  it('break-glass 密码少于 12 位时本地拦截，不发请求（与后端 12～128 对齐）', async () => {
    const user = userEvent.setup()
    render(Login)

    await user.type(screen.getByTestId('login-username'), 'admin')
    await user.type(screen.getByTestId('login-password'), 'password123')
    await user.click(screen.getByTestId('break-glass-toggle'))
    await user.type(screen.getByTestId('break-glass-reason'), '生产事故应急排查')
    await user.click(screen.getByTestId('break-glass-submit'))

    expect(await screen.findByTestId('break-glass-error')).toHaveTextContent('12～128 位密码')
    expect(vi.mocked(breakGlassLogin)).not.toHaveBeenCalled()
    expect(window.localStorage.getItem('pdm_token')).toBeNull()
  })

  it('break-glass 原因少于 8 个字符时本地拦截，不发请求（与后端 8～500 对齐）', async () => {
    const user = userEvent.setup()
    render(Login)

    await user.type(screen.getByTestId('login-username'), 'admin')
    await user.type(screen.getByTestId('login-password'), 'password1234')
    await user.click(screen.getByTestId('break-glass-toggle'))
    await user.type(screen.getByTestId('break-glass-reason'), '应急排查')
    await user.click(screen.getByTestId('break-glass-submit'))

    expect(await screen.findByTestId('break-glass-error')).toHaveTextContent('8～500')
    expect(vi.mocked(breakGlassLogin)).not.toHaveBeenCalled()
    expect(screen.getByTestId('break-glass-hint')).toHaveTextContent('12～128 位')
  })
})
