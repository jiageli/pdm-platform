import type { AlarmLevel } from '../api/types'

// 中文枚举唯一来源在 labels.ts；这里保留 re-export 兼容既有页面与测试。
export {
  equipmentTypeLabels,
  equipmentStatusLabels,
  healthStatusLabels,
  sensorStatusLabels,
  pointStatusLabels,
  valueTypeLabels,
  thresholdLevelLabels,
  thresholdDirectionLabels,
  thresholdOpLabels,
  alarmLevelLabels,
  alarmTypeLabels,
  alarmStatusLabels,
  conditionLabels,
  qualityEventLabels,
  auditTargetTypeLabels,
  auditTargetTypeLabel
} from './labels'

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
