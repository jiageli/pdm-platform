import type {
  AlarmLevel,
  AlarmStatus,
  AlarmType,
  ConditionCode,
  EquipmentStatus,
  EquipmentType,
  HealthStatus,
  PointStatus,
  QualityEventType,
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

export const alarmLevelLabels: Record<AlarmLevel, string> = {
  WARNING: '预警',
  ALARM: '报警',
  CRITICAL: '严重',
  STOP: '停机'
}

export const alarmTypeLabels: Record<AlarmType, string> = {
  THRESHOLD: '阈值告警',
  OFFLINE: '离线告警',
  FLAT_VALUES: '恒值异常'
}

export const alarmStatusLabels: Record<AlarmStatus, string> = {
  OPEN: '待处理',
  HANDLED: '已处理'
}

export const conditionLabels: Record<ConditionCode, string> = {
  '20HZ': '20 Hz 工况',
  '30HZ': '30 Hz 工况',
  '40HZ': '40 Hz 工况',
  UNKNOWN: '工况未知'
}

export const qualityEventLabels: Record<QualityEventType, string> = {
  OUT_OF_ORDER: '乱序',
  OUT_OF_RANGE: '超量程',
  BAD_QUALITY: '坏质量位',
  FLAT_VALUES: '恒值',
  WINDOW_SKIPPED_MISSING: '缺失窗口',
  OFFLINE: '离线'
}

export function alarmLevelClass(level?: AlarmLevel | null): string {
  if (level === 'WARNING') return 'badge-amber'
  if (level === 'ALARM') return 'badge-red'
  if (level === 'CRITICAL') return 'badge-purple'
  if (level === 'STOP') return 'badge-gray'
  return 'badge-gray'
}

export function healthScoreClass(score: number): string {
  if (score >= 90) return 'badge-green'
  if (score >= 70) return 'badge-amber'
  if (score >= 60) return 'badge-red'
  return 'badge-purple'
}

/** 仅用于展示“最后更新时间”，超过 60 s 明确标为已离线。 */
export function formatRelativeTime(value?: string | null, now = Date.now()): string {
  if (!value) return '从未上报'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return String(value)
  const diff = Math.max(0, Math.round((now - date.getTime()) / 1000))
  if (diff < 5) return '刚刚'
  if (diff < 60) return `${diff} 秒前`
  if (diff < 3600) return `${Math.floor(diff / 60)} 分钟前`
  if (diff < 86400) return `${Math.floor(diff / 3600)} 小时前`
  return `${Math.floor(diff / 86400)} 天前`
}
