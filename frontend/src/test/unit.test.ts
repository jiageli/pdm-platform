import { describe, expect, it } from 'vitest'
import { evaluateAccess, matchRoute } from '../router'
import { safeRedirect } from '../utils/format'
import { validateThresholdLevels, defaultThresholds } from '../utils/thresholds'
import { changedKeys } from '../utils/diff'
import { permissionsForRole } from '../utils/roles'
import { SERIES_MAX_POINTS, seriesMaxPoints } from '../utils/series'
import type { Threshold } from '../api/types'

describe('router guard', () => {
  it('解析动态路由参数', () => {
    const match = matchRoute('/equipments/42/edit')
    expect(match.route?.name).toBe('equipment-edit')
    expect(match.params.id).toBe('42')
  })

  it('P0-B 路由：在线监测、监测详情、告警中心', () => {
    expect(matchRoute('/monitor').route?.name).toBe('monitor')
    expect(matchRoute('/monitor/devices/42').route?.name).toBe('monitor-device')
    expect(matchRoute('/monitor/devices/42').params.id).toBe('42')
    expect(matchRoute('/alarms').route?.name).toBe('alarms')
  })

  it('未登录访问受保护路由要求跳登录', () => {
    const match = matchRoute('/equipments')
    expect(evaluateAccess(match, false, () => true)).toBe('login')
  })

  it('已登录但无权限返回 forbidden', () => {
    const match = matchRoute('/audits')
    expect(evaluateAccess(match, true, () => false)).toBe('forbidden')
  })

  it('公开路由始终允许', () => {
    expect(evaluateAccess(matchRoute('/login'), false, () => false)).toBe('ok')
  })

  it('未知路由在已登录时返回 not-found', () => {
    expect(evaluateAccess(matchRoute('/nope'), true, () => true)).toBe('not-found')
  })

  it('redirect 只接受站内路径，拒绝开放重定向', () => {
    expect(safeRedirect('/equipments?page=2')).toBe('/equipments?page=2')
    expect(safeRedirect('https://evil.example')).toBe('/dashboard')
    expect(safeRedirect('//evil.example')).toBe('/dashboard')
    expect(safeRedirect('/login?redirect=/x')).toBe('/dashboard')
    expect(safeRedirect('/')).toBe('/dashboard')
  })
})

describe('threshold validation', () => {
  it('HIGH 默认四级升序通过', () => {
    expect(validateThresholdLevels(defaultThresholds())).toBeNull()
  })

  it('HIGH 顺序倒置时定位到冲突级别', () => {
    const levels = defaultThresholds()
    const warning = levels.find((item) => item.level === 'WARNING') as Threshold
    const alarm = levels.find((item) => item.level === 'ALARM') as Threshold
    warning.value = 80
    alarm.value = 70
    const error = validateThresholdLevels(levels)
    expect(error?.field).toBe('levels[ALARM].value')
  })

  it('LOW 方向要求递减', () => {
    const levels = defaultThresholds().map((item, index) => ({
      ...item,
      direction: 'LOW' as const,
      value: [90, 70, 50, 30][index]
    }))
    expect(validateThresholdLevels(levels)).toBeNull()
  })

  it('BOTH 要求每级低侧值小于高侧值', () => {
    const levels = defaultThresholds().map((item, index) => ({
      ...item,
      direction: 'BOTH' as const,
      value: [80, 60, 40, 20][index],
      valueHigh: [100, 110, 120, 130][index]
    }))
    expect(validateThresholdLevels(levels)).toBeNull()
    levels[2].valueHigh = levels[2].value
    expect(validateThresholdLevels(levels)?.field).toBe('levels[CRITICAL].valueHigh')
  })

  it('持续点数超出 1–60 被拦截', () => {
    const levels = defaultThresholds()
    levels[0].durationPoints = 0
    expect(validateThresholdLevels(levels)?.field).toBe('levels[WARNING].durationPoints')
  })
})

describe('audit diff', () => {
  it('返回发生变化的字段', () => {
    expect(changedKeys({ name: 'a', status: 'RUNNING' }, { name: 'b', status: 'RUNNING' })).toEqual(['name'])
  })
})

describe('角色权限投影', () => {
  it('参数库写权限仅 ADMIN；DEVICE_MANAGER 及其余角色只读', () => {
    expect(permissionsForRole('ADMIN')).toEqual(['*'])
    for (const role of ['DEVICE_MANAGER', 'OPERATOR', 'MAINTAINER', 'VIEWER'] as const) {
      const permissions = permissionsForRole(role)
      expect(permissions).toContain('parameter:read')
      expect(permissions).not.toContain('parameter:write')
    }
  })

  it('P0-B 告警处理与设备 Token 权限按角色投影', () => {
    expect(permissionsForRole('DEVICE_MANAGER')).toContain('alarm:handle')
    expect(permissionsForRole('DEVICE_MANAGER')).toContain('device_token:manage')
    expect(permissionsForRole('MAINTAINER')).toContain('alarm:handle')
    expect(permissionsForRole('MAINTAINER')).not.toContain('device_token:manage')
    for (const role of ['OPERATOR', 'VIEWER'] as const) {
      expect(permissionsForRole(role)).toContain('monitor:read')
      expect(permissionsForRole(role)).not.toContain('alarm:handle')
    }
  })

  it('写权限仅 ADMIN/DEVICE_MANAGER，只读角色没有设备写入口', () => {
    expect(permissionsForRole('DEVICE_MANAGER')).toContain('equipment:write')
    expect(permissionsForRole('DEVICE_MANAGER')).toContain('audit:read')
    for (const role of ['OPERATOR', 'MAINTAINER', 'VIEWER'] as const) {
      expect(permissionsForRole(role)).not.toContain('equipment:write')
      expect(permissionsForRole(role)).not.toContain('audit:read')
    }
  })
})

describe('趋势桶上限（P0-3 前端契约）', () => {
  it('1 h/24 h/7 d 分别请求 1200/1500/2100 桶，24 h/7 d 覆盖完整窗口', () => {
    expect(SERIES_MAX_POINTS).toEqual({ '1h': 1200, '24h': 1500, '7d': 2100 })
    expect(seriesMaxPoints('24h')).toBe(1500)
    expect(seriesMaxPoints('7d')).toBe(2100)
    expect(seriesMaxPoints('24h')).toBeGreaterThanOrEqual(1440)
    expect(seriesMaxPoints('7d')).toBeGreaterThanOrEqual(2016)
  })
})
