import { createServer, type Server } from 'node:http'
import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest'
import { createFault } from '../api/p1'
import { api, setApiBaseURL } from '../api/client'
import { severityClass, severityDisplayLabel, severityWireValue } from '../utils/p1'

// 契约漂移回归：openapi=CRITICAL/MAJOR/MINOR/INFO，当前后端=CRITICAL/HIGH/MEDIUM/LOW。
// 请求层先发后端值；后端对齐 openapi 后返回 severity 400，则用 openapi 原值重试一次。
type Mode = 'backend-legacy' | 'openapi'
let mode: Mode = 'backend-legacy'
let bodies: Record<string, unknown>[] = []
let server: Server
let base = ''

function reply(res: import('node:http').ServerResponse, status: number, body: unknown): void {
  res.writeHead(status, { 'Content-Type': 'application/json' })
  res.end(JSON.stringify(body))
}

beforeAll(async () => {
  server = createServer((req, res) => {
    if (req.method !== 'POST' || req.url !== '/api/v1/faults') {
      reply(res, 404, { code: 'NOT_FOUND', message: 'not found', requestId: 't' })
      return
    }
    let raw = ''
    req.setEncoding('utf8')
    req.on('data', (chunk) => (raw += chunk))
    req.on('end', () => {
      const body = JSON.parse(raw || '{}') as Record<string, unknown>
      bodies.push(body)
      const severity = String(body.severity || '')
      const accepted = mode === 'backend-legacy' ? ['CRITICAL', 'HIGH', 'MEDIUM', 'LOW'] : ['CRITICAL', 'MAJOR', 'MINOR', 'INFO']
      if (!accepted.includes(severity)) {
        reply(res, 400, {
          code: 'VALIDATION_FAILED',
          message: 'severity 不合法',
          requestId: 'req-severity',
          details: { field: 'severity', rule: 'ENUM' }
        })
        return
      }
      reply(res, 201, {
        id: '1',
        faultNo: 'P1-F-TEST-1',
        equipmentId: String(body.equipmentId || '1'),
        faultCode: String(body.faultCode || 'X'),
        severity,
        status: 'RECORDED',
        version: 1
      })
    })
  })
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
  const address = server.address()
  if (!address || typeof address === 'string') throw new Error('server address unavailable')
  base = `http://127.0.0.1:${address.port}`
})

afterAll(async () => {
  setApiBaseURL('')
  await new Promise<void>((resolve) => server.close(() => resolve()))
})

beforeEach(() => {
  mode = 'backend-legacy'
  bodies = []
  setApiBaseURL(base)
  api.defaults.adapter = 'fetch'
})

describe('Severity 契约兼容层', () => {
  it('openapi 值映射到当前后端值，并兼容两套展示标签', () => {
    expect(severityWireValue('MAJOR')).toBe('HIGH')
    expect(severityWireValue('MINOR')).toBe('MEDIUM')
    expect(severityWireValue('INFO')).toBe('LOW')
    expect(severityWireValue('CRITICAL')).toBe('CRITICAL')
    expect(severityWireValue(undefined)).toBeUndefined()
    expect(severityDisplayLabel('HIGH')).toBe('严重')
    expect(severityDisplayLabel('MEDIUM')).toBe('一般')
    expect(severityDisplayLabel('LOW')).toBe('提示')
    expect(severityClass('HIGH')).toBe('badge-red')
    expect(severityClass('MEDIUM')).toBe('badge-amber')
  })

  it('当前后端：MAJOR 以 HIGH 提交并一次成功', async () => {
    const created = await createFault({ equipmentId: '1', faultCode: 'X', severity: 'MAJOR' })
    expect(created.severity).toBe('HIGH')
    expect(bodies.map((item) => item.severity)).toEqual(['HIGH'])
  })

  it('后端已对齐 openapi：先发 HIGH 收到 severity 400，再用 MAJOR 重试成功', async () => {
    mode = 'openapi'
    const created = await createFault({ equipmentId: '1', faultCode: 'X', severity: 'MAJOR' })
    expect(created.severity).toBe('MAJOR')
    expect(bodies.map((item) => item.severity)).toEqual(['HIGH', 'MAJOR'])
  })
})
