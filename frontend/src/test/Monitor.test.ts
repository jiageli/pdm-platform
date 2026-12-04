import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import Monitor from '../views/Monitor.svelte'
import { getMonitorOverview, listMonitorDevices } from '../api/monitor'
import type { MonitorDevice, MonitorDevicePage, MonitorOverview } from '../api/types'
import { setTestAuth } from './helpers'

vi.mock('../api/monitor', () => ({
  getMonitorOverview: vi.fn(),
  listMonitorDevices: vi.fn(),
  getMonitorDevice: vi.fn()
}))

const overview: MonitorOverview = {
  generatedAt: '2026-01-02T08:00:00Z',
  deviceTotal: 2,
  onlineCount: 1,
  offlineCount: 1,
  openAlarmCount: 1,
  criticalAlarmCount: 0,
  healthAvg: 78,
  pointsTotal: 2
}

const onlineDevice: MonitorDevice = {
  id: '1',
  code: 'PUMP-001',
  name: '一号泵',
  orgId: '2',
  status: 'RUNNING',
  healthScore: 90,
  healthStatus: 'HEALTHY',
  online: true,
  lastSeenAt: '2026-01-02T08:00:00Z',
  alarmFlag: true,
  highestAlarmLevel: 'WARNING',
  openAlarmCount: 1,
  condition: '20HZ',
  speedHz: 20,
  diagnosisEligible: true,
  updatedAt: '2026-01-02T08:00:00Z'
}

const offlineDevice: MonitorDevice = {
  id: '2',
  code: 'MOTOR-002',
  name: '二号电机',
  orgId: '2',
  status: 'RUNNING',
  healthScore: 66,
  healthStatus: 'FAULT',
  online: false,
  lastSeenAt: '2026-01-01T00:00:00Z',
  alarmFlag: false,
  highestAlarmLevel: null,
  openAlarmCount: 0,
  condition: 'UNKNOWN',
  speedHz: null,
  diagnosisEligible: false,
  updatedAt: '2026-01-01T00:00:00Z'
}

function page(): MonitorDevicePage {
  return { items: [onlineDevice, offlineDevice], total: 2, page: 1, size: 20 }
}

describe('在线监测列表', () => {
  beforeEach(() => {
    setTestAuth({ permissions: ['monitor:read', 'alarm:read', 'equipment:read'] })
    vi.mocked(getMonitorOverview).mockReset()
    vi.mocked(listMonitorDevices).mockReset()
    vi.mocked(getMonitorOverview).mockResolvedValue(overview)
    vi.mocked(listMonitorDevices).mockResolvedValue(page())
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('渲染概览、在线/离线设备、健康分与告警标识', async () => {
    render(Monitor)

    expect(await screen.findByTestId('monitor-table')).toBeInTheDocument()
    expect(screen.getByTestId('monitor-overview')).toHaveTextContent('设备总数')
    expect(screen.getByTestId('monitor-overview')).toHaveTextContent('78.0')
    const rows = screen.getAllByTestId('monitor-row')
    expect(rows).toHaveLength(2)
    expect(within(rows[0]).getByText('PUMP-001')).toBeInTheDocument()
    expect(within(rows[0]).getByTestId('health-score')).toHaveTextContent('90')
    expect(within(rows[0]).getByTestId('alarm-flag')).toHaveTextContent('预警')
    expect(within(rows[1]).getByText('离线')).toBeInTheDocument()
    expect(rows[1]).toHaveClass('row-offline')
  })

  it('离线筛选提交服务端过滤并回到第 1 页', async () => {
    const user = userEvent.setup()
    render(Monitor)
    await screen.findByTestId('monitor-table')

    await user.selectOptions(screen.getByLabelText('在线状态'), 'false')
    await user.click(screen.getByText('查询'))

    await waitFor(() =>
      expect(listMonitorDevices).toHaveBeenLastCalledWith(expect.objectContaining({ online: false, page: 1 }))
    )
  })

  it('挂载后按 3 s 间隔轮询 /monitor/*', async () => {
    const spy = vi.spyOn(globalThis, 'setInterval')
    render(Monitor)
    await screen.findByTestId('monitor-table')
    expect(spy).toHaveBeenCalledWith(expect.any(Function), 3000)
    spy.mockRestore()
  })

  it('列表接口失败展示可重试错误态', async () => {
    vi.mocked(listMonitorDevices).mockRejectedValueOnce(new Error('network down'))
    render(Monitor)
    expect(await screen.findByTestId('error-state')).toHaveTextContent('network down')
  })
})
