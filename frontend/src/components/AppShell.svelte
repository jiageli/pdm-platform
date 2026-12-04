<script lang="ts">
  import type { Snippet } from 'svelte'
  import { auth, hasPermissionFrom, roleLabel } from '../stores/auth'
  import { navigate } from '../router'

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
  }

  interface NavGroup {
    label: string
    items: NavItem[]
  }

  const groups: NavGroup[] = [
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
        { path: '/audits', label: '审计日志', icon: '☰', permission: 'audit:read' }
      ]
    }
  ]

  const visibleGroups = $derived(
    groups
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
        <div class="brand-sub">P0-B · Telemetry &amp; Alarm</div>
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
              onclick={(event) => {
                event.preventDefault()
                go(item.path)
              }}
            >
              <span class="nav-icon" aria-hidden="true">{item.icon}</span>
              {item.label}
            </a>
          </li>
        {/each}
      </ul>
    {/each}

    <div class="sidebar-foot">
      <div><strong>阶段</strong> P0-B 时序接入与告警</div>
      <div>监测 3 s 轮询 · 告警 10 s 增量 · 组织闭包由服务端过滤</div>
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
