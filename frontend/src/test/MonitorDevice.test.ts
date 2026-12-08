import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, within } from '@testing-library/svelte'
import MonitorDevice from '../views/MonitorDevice.svelte'
import { getIntegrationStatus, getModelStatus } from '../api/integration'
import { getMonitorDevice } from '../api/monitor'
import { listQualityEvents } from '../api/telemetry'
import type { ModelStatus, MonitorDevice as MonitorDeviceModel } from '../api/types'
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

vi.mock('../api/telemetry', () => ({
  getSeries: vi.fn(),
  getDeviceSeries: vi.fn(),
  getLatestValues: vi.fn(),
  listQualityEvents: vi.fn(),
  createDeviceToken: vi.fn(),
  revokeDeviceToken: vi.fn(),
  ingestTelemetry: vi.fn(),
  sendHeartbeat: vi.fn()
}))

const modelClosed: ModelStatus = {
  mode: 'stub',
  circuit: 'CLOSED',
  consecutiveFailures: 0,
  lastProbeAt: '2026-01-01T00:00:00Z',
  lastSuccessAt: '2026-01-01T00:00:00Z',
  modelVersion: 'rules-stub-v1',
  mock: true,
  mockVersion: 'mock-model-v1'
}

const device: MonitorDeviceModel = {
  id: '2',
  code: 'MOTOR-002',
  name: '二号电机',
  orgId: '2',
  status: 'RUNNING',
  healthScore: 66,
  healthStatus: 'FAULT',
  online: false,
  lastSeenAt: '2026-01-01T00:00:00Z',
  alarmFlag: true,
  highestAlarmLevel: 'ALARM',
  openAlarmCount: 1,
  condition: 'UNKNOWN',
  speedHz: null,
  diagnosisEligible: false,
  updatedAt: '2026-01-01T00:00:00Z',
  points: [
    {
      pointId: '10',
      pointCode: 'VIB-10',
      paramCode: 'VIB',
      unit: 'mm/s',
      value: null,
      ts: '2026-01-01T00:00:00Z',
      online: false,
      alarmFlag: true,
      lastSeenAt: '2026-01-01T00:00:00Z'
    }
  ]
}

describe('设备监测详情', () => {
  beforeEach(() => {
    setTestAuth({ permissions: ['monitor:read', 'telemetry:read', 'alarm:read', 'point:read'] })
    vi.mocked(getMonitorDevice).mockReset()
    vi.mocked(listQualityEvents).mockReset()
    vi.mocked(getModelStatus).mockReset()
    vi.mocked(getIntegrationStatus).mockReset()
    vi.mocked(getMonitorDevice).mockResolvedValue(device)
    vi.mocked(getModelStatus).mockResolvedValue(modelClosed)
    vi.mocked(listQualityEvents).mockResolvedValue({
      items: [
        {
          id: '1',
          deviceId: '2',
          pointId: '10',
          type: 'OFFLINE',
          ts: '2026-01-01T00:01:00Z',
          detail: { lastSeenAt: '2026-01-01T00:00:00Z' },
          requestId: 'req-q-1',
          createdAt: '2026-01-01T00:01:00Z'
        }
      ],
      total: 1,
      page: 1,
      size: 20
    })
  })

  it('离线设备提示 + 测点置灰 + 最后更新时间', async () => {
    render(MonitorDevice, { props: { id: '2' } })

    expect(await screen.findByTestId('offline-banner')).toHaveTextContent('60 s 无有效数据')
    expect(screen.getByTestId('device-online')).toHaveTextContent('离线')
    const row = screen.getByTestId('monitor-point-row')
    expect(row).toHaveClass('row-offline')
    expect(within(row).getByText('—（已置灰）')).toBeInTheDocument()
    expect(screen.getByTestId('quality-table')).toHaveTextContent('离线')
    expect(screen.getByTestId('quality-table')).not.toHaveTextContent('req-q-1')
  })

  it('监测详情同样展示全员可见的模型熔断 banner', async () => {
    setTestAuth({ roles: ['VIEWER'], permissions: ['monitor:read'] })
    vi.mocked(getModelStatus).mockResolvedValue({ ...modelClosed, circuit: 'HALF_OPEN', consecutiveFailures: 3 })
    render(MonitorDevice, { props: { id: '2' } })

    const banner = await screen.findByTestId('model-circuit-banner')
    expect(banner).toHaveTextContent('恢复探测')
    expect(banner).toHaveTextContent('正在自动探测')
    expect(banner).not.toHaveTextContent('HALF_OPEN')
  })
})
