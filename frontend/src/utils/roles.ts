import type { RoleCode } from '../api/types'

export const ROLE_NAV: Record<RoleCode, string[]> = {
  ADMIN: ['*'],
  DEVICE_MANAGER: [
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
