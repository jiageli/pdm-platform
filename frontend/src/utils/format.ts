import type {
  EquipmentStatus,
  EquipmentType,
  HealthStatus,
  PointStatus,
  SensorStatus,
  ThresholdDirection,
  ThresholdLevel,
  ThresholdOp,
  ValueType
} from '../api/types'

export const equipmentTypeLabels: Record<EquipmentType, string> = {
  PUMP: '泵',
  MOTOR: '电机',
  COMPRESSOR: '压缩机',
  FAN: '风机',
  OTHER: '其他'
}

export const equipmentStatusLabels: Record<EquipmentStatus, string> = {
  RUNNING: '运行',
  STOPPED: '停机',
  MAINTENANCE: '检修',
  RETIRED: '退役'
}

export const healthStatusLabels: Record<HealthStatus, string> = {
  HEALTHY: '健康',
  SUB_HEALTHY: '亚健康',
  FAULT: '故障',
  SEVERE_FAULT: '严重故障'
}

export const sensorStatusLabels: Record<SensorStatus, string> = {
  ENABLED: '启用',
  DISABLED: '停用'
}

export const pointStatusLabels: Record<PointStatus, string> = {
  ENABLED: '启用',
  DISABLED: '停用'
}

export const valueTypeLabels: Record<ValueType, string> = {
  FLOAT: '浮点',
  INT: '整数',
  BOOL: '布尔'
}

export const thresholdLevelLabels: Record<ThresholdLevel, string> = {
  WARNING: '预警',
  ALARM: '报警',
  CRITICAL: '严重',
  STOP: '停机'
}

export const thresholdDirectionLabels: Record<ThresholdDirection, string> = {
  HIGH: '上限',
  LOW: '下限',
  BOTH: '双侧'
}

export const thresholdOpLabels: Record<ThresholdOp, string> = {
  GT: '>',
  GE: '≥',
  LT: '<',
  LE: '≤',
  OUTSIDE: '区间外',
  INSIDE: '区间内'
}

const pad = (value: number): string => String(value).padStart(2, '0')

export function formatDate(value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return String(value)
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
}

export function formatDateTime(value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return String(value)
  return `${formatDate(value)} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}

export function formatNumber(value?: number | null, suffix = ''): string {
  if (value === null || value === undefined || Number.isNaN(value)) return '—'
  return `${value}${suffix}`
}

export function toDateInput(value?: string | null): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value.slice(0, 10)
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
}

export function toDateTimeInput(value?: string | null): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return `${toDateInput(value)}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export function prettyJson(value: unknown): string {
  if (value === null || value === undefined) return '—'
  try {
    return JSON.stringify(value, null, 2)
  } catch {
    return String(value)
  }
}

export function downloadBlob(blob: Blob, fileName: string): void {
  if (typeof document === 'undefined') return
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = fileName
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}

export function safeRedirect(target: string | null | undefined): string {
  if (!target) return '/dashboard'
  if (!target.startsWith('/') || target.startsWith('//')) return '/dashboard'
  if (target.startsWith('/login')) return '/dashboard'
  if (target === '/' || target.startsWith('/?')) return '/dashboard'
  return target
}
