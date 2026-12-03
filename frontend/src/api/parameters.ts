import { api } from './client'
import type {
  Page,
  Parameter,
  ParameterCreate,
  ParameterReferences,
  ParameterUpdate
} from './types'

export interface ParameterListQuery {
  keyword?: string
  page?: number
  size?: number
}

export async function listParameters(query: ParameterListQuery = {}): Promise<Page<Parameter>> {
  const params = Object.fromEntries(Object.entries(query).filter(([, v]) => v !== '' && v !== undefined))
  const { data } = await api.get<Page<Parameter>>('/api/v1/parameters', { params })
  return data
}

export async function getParameter(id: string): Promise<Parameter> {
  const { data } = await api.get<Parameter>(`/api/v1/parameters/${id}`)
  return data
}

export async function createParameter(payload: ParameterCreate): Promise<Parameter> {
  const { data } = await api.post<Parameter>('/api/v1/parameters', payload)
  return data
}

export async function updateParameter(id: string, payload: ParameterUpdate): Promise<Parameter> {
  const { data } = await api.put<Parameter>(`/api/v1/parameters/${id}`, payload)
  return data
}

export async function deleteParameter(id: string): Promise<void> {
  await api.delete(`/api/v1/parameters/${id}`)
}

export async function getParameterReferences(id: string): Promise<ParameterReferences> {
  const { data } = await api.get<ParameterReferences>(`/api/v1/parameters/${id}/references`)
  return data
}

/** Used by sensor/point forms; keeps the openapi default size but fetches all pages. */
export async function listAllParameters(): Promise<Parameter[]> {
  const first = await listParameters({ page: 1, size: 200 })
  const items = [...first.items]
  const pages = Math.ceil(first.total / 200)
  for (let page = 2; page <= pages; page += 1) {
    const next = await listParameters({ page, size: 200 })
    items.push(...next.items)
  }
  return items
}
