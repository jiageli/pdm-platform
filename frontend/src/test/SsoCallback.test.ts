import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor } from '@testing-library/svelte'
import { ApiError } from '../api/client'
import { exchangeSsoTicket } from '../api/auth'
import SsoCallback from '../views/SsoCallback.svelte'
import { auth, clearSession } from '../stores/auth'

vi.mock('../api/auth', () => ({
  login: vi.fn(),
  logout: vi.fn(),
  getMe: vi.fn(),
  getSsoAuthorizeUrl: vi.fn(),
  exchangeSsoTicket: vi.fn(),
  breakGlassLogin: vi.fn()
}))

const session = {
  token: 'sso-token',
  expiresAt: '2026-12-06T08:00:00Z',
  user: {
    id: '1',
    username: 'admin',
    displayName: '系统管理员',
    orgId: '1',
    orgName: '集团总部',
    roles: ['ADMIN' as const]
  },
  permissions: ['*'],
  menus: []
}

describe('SSO callback 一次性 ticket 兑换', () => {
  beforeEach(() => {
    clearSession()
    vi.mocked(exchangeSsoTicket).mockReset()
    window.history.replaceState({}, '', '/sso/callback')
  })

  it('缺少 ticket → 不调用兑换、不建会话', async () => {
    render(SsoCallback)

    const error = await screen.findByTestId('sso-error')
    expect(error).toHaveTextContent('缺少 ticket')
    expect(vi.mocked(exchangeSsoTicket)).not.toHaveBeenCalled()
    expect(window.localStorage.getItem('pdm_token')).toBeNull()
    expect(auth).toBeTruthy()
  })

  it('无效/重放 ticket → 401 展示中文原因，不写 token', async () => {
    window.history.replaceState({}, '', '/sso/callback?ticket=deadbeefdeadbeefdeadbeefdeadbeef')
    vi.mocked(exchangeSsoTicket).mockRejectedValue(
      new ApiError({ code: 'SSO_TICKET_INVALID', message: '登录票据无效', requestId: 'req-sso-ticket' }, 401)
    )

    render(SsoCallback)

    const error = await screen.findByTestId('sso-error')
    expect(error).toHaveTextContent('登录票据无效')
    expect(error).not.toHaveTextContent('SSO_TICKET_INVALID')
    expect(error).not.toHaveTextContent('req-sso-ticket')
    expect(window.localStorage.getItem('pdm_token')).toBeNull()
  })

  it('有效 ticket → 写入会话并跳转 dashboard', async () => {
    window.history.replaceState({}, '', '/sso/callback?ticket=0123456789abcdef0123456789abcdef')
    vi.mocked(exchangeSsoTicket).mockResolvedValue({ ...session, user: { ...session.user, roles: ['ADMIN'] } })

    render(SsoCallback)

    await waitFor(() => expect(window.location.pathname).toBe('/dashboard'))
    expect(vi.mocked(exchangeSsoTicket)).toHaveBeenCalledWith('0123456789abcdef0123456789abcdef')
    expect(window.localStorage.getItem('pdm_token')).toBe('sso-token')
  })

  it('IdP 回传 error 时不兑换，展示错误', async () => {
    window.history.replaceState({}, '', '/sso/callback?error=access_denied&error_description=user+cancelled')

    render(SsoCallback)

    const error = await screen.findByTestId('sso-error')
    expect(error).toHaveTextContent('user cancelled')
    expect(vi.mocked(exchangeSsoTicket)).not.toHaveBeenCalled()
    expect(window.localStorage.getItem('pdm_token')).toBeNull()
  })
})
