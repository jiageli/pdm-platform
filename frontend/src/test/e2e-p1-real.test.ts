// 真实后端 P1 页面 E2E：仅当设置 PDM_E2E_BASE_URL + PDM_SEED_PASSWORD 时执行。
// 目标：在真实 MySQL 8 + Redis 7 + backend + ai 栈上跑通故障/隐患/工单、知识库、
// 问答三条 P1 页面流程，并覆盖 openapi 与后端 Severity 枚举差异的兼容层。
// mock 结果由 pages-p1-mock.test.ts 单独覆盖，二者不混用。
import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest'
import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import App from '../App.svelte'
import { api, clearToken, setApiBaseURL } from '../api/client'
import { clearSession, setSession } from '../stores/auth'
import { clearNotifications } from '../stores/notifications'
import type { Session } from '../api/types'

const baseURL = (process.env.PDM_E2E_BASE_URL || '').replace(/\/$/, '')
const seedPassword = process.env.PDM_SEED_PASSWORD || ''
const enabled = Boolean(baseURL && seedPassword)
const suffix = `${Date.now().toString(36).toUpperCase()}-${Math.random().toString(36).slice(2, 6).toUpperCase()}`
const equipmentCode = `P1-E2E-${suffix}`
const kbCode = `P1E2E${suffix.replace(/-/g, '')}`
const docSource = `KB-P1E2E-${suffix}`
const docTitle = `P1 真实栈联调文档 ${suffix}`
const docToken = `联调唯一词${suffix.replace(/-/g, '')}`
const docContent = `${docToken} 轴承温度高时先停机确认，再检查润滑与冷却。`

let admin: Session | null = null
let equipmentId = ''
let kbId = ''

async function raw<T>(path: string, init: RequestInit = {}): Promise<T> {
  const response = await fetch(`${baseURL}${path}`, init)
  const text = await response.text()
  const body = text ? (JSON.parse(text) as T) : ({} as T)
  if (!response.ok) throw new Error(`E2E ${init.method || 'GET'} ${path} HTTP ${response.status}`)
  return body
}

function authHeaders(token: string, json = false): Record<string, string> {
  return {
    Authorization: `Bearer ${token}`,
    ...(json ? { 'Content-Type': 'application/json' } : {})
  }
}

describe.skipIf(!enabled)('真实后端 P1 页面 E2E（PDM_E2E_BASE_URL）', () => {
  beforeAll(async () => {
    setApiBaseURL(baseURL)
    api.defaults.adapter = 'fetch'
    admin = await raw<Session>('/api/v1/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username: 'admin', password: seedPassword })
    })
    const equipment = await raw<{ id: string }>('/api/v1/equipments', {
      method: 'POST',
      headers: authHeaders(admin.token, true),
      body: JSON.stringify({ code: equipmentCode, name: 'P1 真实栈 E2E 泵', type: 'PUMP', orgId: '1' })
    })
    equipmentId = equipment.id
  })

  afterAll(async () => {
    if (admin) {
      if (kbId) {
        await fetch(`${baseURL}/api/v1/knowledge-bases/${kbId}`, {
          method: 'DELETE',
          headers: authHeaders(admin.token)
        }).catch(() => undefined)
      }
      if (equipmentId) {
        await fetch(`${baseURL}/api/v1/equipments/${equipmentId}`, {
          method: 'DELETE',
          headers: authHeaders(admin.token)
        }).catch(() => undefined)
      }
    }
    clearSession()
    clearToken()
  })

  beforeEach(() => {
    setApiBaseURL(baseURL)
    api.defaults.adapter = 'fetch'
    clearSession()
    clearToken()
    clearNotifications()
    window.history.replaceState({}, '', '/')
    if (!admin) throw new Error('E2E admin session 未初始化')
    setSession(admin)
  })

  it(
    '流程 A：/faults 人工上报（默认等级）→ 确认 → 处理中 → 关闭',
    async () => {
      const user = userEvent.setup()
      window.history.replaceState({}, '', '/faults')
      render(App)

      await screen.findByTestId('fault-table', {}, { timeout: 10000 })
      await user.click(screen.getByTestId('create-fault'))
      const modal = await screen.findByTestId('modal', {}, { timeout: 10000 })
      const select = within(modal).getByLabelText(/设备/) as HTMLSelectElement
      await waitFor(() => expect(within(select).getAllByRole('option').length).toBeGreaterThan(1), { timeout: 10000 })
      await user.selectOptions(select, equipmentId)
      await user.type(within(modal).getByLabelText(/故障编码/), `P1_E2E_${suffix}`)
      await user.type(within(modal).getByLabelText(/故障名称/), 'P1 真实栈轴承过热')
      await user.type(within(modal).getByLabelText(/描述/), '真实后端页面 E2E')
      await user.click(screen.getByTestId('fault-submit'))

      const panel = await screen.findByTestId('fault-detail-panel', {}, { timeout: 10000 })
      expect(panel).toHaveTextContent('P1 真实栈轴承过热')
      expect(panel).toHaveTextContent('已记录')
      // openapi=MINOR，后端实际=MEDIUM；页面展示统一回 openapi 标签「一般」。
      expect(panel).toHaveTextContent('一般')
      expect(screen.queryByTestId('fault-close')).not.toBeInTheDocument()

      await user.click(screen.getByTestId('fault-confirm'))
      await waitFor(() => expect(panel).toHaveTextContent('已确认'), { timeout: 10000 })
      await waitFor(() => expect(screen.getByTestId('fault-handle')).not.toBeDisabled(), { timeout: 10000 })
      await user.click(screen.getByTestId('fault-handle'))
      await waitFor(() => expect(panel).toHaveTextContent('处理中'), { timeout: 10000 })
      await waitFor(() => expect(screen.getByTestId('fault-close')).not.toBeDisabled(), { timeout: 10000 })
      await user.type(screen.getByLabelText(/关闭说明/), '真实栈更换轴承并复测')
      await user.click(screen.getByTestId('fault-close'))
      await waitFor(() => expect(panel).toHaveTextContent('已关闭'), { timeout: 10000 })
    },
    30_000
  )

  it(
    '流程 B：/knowledge 新建 KB → 新增文档 → Top5 命中 → 软删后不可检索',
    async () => {
      const user = userEvent.setup()
      window.history.replaceState({}, '', '/knowledge')
      render(App)

      await screen.findByTestId('kb-list', {}, { timeout: 10000 })
      await user.click(screen.getByTestId('create-kb'))
      await user.type(await screen.findByLabelText(/^code/), kbCode)
      await user.type(screen.getByLabelText(/名称/), `P1 真实栈知识库 ${suffix}`)
      await user.click(screen.getByTestId('kb-submit'))
      await waitFor(() => expect(screen.queryByTestId('modal')).not.toBeInTheDocument(), { timeout: 10000 })

      const kbList = await screen.findByTestId('kb-list', {}, { timeout: 10000 })
      await waitFor(() => expect(within(kbList).getByText(kbCode)).toBeInTheDocument(), { timeout: 10000 })
      await user.click(await screen.findByTestId('create-doc', {}, { timeout: 10000 }))
      const docModal = await screen.findByTestId('modal', {}, { timeout: 10000 })
      await user.type(within(docModal).getByLabelText(/sourceId/), docSource)
      await user.type(within(docModal).getByLabelText(/标题/), docTitle)
      await user.type(within(docModal).getByLabelText(/正文/), docContent)
      await user.click(screen.getByTestId('doc-submit'))

      const table = await screen.findByTestId('kb-doc-table', {}, { timeout: 10000 })
      expect(table).toHaveTextContent(docSource)

      const search = screen.getByTestId('kb-search-input')
      await user.clear(search)
      await user.type(search, docToken)
      await user.click(screen.getByTestId('kb-search-submit'))
      const result = await screen.findByTestId('kb-search-result', {}, { timeout: 10000 })
      expect(result).toHaveTextContent(docSource)

      await user.click(screen.getByTestId('delete-doc'))
      await user.click(await screen.findByTestId('confirm-action'))
      await waitFor(() => expect(screen.queryByTestId('kb-doc-table')).not.toBeInTheDocument(), { timeout: 10000 })

      await user.click(screen.getByTestId('kb-search-submit'))
      await waitFor(() => expect(screen.getByTestId('kb-search-result')).toHaveTextContent('命中 0 条'), {
        timeout: 10000
      })
      expect(screen.getByText('知识库无命中')).toBeInTheDocument()
    },
    40_000
  )

  it(
    '流程 C：/ai/qa 新建会话提问 → 正文/引用状态可见 → 反馈',
    async () => {
      const user = userEvent.setup()
      window.history.replaceState({}, '', '/ai/qa')
      render(App)

      const questions = await screen.findByTestId('qa-question', {}, { timeout: 10000 })
      await user.click(screen.getByTestId('qa-new-session'))
      // newSession 是异步的：等 toast 确认新会话已选中，避免提问落进其它会话。
      await screen.findByText(/会话 #\d+ 已创建/, {}, { timeout: 10000 })
      await waitFor(() => expect(screen.queryByTestId('qa-error')).not.toBeInTheDocument(), { timeout: 10000 })
      await user.type(questions, '轴承温度高怎么处理')
      await user.click(screen.getByTestId('qa-submit'))

      await waitFor(() => expect(screen.getAllByTestId('qa-message')).toHaveLength(2), { timeout: 30_000 })
      expect(screen.queryByTestId('qa-error')).not.toBeInTheDocument()
      const messages = screen.getByTestId('qa-messages')
      expect(messages).toHaveTextContent('轴承温度高怎么处理')
      // 有引用时展示 citation chip；无引用时必须显式标「通用建议」，不能伪装知识库引用。
      const chips = screen.queryAllByTestId('citation-chip')
      if (chips.length === 0) expect(screen.getAllByTestId('citation-empty')[0]).toHaveTextContent('通用建议')

      await user.click(screen.getByTestId('qa-feedback-helpful'))
      await waitFor(() => expect(screen.getByTestId('qa-feedback-helpful')).toHaveTextContent('已赞'), { timeout: 10000 })
    },
    45_000
  )
})
