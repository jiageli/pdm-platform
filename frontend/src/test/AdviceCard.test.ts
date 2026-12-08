import { describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/svelte'
import AdviceCard from '../components/AdviceCard.svelte'
import { compensateAdvice } from '../api/integration'
import type { Advice } from '../api/types'
import { setTestAuth } from './helpers'

vi.mock('../api/p1', () => ({
  retryAdvice: vi.fn()
}))

vi.mock('../api/integration', () => ({
  compensateAdvice: vi.fn(),
  getModelStatus: vi.fn(),
  getIntegrationStatus: vi.fn(),
  probeModel: vi.fn(),
  getVersion: vi.fn(),
  getMenus: vi.fn()
}))

function advice(overrides: Partial<Advice> = {}): Advice {
  return {
    id: '9',
    adviceNo: 'P1-A-20261205-000009',
    status: 'DEGRADED',
    source: 'RULES',
    modelVersion: 'rules-stub-v1',
    analysis: '机理候选断齿，建议停机检查。',
    suggestions: ['1. 停机挂牌上锁', '2. 检查润滑与齿轮'],
    actions: [
      { index: 1, action: '停机隔离', object: '设备 #1', frequency: '本次', deadline: '立即', text: '停电验电挂牌上锁' }
    ],
    safetyNotice: '涉及拆解必须停电、验电、挂牌上锁。',
    citations: [],
    citationMode: 'GENERAL',
    degraded: true,
    degradedReason: 'AI 生成失败：LLM_TIMEOUT（10s 超时）',
    retryable: true,
    createdAt: '2026-12-05T00:00:00Z',
    ...overrides
  }
}

describe('P1 AdviceCard 降级展示', () => {
  it('DEGRADED + AI 生成失败原因可见，未授权角色不渲染重试按钮', () => {
    setTestAuth({ roles: ['VIEWER'], permissions: ['ai:ask'] })
    render(AdviceCard, { props: { advice: advice() } })

    expect(screen.getByTestId('advice-status')).toHaveTextContent('已降级')
    const degraded = screen.getByTestId('advice-degraded')
    expect(degraded).toHaveTextContent('AI 生成失败')
    expect(degraded).toHaveTextContent('LLM_TIMEOUT')
    expect(screen.getByTestId('advice-analysis')).toHaveTextContent('停机检查')
    expect(screen.getByTestId('advice-actions')).toHaveTextContent('停机隔离')
    expect(screen.getByTestId('advice-safety')).toHaveTextContent('挂牌上锁')
    expect(screen.getByTestId('citation-empty')).toHaveTextContent('通用建议')
    expect(screen.queryByTestId('advice-retry')).not.toBeInTheDocument()
  })

  it('后端未返回 citationMode 时按引用存在与否展示，不把命中引用误标为通用建议', () => {
    setTestAuth({ permissions: ['*'] })
    render(AdviceCard, {
      props: {
        advice: advice({
          citationMode: undefined,
          citations: [
            {
              sourceId: 'KB-ROT-001',
              chunkId: '101',
              title: '轴承温度高处理',
              snippet: '先停机、验电、挂牌上锁',
              score: 0.82,
              documentId: '11'
            }
          ]
        })
      }
    })

    expect(screen.getByTestId('citation-list')).toHaveTextContent('引用原文')
    expect(screen.queryByTestId('citation-empty')).not.toBeInTheDocument()
    expect(screen.getAllByTestId('citation-chip')[0]).toHaveTextContent('KB-ROT-001')
  })

  it('失败建议可发起补偿，展示中文状态且不暴露内部标识', async () => {
    setTestAuth({ permissions: ['ai:diagnose'] })
    vi.mocked(compensateAdvice).mockResolvedValue({
      adviceId: '9',
      requestId: 'cmp:9',
      status: 'PENDING',
      attempts: 1,
      mock: true,
      updatedAt: '2026-12-06T00:00:00Z'
    })
    render(AdviceCard, { props: { advice: advice({ status: 'FAILED' }) } })

    const button = screen.getByTestId('advice-compensate')
    button.click()

    const result = await screen.findByTestId('advice-compensation')
    expect(result).toHaveTextContent('待处理')
    expect(result).toHaveTextContent('尝试 1 次')
    expect(result).not.toHaveTextContent('cmp:9')
    expect(result).not.toHaveTextContent('mock')
    expect(vi.mocked(compensateAdvice)).toHaveBeenCalledWith('9')
  })

  it('BLOCKED 展示安全提示且不渲染危险步骤', () => {
    setTestAuth({ permissions: ['*'] })
    render(AdviceCard, {
      props: {
        advice: advice({
          status: 'BLOCKED',
          suggestions: [],
          actions: [],
          analysis: '',
          safetyNotice: '停电、验电、挂牌上锁；禁止带电拆检。',
          degradedReason: '输入命中危险操作规则'
        })
      }
    })
    expect(screen.getByTestId('advice-blocked')).toHaveTextContent('停电、验电、挂牌上锁')
    expect(screen.queryByTestId('advice-actions')).not.toBeInTheDocument()
  })
})
