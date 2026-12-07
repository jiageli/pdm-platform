<script lang="ts">
  import type { Snippet } from 'svelte'
  import { auth, hasPermissionFrom, roleLabel } from '../stores/auth'
  import { navigate } from '../router'
  import { mountMenuGroups } from '../utils/menus'

  let {
    activePath,
    title,
    user,
    onlogout,
    children
  }: {
    activePath: string
    title: string
    user: { displayName: string; orgName?: string; orgId: string; roles: string[]; username: string } | null
    onlogout: () => void
    children: Snippet
  } = $props()

  interface NavItem {
    path: string
    label: string
    icon: string
    permission: string
    platformCode?: string
  }

  interface NavGroup {
    label: string
    items: NavItem[]
  }


  // 服务端菜单的 icon 是英文标识（dashboard/monitor/alarm…），
  // 直接当文本渲染会溢出并压住中文标签。统一映射为符号，未知则用圆点。
  const ICON_GLYPHS: Record<string, string> = {
    dashboard: '▦', monitor: '◉', alarm: '⚠', equipment: '⚙', parameter: '≡',
    sensor: '◈', point: '◆', import: '⇄', workorder: '🛠', fault: '✖',
    hazard: '△', ai: '✦', knowledge: '📖', audit: '📋', integration: '🔗',
    org: '🏢', user: '👤', menu: '☰'
  }
  function iconGlyph(icon?: string | null): string {
    if (!icon) return '•'
    const key = String(icon).toLowerCase()
    return ICON_GLYPHS[key] || '•'
  }

  const staticGroups: NavGroup[] = [
    {
      label: '概览',
      items: [
        { path: '/dashboard', label: '运行总览', icon: '◫', permission: 'stats:read' },
        { path: '/monitor', label: '在线监测', icon: '◉', permission: 'monitor:read' }
      ]
    },
    {
      label: '告警',
      items: [{ path: '/alarms', label: '告警中心', icon: '⚠', permission: 'alarm:read' }]
    },
    {
      label: '业务闭环',
      items: [
        { path: '/faults', label: '故障清单', icon: '⚑', permission: 'fault:read' },
        { path: '/hazards', label: '隐患清单', icon: '⚐', permission: 'hazard:read' },
        { path: '/workorders', label: '工单中心', icon: '☑', permission: 'workorder:read' }
      ]
    },
    {
      label: 'AI 助手',
      items: [
        { path: '/ai/qa', label: '智能问答', icon: '✦', permission: 'ai:ask' },
        { path: '/knowledge', label: '知识库', icon: '▤', permission: 'knowledge:read' }
      ]
    },
    {
      label: '主数据',
      items: [
        { path: '/equipments', label: '设备台账', icon: '⚙', permission: 'equipment:read' },
        { path: '/parameters', label: '参数库', icon: '≡', permission: 'parameter:read' },
        { path: '/sensors', label: '传感器', icon: '◎', permission: 'sensor:read' },
        { path: '/points', label: '测点与阈值', icon: '⌁', permission: 'point:read' }
      ]
    },
    {
      label: '治理',
      items: [
        { path: '/equipments/import', label: '批量导入', icon: '⇪', permission: 'equipment:import' },
        { path: '/audits', label: '审计日志', icon: '☰', permission: 'audit:read' },
        { path: '/integration', label: '集成状态', icon: '⇄', permission: 'integration:read' }
      ]
    }
  ]

  // P2 菜单挂载：服务端 /api/v1/menus（含 platformCode/sort）优先；
  // 菜单为空时回退到本地静态导航，二者都走同一份权限过滤。
  const visibleGroups = $derived.by(() =>
    mountMenuGroups($auth.menus, staticGroups)
      .map((group) => ({
        ...group,
        items: group.items.filter((item) => hasPermissionFrom($auth, item.permission))
      }))
      .filter((group) => group.items.length > 0)
  )

  function isActive(path: string): boolean {
    if (path === '/equipments') return activePath === '/equipments' || activePath.startsWith('/equipments/')
    if (path === '/points') return activePath === '/points' || activePath.startsWith('/points/')
    if (path === '/monitor') return activePath === '/monitor' || activePath.startsWith('/monitor/')
    if (path === '/faults') return activePath === '/faults' || activePath.startsWith('/faults/')
    if (path === '/hazards') return activePath === '/hazards' || activePath.startsWith('/hazards/')
    if (path === '/workorders') return activePath === '/workorders' || activePath.startsWith('/workorders/')
    if (path === '/ai/qa') return activePath === '/ai/qa'
    if (path === '/integration') return activePath === '/integration' || activePath === '/platform/integration'
    return activePath === path
  }

  function go(path: string): void {
    navigate(path)
  }

  const initials = $derived((user?.displayName || user?.username || 'U').slice(0, 1).toUpperCase())
</script>

<div class="app-shell">
  <aside class="sidebar" aria-label="主导航">
    <div class="brand">
      <div class="brand-mark">P</div>
      <div>
        <div class="brand-title">PDM 预测性维护</div>
        <div class="brand-sub">P2 · Integration &amp; Release</div>
      </div>
    </div>

    {#each visibleGroups as group (group.label)}
      <div class="nav-section-label">{group.label}</div>
      <ul class="nav-list">
        {#each group.items as item (item.path)}
          <li>
            <a
              href={item.path}
              class="nav-link"
              class:active={isActive(item.path)}
              aria-current={isActive(item.path) ? 'page' : undefined}
              title={item.platformCode ? `平台菜单：${item.platformCode}` : undefined}
              data-platform-code={item.platformCode || undefined}
              onclick={(event) => {
                event.preventDefault()
                go(item.path)
              }}
            >
              <span class="nav-icon" aria-hidden="true">{iconGlyph(item.icon)}</span>
              {item.label}
            </a>
          </li>
        {/each}
      </ul>
    {/each}

    <div class="sidebar-foot">
      <div><strong>阶段</strong> P2 平台集成与上线</div>
      <div>SSO · 组织/用户同步 · 菜单挂载 · 告警出站 · 模型熔断 · 构建证据对齐</div>
    </div>
  </aside>

  <div class="main-area">
    <header class="topbar">
      <div class="topbar-left">
        <span class="crumb">PDM</span>
        <span class="crumb">/</span>
        <span class="topbar-title">{title}</span>
      </div>
      <div class="topbar-right">
        {#if user}
          <div class="user-chip">
            <div class="avatar" aria-hidden="true">{initials}</div>
            <div class="user-meta">
              <div class="user-name">{user.displayName} <span class="cell-muted">@{user.username}</span></div>
              <div class="user-org">
                {user.orgName || `组织 ${user.orgId}`} · {user.roles.map(roleLabel).join(' / ')}
              </div>
            </div>
          </div>
          <button type="button" class="btn btn-sm btn-ghost" onclick={onlogout}>退出</button>
        {/if}
      </div>
    </header>

    <main class="page">
      {@render children()}
    </main>
  </div>
</div>
