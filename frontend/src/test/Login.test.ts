import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { ApiError } from '../api/client'
import { login } from '../api/auth'
import Login from '../views/Login.svelte'
import { auth, clearSession } from '../stores/auth'
import { setTestAuth } from './helpers'

vi.mock('../api/auth', () => ({
  login: vi.fn(),
  logout: vi.fn(),
  getMe: vi.fn(),
  getSsoAuthorizeUrl: vi.fn()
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

  it('401 展示错误信息和 requestId', async () => {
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
    expect(alert).toHaveTextContent('req-login-1')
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
})
