import type { Threshold, ThresholdLevel } from '../api/types'

export interface ThresholdValidationError {
  field: string
  message: string
}

export const THRESHOLD_LEVELS: ThresholdLevel[] = ['WARNING', 'ALARM', 'CRITICAL', 'STOP']

export function defaultThresholds(): Threshold[] {
  return THRESHOLD_LEVELS.map((level, index) => ({
    level,
    direction: 'HIGH',
    op: 'GT',
    value: (index + 1) * 10,
    valueHigh: null,
    durationPoints: 1,
    enabled: true
  }))
}

export function normalizeThresholdInput(value: string): number | null {
  if (value === '' || value === null || value === undefined) return null
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : null
}

function levelValue(levels: Threshold[], level: ThresholdLevel): number {
  return levels.find((item) => item.level === level)?.value ?? Number.NaN
}

/**
 * Mirrors the backend DR-03 rules so the editor fails fast.
 * HIGH: warning < alarm < critical < stop; LOW: warning > alarm > critical > stop;
 * BOTH: low side follows LOW, high side follows HIGH, and low < high per row.
 */
export function validateThresholdLevels(levels: Threshold[]): ThresholdValidationError | null {
  if (levels.length !== 4) {
    return { field: 'levels', message: '必须恰好提交预警、报警、严重、停机四级阈值' }
  }

  const seen = new Set<string>()
  for (const item of levels) {
    if (!THRESHOLD_LEVELS.includes(item.level)) {
      return { field: 'levels', message: `未知阈值级别：${item.level}` }
    }
    if (seen.has(item.level)) {
      return { field: `levels[${item.level}]`, message: `阈值级别 ${item.level} 重复` }
    }
    seen.add(item.level)

    if (!Number.isFinite(item.value)) {
      return { field: `levels[${item.level}].value`, message: `${item.level} 的阈值必须是有效数字` }
    }
    if (!Number.isInteger(item.durationPoints) || item.durationPoints < 1 || item.durationPoints > 60) {
      return { field: `levels[${item.level}].durationPoints`, message: '持续点数必须在 1–60 之间' }
    }
    if (item.direction === 'BOTH') {
      if (item.valueHigh === null || item.valueHigh === undefined || !Number.isFinite(item.valueHigh)) {
        return { field: `levels[${item.level}].valueHigh`, message: '双侧阈值必须填写上限值' }
      }
      if (item.value >= item.valueHigh) {
        return { field: `levels[${item.level}].valueHigh`, message: '双侧阈值的低侧值必须小于高侧值' }
      }
    }
  }

  const directions = new Set(levels.map((item) => item.direction))
  if (directions.size !== 1) {
    return { field: 'levels', message: '四级阈值的方向必须一致（HIGH / LOW / BOTH）' }
  }

  const ordered = (attribute: 'value' | 'valueHigh', mode: 'asc' | 'desc'): ThresholdValidationError | null => {
    const values = THRESHOLD_LEVELS.map((level) => {
      const item = levels.find((row) => row.level === level)
      return attribute === 'value' ? item?.value : (item?.valueHigh as number)
    })
    for (let i = 1; i < values.length; i += 1) {
      const previous = values[i - 1] ?? Number.NaN
      const current = values[i] ?? Number.NaN
      const broken = mode === 'asc' ? previous >= current : previous <= current
      if (broken) {
        return {
          field: `levels[${THRESHOLD_LEVELS[i]}].${attribute}`,
          message:
            mode === 'asc'
              ? `阈值顺序错误：${THRESHOLD_LEVELS[i - 1]} 应小于 ${THRESHOLD_LEVELS[i]}`
              : `阈值顺序错误：${THRESHOLD_LEVELS[i - 1]} 应大于 ${THRESHOLD_LEVELS[i]}`
        }
      }
    }
    return null
  }

  const direction = levels[0].direction
  if (direction === 'HIGH') return ordered('value', 'asc')
  if (direction === 'LOW') return ordered('value', 'desc')
  return ordered('value', 'desc') || ordered('valueHigh', 'asc')
}

export function thresholdSummary(levels: Threshold[]): string {
  if (!levels.length) return '未配置'
  const first = levels[0]
  const values = THRESHOLD_LEVELS.map((level) => levelValue(levels, level)).filter((value) => Number.isFinite(value))
  return `${first.direction} · ${values.join(' / ')}`
}
