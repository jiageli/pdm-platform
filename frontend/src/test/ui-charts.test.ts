import { describe, expect, it } from 'vitest'
import type { Alarm, MonitorDevice } from '../api/types'
import {
  abnormalWindow,
  abnormalWindowByThresholds,
  alarmDelta,
  alarmLevelDistribution,
  alarmPeak,
  alarmTrendHasData,
  buildAlarmTrend,
  healthAlarmOverlay,
  healthTrendPoints,
  healthTrendSummary,
  topAbnormalDevices,
  trendStats
} from '../utils/chartData'

function alarm(id: string, level: Alarm['level'], ts: string): Alarm {
  return {
    id,
    dedupKey: `d-${id}`,
    deviceId: '1',
    paramCode: 'VIB',
    type: 'THRESHOLD',
    level,
    status: 'OPEN',
    firstTs: ts,
    lastTs: ts,
    occurrenceCount: 1,
    scoreDelta: 0,
    restored: false,
    createdAt: ts,
    updatedAt: ts
  }
}

function device(id: string, name: string, openAlarmCount: number, healthScore: number): MonitorDevice {
  return {
    id,
    code: `EQ-${id}`,
    name,
    orgId: '1',
    status: 'RUNNING',
    healthScore,
    healthStatus: healthScore >= 90 ? 'HEALTHY' : 'SUB_HEALTHY',
    online: true,
    alarmFlag: openAlarmCount > 0,
    highestAlarmLevel: openAlarmCount > 0 ? 'CRITICAL' : null,
    openAlarmCount,
    condition: '20HZ',
    diagnosisEligible: true,
    updatedAt: '2026-01-02T08:00:00Z'
  }
}

const now = new Date('2026-01-02T20:30:00Z').getTime()

describe('U-04 图表数据有信息量（非平直）', () => {
  it('健康趋势存在下降-处理-回升拐点且标准差 > 0.5', () => {
    const points = Array.from({ length: 24 }, (_, index) => ({
      ts: new Date(now - (23 - index) * 3600_000).toISOString(),
      score: index < 8 ? 95 : index < 16 ? 72 + (index % 2) : 90 + (index % 3),
      samples: 2,
      delta: 0
    }))
    const stats = trendStats(points)
    expect(stats.count).toBe(24)
    expect(stats.stdDev).toBeGreaterThan(0.5)
    expect(stats.min).toBeLessThan(stats.max)
    expect(healthTrendSummary({
      range: '24h',
      bucket: '1h',
      generatedAt: new Date(now).toISOString(),
      hasData: true,
      points,
      summary: { avgScore: stats.avg, minScore: stats.min, maxScore: stats.max, change: stats.change, sampleCount: 48, equipmentCount: 5 }
    })).toContain('最低')
  })

  it('告警趋势按小时堆叠且非全零', () => {
    const alarms = [
      alarm('1', 'WARNING', new Date(now - 2 * 3600_000).toISOString()),
      alarm('2', 'ALARM', new Date(now - 2 * 3600_000).toISOString()),
      alarm('3', 'CRITICAL', new Date(now - 5 * 3600_000).toISOString()),
      alarm('4', 'STOP', new Date(now - 5 * 3600_000).toISOString())
    ]
    const buckets = buildAlarmTrend(alarms, now)
    expect(buckets).toHaveLength(24)
    expect(alarmTrendHasData(buckets)).toBe(true)
    expect(buckets.reduce((sum, bucket) => sum + bucket.total, 0)).toBe(4)
    expect(alarmLevelDistribution(alarms).map((item) => item.count)).toEqual([1, 1, 1, 1])
  })

  it('Top 异常设备按告警降序且条形值有差异', () => {
    const devices = [
      device('1', '一号泵', 8, 62),
      device('2', '二号风机', 4, 74),
      device('3', '三号电机', 2, 88),
      device('4', '四号压缩机', 0, 99)
    ]
    const top = topAbnormalDevices(devices)
    expect(top).toHaveLength(3)
    expect(top.map((item) => item.openAlarmCount)).toEqual([8, 4, 2])
    expect(new Set(top.map((item) => item.openAlarmCount)).size).toBeGreaterThan(1)
  })

  it('无历史数据返回空数组，不补造数据', () => {
    expect(healthTrendPoints(null)).toEqual([])
    expect(healthTrendPoints({
      range: '24h',
      bucket: '1h',
      generatedAt: new Date(now).toISOString(),
      hasData: false,
      points: [],
      summary: { avgScore: 0, minScore: 0, maxScore: 0, change: 0, sampleCount: 0, equipmentCount: 0 }
    })).toEqual([])
    expect(trendStats([])).toMatchObject({ count: 0, stdDev: 0 })
  })

  it('BOTH 阈值高侧越限同样进入异常窗口', () => {
    const samples = Array.from({ length: 12 }, (_, index) => ({
      ts: new Date(now + index * 60_000).toISOString(),
      value: index >= 5 && index <= 7 ? 95 : 40
    }))
    const focused = abnormalWindowByThresholds(
      samples,
      [{ value: 35, valueHigh: 80, direction: 'BOTH' }],
      1
    )
    expect(focused.abnormalCount).toBe(3)
    expect(focused.focused).toBe(true)
    expect(focused.samples.some((sample) => sample.value >= 80)).toBe(true)
  })

  it('设备趋势仅看异常时聚焦越阈值区间并保留上下文', () => {
    const samples = Array.from({ length: 20 }, (_, index) => ({
      ts: new Date(now + index * 60_000).toISOString(),
      value: index >= 8 && index <= 10 ? 92 : 60
    }))
    const focused = abnormalWindow(samples, [80], 2)
    expect(focused.abnormalCount).toBe(3)
    expect(focused.focused).toBe(true)
    expect(focused.samples.length).toBe(7)
    expect(focused.samples.some((sample) => sample.value >= 80)).toBe(true)
  })
})


describe('UI-CH-10/11 告警区间、告警点与峰值标记', () => {
  it('健康趋势叠加告警点与合并后的告警区间，坐标落在真实趋势桶', () => {
    const points = Array.from({ length: 8 }, (_, index) => ({
      ts: new Date(now - (7 - index) * 3600_000).toISOString(),
      score: 95 - index * 3,
      samples: 1,
      delta: index ? -3 : 0
    }))
    const labels = points.map((point) => new Date(point.ts).toISOString().slice(11, 16))
    const overlay = healthAlarmOverlay(points, labels, [
      alarm('a', 'ALARM', points[2].ts),
      { ...alarm('b', 'CRITICAL', points[3].ts), lastTs: points[4].ts, occurrenceCount: 3 }
    ])
    expect(overlay.markerCount).toBe(2)
    expect(overlay.points[0].coord[0]).toBe(labels[2])
    expect(overlay.points[0].coord[1]).toBe(points[2].score)
    expect(overlay.areaCount).toBe(1)
    expect(overlay.areas[0][0].xAxis).toBe(labels[3])
    expect(overlay.areas[0][1].xAxis).toBe(labels[4])
  })

  it('无告警时不制造标记；全零趋势不产生峰值', () => {
    const points = Array.from({ length: 4 }, (_, index) => ({
      ts: new Date(now - index * 3600_000).toISOString(),
      score: 90,
      samples: 1,
      delta: 0
    }))
    const labels = ['10:00', '09:00', '08:00', '07:00']
    expect(healthAlarmOverlay(points, labels, []).markerCount).toBe(0)
    const empty = buildAlarmTrend([], now)
    expect(alarmPeak(empty)).toBeNull()
    expect(alarmDelta(0, 0, false)).toBeNull()
  })

  it('告警趋势峰值返回真实最大桶，较昨日差值为正负整数', () => {
    const buckets = buildAlarmTrend([
      alarm('p1', 'ALARM', new Date(now - 3 * 3600_000).toISOString()),
      alarm('p2', 'STOP', new Date(now - 3 * 3600_000).toISOString()),
      alarm('p3', 'WARNING', new Date(now - 6 * 3600_000).toISOString())
    ], now)
    const peak = alarmPeak(buckets)
    expect(peak?.total).toBe(2)
    expect(peak?.label).toBe(buckets[peak!.index].label)
    expect(alarmDelta(5, 3, true)).toBe(2)
    expect(alarmDelta(3, 5, true)).toBe(-2)
  })
})
