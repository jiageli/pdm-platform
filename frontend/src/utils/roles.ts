import type { RoleCode } from '../api/types'

export const ROLE_NAV: Record<RoleCode, string[]> = {
  ADMIN: ['*'],
  DEVICE_MANAGER: [
    'equipment:read',
    'equipment:write',
    'equipment:import',
    'equipment:export',
    'equipment:restore',
    // 参数库是全局共享字典，写（含关联模型）仅 ADMIN；DEVICE_MANAGER 只读。
    'parameter:read',
    'sensor:read',
    'sensor:write',
    'point:read',
    'point:write',
    'threshold:read',
    'threshold:write',
    'audit:read',
    'stats:read',
    'org:read'
  ],
  OPERATOR: [
    'equipment:read',
    'parameter:read',
    'sensor:read',
    'point:read',
    'threshold:read',
    'stats:read',
    'org:read'
  ],
  MAINTAINER: [
    'equipment:read',
    'parameter:read',
    'sensor:read',
    'point:read',
    'threshold:read',
    'stats:read',
    'org:read'
  ],
  VIEWER: ['equipment:read', 'parameter:read', 'sensor:read', 'point:read', 'threshold:read', 'stats:read']
}

/** Mock-only permission projection; the real backend is authoritative in production. */
export function permissionsForRole(role: RoleCode): string[] {
  return ROLE_NAV[role] || []
}
