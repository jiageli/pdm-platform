import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, within } from '@testing-library/svelte'
import Dashboard from '../views/Dashboard.svelte'
import { getMonitorOverview } from '../api/monitor'
import { getHealth, getStatsOverview } from '../api/stats'
import { setTestAuth } from './helpers'

vi.mock('../api/stats', () => ({
  getStatsOverview: vi.fn(),
  getHealth: vi.fn()
}))

vi.mock('../api/monitor', () => ({
  getMonitorOverview: vi.fn(),
  listMonitorDevices: vi.fn(),
  getMonitorDevice: vi.fn()
}))

describe('运行总览', () => {
  beforeEach(() => {
    vi.mocked(getStatsOverview).mockResolvedValue({
      configuredSensors: 3,
      parameterTotal: 12,
      modelTotal: 4
    })
    vi.mocked(getMonitorOverview).mockReset()
    vi.mocked(getHealth).mockResolvedValue({
      status: 'UP',
      service: 'pdm-backend',
      phase: 'P0-A',
      time: '2026-01-02T08:00:00Z',
      components: { db: 'UP', redis: 'MEMORY' }
    })
  })

  it('P0-B：展示在线/告警/健康均值卡片', async () => {
    setTestAuth({ permissions: ['stats:read', 'monitor:read', 'alarm:read'] })
    vi.mocked(getMonitorOverview).mockResolvedValue({
      generatedAt: '2026-01-02T08:00:00Z',
      deviceTotal: 5,
      onlineCount: 4,
      offlineCount: 1,
      openAlarmCount: 2,
      criticalAlarmCount: 1,
      healthAvg: 78.5,
      pointsTotal: 12
    })
    render(Dashboard)

    const cards = await screen.findByTestId('dashboard-monitor-cards')
    expect(cards).toHaveTextContent('设备总数')
    expect(cards).toHaveTextContent('OPEN 告警')
    expect(cards).toHaveTextContent('78.5')
    expect(cards).toHaveTextContent('告警中')
    expect(screen.getByTestId('trend-empty')).toBeInTheDocument()
  })

  it('展示 FR-33 三项统计与健康组件状态（MEMORY 不冒充 UP）', async () => {
    setTestAuth({ permissions: ['stats:read', 'equipment:read', 'parameter:read', 'sensor:read'] })
    render(Dashboard)

    const stats = await screen.findByTestId('dashboard-stats')
    expect(within(stats).getByText('已配置传感器')).toBeInTheDocument()
    expect(within(stats).getByText('3')).toBeInTheDocument()
    expect(within(stats).getByText('12')).toBeInTheDocument()
    expect(within(stats).getByText('4')).toBeInTheDocument()
    expect(screen.queryByTestId('dashboard-monitor-cards')).not.toBeInTheDocument()

    expect(await screen.findByText('MEMORY')).toBeInTheDocument()
    expect(screen.getByText(/健康响应必须显示 MEMORY 而不是 UP/)).toBeInTheDocument()
    expect(screen.getByTestId('trend-empty')).toBeInTheDocument()
  })
})
