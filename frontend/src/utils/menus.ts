import type { MenuItem } from '../api/types'

export interface NavItem {
  path: string
  label: string
  icon: string
  permission: string
  platformCode?: string
}

export interface NavGroup {
  label: string
  items: NavItem[]
}

/** 平台菜单根/分组到本地导航分区的映射；未知路径落到「平台菜单」。 */
export function navGroupForPath(path: string): string {
  if (path === '/equipments/import') return '治理'
  if (path.startsWith('/equipments')) return '主数据'
  if (path === '/parameters' || path === '/sensors' || path === '/points') return '主数据'
  if (path === '/dashboard' || path === '/monitor') return '概览'
  if (path === '/alarms') return '告警'
  if (path === '/faults' || path === '/hazards' || path === '/workorders') return '业务闭环'
  if (path === '/ai/qa' || path === '/knowledge') return 'AI 助手'
  if (path === '/audits' || path === '/integration') return '治理'
  return '平台菜单'
}

const GROUP_ORDER: string[] = ['概览', '告警', '业务闭环', 'AI 助手', '主数据', '治理', '平台菜单']

/** 深度优先展平菜单树；跳过隐藏项与无 path 的分组节点。 */
export function flattenMenuItems(items: MenuItem[] = [], seen = new Set<string>()): MenuItem[] {
  const result: MenuItem[] = []
  for (const item of items) {
    if (!item) continue
    if (item.visible === false) continue
    if (item.path && !seen.has(item.path)) {
      seen.add(item.path)
      result.push(item)
    }
    if (item.children?.length) {
      result.push(...flattenMenuItems(item.children, seen))
    }
  }
  return result
}

/**
 * 把服务端下发的平台菜单树挂载到本地导航分区。
 * - 菜单为空：使用静态导航（开发/旧后端兼容）。
 * - 菜单非空：以服务端菜单为唯一来源，按 sort/title 排序，未知路径归入「平台菜单」。
 * - 权限过滤由调用方统一处理（hasPermissionFrom），避免两套规则漂移。
 */
export function mountMenuGroups(items: MenuItem[], fallbackGroups: NavGroup[]): NavGroup[] {
  const flat = flattenMenuItems(items)
  if (flat.length === 0) {
    return fallbackGroups.map((group) => ({ ...group, items: group.items.map((item) => ({ ...item })) }))
  }

  const buckets = new Map<string, NavItem[]>()
  const sorted = [...flat].sort((a, b) => {
    const bySort = (a.sort ?? 0) - (b.sort ?? 0)
    return bySort !== 0 ? bySort : a.title.localeCompare(b.title, 'zh-Hans-CN')
  })

  for (const item of sorted) {
    const path = item.path as string
    const group = navGroupForPath(path)
    const list = buckets.get(group) || []
    list.push({
      path,
      label: item.title,
      icon: item.icon || '•',
      permission: item.permission || '',
      platformCode: item.platformCode
    })
    buckets.set(group, list)
  }

  return GROUP_ORDER.filter((group) => (buckets.get(group)?.length || 0) > 0).map((group) => ({
    label: group,
    items: buckets.get(group) || []
  }))
}
