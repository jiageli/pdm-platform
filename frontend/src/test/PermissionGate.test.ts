import { beforeEach, describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/svelte'
import PermissionHost from './PermissionHost.svelte'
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
