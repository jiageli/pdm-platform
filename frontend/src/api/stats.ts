import { api } from './client'
import type { HealthResponse, OrgNode, StatsOverview } from './types'

export async function getHealth(): Promise<HealthResponse> {
  const { data } = await api.get<HealthResponse>('/api/v1/health')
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
