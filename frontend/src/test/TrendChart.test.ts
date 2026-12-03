import { describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/svelte'
import TrendChart from '../components/TrendChart.svelte'
import type { Threshold } from '../api/types'

vi.mock('echarts', () => ({
  init: vi.fn(() => ({ setOption: vi.fn(), resize: vi.fn(), dispose: vi.fn() }))
}))

const thresholds: Threshold[] = [
  { level: 'WARNING', direction: 'HIGH', op: 'GT', value: 70, durationPoints: 1, enabled: true },
  { level: 'ALARM', direction: 'HIGH', op: 'GT', value: 80, durationPoints: 1, enabled: true },
  { level: 'CRITICAL', direction: 'HIGH', op: 'GT', value: 90, durationPoints: 1, enabled: true },
  { level: 'STOP', direction: 'HIGH', op: 'GT', value: 95, durationPoints: 1, enabled: true }
]

describe('TrendChart 空态', () => {
  it('无时序数据时显示空态，不初始化 canvas', () => {
    render(TrendChart, { props: { title: '振动趋势', series: [] } })
    expect(screen.getByTestId('trend-empty')).toBeInTheDocument()
    expect(screen.getByText('暂无时序数据')).toBeInTheDocument()
    expect(screen.queryByTestId('trend-canvas')).not.toBeInTheDocument()
  })

  it('空数据仍展示已配置的阈值线摘要', () => {
    render(TrendChart, { props: { title: '阈值线预览', series: [], thresholds } })
    expect(screen.getByTestId('trend-empty')).toBeInTheDocument()
    expect(screen.getByText('阈值线已就绪：4 级')).toBeInTheDocument()
    expect(screen.getByText('预警')).toBeInTheDocument()
  })

  it('有数据时渲染 ECharts 容器（异步模块不阻塞空态路径）', async () => {
    const series = [{ name: '振动', data: [{ time: '2026-01-01T00:00:00Z', value: 1.2 }] }]
    render(TrendChart, { props: { title: '振动趋势', series } })
    expect(await screen.findByTestId('trend-canvas')).toBeInTheDocument()
  })
})
