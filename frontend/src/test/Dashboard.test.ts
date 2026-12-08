import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import Dashboard from '../views/Dashboard.svelte'
import { listAlarms } from '../api/alarms'
import { getMonitorOverview, listMonitorDevices } from '../api/monitor'
import { getHealthTrend, getStatsOverview } from '../api/stats'
import { setTestAuth } from './helpers'

vi.mock('../api/stats', () => ({
  getStatsOverview: vi.fn(),
  getHealth: vi.fn(),
  getHealthTrend: vi.fn()
}))

vi.mock('../api/monitor', () => ({
  getMonitorOverview: vi.fn(),
  listMonitorDevices: vi.fn(),
  getMonitorDevice: vi.fn()
}))

vi.mock('../api/alarms', () => ({
  listAlarms: vi.fn()
}))

const trend = {
  range: '24h' as const,
  bucket: '1h',
  generatedAt: '2026-01-02T08:00:00Z',
  hasData: true,
  points: Array.from({ length: 24 }, (_, index) => ({
    ts: new Date(Date.UTC(2026, 0, 1, 9 + index)).toISOString(),
    score: index < 8 ? 95 : index < 16 ? 78 : 92,
    samples: 2,
    delta: 0
  })),
  summary: {
    avgScore: 88.4,
    minScore: 78,
    maxScore: 95,
    change: -3,
    sampleCount: 48,
    equipmentCount: 5
  }
}

describe('运行总览', () => {
  beforeEach(() => {
    vi.mocked(getStatsOverview).mockResolvedValue({
      configuredSensors: 3,
      parameterTotal: 12,
      modelTotal: 4
    })
    vi.mocked(getMonitorOverview).mockReset()
    vi.mocked(getHealthTrend).mockReset()
    vi.mocked(listAlarms).mockReset()
    vi.mocked(listMonitorDevices).mockReset()
    vi.mocked(getHealthTrend).mockResolvedValue(trend)
    vi.mocked(listAlarms).mockResolvedValue({ items: [], total: 0, page: 1, size: 200 })
    vi.mocked(listMonitorDevices).mockResolvedValue({ items: [], total: 0, page: 1, size: 200 })
  })

  it('展示在线/告警/健康均值卡片与历史趋势', async () => {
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
    expect(cards).toHaveTextContent('待处理告警')
    expect(cards).toHaveTextContent('78.5')
    expect(cards).toHaveTextContent('需关注')
    expect((await screen.findAllByTestId('chart-panel')).length).toBeGreaterThanOrEqual(3)
    expect(screen.getAllByText(/健康度趋势/).length).toBeGreaterThan(0)
    expect(screen.getByText(/近 24 小时健康均值/)).toBeInTheDocument()
  })

  it('无历史数据时图表显示「暂无历史数据」，服务健康技术信息不再出现在总览', async () => {
    setTestAuth({ permissions: ['stats:read', 'equipment:read', 'parameter:read', 'sensor:read'] })
    vi.mocked(getHealthTrend).mockResolvedValue({
      ...trend,
      hasData: false,
      points: [],
      summary: { avgScore: 0, minScore: 0, maxScore: 0, change: 0, sampleCount: 0, equipmentCount: 0 }
    })
    render(Dashboard)

    const stats = await screen.findByTestId('dashboard-stats')
    expect(within(stats).getByText('已配置传感器')).toBeInTheDocument()
    expect(within(stats).getByText('3')).toBeInTheDocument()
    expect(within(stats).getByText('12')).toBeInTheDocument()
    expect(within(stats).getByText('4')).toBeInTheDocument()
    expect(screen.queryByTestId('dashboard-monitor-cards')).not.toBeInTheDocument()
    expect(screen.queryByText('MEMORY')).not.toBeInTheDocument()
    expect(screen.getAllByText('暂无历史数据').length).toBeGreaterThan(0)
  })

  it('健康趋势支持 2 小时实时与 24 小时聚合切换', async () => {
    const user = userEvent.setup()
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

    await screen.findByTestId('dashboard-monitor-cards')
    await waitFor(() => expect(getHealthTrend).toHaveBeenCalledWith('24h'))
    const twoHour = screen.getByTestId('health-range-2h')
    expect(twoHour).toHaveAttribute('aria-pressed', 'false')
    await user.click(twoHour)
    await waitFor(() => expect(getHealthTrend).toHaveBeenCalledWith('2h'))
    expect(twoHour).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByTestId('health-range-24h')).toHaveAttribute('aria-pressed', 'false')
  })
})
