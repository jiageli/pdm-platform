import { auth, type AuthState } from '../stores/auth'
import type { MenuItem, RoleCode, User } from '../api/types'

export const ALL_PERMISSIONS = [
  'equipment:read',
  'equipment:write',
  'equipment:import',
  'equipment:export',
  'equipment:restore',
  'parameter:read',
  'parameter:write',
  'sensor:read',
  'sensor:write',
  'point:read',
  'point:write',
  'threshold:read',
  'threshold:write',
  'audit:read',
  'stats:read',
  'org:read',
  'telemetry:read',
  'monitor:read',
  'alarm:read',
  'alarm:handle',
  'device_token:manage',
  'health:read',
  'archive:read',
  'fault:read',
  'fault:write',
  'hazard:read',
  'hazard:write',
  'workorder:read',
  'workorder:write',
  'workorder:handle',
  'ai:diagnose',
  'ai:ask',
  'knowledge:read',
  'knowledge:write',
  'integration:read',
  'integration:write'
]

const MENUS: MenuItem[] = []

export function testUser(overrides: Partial<User> = {}): User {
  return {
    id: '1',
    username: 'admin',
    displayName: '平台管理员',
    orgId: '1',
    orgName: '华东能源公司',
    roles: ['ADMIN'],
    ...overrides
  }
}

export function setTestAuth(options: {
  permissions?: string[]
  roles?: RoleCode[]
  token?: string
  user?: Partial<User>
  ready?: boolean
} = {}): AuthState {
  const state: AuthState = {
    token: options.token ?? 'test-token',
    user: testUser({ roles: options.roles ?? ['ADMIN'], ...options.user }),
    permissions: options.permissions ?? ALL_PERMISSIONS,
    menus: MENUS,
    ready: options.ready ?? true,
    loading: false
  }
  auth.set(state)
  if (state.token) window.localStorage.setItem('pdm_token', state.token)
  return state
}

export function clearTestAuth(): void {
  auth.set({ token: '', user: null, permissions: [], menus: [], ready: true, loading: false })
  window.localStorage.clear()
}
