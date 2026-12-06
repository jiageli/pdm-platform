import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor } from '@testing-library/svelte'
import { getIntegrationStatus, probeModel } from '../api/integration'
import IntegrationStatus from '../views/IntegrationStatus.svelte'
import { setTestAuth } from './helpers'
import type { IntegrationStatus as Status } from '../api/types'

vi.mock('../api/integration', () => ({
  getIntegrationStatus: vi.fn(),
  probeModel: vi.fn(),
  getModelStatus: vi.fn(),
  compensateAdvice: vi.fn(),
  getVersion: vi.fn(),
  getMenus: vi.fn()
}))

function payload(overrides: Partial<Status> = {}): Status {
  return {
    env: 'dev',
    sso: { mode: 'mock', mock: true, lastLoginAt: '2026-12-06T01:00:00Z' },
    platform: {
      mode: 'mock',
      mock: true,
      lastSyncBatchId: 'batch-1000',
      lastSyncAt: '2026-12-06T01:01:00Z',
      outboxPending: 2,
      outboxFailed: 1,
      streamClients: 3
    },
    model: {
      mode: 'stub',
      circuit: 'OPEN',
      consecutiveFailures: 3,
      lastProbeAt: '2026-12-06T01:02:00Z',
      lastSuccessAt: null,
      modelVersion: 'rules-stub-v1',
      mock: true,
      mockVersion: 'mock-model-v1',
      cooldownUntil: '2026-12-06T01:03:00Z'
    },
    build: {
      service: 'pdm-backend',
      version: '0.3.0-p2',
      commit: 'abc123',
      builtAt: '2026-12-06T00:00:00Z',
      imageDigest: `sha256:${'a'.repeat(64)}`,
      phase: 'P2',
      integration: { ssoMode: 'mock', platformMode: 'mock', modelMode: 'stub', mock: true }
    },
    ...overrides
  }
}

describe('集成状态页', () => {
  beforeEach(() => {
    setTestAuth({ permissions: ['*'] })
    vi.mocked(getIntegrationStatus).mockReset()
    vi.mocked(probeModel).mockReset()
  })

  it('展示 mock 横幅、SSO/平台模式、outbox 与 imageDigest', async () => {
    vi.mocked(getIntegrationStatus).mockResolvedValue(payload())
    render(IntegrationStatus)

    expect(await screen.findByTestId('integration-mock-banner')).toHaveTextContent('mock，未对接真实系统')
    const summary = screen.getByTestId('integration-summary')
    expect(summary).toHaveTextContent('mock')
    expect(summary).toHaveTextContent('OPEN')

    const platform = screen.getByTestId('integration-platform-card')
    expect(platform).toHaveTextContent('batch-1000')
    expect(platform).toHaveTextContent('2')
    expect(platform).toHaveTextContent('3 / 50')

    expect(screen.getByTestId('integration-digest')).toHaveTextContent(`sha256:${'a'.repeat(64)}`)
    expect(screen.getByTestId('integration-build-card')).toHaveTextContent('abc123')
  })

  it('ADMIN 可手动探活；探活后更新熔断为 CLOSED', async () => {
    vi.mocked(getIntegrationStatus).mockResolvedValue(payload())
    vi.mocked(probeModel).mockResolvedValue({
      mode: 'stub',
      circuit: 'CLOSED',
      consecutiveFailures: 0,
      lastProbeAt: '2026-12-06T01:05:00Z',
      lastSuccessAt: '2026-12-06T01:05:00Z',
      modelVersion: 'rules-stub-v1',
      mock: true
    })

    render(IntegrationStatus)
    await screen.findByTestId('integration-summary')

    const button = screen.getByTestId('integration-probe')
    button.click()

    await waitFor(() => expect(vi.mocked(probeModel)).toHaveBeenCalledTimes(1))
    await waitFor(() => expect(screen.getByTestId('integration-circuit')).toHaveTextContent('CLOSED'))
  })

  it('只读角色隐藏探活按钮（按钮级权限）', async () => {
    setTestAuth({ roles: ['VIEWER'], permissions: ['integration:read'] })
    vi.mocked(getIntegrationStatus).mockResolvedValue(payload())
    render(IntegrationStatus)

    await screen.findByTestId('integration-summary')
    expect(screen.queryByTestId('integration-probe')).not.toBeInTheDocument()
    expect(screen.getByTestId('integration-refresh')).toBeInTheDocument()
  })

  it('加载失败显示统一错误体与重试', async () => {
    vi.mocked(getIntegrationStatus).mockRejectedValueOnce(new Error('network down'))
    render(IntegrationStatus)

    expect(await screen.findByTestId('error-state')).toHaveTextContent('network down')
  })
})
