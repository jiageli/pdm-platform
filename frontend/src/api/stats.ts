import { api } from './client'
import type { HealthResponse, HealthTrendRange, HealthTrendResponse, OrgNode, StatsOverview } from './types'

export async function getHealth(): Promise<HealthResponse> {
  const { data } = await api.get<HealthResponse>('/api/v1/health')
  return data
}

/** 健康度历史趋势：只读 health_changes 聚合；无数据返回 hasData=false。 */
export async function getHealthTrend(range: HealthTrendRange = '24h'): Promise<HealthTrendResponse> {
  const { data } = await api.get<HealthTrendResponse>('/api/v1/health/trend', { params: { range } })
  return data
}

export async function getStatsOverview(): Promise<StatsOverview> {
  const { data } = await api.get<StatsOverview>('/api/v1/stats/overview')
  return data
}

export async function getOrgTree(): Promise<OrgNode[]> {
  const { data } = await api.get<{ items: OrgNode[] }>('/api/v1/orgs/tree')
  return data.items
}

export function flattenOrgTree(nodes: OrgNode[], depth = 0): Array<OrgNode & { depth: number }> {
  return nodes.flatMap((node) => [
    { ...node, depth },
    ...flattenOrgTree(node.children || [], depth + 1)
  ])
}
