import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, within } from '@testing-library/svelte'
import MonitorDevice from '../views/MonitorDevice.svelte'
import { getMonitorDevice } from '../api/monitor'
import { listQualityEvents } from '../api/telemetry'
import type { MonitorDevice as MonitorDeviceModel } from '../api/types'
import { setTestAuth } from './helpers'

vi.mock('../api/monitor', () => ({
  getMonitorOverview: vi.fn(),
  listMonitorDevices: vi.fn(),
  getMonitorDevice: vi.fn()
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
    vi.mocked(getMonitorDevice).mockResolvedValue(device)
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
    expect(screen.getByTestId('quality-table')).toHaveTextContent('req-q-1')
  })
})
