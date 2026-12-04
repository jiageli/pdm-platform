import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { getAlarmChanges } from '../api/alarms'
import type { Alarm } from '../api/types'
import {
  alarmFeed,
  dedupeAlarms,
  mergeAlarms,
  pollAlarmChanges,
  resetAlarmFeed
} from '../stores/alarmFeed'
import { normalizeCursor, parseSseChunk } from '../utils/sse'

vi.mock('../api/alarms', () => ({
  getAlarmChanges: vi.fn(),
  listAlarms: vi.fn(),
  getAlarm: vi.fn(),
  handleAlarm: vi.fn(),
  streamAlarms: vi.fn(),
  alarmStreamSupported: vi.fn(() => false)
}))

function makeAlarm(overrides: Partial<Alarm> = {}): Alarm {
  return {
    id: '1',
    dedupKey: 'key-1',
    deviceId: '1',
    pointId: '2',
    paramCode: 'VIB',
    type: 'THRESHOLD',
    level: 'ALARM',
    status: 'OPEN',
    value: 85,
    thresholdValue: 80,
    firstTs: '2026-01-02T08:00:00Z',
    lastTs: '2026-01-02T08:10:00Z',
    occurrenceCount: 3,
    scoreDelta: -10,
    restored: false,
    createdAt: '2026-01-02T08:00:00Z',
    updatedAt: '2026-01-02T08:10:00Z',
    ...overrides
  }
}

describe('告警增量幂等与 SSE 解析', () => {
  beforeEach(() => {
    resetAlarmFeed()
    vi.mocked(getAlarmChanges).mockReset()
  })

  afterEach(() => {
    resetAlarmFeed()
  })

  it('同 dedupKey 合并为 1 条，保留更大次数与更晚 lastTs', () => {
    const merged = mergeAlarms(
      [makeAlarm({ occurrenceCount: 3 }), makeAlarm({ id: '2', dedupKey: 'key-2', occurrenceCount: 1 })],
      [makeAlarm({ id: '3', occurrenceCount: 9, lastTs: '2026-01-02T08:20:00Z' })]
    )
    expect(merged).toHaveLength(2)
    const first = merged.find((item) => item.dedupKey === 'key-1')
    expect(first?.occurrenceCount).toBe(9)
    expect(first?.lastTs).toBe('2026-01-02T08:20:00Z')
    expect(dedupeAlarms([makeAlarm(), makeAlarm({ occurrenceCount: 7 })])).toHaveLength(1)
  })

  it('已处理状态不会被迟到的 OPEN 事件回退', () => {
    const merged = mergeAlarms(
      [makeAlarm({ status: 'HANDLED', handledAt: '2026-01-02T09:00:00Z' })],
      [makeAlarm({ status: 'OPEN' })]
    )
    expect(merged[0].status).toBe('HANDLED')
    expect(merged[0].handledAt).toBe('2026-01-02T09:00:00Z')
  })

  it('游标轮询推进 nextCursor 且重复事件不重复入库', async () => {
    vi.mocked(getAlarmChanges).mockResolvedValueOnce({
      items: [makeAlarm()],
      nextCursor: '5',
      serverTime: '2026-01-02T08:00:05Z',
      hasMore: false
    })
    await pollAlarmChanges()
    expect(alarmFeedState().cursor).toBe('5')
    expect(alarmFeedState().items).toHaveLength(1)

    vi.mocked(getAlarmChanges).mockResolvedValueOnce({
      items: [makeAlarm({ occurrenceCount: 8 })],
      nextCursor: '8',
      serverTime: '2026-01-02T08:00:10Z',
      hasMore: false
    })
    await pollAlarmChanges()
    expect(alarmFeedState().cursor).toBe('8')
    expect(alarmFeedState().items).toHaveLength(1)
    expect(alarmFeedState().items[0].occurrenceCount).toBe(8)
  })

  it('SSE 解析支持多行 data、id 续传与跨 chunk 缓冲区', () => {
    const first = parseSseChunk('id: 11\nevent: alarm\ndata: {"id":"1",\n')
    expect(first.events).toHaveLength(0)
    const second = parseSseChunk(`${first.rest}data: "dedupKey":"k"}\n\n: ping\n\n`)
    expect(second.events).toHaveLength(1)
    expect(second.events[0].id).toBe('11')
    expect(second.events[0].event).toBe('alarm')
    expect(JSON.parse(second.events[0].data)).toEqual({ id: '1', dedupKey: 'k' })
    expect(normalizeCursor(' 42 ')).toBe('42')
    expect(normalizeCursor('abc')).toBe('0')
  })
})

function alarmFeedState() {
  let snapshot = { items: [] as Alarm[], cursor: '0', status: 'idle', lastError: '', lastUpdated: '', received: 0 }
  const unsubscribe = alarmFeed.subscribe((value) => {
    snapshot = value
  })
  unsubscribe()
  return snapshot
}
