import { api } from './client'
import type {
  Equipment,
  EquipmentBatchCreate,
  EquipmentCreate,
  EquipmentListQuery,
  EquipmentUpdate,
  ImportCommitResult,
  ImportReport,
  Page
} from './types'

export async function listEquipments(query: EquipmentListQuery = {}): Promise<Page<Equipment>> {
  const { data } = await api.get<Page<Equipment>>('/api/v1/equipments', { params: cleanParams(query) })
  return data
}

export async function listAllEquipments(): Promise<Equipment[]> {
  const first = await listEquipments({ page: 1, size: 200 })
  const items = [...first.items]
  const pages = Math.ceil(first.total / 200)
  for (let page = 2; page <= pages; page += 1) {
    const next = await listEquipments({ page, size: 200 })
    items.push(...next.items)
  }
  return items
}

export async function getEquipment(id: string): Promise<Equipment> {
  const { data } = await api.get<Equipment>(`/api/v1/equipments/${id}`)
  return data
}

export async function createEquipment(payload: EquipmentCreate): Promise<Equipment> {
  const { data } = await api.post<Equipment>('/api/v1/equipments', payload)
  return data
}

export async function updateEquipment(id: string, payload: EquipmentUpdate): Promise<Equipment> {
  const { data } = await api.put<Equipment>(`/api/v1/equipments/${id}`, payload)
  return data
}

export async function deleteEquipment(id: string): Promise<void> {
  await api.delete(`/api/v1/equipments/${id}`)
}

export async function restoreEquipment(id: string, version: number): Promise<Equipment> {
  const { data } = await api.post<Equipment>(`/api/v1/equipments/${id}/restore`, { version })
  return data
}

export async function batchCreateEquipments(items: EquipmentCreate[]): Promise<{ created: number; items: Equipment[] }> {
  const payload: EquipmentBatchCreate = { items }
  const { data } = await api.post<{ created: number; items: Equipment[] }>('/api/v1/equipments/batch', payload)
  return data
}

export type EquipmentExportQuery = Pick<EquipmentListQuery, 'keyword' | 'orgId' | 'type' | 'status'>

export async function exportEquipmentsCsv(query: EquipmentExportQuery = {}): Promise<Blob> {
  const { data } = await api.get<Blob>('/api/v1/equipments/export', {
    params: { ...cleanParams(query), format: 'csv' },
    responseType: 'blob'
  })
  return data
}

export async function downloadImportTemplate(): Promise<Blob> {
  const { data } = await api.get<Blob>('/api/v1/equipments/import/template', { responseType: 'blob' })
  return data
}

export async function validateImport(file: File): Promise<ImportReport> {
  const form = new FormData()
  form.append('file', file)
  const { data } = await api.post<ImportReport>('/api/v1/equipments/import/validate', form, {
    timeout: 120_000
  })
  return data
}

export async function commitImport(batchNo: string): Promise<ImportCommitResult> {
  const { data } = await api.post<ImportCommitResult>('/api/v1/equipments/import/commit', { batchNo })
  return data
}

export async function getImportBatch(batchNo: string): Promise<ImportReport> {
  const { data } = await api.get<ImportReport>(`/api/v1/equipments/import/${encodeURIComponent(batchNo)}`)
  return data
}

function cleanParams<T extends object>(query: T): Record<string, unknown> {
  return Object.fromEntries(
    Object.entries(query as Record<string, unknown>).filter(
      ([, value]) => value !== '' && value !== undefined && value !== null
    )
  )
}
