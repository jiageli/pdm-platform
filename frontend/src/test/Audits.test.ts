import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import Audits from '../views/Audits.svelte'
import { getAudit, listAudits } from '../api/audits'
import { setTestAuth } from './helpers'

vi.mock('../api/audits', () => ({
  listAudits: vi.fn(),
  getAudit: vi.fn()
}))

const row = {
  id: '7',
  actorId: '1',
  actorName: '平台管理员',
  action: 'THRESHOLD_UPDATE',
  targetType: 'threshold' as const,
  targetId: '10',
  before: {
    levels: [{ level: 'WARNING', value: 70 }]
  },
  after: {
    levels: [{ level: 'WARNING', value: 75 }]
  },
  ip: '127.0.0.1',
  requestId: 'req-audit-7',
  userAgent: 'vitest',
  createdAt: '2026-01-02T08:00:00Z'
}

describe('审计日志页面', () => {
  beforeEach(() => {
    vi.mocked(listAudits).mockResolvedValue({ items: [row], total: 1, page: 1, size: 20 })
    vi.mocked(getAudit).mockResolvedValue(row)
  })

  it('渲染中文操作/对象/操作人/IP，并可按条件查询', async () => {
    setTestAuth({ roles: ['ADMIN'], permissions: ['*'] })
    const user = userEvent.setup()
    render(Audits)

    expect(await screen.findByText('更新阈值')).toBeInTheDocument()
    expect(screen.getByText('平台管理员')).toBeInTheDocument()
    expect(screen.getByText('127.0.0.1')).toBeInTheDocument()
    expect(within(screen.getByTestId('audit-row')).getByText('阈值')).toBeInTheDocument()
    expect(screen.queryByText('THRESHOLD_UPDATE')).not.toBeInTheDocument()

    await user.type(screen.getByLabelText('操作'), 'THRESHOLD_UPDATE')
    await user.click(screen.getByRole('button', { name: '查询' }))
    expect(vi.mocked(listAudits)).toHaveBeenLastCalledWith(
      expect.objectContaining({ action: 'THRESHOLD_UPDATE', page: 1 })
    )
  })

  it('打开详情展示前后值 diff 与追踪编号', async () => {
    setTestAuth({ roles: ['ADMIN'], permissions: ['*'] })
    const user = userEvent.setup()
    render(Audits)

    await screen.findByText('更新阈值')
    await user.click(screen.getByRole('button', { name: '查看' }))

    expect(await screen.findByTestId('audit-diff')).toBeInTheDocument()
    expect(screen.getByTestId('diff-before')).toHaveTextContent('70')
    expect(screen.getByTestId('diff-after')).toHaveTextContent('75')
    expect(vi.mocked(getAudit)).toHaveBeenCalledWith('7')
  })

  it('对象类型覆盖全部 17 类且以中文展示', async () => {
    setTestAuth({ roles: ['ADMIN'], permissions: ['*'] })
    render(Audits)
    await screen.findByText('更新阈值')

    const select = screen.getByLabelText('对象类型')
    const expected = [
      '设备', '参数', '传感器', '测点', '阈值', '批量导入',
      '故障', '隐患', '工单', '智能诊断', '智能建议',
      '问答会话', '问答消息', '知识库', '知识文档',
      '告警', '设备令牌'
    ]
    for (const target of expected) {
      expect(within(select).getByRole('option', { name: target })).toBeInTheDocument()
    }
    expect(within(select).getAllByRole('option')).toHaveLength(expected.length + 1)
  })
})
