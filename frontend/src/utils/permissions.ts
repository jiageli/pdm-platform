export const PERMISSIONS = {
  equipmentRead: 'equipment:read',
  equipmentWrite: 'equipment:write',
  equipmentImport: 'equipment:import',
  equipmentExport: 'equipment:export',
  equipmentRestore: 'equipment:restore',
  parameterRead: 'parameter:read',
  parameterWrite: 'parameter:write',
  sensorRead: 'sensor:read',
  sensorWrite: 'sensor:write',
  pointRead: 'point:read',
  pointWrite: 'point:write',
  thresholdRead: 'threshold:read',
  thresholdWrite: 'threshold:write',
  auditRead: 'audit:read',
  statsRead: 'stats:read',
  orgRead: 'org:read',
  telemetryRead: 'telemetry:read',
  monitorRead: 'monitor:read',
  alarmRead: 'alarm:read',
  alarmHandle: 'alarm:handle',
  deviceTokenManage: 'device_token:manage'
} as const

export type PermissionCode = (typeof PERMISSIONS)[keyof typeof PERMISSIONS]
