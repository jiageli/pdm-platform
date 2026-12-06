import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor } from '@testing-library/svelte'
import { ApiError } from '../api/client'
import { getModelStatus } from '../api/integration'
import ModelCircuitBanner from '../components/ModelCircuitBanner.svelte'
import { setTestAuth } from './helpers'
import type { ModelStatus } from '../api/types'

vi.mock('../api/integration', () => ({
  getModelStatus: vi.fn(),
  getIntegrationStatus: vi.fn(),
  probeModel: vi.fn(),
  compensateAdvice: vi.fn(),
  getVersion: vi.fn(),
  getMenus: vi.fn()
}))

function status(overrides: Partial<ModelStatus> = {}): ModelStatus {
  return {
    mode: 'stub',
    circuit: 'CLOSED',
    consecutiveFailures: 0,
    lastProbeAt: '2026-12-06T00:00:00Z',
    lastSuccessAt: '2026-12-06T00:00:00Z',
    modelVersion: 'rules-stub-v1',
    mock: true,
    mockVersion: 'mock-model-v1',
    ...overrides
  }
}

describe('模型熔断 banner（/ai 页）', () => {
  beforeEach(() => {
    setTestAuth({ permissions: ['*'] })
    vi.mocked(getModelStatus).mockReset()
  })

  it('OPEN 展示熔断、连续失败次数与 PENDING 语义', async () => {
    vi.mocked(getModelStatus).mockResolvedValue(
      status({ circuit: 'OPEN', consecutiveFailures: 3, lastSuccessAt: null, cooldownUntil: '2026-12-06T00:01:00Z' })
    )
    render(ModelCircuitBanner)

    const banner = await screen.findByTestId('model-circuit-banner')
    expect(banner).toHaveTextContent('模型服务熔断（OPEN）')
    expect(banner).toHaveTextContent('连续失败 3 次')
    expect(banner).toHaveTextContent('PENDING')
    expect(banner).toHaveTextContent('mock')
  })

  it('HALF_OPEN 展示半开单探提示', async () => {
    vi.mocked(getModelStatus).mockResolvedValue(status({ circuit: 'HALF_OPEN', consecutiveFailures: 3 }))
    render(ModelCircuitBanner)

    const banner = await screen.findByTestId('model-circuit-banner')
    expect(banner).toHaveTextContent('HALF_OPEN')
    expect(banner).toHaveTextContent('半开单探')
  })

  it('CLOSED 不渲染 banner', async () => {
    vi.mocked(getModelStatus).mockResolvedValue(status())
    render(ModelCircuitBanner)

    await waitFor(() => expect(vi.mocked(getModelStatus)).toHaveBeenCalled())
    expect(screen.queryByTestId('model-circuit-banner')).not.toBeInTheDocument()
  })

  it('403（非 ADMIN）静默降级，不阻塞问答页面', async () => {
    vi.mocked(getModelStatus).mockRejectedValue(
      new ApiError({ code: 'FORBIDDEN', message: '无权限', requestId: 'req-model-403' }, 403)
    )
    render(ModelCircuitBanner)

    await waitFor(() => expect(vi.mocked(getModelStatus)).toHaveBeenCalled())
    expect(screen.queryByTestId('model-circuit-banner')).not.toBeInTheDocument()
  })
})
