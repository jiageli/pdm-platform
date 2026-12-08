import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import Alarms from '../views/Alarms.svelte'
import { getAlarmChanges, getAlarm, handleAlarm, listAlarms } from '../api/alarms'
import { getMonitorOverview } from '../api/monitor'
import type { Alarm, MonitorOverview } from '../api/types'
import { resetAlarmFeed } from '../stores/alarmFeed'
import { setTestAuth } from './helpers'

vi.mock('../api/alarms', () => ({
  listAlarms: vi.fn(),
  getAlarm: vi.fn(),
  handleAlarm: vi.fn(),
  getAlarmChanges: vi.fn(),
  streamAlarms: vi.fn(),
  alarmStreamSupported: vi.fn(() => false)
}))

vi.mock('../api/monitor', () => ({
  getMonitorOverview: vi.fn(),
  listMonitorDevices: vi.fn(),
  getMonitorDevice: vi.fn()
}))

const alarm: Alarm = {
  id: '7',
  dedupKey: 'dedup-key-7',
  deviceId: '1',
  pointId: '11',
  paramCode: 'VIB',
  type: 'THRESHOLD',
  level: 'ALARM',
  status: 'OPEN',
  value: 85,
  thresholdValue: 80,
  firstTs: '2026-01-02T08:00:00Z',
  lastTs: '2026-01-02T08:10:00Z',
  occurrenceCount: 50,
  scoreDelta: -10,
  restored: false,
  handledBy: null,
  handledAt: null,
  handleNote: null,
  createdAt: '2026-01-02T08:00:00Z',
  updatedAt: '2026-01-02T08:10:00Z'
}

const duplicate: Alarm = { ...alarm, occurrenceCount: 60, lastTs: '2026-01-02T08:12:00Z' }
const handled: Alarm = {
  ...alarm,
  id: '8',
  dedupKey: 'dedup-key-8',
  type: 'OFFLINE',
  level: 'WARNING',
  status: 'HANDLED',
  pointId: null,
  paramCode: 'OFFLINE',
  occurrenceCount: 1,
  scoreDelta: 0,
  restored: true,
  handledBy: '检修人员',
  handledAt: '2026-01-02T09:00:00Z',
  handleNote: '已处理'
}

const overview: MonitorOverview = {
  generatedAt: '2026-01-02T08:00:00Z',
  deviceTotal: 4,
  onlineCount: 3,
  offlineCount: 1,
  openAlarmCount: 2,
  criticalAlarmCount: 1,
  healthAvg: 82.5,
  pointsTotal: 12
}

describe('告警中心', () => {
  beforeEach(() => {
    setTestAuth({ permissions: ['alarm:read', 'alarm:handle', 'monitor:read'] })
    vi.mocked(listAlarms).mockReset()
    vi.mocked(getAlarm).mockReset()
    vi.mocked(handleAlarm).mockReset()
    vi.mocked(getAlarmChanges).mockReset()
    vi.mocked(getMonitorOverview).mockReset()
    resetAlarmFeed()
    vi.mocked(listAlarms).mockResolvedValue({ items: [alarm, duplicate, handled], total: 3, page: 1, size: 20 })
    vi.mocked(getAlarm).mockResolvedValue(alarm)
    vi.mocked(getAlarmChanges).mockResolvedValue({
      items: [],
      nextCursor: '0',
      serverTime: '2026-01-02T08:00:00Z',
      hasMore: false
    })
    vi.mocked(getMonitorOverview).mockResolvedValue(overview)
  })

  afterEach(() => {
    resetAlarmFeed()
  })

  it('渲染告警列表并按 dedupKey 只展示 1 条同日重复告警', async () => {
    render(Alarms)

    expect(await screen.findByTestId('alarm-table')).toBeInTheDocument()
    const rows = screen.getAllByTestId('alarm-row')
    expect(rows).toHaveLength(2)
    expect(within(rows[0]).getByText('报警')).toBeInTheDocument()
    expect(within(rows[0]).getAllByText(/VIB/).length).toBeGreaterThan(0)
    expect(screen.getByTestId('alarm-live')).toBeInTheDocument()
    expect(screen.getByTestId('alarm-table')).toHaveTextContent('设备 #1')
    expect(screen.getByTestId('alarm-table')).not.toHaveTextContent(/\b(OPEN|HANDLED|ALARM|CRITICAL|WARNING|STOP)\b/)
  })

  it('处理告警：填写说明后调用幂等接口并刷新', async () => {
    const user = userEvent.setup()
    vi.mocked(handleAlarm).mockResolvedValue({
      id: '7',
      status: 'HANDLED',
      healthScore: 100,
      scoreRestored: 10,
      idempotent: false,
      handledAt: '2026-01-02T10:00:00Z'
    })
    render(Alarms)
    await screen.findByTestId('alarm-table')

    await user.click(screen.getAllByText('查看')[0])
    const dialog = await screen.findByTestId('modal')
    expect(dialog).toHaveTextContent('健康影响')
    expect(dialog).not.toHaveTextContent('dedup-key-7')
    await user.type(screen.getByLabelText(/处理说明/), '已现场复位')
    await user.click(screen.getByTestId('alarm-handle-submit'))

    await waitFor(() => expect(handleAlarm).toHaveBeenCalledWith('7', '已现场复位'))
    await waitFor(() => expect(vi.mocked(listAlarms).mock.calls.length).toBeGreaterThanOrEqual(3))
  })

  it('无 alarm:handle 权限时不渲染处理入口与提交按钮', async () => {
    setTestAuth({ permissions: ['alarm:read'] })
    const user = userEvent.setup()
    render(Alarms)
    await screen.findByTestId('alarm-table')

    expect(screen.queryByTestId('alarm-handle-entry')).not.toBeInTheDocument()
    await user.click(screen.getAllByText('查看')[0])
    const dialog = await screen.findByTestId('modal')
    expect(dialog).toHaveTextContent('当前角色没有 alarm:handle 权限')
    expect(screen.queryByTestId('alarm-handle-submit')).not.toBeInTheDocument()
  })

  it('10 s 增量变更按 dedupKey 展示到实时面板', async () => {
    vi.mocked(getAlarmChanges).mockResolvedValue({
      items: [alarm],
      nextCursor: '9',
      serverTime: '2026-01-02T08:00:05Z',
      hasMore: false
    })
    render(Alarms)

    await waitFor(() => expect(screen.getByTestId('alarm-live')).toHaveTextContent('阈值告警'))
    expect(screen.getByTestId('alarm-live')).toHaveTextContent('本次接收')
    expect(screen.getByTestId('alarm-live')).toHaveTextContent('1 条')
  })
})
