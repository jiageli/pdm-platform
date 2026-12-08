import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor, within } from '@testing-library/svelte'
import EquipmentList from '../views/EquipmentList.svelte'
import { listEquipments } from '../api/equipments'
import { setTestAuth } from './helpers'

vi.mock('../api/equipments', () => ({
  listEquipments: vi.fn(),
  deleteEquipment: vi.fn(),
  restoreEquipment: vi.fn(),
  exportEquipmentsCsv: vi.fn(),
  getEquipment: vi.fn(),
  createEquipment: vi.fn(),
  updateEquipment: vi.fn()
}))

vi.mock('../api/stats', () => ({
  getOrgTree: vi.fn(async () => []),
  flattenOrgTree: vi.fn(() => [])
}))

const page = {
  items: [
    {
      id: '1',
      orgId: '1',
      orgName: '华东能源公司',
      code: 'PUMP-2026-0001',
      name: '1号给水泵',
      type: 'PUMP' as const,
      status: 'RUNNING' as const,
      healthStatus: 'HEALTHY' as const,
      model: 'KSB-200',
      version: 1,
      updatedAt: '2026-01-02T08:00:00Z'
    },
    {
      id: '2',
      orgId: '2',
      orgName: '华南能源公司',
      code: 'MOTOR-2026-0002',
      name: '2号循环电机',
      type: 'MOTOR' as const,
      status: 'STOPPED' as const,
      healthStatus: 'SUB_HEALTHY' as const,
      version: 1,
      updatedAt: '2026-01-03T08:00:00Z'
    }
  ],
  total: 2,
  page: 1,
  size: 20
}

describe('设备列表', () => {
  beforeEach(() => {
    vi.mocked(listEquipments).mockReset()
    vi.mocked(listEquipments).mockResolvedValue(page)
  })

  it('渲染服务端分页数据并展示健康状态', async () => {
    setTestAuth()
    render(EquipmentList)

    expect((await screen.findAllByText('PUMP-2026-0001')).length).toBeGreaterThan(0)
    expect(screen.getAllByText('1号给水泵').length).toBeGreaterThan(0)
    expect(screen.getAllByTestId('equipment-row')).toHaveLength(2)
    expect(screen.getAllByText('健康').length).toBeGreaterThan(0)
    expect(screen.getByText('共 2 条 · 当前 1–2')).toBeInTheDocument()
    expect(vi.mocked(listEquipments)).toHaveBeenCalledWith(
      expect.objectContaining({ page: 1, size: 20, sort: 'createdAt', order: 'desc' })
    )
  })

  it('VIEWER 不渲染新增/编辑/删除按钮', async () => {
    setTestAuth({
      roles: ['VIEWER'],
      permissions: ['equipment:read', 'stats:read']
    })
    render(EquipmentList)

    await screen.findAllByText('PUMP-2026-0001')
    expect(screen.queryByTestId('create-equipment')).not.toBeInTheDocument()
    const row = screen.getAllByTestId('equipment-row')[0]
    expect(within(row).queryByText('编辑')).not.toBeInTheDocument()
    expect(within(row).queryByText('删除')).not.toBeInTheDocument()
    expect(within(row).getByText('查看')).toBeInTheDocument()
  })

  it('MANAGER 渲染写操作与导入导出入口', async () => {
    setTestAuth({
      roles: ['DEVICE_MANAGER'],
      permissions: [
        'equipment:read',
        'equipment:write',
        'equipment:import',
        'equipment:export',
        'equipment:restore',
        'stats:read'
      ]
    })
    render(EquipmentList)

    await screen.findAllByText('PUMP-2026-0001')
    expect(screen.getByTestId('create-equipment')).toBeInTheDocument()
    expect(screen.getByText('批量导入')).toBeInTheDocument()
    expect(screen.getByText('导出 CSV')).toBeInTheDocument()
    const row = screen.getAllByTestId('equipment-row')[0]
    expect(within(row).getByText('编辑')).toBeInTheDocument()
    expect(within(row).getByText('删除')).toBeInTheDocument()
  })

  it('空列表展示空态', async () => {
    vi.mocked(listEquipments).mockResolvedValue({ items: [], total: 0, page: 1, size: 20 })
    setTestAuth()
    render(EquipmentList)
    expect(await screen.findByTestId('empty-state')).toBeInTheDocument()
    expect(screen.getByText('当前条件下没有设备')).toBeInTheDocument()
  })

  it('加载失败展示 error state 与中文原因，不展示请求追踪号', async () => {
    const { ApiError } = await import('../api/client')
    vi.mocked(listEquipments).mockRejectedValue(
      new ApiError({ code: 'INTERNAL', message: '服务器错误', requestId: 'req-list-1' }, 500)
    )
    setTestAuth()
    render(EquipmentList)
    const errorState = await screen.findByTestId('error-state')
    await waitFor(() => expect(errorState).toHaveTextContent('服务器错误'))
    expect(errorState).not.toHaveTextContent('req-list-1')
    expect(errorState).not.toHaveTextContent('requestId')
  })
})
