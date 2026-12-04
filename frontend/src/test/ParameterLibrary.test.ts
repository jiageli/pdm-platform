import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, within } from '@testing-library/svelte'
import ParameterLibrary from '../views/ParameterLibrary.svelte'
import { listParameters } from '../api/parameters'
import { permissionsForRole } from '../utils/roles'
import { setTestAuth } from './helpers'

vi.mock('../api/parameters', () => ({
  listParameters: vi.fn(),
  getParameter: vi.fn(),
  createParameter: vi.fn(),
  updateParameter: vi.fn(),
  deleteParameter: vi.fn(),
  getParameterReferences: vi.fn(),
  listAllParameters: vi.fn()
}))

const page = {
  items: [
    {
      id: '1',
      paramCode: 'VIB_X',
      name: 'X 向振动速度',
      unit: 'mm/s',
      valueType: 'FLOAT' as const,
      rangeMin: 0,
      rangeMax: 100,
      precision: 2,
      description: '轴承 X 向振动',
      referenceCount: 2,
      relatedModels: [{ modelCode: 'KSB-200', modelName: 'KSB 200' }],
      version: 1,
      updatedAt: '2026-01-02T08:00:00Z'
    }
  ],
  total: 1,
  page: 1,
  size: 20
}

describe('参数库权限与关联型号', () => {
  beforeEach(() => {
    vi.mocked(listParameters).mockReset()
    vi.mocked(listParameters).mockResolvedValue(page)
  })

  it('DEVICE_MANAGER 只读：不渲染新增/编辑/删除按钮', async () => {
    setTestAuth({
      roles: ['DEVICE_MANAGER'],
      permissions: permissionsForRole('DEVICE_MANAGER')
    })
    render(ParameterLibrary)

    const row = (await screen.findByText('VIB_X')).closest('tr')
    expect(row).not.toBeNull()
    expect(permissionsForRole('DEVICE_MANAGER')).not.toContain('parameter:write')
    expect(screen.queryByTestId('create-parameter')).not.toBeInTheDocument()
    expect(within(row as HTMLElement).queryByText('编辑')).not.toBeInTheDocument()
    expect(within(row as HTMLElement).getByText('只读')).toBeInTheDocument()
  })

  it('ADMIN 渲染写按钮并展示引用数与关联型号', async () => {
    setTestAuth({ roles: ['ADMIN'], permissions: ['*'] })
    render(ParameterLibrary)

    expect(await screen.findByTestId('create-parameter')).toBeInTheDocument()
    const row = screen.getByText('VIB_X').closest('tr') as HTMLElement
    expect(within(row).getByText('2')).toBeInTheDocument()
    expect(within(row).getByText('KSB-200')).toBeInTheDocument()
    expect(within(row).getByText('编辑')).toBeInTheDocument()
    expect(within(row).getByText('删除')).toBeInTheDocument()
  })

  it('空态仍隐藏无权限角色的新增入口', async () => {
    vi.mocked(listParameters).mockResolvedValue({ items: [], total: 0, page: 1, size: 20 })
    setTestAuth({ roles: ['VIEWER'], permissions: ['parameter:read'] })
    render(ParameterLibrary)

    expect(await screen.findByTestId('empty-state')).toBeInTheDocument()
    expect(screen.queryByTestId('create-parameter')).not.toBeInTheDocument()
  })
})
