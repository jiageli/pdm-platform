import { ApiError, api, getToken, resolveApiBaseURL } from './client'
import type {
  Alarm,
  AlarmChangePage,
  AlarmHandleResult,
  AlarmQuery,
  ApiErrorBody,
  Page
} from './types'
import { parseSseChunk } from '../utils/sse'

function cleanParams<T extends object>(query: T): Record<string, unknown> {
  return Object.fromEntries(
    Object.entries(query as Record<string, unknown>).filter(
      ([, value]) => value !== '' && value !== undefined && value !== null
    )
  )
}

export async function listAlarms(query: AlarmQuery = {}): Promise<Page<Alarm>> {
  const { data } = await api.get<Page<Alarm>>('/api/v1/alarms', { params: cleanParams(query) })
  return data
}

export async function getAlarm(id: string): Promise<Alarm> {
  const { data } = await api.get<Alarm>(`/api/v1/alarms/${id}`)
  return data
}

export async function handleAlarm(id: string, note: string): Promise<AlarmHandleResult> {
  const { data } = await api.post<AlarmHandleResult>(`/api/v1/alarms/${id}/handle`, {
    status: 'HANDLED',
    note
  })
  return data
}

/**
 * 10 s 增量推送的游标轮询兜底。首屏传 since=0；之后使用 nextCursor。
 * 与 SSE 共用 dedupKey，调用方按 dedupKey 去重。
 */
export async function getAlarmChanges(since = '0', limit = 200): Promise<AlarmChangePage> {
  const { data } = await api.get<AlarmChangePage>('/api/v1/alarms/changes', {
    params: cleanParams({ since, limit })
  })
  return data
}

export interface AlarmStreamOptions {
  since?: string
  signal?: AbortSignal
  onAlarm: (alarm: Alarm) => void
  onCursor?: (cursor: string) => void
  onOpen?: () => void
}

function requestId(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return `web-${Date.now()}-${Math.random().toString(16).slice(2, 10)}`
}

export function alarmStreamSupported(): boolean {
  return typeof fetch === 'function' && typeof TextDecoder !== 'undefined'
}

/**
 * SSE 主通道。EventSource 无法附带 Authorization 头，因此使用 fetch + ReadableStream
 * 手动解析 `text/event-stream`；断线时用游标重连（服务端先补发 since 之后的事件）。
 */
export async function streamAlarms(options: AlarmStreamOptions): Promise<void> {
  if (!alarmStreamSupported()) throw new Error('当前浏览器不支持 SSE 流读取')
  const token = getToken()
  const base = resolveApiBaseURL()
  const since = options.since || '0'
  const response = await fetch(`${base}/api/v1/alarms/stream?since=${encodeURIComponent(since)}`, {
    method: 'GET',
    headers: {
      Accept: 'text/event-stream',
      Authorization: token ? `Bearer ${token}` : '',
      'Cache-Control': 'no-cache',
      'X-Request-ID': requestId()
    },
    signal: options.signal
  })

  if (!response.ok) {
    let body: Partial<ApiErrorBody> | undefined
    try {
      body = (await response.json()) as typeof body
    } catch {
      body = undefined
    }
    throw new ApiError(body, response.status, '告警推送连接失败')
  }

  options.onOpen?.()
  if (!response.body) return

  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  while (true) {
    const { value, done } = await reader.read()
    if (done) break
    buffer += decoder.decode(value, { stream: true })
    const { events, rest } = parseSseChunk(buffer)
    buffer = rest
    for (const event of events) {
      if (event.id && options.onCursor) options.onCursor(event.id)
      if (event.event === 'ping' || event.data === 'ping') continue
      try {
        const payload = JSON.parse(event.data) as Alarm | { alarm?: Alarm }
        const alarm = 'alarm' in payload && payload.alarm ? payload.alarm : (payload as Alarm)
        if (alarm && alarm.id && alarm.dedupKey) options.onAlarm(alarm)
      } catch {
        /* 心跳/非 JSON 事件忽略；不要让单个坏事件中断推送 */
      }
    }
  }
}
