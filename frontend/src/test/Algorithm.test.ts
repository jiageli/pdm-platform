import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import Algorithm from '../views/Algorithm.svelte'
import { listEquipments } from '../api/equipments'
import { getThresholds, listPoints, putThresholds } from '../api/points'
import { listFaults } from '../api/p1'
import { setTestAuth } from './helpers'

vi.mock('../api/equipments', () => ({ listEquipments: vi.fn() }))
vi.mock('../api/points', () => ({ listPoints: vi.fn(), getThresholds: vi.fn(), putThresholds: vi.fn() }))
vi.mock('../api/p1', () => ({ listFaults: vi.fn() }))

const equipment = {
  id: '1',
  orgId: '1',
  code: 'PUMP-001',
  name: '一号泵',
  type: 'PUMP' as const,
  status: 'RUNNING' as const,
  healthStatus: 'HEALTHY' as const,
  version: 1,
  createdAt: '2026-01-01T00:00:00Z',
  updatedAt: '2026-01-01T00:00:00Z'
}

const point = {
  id: '11',
  equipmentId: '1',
  equipmentCode: 'PUMP-001',
  pointCode: 'PT-001',
  name: '轴承温度',
  sensorId: '3',
  paramCode: 'TEMP',
  unit: '℃',
  diagnosisEligible: true,
  status: 'ENABLED' as const,
  version: 1
}

const levels = [
  { level: 'WARNING' as const, direction: 'HIGH' as const, op: 'GT' as const, value: 70, valueHigh: null, durationPoints: 3, enabled: true },
  { level: 'ALARM' as const, direction: 'HIGH' as const, op: 'GT' as const, value: 80, valueHigh: null, durationPoints: 3, enabled: true },
  { level: 'CRITICAL' as const, direction: 'HIGH' as const, op: 'GT' as const, value: 90, valueHigh: null, durationPoints: 3, enabled: true },
  { level: 'STOP' as const, direction: 'HIGH' as const, op: 'GT' as const, value: 95, valueHigh: null, durationPoints: 3, enabled: true }
]

describe('算法管理', () => {
  beforeEach(() => {
    vi.mocked(listEquipments).mockResolvedValue({ items: [equipment], total: 1, page: 1, size: 200 })
    vi.mocked(listPoints).mockResolvedValue({ items: [point], total: 1, page: 1, size: 200 })
    vi.mocked(getThresholds).mockResolvedValue({ pointId: '11', version: 3, levels, updatedAt: '2026-01-02T08:00:00Z' })
    vi.mocked(putThresholds).mockResolvedValue({ pointId: '11', version: 4, levels })
    vi.mocked(listFaults).mockResolvedValue({ items: [], total: 0, page: 1, size: 10 })
  })

  it('阈值 Tab 展示四级上下限并在保存后提示已生效', async () => {
    setTestAuth({ permissions: ['threshold:read', 'threshold:write', 'equipment:read', 'point:read'] })
    const user = userEvent.setup()
    render(Algorithm)

    const table = await screen.findByTestId('algorithm-threshold-table')
    expect(table).toHaveTextContent('预警')
    expect(table).toHaveTextContent('报警')
    expect(table).toHaveTextContent('严重')
    expect(table).toHaveTextContent('停机')
    expect(table).toHaveTextContent('70')
    expect(table).toHaveTextContent('95')

    await user.click(screen.getByTestId('algorithm-save'))
    await waitFor(() => expect(putThresholds).toHaveBeenCalledWith('11', expect.objectContaining({ version: 3 })))
  })

  it('健康评估 Tab 只读展示权重，保存入口禁用', async () => {
    setTestAuth({ permissions: ['threshold:read', 'threshold:write', 'equipment:read', 'point:read'] })
    const user = userEvent.setup()
    render(Algorithm)
    await screen.findByTestId('algorithm-threshold-table')

    await user.click(screen.getByRole('tab', { name: '健康评估' }))
    expect(screen.getByText('健康扣分权重')).toBeInTheDocument()
    expect(screen.getByText('-30')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '保存配置' })).toBeDisabled()
  })

  it('只读角色不渲染保存按钮', async () => {
    setTestAuth({ permissions: ['threshold:read', 'equipment:read', 'point:read'] })
    render(Algorithm)
    await screen.findByTestId('algorithm-threshold-table')
    expect(screen.queryByTestId('algorithm-save')).not.toBeInTheDocument()
    expect(screen.getByText('只读')).toBeInTheDocument()
  })
})
