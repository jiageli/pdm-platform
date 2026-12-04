import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/svelte'
import Thresholds from '../views/Thresholds.svelte'
import { getPoint, getThresholds } from '../api/points'
import { setTestAuth } from './helpers'

vi.mock('../api/points', () => ({
  getPoint: vi.fn(),
  getThresholds: vi.fn(),
  putThresholds: vi.fn(),
  listPoints: vi.fn(),
  createPoint: vi.fn(),
  updatePoint: vi.fn(),
  deletePoint: vi.fn()
}))

const point = {
  id: '10',
  equipmentId: '1',
  equipmentCode: 'PUMP-2026-0001',
  pointCode: 'PT-VIB-X',
  name: 'X 向振动',
  sensorId: '3',
  sensorSn: 'SN-VIB-001',
  paramCode: 'VIB_X',
  unit: 'mm/s',
  speedHz: null,
  diagnosisEligible: false,
  status: 'ENABLED' as const,
  version: 1
}

describe('四级阈值页面', () => {
  beforeEach(() => {
    vi.mocked(getPoint).mockResolvedValue(point)
    vi.mocked(getThresholds).mockResolvedValue({
      pointId: '10',
      version: 1,
      levels: []
    })
  })

  it('未配置时载入默认四级并提示待保存，趋势图保持空态', async () => {
    setTestAuth({ permissions: ['threshold:read', 'threshold:write', 'point:read'] })
    render(Thresholds, { props: { id: '10' } })

    expect(await screen.findByTestId('threshold-editor')).toBeInTheDocument()
    expect(screen.getByText('默认值待保存')).toBeInTheDocument()
    expect(screen.getAllByRole('spinbutton')).toHaveLength(12)
    expect(screen.getByTestId('trend-empty')).toBeInTheDocument()
    expect(screen.getByText('阈值线已就绪：4 级')).toBeInTheDocument()
    expect(screen.getByText('PT-VIB-X')).toBeInTheDocument()
  })

  it('只读角色不渲染保存按钮，编辑器标记 readonly', async () => {
    setTestAuth({ permissions: ['threshold:read'] })
    render(Thresholds, { props: { id: '10' } })

    await screen.findByTestId('threshold-editor')
    expect(screen.queryByTestId('threshold-save')).not.toBeInTheDocument()
    expect(screen.getByLabelText('阈值方向')).toBeDisabled()
    expect(screen.getByText('当前角色只读；按钮已按 threshold:write 权限隐藏。')).toBeInTheDocument()
  })
})
