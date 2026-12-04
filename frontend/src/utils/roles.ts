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
    'org:read',
    // P0-B：DEVICE_MANAGER 可在组织闭包内处理告警并管理设备 Token。
    'telemetry:read',
    'monitor:read',
    'alarm:read',
    'alarm:handle',
    'device_token:manage'
  ],
  OPERATOR: [
    'equipment:read',
    'parameter:read',
    'sensor:read',
    'point:read',
    'threshold:read',
    'stats:read',
    'org:read',
    'telemetry:read',
    'monitor:read',
    'alarm:read'
  ],
  MAINTAINER: [
    'equipment:read',
    'parameter:read',
    'sensor:read',
    'point:read',
    'threshold:read',
    'stats:read',
    'org:read',
    'telemetry:read',
    'monitor:read',
    'alarm:read',
    'alarm:handle'
  ],
  VIEWER: [
    'equipment:read',
    'parameter:read',
    'sensor:read',
    'point:read',
    'threshold:read',
    'stats:read',
    'telemetry:read',
    'monitor:read',
    'alarm:read'
  ]
}

/** Mock-only permission projection; the real backend is authoritative in production. */
export function permissionsForRole(role: RoleCode): string[] {
  return ROLE_NAV[role] || []
}
