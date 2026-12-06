import { api } from './client'
import type {
  CompensateResponse,
  IntegrationStatus,
  MenuItem,
  ModelStatus,
  VersionResponse
} from './types'

/** P2：构建版本（证据对齐用，公开接口）。 */
export async function getVersion(): Promise<VersionResponse> {
  const { data } = await api.get<VersionResponse>('/api/v1/version')
  return data
}

/** P2：当前用户可见的平台菜单树（平台挂载 code / 排序 / 权限过滤由服务端完成）。 */
export async function getMenus(): Promise<MenuItem[]> {
  const { data } = await api.get<{ items: MenuItem[] }>('/api/v1/menus')
  return data.items || []
}

/** P2：集成模式、同步/出站积压与模型熔断概览。 */
export async function getIntegrationStatus(): Promise<IntegrationStatus> {
  const { data } = await api.get<IntegrationStatus>('/api/v1/integration/status')
  return data
}

/** P2：模型服务心跳/熔断状态。 */
export async function getModelStatus(): Promise<ModelStatus> {
  const { data } = await api.get<ModelStatus>('/api/v1/integration/model/status')
  return data
}

/** P2：手动探活一次（ADMIN / integration:write）。 */
export async function probeModel(): Promise<ModelStatus> {
  const { data } = await api.post<ModelStatus>('/api/v1/integration/model/probe')
  return data
}

/**
 * P2：模型补偿。requestId 由服务端固定为 cmp:<adviceId>，
 * 重试复用同一键，前端不要自行生成/改写。
 */
export async function compensateAdvice(id: string): Promise<CompensateResponse> {
  const { data } = await api.post<CompensateResponse>(`/api/v1/ai/advices/${id}/compensate`)
  return data
}
