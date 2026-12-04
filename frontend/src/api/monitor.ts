import { api } from './client'
import type { MonitorDevice, MonitorDeviceQuery, MonitorDevicePage, MonitorOverview } from './types'

function cleanParams<T extends object>(query: T): Record<string, unknown> {
  return Object.fromEntries(
    Object.entries(query as Record<string, unknown>).filter(
      ([, value]) => value !== '' && value !== undefined && value !== null
    )
  )
}

/** 首页概览：3 s 轮询入口，数据新鲜度由 generatedAt 展示。 */
export async function getMonitorOverview(): Promise<MonitorOverview> {
  const { data } = await api.get<MonitorOverview>('/api/v1/monitor/overview')
  return data
}

/** 在线监测设备列表：online/alarmLevel/orgId 均为服务端过滤，前端不二次裁剪。 */
export async function listMonitorDevices(query: MonitorDeviceQuery = {}): Promise<MonitorDevicePage> {
  const { data } = await api.get<MonitorDevicePage>('/api/v1/monitor/devices', {
    params: cleanParams(query)
  })
  return data
}

/** 设备监测详情：包含测点最新值与 online/lastSeenAt 置灰依据。 */
export async function getMonitorDevice(id: string): Promise<MonitorDevice> {
  const { data } = await api.get<MonitorDevice>(`/api/v1/monitor/devices/${id}`)
  return data
}

export type { MonitorDevicePage }
