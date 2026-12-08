import type {
  Alarm,
  AlarmLevel,
  HealthTrendPoint,
  HealthTrendResponse,
  MonitorDevice
} from '../api/types'

export const ALARM_LEVELS: AlarmLevel[] = ['WARNING', 'ALARM', 'CRITICAL', 'STOP']

export interface AlarmBucket {
  key: string
  label: string
  WARNING: number
  ALARM: number
  CRITICAL: number
  STOP: number
  total: number
}

const HOUR_MS = 3600 * 1000

function hourFloor(value: number): number {
  return Math.floor(value / HOUR_MS) * HOUR_MS
}

function hourLabel(value: number): string {
  const date = new Date(value)
  return `${String(date.getHours()).padStart(2, '0')}:00`
}

/** 近 N 小时按小时分桶；空桶保留为 0，不在客户端补造样本。 */
export function buildAlarmTrend(alarms: Alarm[], now: number = Date.now(), hours = 24): AlarmBucket[] {
  const end = hourFloor(now)
  const start = end - (hours - 1) * HOUR_MS
  const buckets = new Map<number, AlarmBucket>()
  for (let i = 0; i < hours; i += 1) {
    const ts = start + i * HOUR_MS
    buckets.set(ts, {
      key: new Date(ts).toISOString(),
      label: hourLabel(ts),
      WARNING: 0,
      ALARM: 0,
      CRITICAL: 0,
      STOP: 0,
      total: 0
    })
  }
  for (const alarm of alarms) {
    const parsed = new Date(alarm.firstTs || alarm.lastTs).getTime()
    if (Number.isNaN(parsed)) continue
    const bucket = buckets.get(hourFloor(parsed))
    if (!bucket) continue
    bucket[alarm.level] += 1
    bucket.total += 1
  }
  return [...buckets.values()]
}

export function alarmTrendHasData(buckets: AlarmBucket[]): boolean {
  return buckets.some((bucket) => bucket.total > 0)
}

/** 告警等级分布：保持四级固定顺序，环形图中心显示总数。 */
export function alarmLevelDistribution(alarms: Alarm[]): Array<{ level: AlarmLevel; count: number }> {
  return ALARM_LEVELS.map((level) => ({
    level,
    count: alarms.filter((alarm) => alarm.level === level).length
  }))
}

export interface AbnormalDevice {
  id: string
  name: string
  code: string
  openAlarmCount: number
  healthScore: number
}

/** Top 异常设备：未处理告警降序、健康分升序；无告警设备不进入榜单。 */
export function topAbnormalDevices(devices: MonitorDevice[], limit = 5): AbnormalDevice[] {
  return devices
    .filter((device) => Number(device.openAlarmCount) > 0)
    .sort((left, right) => {
      if (right.openAlarmCount !== left.openAlarmCount) return right.openAlarmCount - left.openAlarmCount
      if (left.healthScore !== right.healthScore) return left.healthScore - right.healthScore
      return left.code.localeCompare(right.code)
    })
    .slice(0, limit)
    .map((device) => ({
      id: device.id,
      name: device.name,
      code: device.code,
      openAlarmCount: device.openAlarmCount,
      healthScore: device.healthScore
    }))
}

export function healthTrendPoints(response: HealthTrendResponse | null): HealthTrendPoint[] {
  if (!response?.hasData) return []
  return response.points.filter((point) => Number.isFinite(point.score))
}

export interface TrendStats {
  count: number
  avg: number
  min: number
  max: number
  stdDev: number
  change: number
}

export function trendStats(points: HealthTrendPoint[]): TrendStats {
  if (points.length === 0) {
    return { count: 0, avg: 0, min: 0, max: 0, stdDev: 0, change: 0 }
  }
  const values = points.map((point) => point.score)
  const avg = values.reduce((sum, value) => sum + value, 0) / values.length
  const variance = values.reduce((sum, value) => sum + (value - avg) ** 2, 0) / values.length
  return {
    count: values.length,
    avg: Number(avg.toFixed(1)),
    min: Math.min(...values),
    max: Math.max(...values),
    stdDev: Number(Math.sqrt(variance).toFixed(2)),
    change: Number((values[values.length - 1] - values[0]).toFixed(1))
  }
}

export function healthTrendSummary(
  response: HealthTrendResponse | null,
  windowLabel = '近 24 小时'
): string {
  const points = healthTrendPoints(response)
  if (points.length === 0) return '暂无历史数据'
  const stats = trendStats(points)
  const direction = stats.change < 0 ? '下降' : stats.change > 0 ? '回升' : '持平'
  return `${windowLabel}健康均值 ${stats.avg}，最低 ${stats.min}，最高 ${stats.max}，首尾${direction} ${Math.abs(stats.change)}`
}

/** 设备趋势“仅看异常”：保留越阈值点及其前后各一桶，避免丢失异常上下文。 */
export type ThresholdLike = { value: number; valueHigh?: number | null; direction?: string }

/**
 * 按阈值方向判定异常窗口：HIGH(默认) 上越限、LOW 下越限、BOTH 任一侧越限。
 * 与后端告警判定口径一致，避免 LOW/BOTH 设备的"仅看异常"漏判。
 */
export function abnormalWindowByThresholds<T extends { value: number }>(
  samples: T[],
  thresholds: ThresholdLike[],
  context = 1
): { samples: T[]; abnormalCount: number; focused: boolean } {
  if (samples.length === 0 || thresholds.length === 0) {
    return { samples, abnormalCount: 0, focused: false }
  }
  const violated = (value: number): boolean =>
    thresholds.some((threshold) => {
      const direction = (threshold.direction || 'HIGH').toUpperCase()
      const high = typeof threshold.valueHigh === 'number' ? threshold.valueHigh : null
      if (direction === 'LOW') return value <= threshold.value
      if (direction === 'BOTH') return (high !== null && value >= high) || value <= threshold.value
      return value >= threshold.value
    })
  const flags = samples.map((sample) => violated(sample.value))
  const abnormalCount = flags.filter(Boolean).length
  if (abnormalCount === 0) return { samples, abnormalCount, focused: false }
  const first = flags.indexOf(true)
  const last = flags.lastIndexOf(true)
  const start = Math.max(0, first - context)
  const end = Math.min(samples.length, last + context + 1)
  return { samples: samples.slice(start, end), abnormalCount, focused: start > 0 || end < samples.length }
}

export function abnormalWindow<T extends { value: number }>(
  samples: T[],
  thresholds: number[],
  context = 1
): { samples: T[]; abnormalCount: number; focused: boolean } {
  if (samples.length === 0 || thresholds.length === 0) {
    return { samples, abnormalCount: 0, focused: false }
  }
  const flags = samples.map((sample) => thresholds.some((threshold) => sample.value >= threshold))
  const abnormalCount = flags.filter(Boolean).length
  if (abnormalCount === 0) return { samples, abnormalCount, focused: false }
  const first = flags.indexOf(true)
  const last = flags.lastIndexOf(true)
  const start = Math.max(0, first - context)
  const end = Math.min(samples.length, last + context + 1)
  return { samples: samples.slice(start, end), abnormalCount, focused: start > 0 || end < samples.length }
}

export interface AlarmPeak {
  index: number
  label: string
  total: number
}

/** 告警趋势峰值桶：用于 markPoint 标注；全零返回 null，禁止在空图上标假峰值。 */
export function alarmPeak(buckets: AlarmBucket[]): AlarmPeak | null {
  let index = -1
  let total = 0
  buckets.forEach((bucket, current) => {
    if (bucket.total > total) {
      total = bucket.total
      index = current
    }
  })
  if (index < 0 || total <= 0) return null
  return { index, label: buckets[index].label, total }
}

export interface HealthAlarmOverlay {
  points: Array<{ coord: [string, number]; value: number; name: string }>
  areas: Array<Array<{ xAxis: string; name?: string }>>
  markerCount: number
  areaCount: number
}

function nearestIndex(points: HealthTrendPoint[], ts: string): number {
  const target = new Date(ts).getTime()
  if (!Number.isFinite(target)) return -1
  let best = -1
  let diff = Number.POSITIVE_INFINITY
  points.forEach((point, index) => {
    const current = new Date(point.ts).getTime()
    if (!Number.isFinite(current)) return
    const distance = Math.abs(current - target)
    if (distance < diff) {
      diff = distance
      best = index
    }
  })
  return best
}

/**
 * 健康趋势叠加层：把同窗口告警映射到最近的趋势桶，输出告警点与合并后的告警区间。
 * labels 必须与趋势图 x 轴分类完全一致，避免标记落到错误时间；无告警时返回空数组。
 */
export function healthAlarmOverlay(
  points: HealthTrendPoint[],
  labels: string[],
  alarms: Alarm[],
  maxPoints = 12
): HealthAlarmOverlay {
  if (points.length === 0 || labels.length !== points.length) {
    return { points: [], areas: [], markerCount: 0, areaCount: 0 }
  }
  const spans: Array<[number, number]> = []
  const markers: Array<{ index: number; alarm: Alarm }> = []
  for (const alarm of alarms) {
    const start = nearestIndex(points, alarm.firstTs || alarm.lastTs)
    const end = nearestIndex(points, alarm.lastTs || alarm.firstTs)
    if (start < 0 || end < 0) continue
    const left = Math.min(start, end)
    const right = Math.max(start, end)
    if (right > left) spans.push([left, right])
    // 同一桶只放一个标记，避免密集告警把趋势图覆盖。
    if (!markers.some((item) => item.index === left)) markers.push({ index: left, alarm })
  }
  spans.sort((a, b) => a[0] - b[0])
  const merged: Array<[number, number]> = []
  for (const span of spans) {
    const last = merged[merged.length - 1]
    if (last && span[0] <= last[1] + 1) last[1] = Math.max(last[1], span[1])
    else merged.push([span[0], span[1]])
  }
  markers.sort((a, b) => a.index - b.index)
  return {
    points: markers.slice(0, maxPoints).map(({ index, alarm }) => ({
      coord: [labels[index], points[index].score] as [string, number],
      value: Math.max(1, alarm.occurrenceCount),
      name: alarm.paramCode || '告警'
    })),
    areas: merged
      .slice(0, 6)
      .map(([start, end]) => [
        { xAxis: labels[start], name: '告警区间' },
        { xAxis: labels[end] }
      ]),
    markerCount: markers.length,
    areaCount: merged.length
  }
}

/** 环比昨日：仅当上一窗口真实返回时才给差值，避免把缺失数据当成 0。 */
export function alarmDelta(current: number, previous: number, hasPrevious: boolean): number | null {
  if (!hasPrevious) return null
  return current - previous
}
