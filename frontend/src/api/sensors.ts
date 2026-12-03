import { api } from './client'
import type { Page, Sensor, SensorCreate, SensorListQuery, SensorUpdate } from './types'

export async function listSensors(query: SensorListQuery = {}): Promise<Page<Sensor>> {
  const params = Object.fromEntries(Object.entries(query).filter(([, v]) => v !== '' && v !== undefined))
  const { data } = await api.get<Page<Sensor>>('/api/v1/sensors', { params })
  return data
}

export async function listAllSensors(query: Omit<SensorListQuery, 'page' | 'size'> = {}): Promise<Sensor[]> {
  const first = await listSensors({ ...query, page: 1, size: 200 })
  const items = [...first.items]
  const pages = Math.ceil(first.total / 200)
  for (let page = 2; page <= pages; page += 1) {
    const next = await listSensors({ ...query, page, size: 200 })
    items.push(...next.items)
  }
  return items
}

export async function getSensor(id: string): Promise<Sensor> {
  const { data } = await api.get<Sensor>(`/api/v1/sensors/${id}`)
  return data
}

export async function createSensor(payload: SensorCreate): Promise<Sensor> {
  const { data } = await api.post<Sensor>('/api/v1/sensors', payload)
  return data
}

export async function updateSensor(id: string, payload: SensorUpdate): Promise<Sensor> {
  const { data } = await api.put<Sensor>(`/api/v1/sensors/${id}`, payload)
  return data
}

export async function deleteSensor(id: string): Promise<void> {
  await api.delete(`/api/v1/sensors/${id}`)
}
