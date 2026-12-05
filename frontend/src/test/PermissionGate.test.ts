import { beforeEach, describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/svelte'
import PermissionHost from './PermissionHost.svelte'
import { permissionsForRole } from '../utils/roles'
import { setTestAuth } from './helpers'

describe('PermissionGate', () => {
  beforeEach(() => {
    setTestAuth({ permissions: [] })
  })

  it('无权限时按钮不渲染', () => {
    render(PermissionHost, { props: { permission: 'equipment:write' } })
    expect(screen.queryByTestId('allowed-action')).not.toBeInTheDocument()
  })

  it('有权限时渲染按钮', () => {
    setTestAuth({ permissions: ['equipment:write'] })
    render(PermissionHost, { props: { permission: 'equipment:write' } })
    expect(screen.getByTestId('allowed-action')).toBeInTheDocument()
  })

  it('通配权限 * 生效', () => {
    setTestAuth({ permissions: ['*'] })
    render(PermissionHost, { props: { permission: 'parameter:write' } })
    expect(screen.getByTestId('allowed-action')).toBeInTheDocument()
  })
})

describe('角色权限投影（requirement §4）', () => {
  it('MAINTAINER 无 workorder:write，仅 workorder:handle', () => {
    const permissions = permissionsForRole('MAINTAINER')
    expect(permissions).not.toContain('workorder:write')
    expect(permissions).toContain('workorder:handle')
    expect(permissions).toContain('fault:write')
    expect(permissions).toContain('hazard:write')
  })

  it('VIEWER 无 ai:diagnose / knowledge:write', () => {
    const permissions = permissionsForRole('VIEWER')
    expect(permissions).not.toContain('ai:diagnose')
    expect(permissions).not.toContain('knowledge:write')
    expect(permissions).toContain('ai:ask')
    expect(permissions).toContain('knowledge:read')
  })

  it('OPERATOR 无 workorder:write / workorder:handle', () => {
    const permissions = permissionsForRole('OPERATOR')
    expect(permissions).not.toContain('workorder:write')
    expect(permissions).not.toContain('workorder:handle')
  })
})
