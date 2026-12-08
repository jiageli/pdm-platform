import { describe, expect, it } from 'vitest'
import {
  alarmLevelLabels,
  alarmStatusLabels,
  auditTargetTypes,
  auditTargetTypeLabel,
  confidenceLabelLabels,
  faultStatusLabels,
  hazardStatusLabels,
  serviceStatusLabels,
  severityDisplayLabel,
  thresholdLevelLabels
} from '../utils/labels'

describe('U-03 状态/等级/类型/来源全中文', () => {
  it('固定映射与 ui-spec UI-T-02 一致', () => {
    expect(alarmStatusLabels.OPEN).toBe('待处理')
    expect(faultStatusLabels.HANDLING).toBe('处理中')
    expect(faultStatusLabels.CLOSED).toBe('已关闭')
    expect(faultStatusLabels.CONFIRMED).toBe('已确认')
    expect(confidenceLabelLabels.SUSPECTED).toBe('疑似')
    expect(confidenceLabelLabels.RECORDED).toBe('已记录')
    expect(alarmLevelLabels.CRITICAL).toBe('严重')
    expect(thresholdLevelLabels.WARNING).toBe('预警')
    expect(thresholdLevelLabels.ALARM).toBe('报警')
    expect(thresholdLevelLabels.STOP).toBe('停机')
    expect(hazardStatusLabels.OPEN).toBe('待处理')
    expect(serviceStatusLabels.UP).toBe('正常')
    expect(serviceStatusLabels.DOWN).toBe('异常')
  })

  it('所有展示值不含英文枚举', () => {
    const forbidden = /^(CONFIRMED|HANDLING|OPEN|CLOSED|CRITICAL|SUSPECTED|RECORDED|UP|DOWN|HANDLED|PENDING)$/
    const values = [
      ...Object.values(alarmStatusLabels),
      ...Object.values(faultStatusLabels),
      ...Object.values(confidenceLabelLabels),
      ...Object.values(alarmLevelLabels),
      ...Object.values(hazardStatusLabels),
      ...Object.values(serviceStatusLabels)
    ]
    for (const value of values) expect(value).not.toMatch(forbidden)
  })

  it('审计对象类型全部中文，未知值不直出英文', () => {
    expect(auditTargetTypeLabel('threshold')).toBe('阈值')
    expect(auditTargetTypeLabel('ai_diagnosis')).toBe('智能诊断')
    expect(auditTargetTypeLabel('unknown_target')).toBe('其他对象')
    expect(severityDisplayLabel(undefined)).toBe('提示')
    expect(severityDisplayLabel('CRITICAL')).toBe('严重')
    expect(auditTargetTypes).toHaveLength(17)
  })
})
