import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/svelte'
import { ApiError } from '../api/client'
import EmptyState from '../components/EmptyState.svelte'
import ErrorState from '../components/ErrorState.svelte'
import LoadingState from '../components/LoadingState.svelte'
import ChartPanel from '../components/ChartPanel.svelte'

describe('U-08 空 / 错 / 加载态', () => {
  it('空态包含标题与业务说明', () => {
    render(EmptyState, { props: { title: '暂无历史数据', description: '有数据后自动展示。' } })
    expect(screen.getByTestId('empty-state')).toHaveTextContent('暂无历史数据')
    expect(screen.getByTestId('empty-state')).toHaveTextContent('有数据后自动展示')
  })

  it('错误态展示中文原因与重试按钮，不展示请求追踪号', () => {
    const error = new ApiError(
      { code: 'DEPENDENCY_UNAVAILABLE', message: '服务暂不可用，请稍后重试', requestId: 'req-ui-1' },
      503
    )
    render(ErrorState, { props: { error, title: '列表加载失败', onretry: () => {} } })
    const state = screen.getByTestId('error-state')
    expect(state).toHaveTextContent('列表加载失败')
    expect(state).not.toHaveTextContent('req-ui-1')
    expect(state).not.toHaveTextContent('requestId')
    expect(screen.getByRole('button', { name: '重试' })).toBeInTheDocument()
  })

  it('加载态至少有 3 行骨架占位', () => {
    const { container } = render(LoadingState, { props: { label: '正在加载…', rows: 4 } })
    expect(screen.getByTestId('loading-state')).toHaveAttribute('aria-busy', 'true')
    expect(container.querySelectorAll('.skeleton').length).toBeGreaterThanOrEqual(4)
  })

  it('图表空态固定「暂无历史数据」，不渲染画布', () => {
    render(ChartPanel, {
      props: { title: '健康度趋势', option: null, empty: true, emptyTitle: '暂无历史数据' }
    })
    expect(screen.getByTestId('chart-empty')).toHaveTextContent('暂无历史数据')
    expect(screen.queryByTestId('chart-canvas')).not.toBeInTheDocument()
  })
})
