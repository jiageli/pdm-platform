import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen, waitFor } from '@testing-library/svelte'
import { ApiError } from '../api/client'
import { getIntegrationStatus, getModelStatus } from '../api/integration'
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

function integrationSnapshot(model: ModelStatus, overrides: Record<string, unknown> = {}) {
  return {
    env: 'dev',
    sso: { mode: 'mock', mock: true, lastLoginAt: '2026-12-06T00:00:00Z' },
    platform: {
      mode: 'mock',
      mock: true,
      lastSyncBatchId: 'batch-1',
      lastSyncAt: '2026-12-06T00:00:00Z',
      outboxPending: 0,
      outboxFailed: 0,
      streamClients: 0
    },
    model,
    build: {
      service: 'pdm-backend',
      version: '0.3.0-p2',
      commit: 'abc123',
      builtAt: '2026-12-06T00:00:00Z',
      imageDigest: `sha256:${'a'.repeat(64)}`,
      phase: 'P2'
    },
    ...overrides
  } as Awaited<ReturnType<typeof getIntegrationStatus>>
}

describe('模型熔断 banner（/ai 页）', () => {
  beforeEach(() => {
    setTestAuth({ permissions: ['*'] })
    vi.mocked(getModelStatus).mockReset()
    vi.mocked(getIntegrationStatus).mockReset()
  })

  it('熔断中展示连续失败次数与待处理语义，且不暴露英文枚举', async () => {
    vi.mocked(getModelStatus).mockResolvedValue(
      status({ circuit: 'OPEN', consecutiveFailures: 3, lastSuccessAt: null, cooldownUntil: '2026-12-06T00:01:00Z' })
    )
    render(ModelCircuitBanner)

    const banner = await screen.findByTestId('model-circuit-banner')
    expect(banner).toHaveTextContent('智能建议服务暂不可用（熔断中）')
    expect(banner).toHaveTextContent('连续失败 3 次')
    expect(banner).toHaveTextContent('任务保留待处理')
    expect(banner).not.toHaveTextContent('OPEN')
    expect(banner).not.toHaveTextContent('mock')
  })

  it('恢复探测阶段展示自动探测提示', async () => {
    vi.mocked(getModelStatus).mockResolvedValue(status({ circuit: 'HALF_OPEN', consecutiveFailures: 3 }))
    render(ModelCircuitBanner)

    const banner = await screen.findByTestId('model-circuit-banner')
    expect(banner).toHaveTextContent('恢复探测')
    expect(banner).toHaveTextContent('正在自动探测')
    expect(banner).not.toHaveTextContent('HALF_OPEN')
  })

  it('CLOSED 不渲染 banner', async () => {
    vi.mocked(getModelStatus).mockResolvedValue(status())
    render(ModelCircuitBanner)

    await waitFor(() => expect(vi.mocked(getModelStatus)).toHaveBeenCalled())
    expect(screen.queryByTestId('model-circuit-banner')).not.toBeInTheDocument()
  })

  it('VIEWER（无 integration:read）也能看到熔断 banner，不被 ADMIN 权限挡住', async () => {
    setTestAuth({ roles: ['VIEWER'], permissions: ['ai:ask', 'knowledge:read'] })
    vi.mocked(getModelStatus).mockResolvedValue(status({ circuit: 'OPEN', consecutiveFailures: 3 }))
    render(ModelCircuitBanner)

    const banner = await screen.findByTestId('model-circuit-banner')
    expect(banner).toHaveTextContent('熔断中')
    expect(banner).toHaveTextContent('已暂停')
    // 只读角色没有 integration:read，不展示跳转集成页按钮，但提示本身仍可见。
    expect(screen.queryByTestId('model-circuit-detail')).not.toBeInTheDocument()
  })

  it('model/status 403 时回退 integration/status 的裁剪 model 字段', async () => {
    vi.mocked(getModelStatus).mockRejectedValue(
      new ApiError({ code: 'FORBIDDEN', message: '无权限', requestId: 'req-model-403' }, 403)
    )
    vi.mocked(getIntegrationStatus).mockResolvedValue(
      integrationSnapshot(status({ circuit: 'OPEN', consecutiveFailures: 3 }))
    )
    render(ModelCircuitBanner)

    const banner = await screen.findByTestId('model-circuit-banner')
    expect(banner).toHaveTextContent('熔断中')
    expect(vi.mocked(getIntegrationStatus)).toHaveBeenCalledTimes(1)
  })

  it('两个状态接口都 403 时展示无敏感字段的降级提示，而非完全静默', async () => {
    const forbidden = new ApiError({ code: 'FORBIDDEN', message: '无权限', requestId: 'req-model-403' }, 403)
    vi.mocked(getModelStatus).mockRejectedValue(forbidden)
    vi.mocked(getIntegrationStatus).mockRejectedValue(forbidden)
    render(ModelCircuitBanner)

    const notice = await screen.findByTestId('model-circuit-unavailable')
    expect(notice).toHaveTextContent('智能建议服务状态当前不可读')
    expect(notice).toHaveTextContent('保留待处理状态')
    expect(screen.queryByTestId('model-circuit-banner')).not.toBeInTheDocument()
    expect(notice).not.toHaveTextContent('req-model-403')
  })

  it('网络错误不冒充权限降级提示', async () => {
    vi.mocked(getModelStatus).mockRejectedValue(new ApiError({ code: 'NETWORK_ERROR', message: '网络异常' }, 0))
    vi.mocked(getIntegrationStatus).mockRejectedValue(new ApiError({ code: 'NETWORK_ERROR', message: '网络异常' }, 0))
    render(ModelCircuitBanner)

    await waitFor(() => expect(vi.mocked(getIntegrationStatus)).toHaveBeenCalled())
    expect(screen.queryByTestId('model-circuit-unavailable')).not.toBeInTheDocument()
    expect(screen.queryByTestId('model-circuit-banner')).not.toBeInTheDocument()
  })
})
