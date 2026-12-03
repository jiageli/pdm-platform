import { get, writable } from 'svelte/store'
import { clearToken, getToken, setToken } from '../api/client'
import { getMe, login as apiLogin, logout as apiLogout } from '../api/auth'
import type { MenuItem, User } from '../api/types'

export interface AuthState {
  token: string
  user: User | null
  permissions: string[]
  menus: MenuItem[]
  ready: boolean
  loading: boolean
}

const initialToken = getToken()

export const auth = writable<AuthState>({
  token: initialToken,
  user: null,
  permissions: [],
  menus: [],
  ready: false,
  loading: false
})

export function setSession(payload: { token: string; user: User; permissions: string[]; menus: MenuItem[] }): void {
  setToken(payload.token)
  auth.set({
    token: payload.token,
    user: payload.user,
    permissions: payload.permissions,
    menus: payload.menus,
    ready: true,
    loading: false
  })
}

export function clearSession(): void {
  clearToken()
  auth.set({ token: '', user: null, permissions: [], menus: [], ready: true, loading: false })
}

export async function loginUser(username: string, password: string, orgId?: string): Promise<AuthState> {
  auth.update((state) => ({ ...state, loading: true }))
  try {
    const session = await apiLogin(username, password, orgId)
    setSession(session)
    return get(auth)
  } catch (error) {
    auth.update((state) => ({ ...state, loading: false }))
    throw error
  }
}

export async function loadSession(): Promise<AuthState> {
  const token = getToken()
  if (!token) {
    auth.set({ token: '', user: null, permissions: [], menus: [], ready: true, loading: false })
    return get(auth)
  }
  auth.update((state) => ({ ...state, token, loading: true }))
  try {
    const me = await getMe()
    auth.set({ token, user: me.user, permissions: me.permissions, menus: me.menus, ready: true, loading: false })
  } catch {
    clearSession()
  }
  return get(auth)
}

export async function logoutUser(): Promise<void> {
  try {
    if (getToken()) await apiLogout()
  } catch {
    /* the local session is cleared even if the server is unreachable */
  } finally {
    clearSession()
  }
}

export function hasPermissionFrom(state: AuthState, permission: string): boolean {
  if (!permission) return true
  if (state.permissions.includes('*')) return true
  return state.permissions.includes(permission)
}

export function can(permission: string): boolean {
  return hasPermissionFrom(get(auth), permission)
}

export function canAny(permissions: string[]): boolean {
  const state = get(auth)
  return permissions.some((permission) => hasPermissionFrom(state, permission))
}

export function roleLabel(role: string): string {
  return {
    ADMIN: '管理员',
    DEVICE_MANAGER: '设备管理员',
    OPERATOR: '运行人员',
    MAINTAINER: '检修人员',
    VIEWER: '访客'
  }[role] || role
}
