import { get, writable } from 'svelte/store'
import { alarmStreamSupported, getAlarmChanges, streamAlarms } from '../api/alarms'
import { isApiError } from '../api/client'
import type { Alarm } from '../api/types'

export interface AlarmFeedState {
  items: Alarm[]
  cursor: string
  status: 'idle' | 'polling' | 'live' | 'error'
  lastError: string
  lastUpdated: string
  received: number
}

const INITIAL: AlarmFeedState = {
  items: [],
  cursor: '0',
  status: 'idle',
  lastError: '',
  lastUpdated: '',
  received: 0
}

const MAX_ITEMS = 100

export const alarmFeed = writable<AlarmFeedState>({ ...INITIAL })

/**
 * 推送/轮询共用幂等：按 dedupKey 合并；同键取更大的 occurrenceCount 与更晚的 lastTs。
 * 列表排序按 lastTs 倒序，避免同一天同键出现多条重复展示。
 */
export function dedupeAlarms(items: Alarm[]): Alarm[] {
  const byKey = new Map<string, Alarm>()
  for (const alarm of items) {
    const previous = byKey.get(alarm.dedupKey)
    if (!previous || alarm.occurrenceCount >= previous.occurrenceCount) byKey.set(alarm.dedupKey, alarm)
  }
  return [...byKey.values()]
}

export function mergeAlarms(current: Alarm[], incoming: Alarm[]): Alarm[] {
  const byKey = new Map<string, Alarm>()
  for (const alarm of current) byKey.set(alarm.dedupKey, alarm)
  for (const alarm of incoming) {
    const previous = byKey.get(alarm.dedupKey)
    if (!previous) {
      byKey.set(alarm.dedupKey, alarm)
      continue
    }
    byKey.set(alarm.dedupKey, {
      ...alarm,
      occurrenceCount: Math.max(previous.occurrenceCount, alarm.occurrenceCount),
      firstTs: previous.firstTs || alarm.firstTs,
      lastTs: new Date(alarm.lastTs).getTime() >= new Date(previous.lastTs).getTime() ? alarm.lastTs : previous.lastTs,
      status: previous.status === 'HANDLED' ? 'HANDLED' : alarm.status,
      handledAt: previous.handledAt || alarm.handledAt,
      handledBy: previous.handledBy || alarm.handledBy,
      handleNote: previous.handleNote || alarm.handleNote
    })
  }
  return [...byKey.values()]
    .sort((a, b) => new Date(b.lastTs).getTime() - new Date(a.lastTs).getTime())
    .slice(0, MAX_ITEMS)
}

export function resetAlarmFeed(): void {
  stopAlarmFeed()
  alarmFeed.set({ ...INITIAL, items: [] })
}

function apply(items: Alarm[], cursor?: string): Alarm[] {
  if (items.length === 0) {
    if (cursor !== undefined) alarmFeed.update((state) => ({ ...state, cursor }))
    return []
  }
  alarmFeed.update((state) => ({
    ...state,
    items: mergeAlarms(state.items, items),
    cursor: cursor !== undefined ? cursor : state.cursor,
    lastUpdated: new Date().toISOString(),
    received: state.received + items.length
  }))
  return items
}

/** 拉取一次增量；首屏/轮询共用。错误写入 store，不抛给定时器。 */
export async function pollAlarmChanges(): Promise<Alarm[]> {
  const state = get(alarmFeed)
  try {
    const page = await getAlarmChanges(state.cursor || '0')
    const merged = apply(page.items, page.nextCursor)
    alarmFeed.update((current) => ({
      ...current,
      status: current.status === 'live' ? 'live' : 'polling',
      lastError: '',
      lastUpdated: page.serverTime || current.lastUpdated
    }))
    return merged
  } catch (error) {
    const message = isApiError(error) ? error.display() : error instanceof Error ? error.message : '告警增量拉取失败'
    alarmFeed.update((current) => ({ ...current, status: 'error', lastError: message }))
    return []
  }
}

let running = false
let intervalId: ReturnType<typeof setInterval> | null = null
let reconnectId: ReturnType<typeof setTimeout> | null = null
let abortController: AbortController | null = null
let pollBusy = false

async function pollSafely(): Promise<void> {
  if (pollBusy) return
  pollBusy = true
  try {
    await pollAlarmChanges()
  } finally {
    pollBusy = false
  }
}

async function connectStream(): Promise<void> {
  if (!running) return
  abortController = new AbortController()
  try {
    alarmFeed.update((state) => ({ ...state, status: 'live', lastError: '' }))
    await streamAlarms({
      since: get(alarmFeed).cursor,
      signal: abortController.signal,
      onAlarm: (alarm) => {
        apply([alarm])
      },
      onCursor: (cursor) => {
        alarmFeed.update((state) => ({ ...state, cursor }))
      }
    })
  } catch (error) {
    if (!running) return
    const message = isApiError(error)
      ? error.display()
      : error instanceof Error
        ? error.message
        : 'SSE 连接中断'
    alarmFeed.update((state) => ({
      ...state,
      status: state.status === 'live' ? 'polling' : state.status,
      lastError: message
    }))
  } finally {
    abortController = null
  }
  if (running) {
    reconnectId = setTimeout(() => {
      void connectStream()
    }, 5000)
  }
}

/**
 * 启动告警增量：SSE 主通道 + 10 s 游标轮询兜底。
 * 测试环境默认不建立 SSE（jsdom 无真实流），通过 `stream: true` 显式开启。
 */
export function startAlarmFeed(options: { intervalMs?: number; stream?: boolean } = {}): void {
  if (running) return
  running = true
  alarmFeed.update((state) => ({ ...state, status: 'polling' }))
  void pollSafely()
  intervalId = setInterval(() => {
    void pollSafely()
  }, options.intervalMs ?? 10_000)

  const stream = options.stream ?? import.meta.env.MODE !== 'test'
  if (stream && alarmStreamSupported()) {
    void connectStream()
  }
}

export function stopAlarmFeed(): void {
  running = false
  if (intervalId) {
    clearInterval(intervalId)
    intervalId = null
  }
  if (reconnectId) {
    clearTimeout(reconnectId)
    reconnectId = null
  }
  abortController?.abort()
  abortController = null
  pollBusy = false
}
