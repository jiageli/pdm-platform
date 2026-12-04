import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/svelte'
import Dashboard from '../views/Dashboard.svelte'
import { getHealth, getStatsOverview } from '../api/stats'
import { setTestAuth } from './helpers'

vi.mock('../api/stats', () => ({
  getStatsOverview: vi.fn(),
  getHealth: vi.fn()
}))

describe('运行总览', () => {
  beforeEach(() => {
    vi.mocked(getStatsOverview).mockResolvedValue({
      configuredSensors: 3,
      parameterTotal: 12,
      modelTotal: 4
    })
    vi.mocked(getHealth).mockResolvedValue({
      status: 'UP',
      service: 'pdm-backend',
      phase: 'P0-A',
      time: '2026-01-02T08:00:00Z',
      components: { db: 'UP', redis: 'MEMORY' }
    })
  })

  it('展示 FR-33 三项统计与健康组件状态（MEMORY 不冒充 UP）', async () => {
    setTestAuth({ permissions: ['stats:read', 'equipment:read', 'parameter:read', 'sensor:read'] })
    render(Dashboard)

    expect(await screen.findByText('已配置传感器')).toBeInTheDocument()
    expect(screen.getByText('3')).toBeInTheDocument()
    expect(screen.getByText('12')).toBeInTheDocument()
    expect(screen.getByText('4')).toBeInTheDocument()
    expect(screen.queryByText('设备总数')).not.toBeInTheDocument()

    expect(await screen.findByText('MEMORY')).toBeInTheDocument()
    expect(screen.getByText(/健康响应必须显示 MEMORY 而不是 UP/)).toBeInTheDocument()
    expect(screen.getByTestId('trend-empty')).toBeInTheDocument()
  })
})
