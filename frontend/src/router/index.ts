export interface RouteDef {
  path: string
  name: string
  permission?: string
  public?: boolean
}

export interface RouteMatch {
  route: RouteDef | null
  params: Record<string, string>
}

export const ROUTES: RouteDef[] = [
  { path: '/login', name: 'login', public: true },
  { path: '/sso/callback', name: 'sso-callback', public: true },
  { path: '/403', name: 'forbidden' },
  { path: '/dashboard', name: 'dashboard', permission: 'stats:read' },
  { path: '/monitor', name: 'monitor', permission: 'monitor:read' },
  { path: '/monitor/devices/:id', name: 'monitor-device', permission: 'monitor:read' },
  { path: '/alarms', name: 'alarms', permission: 'alarm:read' },
  { path: '/equipments', name: 'equipment-list', permission: 'equipment:read' },
  { path: '/equipments/new', name: 'equipment-new', permission: 'equipment:write' },
  { path: '/equipments/import', name: 'equipment-import', permission: 'equipment:import' },
  { path: '/import', name: 'equipment-import', permission: 'equipment:import' },
  { path: '/equipments/:id', name: 'equipment-detail', permission: 'equipment:read' },
  { path: '/equipments/:id/edit', name: 'equipment-edit', permission: 'equipment:write' },
  { path: '/parameters', name: 'parameters', permission: 'parameter:read' },
  { path: '/sensors', name: 'sensors', permission: 'sensor:read' },
  { path: '/points', name: 'points', permission: 'point:read' },
  { path: '/points/:id/thresholds', name: 'thresholds', permission: 'threshold:read' },
  { path: '/faults', name: 'faults', permission: 'fault:read' },
  { path: '/faults/:id', name: 'fault-detail', permission: 'fault:read' },
  { path: '/hazards', name: 'hazards', permission: 'hazard:read' },
  { path: '/hazards/:id', name: 'hazard-detail', permission: 'hazard:read' },
  { path: '/workorders', name: 'workorders', permission: 'workorder:read' },
  { path: '/workorders/:id', name: 'workorder-detail', permission: 'workorder:read' },
  { path: '/equipments/:id/health', name: 'equipment-health', permission: 'health:read' },
  { path: '/equipments/:id/archive', name: 'equipment-archive', permission: 'archive:read' },
  { path: '/ai/qa', name: 'qa', permission: 'ai:ask' },
  { path: '/knowledge', name: 'knowledge', permission: 'knowledge:read' },
  { path: '/algorithms', name: 'algorithms', permission: 'threshold:read' },
  { path: '/audits', name: 'audits', permission: 'audit:read' },
  { path: '/integration', name: 'integration', permission: 'integration:read' },
  { path: '/platform/integration', name: 'integration', permission: 'integration:read' }
]

function splitPath(path: string): string[] {
  return path.split('/').filter(Boolean)
}

export function matchPath(pattern: string, pathname: string): Record<string, string> | null {
  const patternParts = splitPath(pattern)
  const pathParts = splitPath(pathname)
  if (patternParts.length !== pathParts.length) return null
  const params: Record<string, string> = {}
  for (let i = 0; i < patternParts.length; i += 1) {
    const expected = patternParts[i]
    const actual = pathParts[i]
    if (expected.startsWith(':')) {
      if (!actual) return null
      params[expected.slice(1)] = decodeURIComponent(actual)
    } else if (expected !== actual) {
      return null
    }
  }
  return params
}

export function matchRoute(pathname: string, routes: RouteDef[] = ROUTES): RouteMatch {
  for (const route of routes) {
    const params = matchPath(route.path, pathname)
    if (params) return { route, params }
  }
  return { route: null, params: {} }
}

export function currentLocation(): string {
  if (typeof window === 'undefined') return '/'
  return `${window.location.pathname}${window.location.search}`
}

export function navigate(to: string, options: { replace?: boolean; silent?: boolean } = {}): void {
  if (typeof window === 'undefined') return
  const target = to.startsWith('/') ? to : `/${to}`
  const current = currentLocation()
  if (current === target) {
    if (!options.silent) window.dispatchEvent(new CustomEvent('pdm:navigate'))
    return
  }
  if (options.replace) window.history.replaceState({}, '', target)
  else window.history.pushState({}, '', target)
  if (!options.silent) window.dispatchEvent(new CustomEvent('pdm:navigate'))
}

export function redirectToLogin(): void {
  if (typeof window === 'undefined') return
  if (window.location.pathname === '/login') return
  const redirect = encodeURIComponent(currentLocation())
  navigate(`/login?redirect=${redirect}`, { replace: true })
}

export function queryParam(name: string): string | null {
  if (typeof window === 'undefined') return null
  return new URLSearchParams(window.location.search).get(name)
}

export type AccessDecision = 'ok' | 'login' | 'forbidden' | 'not-found'

export function evaluateAccess(
  match: RouteMatch,
  hasToken: boolean,
  hasPermission: (permission: string) => boolean
): AccessDecision {
  if (!match.route) return hasToken ? 'not-found' : 'login'
  if (match.route.public) return 'ok'
  if (!hasToken) return 'login'
  if (match.route.permission && !hasPermission(match.route.permission)) return 'forbidden'
  return 'ok'
}
