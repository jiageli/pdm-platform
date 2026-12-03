import { api } from './client'
import type {
  Page,
  Point,
  PointCreate,
  PointListQuery,
  PointUpdate,
  ThresholdSet,
  ThresholdUpdateRequest
} from './types'

export async function listPoints(query: PointListQuery = {}): Promise<Page<Point>> {
  const params = Object.fromEntries(Object.entries(query).filter(([, v]) => v !== '' && v !== undefined))
  const { data } = await api.get<Page<Point>>('/api/v1/points', { params })
  return data
}

export async function getPoint(id: string): Promise<Point> {
  const { data } = await api.get<Point>(`/api/v1/points/${id}`)
  return data
}

export async function createPoint(payload: PointCreate): Promise<Point> {
  const { data } = await api.post<Point>('/api/v1/points', payload)
  return data
}

export async function updatePoint(id: string, payload: PointUpdate): Promise<Point> {
  const { data } = await api.put<Point>(`/api/v1/points/${id}`, payload)
  return data
}

export async function deletePoint(id: string): Promise<void> {
  await api.delete(`/api/v1/points/${id}`)
}

export async function getThresholds(pointId: string): Promise<ThresholdSet> {
  const { data } = await api.get<ThresholdSet>(`/api/v1/points/${pointId}/thresholds`)
  return data
}

export async function putThresholds(pointId: string, payload: ThresholdUpdateRequest): Promise<ThresholdSet> {
  const { data } = await api.put<ThresholdSet>(`/api/v1/points/${pointId}/thresholds`, payload)
  return data
}
