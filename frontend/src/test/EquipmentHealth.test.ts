import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/svelte'
import EquipmentHealth from '../views/EquipmentHealth.svelte'
import { getHealthHistory, getHealthReport, getHealthSnapshot } from '../api/p1'
import { setTestAuth } from './helpers'

vi.mock('echarts', () => ({
  init: vi.fn(() => ({ setOption: vi.fn(), resize: vi.fn(), dispose: vi.fn() }))
}))

vi.mock('../api/p1', () => ({
  getHealthSnapshot: vi.fn(),
  getHealthReport: vi.fn(),
  getHealthHistory: vi.fn()
}))

describe('设备健康度：统一扣分台账', () => {
  beforeEach(() => {
    setTestAuth({ permissions: ['health:read', 'archive:read'] })
    vi.mocked(getHealthSnapshot).mockResolvedValue({
      equipmentId: '1',
      score: 90,
      level: 'HEALTHY',
      deductions: [
        { sourceType: 'ALARM', sourceId: '8', kind: 'RESTORE', restored: true, ruleCode: 'STOP', delta: 20, reason: '告警 STOP 处理回补', occurredAt: '2026-01-02T09:00:00Z' },
        { sourceType: 'FAULT', sourceId: '9', kind: 'DEDUCT', restored: false, ruleCode: 'FAULT_CREATE', delta: -30, reason: '故障扣分', occurredAt: '2026-01-02T08:00:00Z' }
      ],
      deductionTotal: -10,
      scoreReconciled: true,
      sameDayDedup: true,
      lastCalculatedAt: '2026-01-02T09:00:00Z'
    })
    vi.mocked(getHealthReport).mockResolvedValue({
      equipmentId: '1',
      generatedAt: '2026-01-02T09:00:00Z',
      score: 90,
      level: 'HEALTHY',
      windowDays: 30,
      deductions: [
        { sourceType: 'ALARM', sourceId: '8', kind: 'RESTORE', restored: true, ruleCode: 'STOP', delta: 20, reason: '告警 STOP 处理回补', occurredAt: '2026-01-02T09:00:00Z' },
        { sourceType: 'FAULT', sourceId: '9', kind: 'DEDUCT', restored: false, ruleCode: 'FAULT_CREATE', delta: -30, reason: '故障扣分', occurredAt: '2026-01-02T08:00:00Z' }
      ],
      deductionTotal: -10,
      scoreReconciled: true,
      topFaults: [],
      recommendations: ['保持定期巡检'],
      disclaimer: '规则聚合，不调用大模型'
    })
    vi.mocked(getHealthHistory).mockResolvedValue({ items: [], total: 0, page: 1, size: 20 })
  })

  it('合并 ALARM/FAULT 明细，回补为正且对账一致', async () => {
    render(EquipmentHealth, { props: { id: '1' } })

    const summary = await screen.findByTestId('health-summary')
    expect(summary).toHaveTextContent('90')
    expect(screen.getByTestId('health-deduction-total')).toHaveTextContent('-10')
    expect(screen.getByTestId('health-reconcile')).toHaveTextContent('对账一致')

    const rows = screen.getAllByTestId('health-deduction-row')
    expect(rows).toHaveLength(2)
    expect(rows.some((row) => row.textContent?.includes('告警'))).toBe(true)
    expect(rows.some((row) => row.textContent?.includes('故障'))).toBe(true)
    expect(rows.some((row) => row.textContent?.includes('已回补'))).toBe(true)

    const restores = screen.getAllByText('+20')
    expect(restores.length).toBeGreaterThan(0)
    for (const restore of restores) expect(restore).toHaveClass('badge-green')
    const deducts = screen.getAllByText('-30')
    expect(deducts.length).toBeGreaterThan(0)
    for (const deduct of deducts) expect(deduct).toHaveClass('badge-red')
  })
})
