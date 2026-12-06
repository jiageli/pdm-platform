import { describe, expect, it } from 'vitest'
import { flattenMenuItems, mountMenuGroups, navGroupForPath } from '../utils/menus'
import type { MenuItem } from '../api/types'

const fallback = [
  {
    label: '概览',
    items: [{ path: '/dashboard', label: '运行总览', icon: '◫', permission: 'stats:read' }]
  }
]

function menu(overrides: Partial<MenuItem> = {}): MenuItem {
  return {
    id: 'menu',
    title: '菜单',
    permission: '',
    ...overrides
  }
}

describe('平台菜单挂载', () => {
  it('嵌套菜单树深度优先展平：跳过隐藏项与无 path 分组节点', () => {
    const flat = flattenMenuItems([
      menu({ id: 'root', title: 'PDM', children: [
        menu({ id: 'monitor', title: '在线监测', path: '/monitor', permission: 'monitor:read' }),
        menu({ id: 'hidden', title: '隐藏', path: '/hidden', visible: false }),
        menu({ id: 'group', title: '治理', children: [
          menu({ id: 'audits', title: '审计日志', path: '/audits', permission: 'audit:read' })
        ] })
      ] })
    ])

    expect(flat.map((item) => item.path)).toEqual(['/monitor', '/audits'])
  })

  it('按 path 分区并按 sort/title 排序，未知路径落到平台菜单', () => {
    const groups = mountMenuGroups(
      [
        menu({ id: 'integration', title: '集成状态', path: '/integration', icon: '⇄', sort: 90, permission: 'integration:read' }),
        menu({ id: 'audits', title: '审计日志', path: '/audits', sort: 20, permission: 'audit:read' }),
        menu({ id: 'alarm', title: '告警中心', path: '/alarms', sort: 10, permission: 'alarm:read' }),
        menu({ id: 'custom', title: '平台自定义', path: '/platform/custom', sort: 1, permission: 'platform:read' })
      ],
      fallback
    )

    expect(groups.map((group) => group.label)).toEqual(['告警', '治理', '平台菜单'])
    expect(groups[0].items[0].label).toBe('告警中心')
    expect(groups[1].items.map((item) => item.label)).toEqual(['审计日志', '集成状态'])
    expect(groups[2].items[0].path).toBe('/platform/custom')
  })

  it('菜单为空时回退静态导航，不丢失本地入口', () => {
    const groups = mountMenuGroups([], fallback)
    expect(groups).toEqual(fallback)
    expect(groups[0].items[0].path).toBe('/dashboard')
  })

  it('path 分区优先级：/equipments/import 不落到主数据', () => {
    expect(navGroupForPath('/equipments/import')).toBe('治理')
    expect(navGroupForPath('/equipments/1')).toBe('主数据')
    expect(navGroupForPath('/unknown')).toBe('平台菜单')
  })
})
