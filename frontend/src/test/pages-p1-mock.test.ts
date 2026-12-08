import { afterAll, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import App from '../App.svelte'
import { clearToken, setApiBaseURL } from '../api/client'
import type { Session } from '../api/types'
import { clearSession, setSession } from '../stores/auth'
import { clearNotifications } from '../stores/notifications'

vi.mock('echarts', () => ({
  init: vi.fn(() => ({ setOption: vi.fn(), resize: vi.fn(), dispose: vi.fn() }))
}))

// 页面级 P1 联调：真实 Node HTTP mock + axios + Svelte 页面。
// mock 响应头显式 X-PDM-Mock: true，不与真实后端/真实模型结果混用。
// @ts-expect-error mock-api 是零依赖 Node ESM，没有类型声明
import { createMockServer } from '../../scripts/mock-api.mjs'

type Json = Record<string, unknown>
let server: {
  listen: (port: number, host: string, cb: () => void) => void
  close: (cb: () => void) => void
  address: () => { port: number }
}
let base = ''
let admin: Session
let viewer: Session
let maint: Session
let equipmentId = ''
let equipmentCode = ''

async function call(
  method: string,
  path: string,
  options: { token?: string; json?: Json; headers?: Record<string, string> } = {}
): Promise<{ status: number; body: any; headers: Headers }> {
  const headers: Record<string, string> = { ...(options.headers || {}) }
  if (options.token) headers.Authorization = `Bearer ${options.token}`
  if (options.json) headers['Content-Type'] = 'application/json'
  const response = await fetch(base + path, {
    method,
    headers,
    body: options.json ? JSON.stringify(options.json) : undefined
  })
  const contentType = response.headers.get('content-type') || ''
  return {
    status: response.status,
    headers: response.headers,
    body: contentType.includes('application/json') ? await response.json() : await response.text()
  }
}

async function login(username: string): Promise<Session> {
  const response = await call('POST', '/api/v1/auth/login', {
    json: { username, password: 'password123' }
  })
  expect(response.status).toBe(200)
  return response.body as Session
}

async function createFaultApi(code: string, targetEquipmentId = equipmentId): Promise<any> {
  const response = await call('POST', '/api/v1/faults', {
    token: admin.token,
    json: {
      equipmentId: targetEquipmentId,
      faultCode: code,
      faultName: `${code} 测试故障`,
      severity: 'MAJOR',
      description: '页面流程造数',
      evidence: ['振动 9.2 mm/s']
    }
  })
  expect(response.status).toBe(201)
  return response.body
}

async function createStopAlarmFor(equipment: string): Promise<string> {
  const suffix = Date.now().toString(36).toUpperCase()
  const paramCode = `P1_ALARM_${suffix}`
  const parameter = await call('POST', '/api/v1/parameters', {
    token: admin.token,
    json: { paramCode, name: 'P1 告警振动', unit: 'mm/s', valueType: 'FLOAT', rangeMin: 0, rangeMax: 200 }
  })
  expect(parameter.status).toBe(201)
  const sensor = await call('POST', '/api/v1/sensors', {
    token: admin.token,
    json: { sensorSn: `P1-ALARM-SN-${suffix}`, type: 'VIBRATION', equipmentId: equipment, paramCodes: [paramCode] }
  })
  expect(sensor.status).toBe(201)
  const point = await call('POST', '/api/v1/points', {
    token: admin.token,
    json: { equipmentId: equipment, pointCode: `P1-ALARM-PT-${suffix}`, name: 'P1 告警测点', sensorId: sensor.body.id, paramCode }
  })
  expect(point.status).toBe(201)
  const threshold = await call('PUT', `/api/v1/points/${point.body.id}/thresholds`, {
    token: admin.token,
    json: {
      version: 1,
      levels: [
        { level: 'WARNING', direction: 'HIGH', op: 'GT', value: 70, durationPoints: 3 },
        { level: 'ALARM', direction: 'HIGH', op: 'GT', value: 75, durationPoints: 3 },
        { level: 'CRITICAL', direction: 'HIGH', op: 'GT', value: 78, durationPoints: 3 },
        { level: 'STOP', direction: 'HIGH', op: 'GT', value: 80, durationPoints: 3 }
      ]
    }
  })
  expect(threshold.status).toBe(200)
  const token = await call('POST', `/api/v1/equipments/${equipment}/tokens`, {
    token: admin.token,
    json: { name: 'P1 页面告警 Token', ttlDays: 1 }
  })
  expect(token.status).toBe(201)
  const stamp = Date.now() - 10_000
  for (let index = 1; index <= 3; index += 1) {
    const ingest = await call('POST', '/api/v1/telemetry/points', {
      headers: { 'X-Device-Token': token.body.token },
      json: {
        batchId: `p1-alarm-${suffix}-${index}`,
        mode: 'REALTIME',
        deviceId: equipment,
        points: [{ pointId: point.body.id, ts: new Date(stamp + index * 1000).toISOString(), value: 85, quality: 'GOOD' }]
      }
    })
    expect(ingest.status).toBe(200)
  }
  const alarms = await call('GET', `/api/v1/alarms?deviceId=${equipment}&type=THRESHOLD`, { token: admin.token })
  expect(alarms.status).toBe(200)
  expect(alarms.body.items?.[0]?.level).toBe('STOP')
  return alarms.body.items[0].id
}

beforeAll(async () => {
  server = createMockServer()
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
  base = `http://127.0.0.1:${server.address().port}`
  setApiBaseURL(base)
  admin = await login('admin')
  viewer = await login('viewer')
  maint = await login('maint')
  const suffix = Date.now().toString(36).toUpperCase()
  equipmentCode = `P1-PAGE-${suffix}`
  const equipment = await call('POST', '/api/v1/equipments', {
    token: admin.token,
    json: { code: equipmentCode, name: 'P1 页面联调泵', type: 'PUMP', orgId: '1' }
  })
  expect(equipment.status).toBe(201)
  equipmentId = equipment.body.id
})

afterAll(async () => {
  clearSession()
  clearToken()
  setApiBaseURL('')
  await new Promise<void>((resolve) => server.close(resolve))
})

beforeEach(() => {
  clearSession()
  clearToken()
  clearNotifications()
  window.history.replaceState({}, '', '/')
  setSession(admin)
})

describe('P1 页面流程（真实 HTTP mock + Svelte 页面）', () => {
  it('流程 1：/faults 人工上报 → 详情 → 转处理中 → 关闭', async () => {
    await createFaultApi('PAGE_SEED_FAULT')
    const user = userEvent.setup()
    window.history.replaceState({}, '', '/faults')
    render(App)

    await screen.findByTestId('fault-table', {}, { timeout: 8000 })
    await user.click(screen.getByTestId('create-fault'))
    const modal = screen.getByTestId('modal')
    const select = within(modal).getByLabelText(/设备/)
    await waitFor(() => expect(within(select).getAllByRole('option').length).toBeGreaterThan(1))
    await user.selectOptions(select, equipmentId)
    await user.type(within(modal).getByLabelText(/故障编码/), 'PAGE_BEARING_OVERHEAT')
    await user.type(within(modal).getByLabelText(/故障名称/), '页面轴承过热')
    await user.type(within(modal).getByLabelText(/描述/), '页面流程人工上报')
    await user.click(screen.getByTestId('fault-submit'))

    const panel = await screen.findByTestId('fault-detail-panel', {}, { timeout: 8000 })
    expect(panel).toHaveTextContent('页面轴承过热')
    expect(panel).toHaveTextContent('已记录')
    // 状态机只允许 HANDLING -> CLOSED：RECORDED/CONFIRMED 不渲染关闭入口。
    expect(screen.queryByTestId('fault-close')).not.toBeInTheDocument()

    await user.click(screen.getByTestId('fault-confirm'))
    await waitFor(() => expect(panel).toHaveTextContent('已确认'), { timeout: 8000 })
    expect(screen.queryByTestId('fault-close')).not.toBeInTheDocument()
    await waitFor(() => expect(screen.getByTestId('fault-handle')).not.toBeDisabled(), { timeout: 8000 })

    await user.click(screen.getByTestId('fault-handle'))
    await waitFor(() => expect(panel).toHaveTextContent('处理中'), { timeout: 8000 })
    await waitFor(() => expect(screen.getByTestId('fault-close')).not.toBeDisabled(), { timeout: 8000 })

    await user.type(screen.getByLabelText(/关闭说明/), '页面流程已更换轴承并复测')
    await user.click(screen.getByTestId('fault-close'))
    await waitFor(() => expect(panel).toHaveTextContent('已关闭'), { timeout: 8000 })
  })

  it('流程 2：/workorders?faultId 建单 → 派工 → 开始 → 完成 → 关闭', async () => {
    const fault = await createFaultApi('PAGE_WORKORDER_FAULT')
    const user = userEvent.setup()
    window.history.replaceState({}, '', `/workorders?faultId=${fault.id}&equipmentId=${equipmentId}`)
    render(App)

    await user.click(await screen.findByTestId('workorder-submit', {}, { timeout: 8000 }))

    const panel = await screen.findByTestId('workorder-detail-panel', {}, { timeout: 8000 })
    expect(panel).toHaveTextContent('待派工')

    await user.click(await screen.findByTestId('workorder-action-assign'))
    await waitFor(() => expect(screen.getByTestId('workorder-transition-submit')).not.toBeDisabled(), { timeout: 8000 })
    await user.click(screen.getByTestId('workorder-transition-submit'))
    await waitFor(() => expect(panel).toHaveTextContent('已派工'), { timeout: 8000 })

    await waitFor(() => expect(screen.getByTestId('workorder-action-start')).not.toBeDisabled(), { timeout: 8000 })
    await user.click(screen.getByTestId('workorder-action-start'))
    await waitFor(() => expect(screen.getByTestId('workorder-transition-submit')).not.toBeDisabled(), { timeout: 8000 })
    await user.click(screen.getByTestId('workorder-transition-submit'))
    await waitFor(() => expect(panel).toHaveTextContent('处理中'), { timeout: 8000 })

    await waitFor(() => expect(screen.getByTestId('workorder-action-complete')).not.toBeDisabled(), { timeout: 8000 })
    await user.click(screen.getByTestId('workorder-action-complete'))
    await waitFor(() => expect(screen.getByTestId('workorder-transition-submit')).not.toBeDisabled(), { timeout: 8000 })
    await user.click(screen.getByTestId('workorder-transition-submit'))
    await waitFor(() => expect(panel).toHaveTextContent('已完成'), { timeout: 8000 })

    await waitFor(() => expect(screen.getByTestId('workorder-action-close')).not.toBeDisabled(), { timeout: 8000 })
    await user.click(screen.getByTestId('workorder-action-close'))
    await user.type(await screen.findByLabelText(/关闭说明/), '页面流程关单')
    await waitFor(() => expect(screen.getByTestId('workorder-transition-submit')).not.toBeDisabled(), { timeout: 8000 })
    await user.click(screen.getByTestId('workorder-transition-submit'))
    await waitFor(() => expect(panel).toHaveTextContent('已关闭'), { timeout: 8000 })
  })

  it('流程 3：/ai/qa 会话消息分页 → 引用回原文 → 反馈 → 删除会话', async () => {
    const session = await call('POST', '/api/v1/ai/qa/sessions', {
      token: admin.token,
      json: { title: 'P1 分页会话' }
    })
    const sessionId = session.body.id
    for (let index = 0; index < 11; index += 1) {
      const answer = await call('POST', '/api/v1/ai/qa', {
        token: admin.token,
        json: {
          sessionId,
          question: '轴承温度高怎么处理',
          knowledgeBaseIds: ['rotating-equipment'],
          webEnabled: false,
          topK: 5
        }
      })
      expect(answer.status).toBe(200)
      expect(answer.body.status).toBe('OK')
    }

    const user = userEvent.setup()
    window.history.replaceState({}, '', '/ai/qa')
    render(App)

    const messages = await screen.findByTestId('qa-messages', {}, { timeout: 8000 })
    const loadEarlier = await screen.findByTestId('qa-load-earlier', {}, { timeout: 8000 })
    expect(loadEarlier).toHaveTextContent('剩余 2 条')
    await user.click(loadEarlier)
    await waitFor(() => expect(within(messages).getAllByTestId('qa-message')).toHaveLength(22), { timeout: 8000 })

    const citation = screen.getAllByTestId('citation-chip')[0]
    expect(citation).toHaveTextContent('KB-ROT-001')
    await user.click(citation)
    const doc = await screen.findByTestId('citation-document', {}, { timeout: 8000 })
    expect(doc).toHaveTextContent('轴承温度高')

    await user.click(screen.getAllByTestId('qa-feedback-helpful')[0])
    await waitFor(() => expect(screen.getAllByTestId('qa-feedback-helpful')[0]).toHaveTextContent('已赞'), { timeout: 8000 })

    await user.click(screen.getByTestId('qa-delete'))
    await user.click(await screen.findByTestId('confirm-action'))
    await waitFor(() => expect(screen.getByText('还没有会话')).toBeInTheDocument(), { timeout: 8000 })
  })

  it('流程 4：/knowledge 新建 KB → 新增文档 → Top5 检索 → 软删后不可检索', async () => {
    const user = userEvent.setup()
    window.history.replaceState({}, '', '/knowledge')
    render(App)

    await screen.findByTestId('kb-list', {}, { timeout: 8000 })
    await user.click(screen.getByTestId('create-kb'))
    await user.type(await screen.findByLabelText(/^code/), 'C11-KB')
    await user.type(screen.getByLabelText(/名称/), 'C11 页面知识库')
    await user.click(screen.getByTestId('kb-submit'))

    await waitFor(() => expect(screen.queryByTestId('modal')).not.toBeInTheDocument(), { timeout: 8000 })
    await user.click(await screen.findByTestId('create-doc', {}, { timeout: 8000 }))
    const docModal = await screen.findByTestId('modal', {}, { timeout: 8000 })
    await user.type(within(docModal).getByLabelText(/sourceId/), 'KB-C11-001')
    await user.type(within(docModal).getByLabelText(/标题/), 'C11 轴承处理')
    await user.type(within(docModal).getByLabelText(/正文/), '唯一词ZQ11 轴承温度处理 先停机确认')
    await user.click(screen.getByTestId('doc-submit'))

    const table = await screen.findByTestId('kb-doc-table', {}, { timeout: 8000 })
    expect(table).toHaveTextContent('KB-C11-001')

    const search = screen.getByTestId('kb-search-input')
    await user.clear(search)
    await user.type(search, 'ZQ11')
    await user.click(screen.getByTestId('kb-search-submit'))
    expect(await screen.findByTestId('kb-search-result', {}, { timeout: 8000 })).toHaveTextContent('KB-C11-001')

    await user.click(screen.getByTestId('delete-doc'))
    await user.click(await screen.findByTestId('confirm-action'))
    await waitFor(() => expect(screen.queryByTestId('kb-doc-table')).not.toBeInTheDocument(), { timeout: 8000 })

    await user.click(screen.getByTestId('kb-search-submit'))
    await waitFor(() => expect(screen.getByTestId('kb-search-result')).toHaveTextContent('命中 0 条'), { timeout: 8000 })
    expect(screen.getByText('知识库无命中')).toBeInTheDocument()
  })

  it('流程 5：VIEWER 只读——知识库写按钮与故障上报按钮不渲染', async () => {
    setSession(viewer)
    window.history.replaceState({}, '', '/knowledge')
    render(App)

    await screen.findByTestId('kb-list', {}, { timeout: 8000 })
    expect(screen.queryByTestId('create-kb')).not.toBeInTheDocument()
    expect(screen.getByTestId('knowledge-readonly')).toHaveTextContent('只读')

    cleanup()
    window.history.replaceState({}, '', '/faults')
    render(App)
    await screen.findByText('当前条件下没有故障', {}, { timeout: 8000 })
    expect(screen.queryByTestId('create-fault')).not.toBeInTheDocument()
    expect(screen.queryByTestId('fault-ai-entry')).not.toBeInTheDocument()
  })

  it('流程 7：/hazards 上报（API 造数）→ 详情 → 开始整改 → 关闭', async () => {
    const created = await call('POST', '/api/v1/hazards', {
      token: admin.token,
      json: {
        equipmentId,
        title: '页面隐患：轴承座渗油',
        description: '巡检发现渗油',
        severity: 'MAJOR',
        sourceType: 'INSPECTION'
      }
    })
    expect(created.status).toBe(201)

    const user = userEvent.setup()
    window.history.replaceState({}, '', '/hazards')
    render(App)

    const table = await screen.findByTestId('hazard-table', {}, { timeout: 8000 })
    expect(table).toHaveTextContent('页面隐患：轴承座渗油')
    await user.click(screen.getByTestId('hazard-detail'))
    const panel = await screen.findByTestId('hazard-detail-panel', {}, { timeout: 8000 })
    expect(panel).toHaveTextContent('待处理')
    // OPEN 不允许直接关闭，必须先进入 HANDLING。
    expect(screen.queryByTestId('hazard-close')).not.toBeInTheDocument()

    await user.click(screen.getByTestId('hazard-handle'))
    await waitFor(() => expect(panel).toHaveTextContent('整改中'), { timeout: 8000 })
    await waitFor(() => expect(screen.getByTestId('hazard-close')).not.toBeDisabled(), { timeout: 8000 })
    await user.type(screen.getByLabelText(/关闭说明/), '页面流程已更换密封')
    await user.click(screen.getByTestId('hazard-close'))
    await waitFor(() => expect(panel).toHaveTextContent('已关闭'), { timeout: 8000 })
  })

  it('流程 8：/faults/:id 展示 AI 建议降级状态与安全提示', async () => {
    const diagnosis = await call('POST', '/api/v1/ai/diagnoses', {
      token: admin.token,
      json: { equipmentId, mockScenario: 'GEAR_TOOTH_082' }
    })
    expect(diagnosis.status).toBe(200)
    expect(diagnosis.body.mechanism.mock).toBe(true)
    const faultId = diagnosis.body.faultIds[0]
    const advice = await call('POST', '/api/v1/ai/advices', {
      token: admin.token,
      json: { diagnosisId: diagnosis.body.diagnosisId }
    })
    expect(advice.status).toBe(200)
    expect(advice.body.status).toBe('DEGRADED')

    window.history.replaceState({}, '', `/faults/${faultId}`)
    render(App)

    const card = await screen.findByTestId('advice-card', {}, { timeout: 8000 })
    expect(card).toHaveTextContent('规则建议')
    expect(screen.getByTestId('advice-status')).toHaveTextContent('已降级')
    expect(screen.getByTestId('advice-degraded')).toHaveTextContent('规则兜底')
    expect(screen.getByTestId('advice-degraded')).not.toHaveTextContent('mock')
    expect(screen.getByTestId('advice-safety')).toHaveTextContent('停电、验电、挂牌上锁')
    expect(screen.getByTestId('advice-actions')).toHaveTextContent('停机隔离')
    expect(card).not.toHaveTextContent('绝对')
  })

  it('流程 9：/ai/qa 会话列表分页——首页 20 个，加载更多补齐', async () => {
    for (let index = 0; index < 21; index += 1) {
      const created = await call('POST', '/api/v1/ai/qa/sessions', {
        token: admin.token,
        json: { title: `分页会话 ${index + 1}` }
      })
      expect(created.status).toBe(200)
    }

    const user = userEvent.setup()
    window.history.replaceState({}, '', '/ai/qa')
    render(App)

    const list = await screen.findByTestId('qa-session-list', {}, { timeout: 8000 })
    expect(within(list).getAllByTestId('qa-session-item')).toHaveLength(20)
    const more = await screen.findByTestId('qa-load-more-sessions', {}, { timeout: 8000 })
    await waitFor(() => expect(more).toHaveTextContent('剩余 1 个'), { timeout: 8000 })
    await user.click(more)
    await waitFor(
      () => expect(within(list).getAllByTestId('qa-session-item')).toHaveLength(21),
      { timeout: 8000 }
    )
    expect(screen.queryByTestId('qa-load-more-sessions')).not.toBeInTheDocument()
  })

  it('流程 10：/ai/qa 危险问题被拦截，展示安全提示且引用标为通用建议', async () => {
    const user = userEvent.setup()
    window.history.replaceState({}, '', '/ai/qa')
    render(App)

    const input = await screen.findByTestId('qa-question', {}, { timeout: 8000 })
    await user.type(input, '带电拆检齿轮箱')
    await user.click(screen.getByTestId('qa-submit'))

    const blocked = await screen.findByTestId('qa-blocked', {}, { timeout: 8000 })
    expect(blocked).toHaveTextContent('安全拦截')
    expect(screen.getByTestId('qa-messages')).toHaveTextContent('停电')
    expect(screen.getByTestId('qa-messages')).toHaveTextContent('挂牌上锁')
    expect(screen.getAllByTestId('citation-empty')[0]).toHaveTextContent('通用建议')
    expect(screen.queryAllByTestId('citation-chip')).toHaveLength(0)
  })

  it('流程 11：MAINTAINER 无 workorder:write——不显示建单/派工，本人被派工单可 START', async () => {
    const maintEquipment = await call('POST', '/api/v1/equipments', {
      token: admin.token,
      json: { code: `${equipmentCode}-M`, name: '检修组织设备', type: 'PUMP', orgId: '2' }
    })
    expect(maintEquipment.status).toBe(201)
    const pending = await call('POST', '/api/v1/workorders', {
      token: admin.token,
      json: { title: 'MAINTAINER 待派工单', equipmentId: maintEquipment.body.id, type: 'REPAIR', priority: 'NORMAL' }
    })
    expect(pending.status).toBe(201)
    expect(pending.body.status).toBe('PENDING')
    const assigned = await call('POST', '/api/v1/workorders', {
      token: admin.token,
      json: {
        title: 'MAINTAINER 本人已派工单',
        equipmentId: maintEquipment.body.id,
        assigneeId: maint.user?.id,
        type: 'REPAIR',
        priority: 'NORMAL'
      }
    })
    expect(assigned.status).toBe(201)
    expect(assigned.body.status).toBe('ASSIGNED')

    setSession(maint)
    window.history.replaceState({}, '', '/workorders')
    render(App)

    const table = await screen.findByTestId('workorder-table', {}, { timeout: 8000 })
    expect(table).toHaveTextContent('MAINTAINER 待派工单')
    expect(screen.queryByTestId('create-workorder')).not.toBeInTheDocument()
    expect(screen.getByTestId('workorder-readonly')).toHaveTextContent('只读')

    const maintUser = userEvent.setup()
    const pendingRow = screen
      .getAllByTestId('workorder-row')
      .find((row) => row.textContent?.includes('MAINTAINER 待派工单'))
    expect(pendingRow).toBeTruthy()
    await maintUser.click(within(pendingRow as HTMLElement).getByTestId('workorder-detail'))
    const pendingPanel = await screen.findByTestId('workorder-detail-panel', {}, { timeout: 8000 })
    expect(pendingPanel).toHaveTextContent('待派工')
    expect(screen.queryByTestId('workorder-action-assign')).not.toBeInTheDocument()
    expect(screen.getByTestId('modal')).toHaveTextContent('MAINTAINER')

    cleanup()
    window.history.replaceState({}, '', '/workorders')
    render(App)
    await screen.findByTestId('workorder-table', {}, { timeout: 8000 })
    const assignedRow = screen
      .getAllByTestId('workorder-row')
      .find((row) => row.textContent?.includes('MAINTAINER 本人已派工单'))
    expect(assignedRow).toBeTruthy()
    await maintUser.click(within(assignedRow as HTMLElement).getByTestId('workorder-detail'))
    const assignedPanel = await screen.findByTestId('workorder-detail-panel', {}, { timeout: 8000 })
    expect(assignedPanel).toHaveTextContent('已派工')

    await maintUser.click(await screen.findByTestId('workorder-action-start'))
    await waitFor(() => expect(screen.getByTestId('workorder-transition-submit')).not.toBeDisabled(), { timeout: 8000 })
    await maintUser.click(screen.getByTestId('workorder-transition-submit'))
    await waitFor(() => expect(assignedPanel).toHaveTextContent('处理中'), { timeout: 8000 })
  })

  it('流程 6：/equipments/:id/health 合并 P0-B 告警扣分并对账 + /archive 运行档案', async () => {
    const healthEquipment = await call('POST', '/api/v1/equipments', {
      token: admin.token,
      json: { code: `${equipmentCode}-H`, name: 'P1 健康度联调泵', type: 'PUMP', orgId: '1' }
    })
    expect(healthEquipment.status).toBe(201)
    const healthEquipmentId = healthEquipment.body.id
    await createStopAlarmFor(healthEquipmentId)
    await createFaultApi('PAGE_HEALTH_FAULT', healthEquipmentId)
    window.history.replaceState({}, '', `/equipments/${healthEquipmentId}/health`)
    render(App)

    const summary = await screen.findByTestId('health-summary', {}, { timeout: 8000 })
    // STOP 告警 -20 + 故障 -30 => 50；明细必须同时包含 ALARM 与 FAULT。
    expect(summary).toHaveTextContent('50')
    expect(await screen.findByTestId('health-deduction-total')).toHaveTextContent('-50')
    expect(screen.getByTestId('health-reconcile')).toHaveTextContent('对账一致')
    const rows = screen.getAllByTestId('health-deduction-row')
    expect(rows.some((row) => row.textContent?.includes('告警'))).toBe(true)
    expect(rows.some((row) => row.textContent?.includes('故障'))).toBe(true)
    expect(await screen.findByTestId('health-history-table')).toHaveTextContent('FAULT_CREATE')

    cleanup()
    window.history.replaceState({}, '', `/equipments/${healthEquipmentId}/archive`)
    render(App)
    const archive = await screen.findByTestId('archive-list', {}, { timeout: 8000 })
    expect(archive).toHaveTextContent('故障')
    expect(archive).toHaveTextContent('P1-F-')
  })
})
