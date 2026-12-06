import { api } from './client'
import type { BreakGlassRequest, MeResponse, Session, SsoAuthorizeResponse } from './types'

export async function login(username: string, password: string, orgId?: string): Promise<Session> {
  const { data } = await api.post<Session>('/api/v1/auth/login', { username, password, orgId })
  return data
}

export async function logout(): Promise<void> {
  await api.post('/api/v1/auth/logout')
}

export async function getMe(): Promise<MeResponse> {
  const { data } = await api.get<MeResponse>('/api/v1/auth/me')
  return data
}

export async function getSsoAuthorizeUrl(redirect?: string): Promise<SsoAuthorizeResponse> {
  const { data } = await api.get<SsoAuthorizeResponse>('/api/v1/auth/sso/authorize', {
    params: redirect ? { redirect } : undefined
  })
  return data
}

/** P2：一次性 ticket 兑换会话（GETDEL 语义由服务端保证，前端不得重试同一 ticket）。 */
export async function exchangeSsoTicket(ticket: string): Promise<Session> {
  const { data } = await api.post<Session>('/api/v1/auth/sso/exchange', { ticket })
  return data
}

/** P2：break-glass 应急登录（默认关闭；启用需 ADMIN + 原因 + 审计）。 */
export async function breakGlassLogin(payload: BreakGlassRequest): Promise<Session> {
  const { data } = await api.post<Session>('/api/v1/auth/break-glass', payload)
  return data
}
