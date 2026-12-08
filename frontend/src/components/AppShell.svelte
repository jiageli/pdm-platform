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

  interface NavChild {
    path: string
    label: string
    permission?: string
  }

  interface NavGroup {
    label: string
    path?: string
    permission?: string
    icon?: string
    children?: NavChild[]
  }

  const ICON_GLYPHS: Record<string, string> = {
    dashboard: '▦', equipment: '⚙', monitor: '⚠', health: '♡', algorithm: '≡', knowledge: '📖'
  }

  function iconGlyph(icon?: string | null): string {
    if (!icon) return '•'
    return ICON_GLYPHS[icon] || '•'
  }

  // 顶部一级导航固定 6 项；二级入口沿用现有 URL，不新增语义。
  const PRIMARY_NAV: NavGroup[] = [
    { label: '首页', path: '/dashboard', permission: 'stats:read', icon: 'dashboard' },
    {
      label: '设备管理',
      permission: 'equipment:read',
      icon: 'equipment',
      children: [
        { path: '/equipments', label: '设备台账', permission: 'equipment:read' },
        { path: '/parameters', label: '参数库', permission: 'parameter:read' },
        { path: '/sensors', label: '传感器', permission: 'sensor:read' },
        { path: '/points', label: '测点与阈值', permission: 'point:read' },
        { path: '/equipments/import', label: '批量导入', permission: 'equipment:import' }
      ]
    },
    {
      label: '检测预警',
      permission: 'monitor:read',
      icon: 'monitor',
      children: [
        { path: '/monitor', label: '在线监测', permission: 'monitor:read' },
        { path: '/alarms', label: '告警清单', permission: 'alarm:read' },
        { path: '/faults', label: '故障清单', permission: 'fault:read' },
        { path: '/hazards', label: '隐患清单', permission: 'hazard:read' },
        { path: '/workorders', label: '工单中心', permission: 'workorder:read' }
      ]
    },
    {
      label: '智能诊断',
      permission: 'health:read',
      icon: 'health',
      children: [
        { path: '/equipments', label: '健康诊断', permission: 'health:read' },
        { path: '/equipments', label: '运行档案', permission: 'archive:read' },
        { path: '/ai/qa', label: '智能问答', permission: 'ai:ask' }
      ]
    },
    {
      label: '算法管理',
      permission: 'threshold:read',
      icon: 'algorithm',
      children: [
        { path: '/algorithms?tab=threshold', label: '阈值管理', permission: 'threshold:read' },
        { path: '/algorithms?tab=health', label: '健康评估', permission: 'threshold:read' },
        { path: '/algorithms?tab=feedback', label: '故障反馈优化', permission: 'threshold:read' }
      ]
    },
    { label: '知识库管理', path: '/knowledge', permission: 'knowledge:read', icon: 'knowledge' }
  ]

  let openMenu = $state('')

  const visibleNav = $derived.by(() =>
    PRIMARY_NAV.filter((item) => {
      if (item.children?.length) {
        return item.children.some((child) => !child.permission || hasPermissionFrom($auth, child.permission))
      }
      return !item.permission || hasPermissionFrom($auth, item.permission)
    }).map((item) => ({
      ...item,
      children: item.children?.filter((child) => !child.permission || hasPermissionFrom($auth, child.permission))
    }))
  )

  function pathOnly(path: string): string {
    return path.split('?')[0]
  }

  function isActive(path: string): boolean {
    const target = pathOnly(path)
    if (target === '/equipments') return activePath === '/equipments' || activePath.startsWith('/equipments/')
    if (target === '/points') return activePath === '/points' || activePath.startsWith('/points/')
    if (target === '/monitor') return activePath === '/monitor' || activePath.startsWith('/monitor/')
    if (target === '/faults') return activePath === '/faults' || activePath.startsWith('/faults/')
    if (target === '/hazards') return activePath === '/hazards' || activePath.startsWith('/hazards/')
    if (target === '/workorders') return activePath === '/workorders' || activePath.startsWith('/workorders/')
    if (target === '/integration') return activePath === '/integration' || activePath === '/platform/integration'
    return activePath === target
  }

  function isGroupActive(item: NavGroup): boolean {
    if (!item.children?.length) return Boolean(item.path && isActive(item.path))
    if (item.label === '设备管理') {
      return ['/equipments', '/parameters', '/sensors', '/points'].some(
        (prefix) => activePath === prefix || activePath.startsWith(`${prefix}/`)
      )
    }
    if (item.label === '检测预警') {
      return ['/monitor', '/alarms', '/faults', '/hazards', '/workorders'].some(
        (prefix) => activePath === prefix || activePath.startsWith(`${prefix}/`)
      )
    }
    if (item.label === '智能诊断') {
      return activePath === '/ai/qa' || activePath.endsWith('/health') || activePath.endsWith('/archive')
    }
    if (item.label === '算法管理') return activePath === '/algorithms'
    return false
  }

  function go(path: string): void {
    openMenu = ''
    navigate(path)
  }

  function toggleMenu(label: string): void {
    openMenu = openMenu === label ? '' : label
  }

  function onWindowClick(event: MouseEvent): void {
    const target = event.target as HTMLElement | null
    if (!target || !target.closest('.nav-group')) openMenu = ''
  }

  function onWindowKeydown(event: KeyboardEvent): void {
    if (event.key === 'Escape') openMenu = ''
  }

  const initials = $derived((user?.displayName || user?.username || 'U').slice(0, 1).toUpperCase())
  const canAudit = $derived(hasPermissionFrom($auth, 'audit:read'))
  const canIntegration = $derived(hasPermissionFrom($auth, 'integration:read'))
</script>

<svelte:window onclick={onWindowClick} onkeydown={onWindowKeydown} />

<div class="app-shell">
  <header class="app-header">
    <div class="header-inner">
      <a
        class="brand"
        href="/dashboard"
        onclick={(event) => {
          event.preventDefault()
          go('/dashboard')
        }}
      >
        <div class="brand-mark">P</div>
        <div>
          <div class="brand-title">设备预测性维护</div>
          <div class="brand-sub">PDM 智能运维平台</div>
        </div>
      </a>

      <nav class="top-nav" aria-label="主导航">
        {#each visibleNav as item (item.label)}
          {#if item.children?.length}
            <div class="nav-group">
              <button
                type="button"
                class="nav-item nav-trigger"
                class:active={isGroupActive(item)}
                aria-haspopup="menu"
                aria-expanded={openMenu === item.label}
                onclick={() => toggleMenu(item.label)}
              >
                <span class="nav-glyph" aria-hidden="true">{iconGlyph(item.icon)}</span>
                {item.label}
                <span class="nav-caret" aria-hidden="true">▾</span>
              </button>
              {#if openMenu === item.label}
                <div class="nav-dropdown" role="menu">
                  {#each item.children as child (child.label)}
                    <a
                      href={child.path}
                      role="menuitem"
                      class:active={isActive(child.path) && (item.label !== '智能诊断' || child.label === '智能问答')}
                      onclick={(event) => {
                        event.preventDefault()
                        go(child.path)
                      }}
                    >
                      {child.label}
                    </a>
                  {/each}
                </div>
              {/if}
            </div>
          {:else}
            <a
              class="nav-item"
              class:active={isActive(item.path || '')}
              href={item.path}
              aria-current={isActive(item.path || '') ? 'page' : undefined}
              onclick={(event) => {
                event.preventDefault()
                go(item.path || '/dashboard')
              }}
            >
              <span class="nav-glyph" aria-hidden="true">{iconGlyph(item.icon)}</span>
              {item.label}
            </a>
          {/if}
        {/each}
      </nav>

      <div class="header-right">
        <span class="topbar-title" title={title}>{title}</span>
        {#if user}
          <div class="nav-group user-menu">
            <button
              type="button"
              class="user-chip"
              aria-haspopup="menu"
              aria-expanded={openMenu === 'user'}
              onclick={() => toggleMenu('user')}
            >
              <span class="avatar" aria-hidden="true">{initials}</span>
              <span class="user-meta">
                <span class="user-name">{user.displayName}</span>
                <span class="user-org">{user.orgName || `组织 ${user.orgId}`} · {user.roles.map(roleLabel).join(' / ')}</span>
              </span>
              <span class="nav-caret" aria-hidden="true">▾</span>
            </button>
            {#if openMenu === 'user'}
              <div class="nav-dropdown user-dropdown" role="menu">
                {#if canAudit}
                  <a href="/audits" role="menuitem" onclick={(event) => { event.preventDefault(); go('/audits') }}>审计日志</a>
                {/if}
                {#if canIntegration}
                  <a href="/integration" role="menuitem" onclick={(event) => { event.preventDefault(); go('/integration') }}>系统管理</a>
                {/if}
                <button type="button" class="dropdown-action" role="menuitem" onclick={onlogout}>退出登录</button>
              </div>
            {/if}
          </div>
        {/if}
      </div>
    </div>
  </header>

  <main class="page">
    {@render children()}
  </main>
</div>
