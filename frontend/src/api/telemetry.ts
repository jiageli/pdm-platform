import { api } from './client'
import type {
  CollectorHeartbeatResponse,
  DeviceTokenCreateRequest,
  DeviceTokenCreated,
  Page,
  QualityEvent,
  QualityEventQuery,
  SeriesQuery,
  SeriesResponse,
  TelemetryBatchRequest,
  TelemetryIngestResult,
  TelemetryLatestResponse
} from './types'

function cleanParams<T extends object>(query: T): Record<string, unknown> {
  return Object.fromEntries(
    Object.entries(query as Record<string, unknown>).filter(
      ([, value]) => value !== '' && value !== undefined && value !== null
    )
  )
}

/**
 * 趋势读接口：provider 为 TimeSeriesStore，handler 不直接写 SQL。
 * `point` 同时接受 pointId 或 pointCode；range=1h/24h/7d 由服务端预设降采样。
 */
export async function getSeries(equipmentId: string, query: SeriesQuery): Promise<SeriesResponse> {
  const { data } = await api.get<SeriesResponse>(`/api/v1/equipments/${equipmentId}/series`, {
    params: cleanParams(query)
  })
  return data
}

/** 兼容别名（openapi 标记 deprecated），仅用于旧链接兼容，新页面统一走 equipments series。 */
export async function getDeviceSeries(deviceId: string, query: SeriesQuery): Promise<SeriesResponse> {
  const { data } = await api.get<SeriesResponse>(`/api/v1/devices/${deviceId}/series`, {
    params: cleanParams(query)
  })
  return data
}

export async function getLatestValues(deviceId: string, pointId?: string): Promise<TelemetryLatestResponse> {
  const { data } = await api.get<TelemetryLatestResponse>('/api/v1/telemetry/latest', {
    params: cleanParams({ deviceId, pointId })
  })
  return data
}

export async function listQualityEvents(query: QualityEventQuery = {}): Promise<Page<QualityEvent>> {
  const { data } = await api.get<Page<QualityEvent>>('/api/v1/telemetry/quality', {
    params: cleanParams(query)
  })
  return data
}

/** 设备 Token 明文仅在本响应出现一次；页面不得缓存/回写 localStorage。 */
export async function createDeviceToken(
  equipmentId: string,
  payload: DeviceTokenCreateRequest
): Promise<DeviceTokenCreated> {
  const { data } = await api.post<DeviceTokenCreated>(`/api/v1/equipments/${equipmentId}/tokens`, payload)
  return data
}

export async function revokeDeviceToken(equipmentId: string, tokenId: string): Promise<void> {
  await api.delete(`/api/v1/equipments/${equipmentId}/tokens/${tokenId}`)
}

/**
 * 采集端接口的前端镜像，仅用于联调/测试与错误码展示；浏览器页面不直接写入遥测。
 * 设备 Token 通过 `X-Device-Token` 传递，普通用户 JWT 不应调用批量上报。
 */
export async function ingestTelemetry(
  payload: TelemetryBatchRequest,
  options: { deviceToken?: string } = {}
): Promise<TelemetryIngestResult> {
  const { data } = await api.post<TelemetryIngestResult>('/api/v1/telemetry/points', payload, {
    headers: options.deviceToken ? { 'X-Device-Token': options.deviceToken } : undefined
  })
  return data
}

export async function sendHeartbeat(payload: {
  deviceId: string
  agentVersion: string
  buffered: number
  sentAt: string
}): Promise<CollectorHeartbeatResponse> {
  const { data } = await api.post<CollectorHeartbeatResponse>('/api/v1/telemetry/heartbeat', payload)
  return data
}
