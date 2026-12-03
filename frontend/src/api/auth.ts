import { api } from './client'
import type { MeResponse, Session, SsoAuthorizeResponse } from './types'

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
