import { api } from './client'
import type { AuditListQuery, AuditLog, Page } from './types'

export async function listAudits(query: AuditListQuery = {}): Promise<Page<AuditLog>> {
  const params = Object.fromEntries(Object.entries(query).filter(([, v]) => v !== '' && v !== undefined))
  const { data } = await api.get<Page<AuditLog>>('/api/v1/audits', { params })
  return data
}

export async function getAudit(id: string): Promise<AuditLog> {
  const { data } = await api.get<AuditLog>(`/api/v1/audits/${id}`)
  return data
}
