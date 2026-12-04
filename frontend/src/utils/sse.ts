export interface SseEvent {
  id?: string
  event?: string
  data: string
}

export interface ParsedSseChunk {
  events: SseEvent[]
  rest: string
}

/**
 * 增量解析 SSE 文本块，调用方保存 `rest` 并在下一个 chunk 拼接。
 * 规范要点：事件以空行结束；data 多行用 \n 连接；注释行以 `:` 开头；id 可续传。
 */
export function parseSseChunk(chunk: string): ParsedSseChunk {
  const normalized = chunk.replace(/\r\n/g, '\n').replace(/\r/g, '\n')
  const blocks = normalized.split('\n\n')
  const rest = blocks.pop() ?? ''
  const events: SseEvent[] = []

  for (const block of blocks) {
    if (!block.trim()) continue
    let id: string | undefined
    let event: string | undefined
    const data: string[] = []
    for (const line of block.split('\n')) {
      if (!line || line.startsWith(':')) continue
      const colon = line.indexOf(':')
      const field = colon === -1 ? line : line.slice(0, colon)
      let value = colon === -1 ? '' : line.slice(colon + 1)
      if (value.startsWith(' ')) value = value.slice(1)
      if (field === 'id') id = value
      else if (field === 'event') event = value
      else if (field === 'data') data.push(value)
    }
    if (data.length === 0) continue
    events.push({ id, event, data: data.join('\n') })
  }

  return { events, rest }
}

/** 解析 `Last-Event-ID` / `since` 中可能出现的十进制游标；非法值按 0 处理。 */
export function normalizeCursor(value: string | null | undefined): string {
  if (!value) return '0'
  const trimmed = value.trim()
  return /^\d+$/.test(trimmed) ? trimmed : '0'
}
