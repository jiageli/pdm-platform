import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import Monitor from '../views/Monitor.svelte'
import { getIntegrationStatus, getModelStatus } from '../api/integration'
import { getMonitorOverview, listMonitorDevices } from '../api/monitor'
import type { ModelStatus, MonitorDevice, MonitorDevicePage, MonitorOverview } from '../api/types'
import { setTestAuth } from './helpers'

vi.mock('../api/monitor', () => ({
  getMonitorOverview: vi.fn(),
  listMonitorDevices: vi.fn(),
  getMonitorDevice: vi.fn()
}))

vi.mock('../api/integration', () => ({
  getModelStatus: vi.fn(),
  getIntegrationStatus: vi.fn(),
  probeModel: vi.fn(),
  compensateAdvice: vi.fn(),
  getVersion: vi.fn(),
  getMenus: vi.fn()
}))

const modelClosed: ModelStatus = {
  mode: 'stub',
  circuit: 'CLOSED',
  consecutiveFailures: 0,
  lastProbeAt: '2026-01-02T08:00:00Z',
  lastSuccessAt: '2026-01-02T08:00:00Z',
  modelVersion: 'rules-stub-v1',
  mock: true,
  mockVersion: 'mock-model-v1'
}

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
    vi.mocked(getModelStatus).mockReset()
    vi.mocked(getIntegrationStatus).mockReset()
    vi.mocked(getMonitorOverview).mockResolvedValue(overview)
    vi.mocked(listMonitorDevices).mockResolvedValue(page())
    vi.mocked(getModelStatus).mockResolvedValue(modelClosed)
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

  it('模型熔断时监测页对 VIEWER 也展示中文 banner', async () => {
    setTestAuth({ roles: ['VIEWER'], permissions: ['monitor:read'] })
    vi.mocked(getModelStatus).mockResolvedValue({
      ...modelClosed,
      circuit: 'OPEN',
      consecutiveFailures: 3
    })
    render(Monitor)

    const banner = await screen.findByTestId('model-circuit-banner')
    expect(banner).toHaveTextContent('熔断中')
    expect(banner).toHaveTextContent('任务保留待处理')
    expect(banner).not.toHaveTextContent('OPEN')
    expect(banner).not.toHaveTextContent('mock')
    // VIEWER 无 integration:read，banner 不展示跳转按钮，但熔断提示本身必须可见。
    expect(screen.queryByTestId('model-circuit-detail')).not.toBeInTheDocument()
  })

  it('列表接口失败展示可重试错误态', async () => {
    vi.mocked(listMonitorDevices).mockRejectedValueOnce(new Error('network down'))
    render(Monitor)
    expect(await screen.findByTestId('error-state')).toHaveTextContent('network down')
  })
})
