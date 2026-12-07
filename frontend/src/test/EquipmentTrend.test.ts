import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import EquipmentDetail from '../views/EquipmentDetail.svelte'
import { getEquipment } from '../api/equipments'
import { getThresholds, listPoints } from '../api/points'
import { createDeviceToken, getLatestValues, getSeries } from '../api/telemetry'
import type { Equipment, Point, SeriesResponse, Threshold } from '../api/types'
import { setTestAuth } from './helpers'

vi.mock('echarts', () => ({
  init: vi.fn(() => ({ setOption: vi.fn(), resize: vi.fn(), dispose: vi.fn() }))
}))

vi.mock('../api/equipments', () => ({
  getEquipment: vi.fn(),
  deleteEquipment: vi.fn(),
  restoreEquipment: vi.fn()
}))

vi.mock('../api/points', () => ({
  listPoints: vi.fn(),
  getThresholds: vi.fn()
}))

vi.mock('../api/telemetry', () => ({
  createDeviceToken: vi.fn(),
  getLatestValues: vi.fn(),
  getSeries: vi.fn(),
  revokeDeviceToken: vi.fn()
}))

const equipment: Equipment = {
  id: '1',
  orgId: '2',
  orgName: '华东工厂',
  code: 'PUMP-001',
  name: '一号泵',
  type: 'PUMP',
  status: 'RUNNING',
  healthStatus: 'HEALTHY',
  version: 1,
  createdAt: '2026-01-01T00:00:00Z',
  updatedAt: '2026-01-02T00:00:00Z'
}

const point: Point = {
  id: '10',
  equipmentId: '1',
  pointCode: 'VIB-10',
  name: '驱动端振动',
  sensorId: '2',
  paramCode: 'VIB',
  unit: 'mm/s',
  speedHz: 20,
  diagnosisEligible: true,
  status: 'ENABLED',
  version: 1
}

const thresholds: Threshold[] = [
  { level: 'WARNING', direction: 'HIGH', op: 'GT', value: 70, durationPoints: 3, enabled: true },
  { level: 'ALARM', direction: 'HIGH', op: 'GT', value: 80, durationPoints: 3, enabled: true },
  { level: 'CRITICAL', direction: 'HIGH', op: 'GT', value: 90, durationPoints: 3, enabled: true },
  { level: 'STOP', direction: 'HIGH', op: 'GT', value: 95, durationPoints: 3, enabled: true }
]

function series(range: '1h' | '24h' | '7d'): SeriesResponse {
  return {
    deviceId: '1',
    pointId: '10',
    paramCode: 'VIB',
    unit: 'mm/s',
    from: '2026-01-02T00:00:00Z',
    to: '2026-01-02T01:00:00Z',
    interval: range === '1h' ? '10s' : range === '24h' ? '1m' : '5m',
    samples: [],
    truncated: false,
    condition: '20HZ',
    diagnosisEligible: true
  }
}

describe('设备详情 P0-B 趋势与 Token', () => {
  beforeEach(() => {
    setTestAuth({
      permissions: [
        'equipment:read',
        'equipment:write',
        'point:read',
        'threshold:read',
        'telemetry:read',
        'device_token:manage'
      ]
    })
    vi.mocked(getEquipment).mockReset()
    vi.mocked(listPoints).mockReset()
    vi.mocked(getThresholds).mockReset()
    vi.mocked(getSeries).mockReset()
    vi.mocked(getLatestValues).mockReset()
    vi.mocked(createDeviceToken).mockReset()
    vi.mocked(getEquipment).mockResolvedValue(equipment)
    vi.mocked(listPoints).mockResolvedValue({ items: [point], total: 1, page: 1, size: 200 })
    vi.mocked(getThresholds).mockResolvedValue({ pointId: '10', version: 2, levels: thresholds })
    vi.mocked(getSeries).mockImplementation(async (_id, query) => series(query.range || '24h'))
    vi.mocked(getLatestValues).mockResolvedValue({
      items: [
        {
          deviceId: '1',
          pointId: '10',
          paramCode: 'VIB',
          unit: 'mm/s',
          value: 85,
          ts: '2026-01-02T08:00:00Z',
          quality: 'GOOD',
          online: true,
          lastSeenAt: '2026-01-02T08:00:00Z',
          updatedAt: '2026-01-02T08:00:01Z'
        }
      ]
    })
  })

  it('默认 24h 且仅看异常开启；空态可见，切换 1h 重新请求', async () => {
    const user = userEvent.setup()
    render(EquipmentDetail, { props: { id: '1' } })

    const trend = await screen.findByTestId('equipment-trend')
    await waitFor(() => expect(getSeries).toHaveBeenCalledWith('1', { point: '10', range: '24h', maxPoints: 1500 }))
    expect(within(trend).getByTestId('trend-empty')).toHaveTextContent('暂无历史数据')
    expect((screen.getByTestId('trend-abnormal-only') as HTMLInputElement).checked).toBe(true)

    await user.click(screen.getByTestId('trend-range-1h'))
    await waitFor(() => expect(getSeries).toHaveBeenCalledWith('1', { point: '10', range: '1h', maxPoints: 1200 }))
  })

  it('最新值表格展示自动刷新结果', async () => {
    render(EquipmentDetail, { props: { id: '1' } })
    const table = await screen.findByTestId('latest-table')
    expect(table).toHaveTextContent('85 mm/s')
    expect(table).toHaveTextContent('正常')
    expect(getLatestValues).toHaveBeenCalledWith('1')
  })

  it('设备 Token 明文只在创建后展示，并调用创建接口', async () => {
    const user = userEvent.setup()
    vi.mocked(createDeviceToken).mockResolvedValue({
      id: '3',
      deviceId: '1',
      token: 'pdm_dev_plaintext_once',
      name: '采集端 Token',
      expiresAt: '2026-04-02T00:00:00Z',
      createdAt: '2026-01-02T00:00:00Z'
    })
    render(EquipmentDetail, { props: { id: '1' } })

    await screen.findByTestId('device-token-card')
    await user.click(screen.getByTestId('device-token-create'))
    await user.click(screen.getByTestId('device-token-submit'))

    expect(await screen.findByTestId('device-token-secret')).toHaveTextContent('pdm_dev_plaintext_once')
    expect(createDeviceToken).toHaveBeenCalledWith('1', { name: '采集端 Token', ttlDays: 90 })
  })

  it('24h 显式 maxPoints=1500、7d 显式 maxPoints=2100，避免默认 1200 丢最新桶', async () => {
    const user = userEvent.setup()
    vi.mocked(getSeries).mockImplementation(async (_id, query) => ({
      ...series(query.range || '1h'),
      samples: Array.from({ length: query.range === '7d' ? 2016 : 1440 }, (_, index) => ({
        ts: new Date(Date.UTC(2026, 0, 2, 0, 0, index)).toISOString(),
        value: 50 + (index % 10),
        min: 50,
        max: 59,
        count: 1
      }))
    }))
    render(EquipmentDetail, { props: { id: '1' } })
    await screen.findByTestId('equipment-trend')

    expect(await screen.findByTestId('trend-sample-count')).toHaveTextContent('1440 点')

    await user.click(screen.getByTestId('trend-range-7d'))
    await waitFor(() =>
      expect(getSeries).toHaveBeenCalledWith('1', { point: '10', range: '7d', maxPoints: 2100 })
    )
    expect(await screen.findByTestId('trend-sample-count')).toHaveTextContent('2016 点')
    expect(screen.queryByTestId('trend-truncated')).not.toBeInTheDocument()
  })

  it('服务端尾部截断时提示“仅保留最新 N 点”，不再写死 1200', async () => {
    const user = userEvent.setup()
    vi.mocked(getSeries).mockImplementation(async (_id, query) => ({
      ...series(query.range || '1h'),
      samples: Array.from({ length: 3 }, (_, index) => ({
        ts: new Date(Date.UTC(2026, 0, 2, 8, 0, index)).toISOString(),
        value: 80,
        min: 80,
        max: 80,
        count: 1
      })),
      truncated: query.range === '24h'
    }))
    render(EquipmentDetail, { props: { id: '1' } })
    await screen.findByTestId('equipment-trend')
    await waitFor(() => expect(getSeries).toHaveBeenCalledWith('1', { point: '10', range: '24h', maxPoints: 1500 }))
    vi.mocked(getSeries).mockImplementation(async (_id, query) => ({
      ...series(query.range || '24h'),
      samples: Array.from({ length: 3 }, (_, index) => ({
        ts: new Date(Date.UTC(2026, 0, 2, 8, 0, index)).toISOString(),
        value: 80,
        min: 80,
        max: 80,
        count: 1
      })),
      truncated: true
    }))
    await user.click(screen.getByTestId('trend-range-7d'))
    await user.click(screen.getByTestId('trend-range-24h'))

    const badge = await screen.findByTestId('trend-truncated')
    expect(badge).toHaveTextContent('已截断：仅保留最新 3 点')
    expect(badge).not.toHaveTextContent('1200')
  })

  it('无 device_token:manage 权限时隐藏 Token 卡片', async () => {
    setTestAuth({ permissions: ['equipment:read', 'point:read', 'telemetry:read'] })
    render(EquipmentDetail, { props: { id: '1' } })
    await screen.findByTestId('equipment-trend')
    expect(screen.queryByTestId('device-token-card')).not.toBeInTheDocument()
  })
})
