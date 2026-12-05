import { api, isApiError } from './client'
import { severityWireValue } from '../utils/p1'
import type {
  Advice,
  AdviceGenerateRequest,
  AdviceListQuery,
  AlarmToFaultRequest,
  ArchiveEvent,
  ArchiveListQuery,
  DiagnosisDetail,
  DiagnosisRequest,
  FaultCloseRequest,
  FaultCreateRequest,
  FaultEvent,
  FaultListQuery,
  FaultUpdateRequest,
  FeedbackRequest,
  Hazard,
  HazardCloseRequest,
  HazardCreateRequest,
  HazardListQuery,
  HazardUpdateRequest,
  HealthChange,
  HealthReport,
  HealthSnapshot,
  KnowledgeBase,
  KnowledgeBaseCreateRequest,
  KnowledgeBaseUpdateRequest,
  KnowledgeDocument,
  KnowledgeDocumentCreateRequest,
  KnowledgeDocumentSummary,
  KnowledgeDocumentUpdateRequest,
  KnowledgeSearchRequest,
  KnowledgeSearchResponse,
  Page,
  QaAnswer,
  QaAskRequest,
  QaMessage,
  QaSession,
  WorkOrder,
  WorkOrderCreateRequest,
  WorkOrderListQuery,
  WorkOrderTransitionRequest,
  WorkOrderUpdateRequest
} from './types'

function cleanParams<T extends object>(query: T): Record<string, unknown> {
  return Object.fromEntries(
    Object.entries(query as Record<string, unknown>).filter(
      ([, value]) => value !== '' && value !== undefined && value !== null
    )
  )
}

// ---------------------------------------------------------------------------
// 故障 / 隐患 / 工单
// ---------------------------------------------------------------------------

/**
 * 契约差异兼容：openapi 的 Severity 为 CRITICAL/MAJOR/MINOR/INFO，当前后端
 * 运行时仍校验 CRITICAL/HIGH/MEDIUM/LOW。先按后端实际值提交；若后端已对齐
 * openapi 并返回 severity 字段 400，则用原值重试一次（校验失败无副作用）。
 * 根因修复（后端或 openapi 任一侧对齐）后，此兼容层可删除。
 */
function isSeverityEnumError(error: unknown): boolean {
  return isApiError(error) && error.status === 400 && (error.field === 'severity' || /severity/i.test(error.message))
}

async function withSeverityCompat<T>(payload: object, send: (body: object) => Promise<T>): Promise<T> {
  const record = payload as Record<string, unknown>
  const severity = typeof record.severity === 'string' ? record.severity : undefined
  const wire = severityWireValue(severity)
  if (!wire || wire === severity) return send(payload)
  try {
    return await send({ ...record, severity: wire })
  } catch (error) {
    if (isSeverityEnumError(error)) return send(payload)
    throw error
  }
}

export async function listFaults(query: FaultListQuery = {}): Promise<Page<FaultEvent>> {
  const { data } = await api.get<Page<FaultEvent>>('/api/v1/faults', { params: cleanParams(query) })
  return data
}

export async function getFault(id: string): Promise<FaultEvent> {
  const { data } = await api.get<FaultEvent>(`/api/v1/faults/${id}`)
  return data
}

export async function createFault(payload: FaultCreateRequest): Promise<FaultEvent> {
  return withSeverityCompat(payload, async (body) => {
    const { data } = await api.post<FaultEvent>('/api/v1/faults', body)
    return data
  })
}

export async function updateFault(id: string, payload: FaultUpdateRequest): Promise<FaultEvent> {
  return withSeverityCompat(payload, async (body) => {
    const { data } = await api.put<FaultEvent>(`/api/v1/faults/${id}`, body)
    return data
  })
}

export async function closeFault(id: string, payload: FaultCloseRequest): Promise<FaultEvent> {
  const { data } = await api.post<FaultEvent>(`/api/v1/faults/${id}/close`, payload)
  return data
}

export async function convertAlarmToFault(alarmId: string, payload: AlarmToFaultRequest = {}): Promise<FaultEvent> {
  const { data } = await api.post<FaultEvent>(`/api/v1/alarms/${alarmId}/fault`, payload)
  return data
}

export async function listHazards(query: HazardListQuery = {}): Promise<Page<Hazard>> {
  const { data } = await api.get<Page<Hazard>>('/api/v1/hazards', { params: cleanParams(query) })
  return data
}

export async function getHazard(id: string): Promise<Hazard> {
  const { data } = await api.get<Hazard>(`/api/v1/hazards/${id}`)
  return data
}

export async function createHazard(payload: HazardCreateRequest): Promise<Hazard> {
  return withSeverityCompat(payload, async (body) => {
    const { data } = await api.post<Hazard>('/api/v1/hazards', body)
    return data
  })
}

export async function updateHazard(id: string, payload: HazardUpdateRequest): Promise<Hazard> {
  return withSeverityCompat(payload, async (body) => {
    const { data } = await api.put<Hazard>(`/api/v1/hazards/${id}`, body)
    return data
  })
}

export async function closeHazard(id: string, payload: HazardCloseRequest): Promise<Hazard> {
  const { data } = await api.post<Hazard>(`/api/v1/hazards/${id}/close`, payload)
  return data
}

export async function listWorkOrders(query: WorkOrderListQuery = {}): Promise<Page<WorkOrder>> {
  const { data } = await api.get<Page<WorkOrder>>('/api/v1/workorders', { params: cleanParams(query) })
  return data
}

export async function getWorkOrder(id: string): Promise<WorkOrder> {
  const { data } = await api.get<WorkOrder>(`/api/v1/workorders/${id}`)
  return data
}

export async function createWorkOrder(payload: WorkOrderCreateRequest): Promise<WorkOrder> {
  const { data } = await api.post<WorkOrder>('/api/v1/workorders', payload)
  return data
}

export async function updateWorkOrder(id: string, payload: WorkOrderUpdateRequest): Promise<WorkOrder> {
  const { data } = await api.put<WorkOrder>(`/api/v1/workorders/${id}`, payload)
  return data
}

export async function transitionWorkOrder(id: string, payload: WorkOrderTransitionRequest): Promise<WorkOrder> {
  const { data } = await api.post<WorkOrder>(`/api/v1/workorders/${id}/transitions`, payload)
  return data
}

// ---------------------------------------------------------------------------
// 健康 / 运行档案
// ---------------------------------------------------------------------------
export async function getHealthSnapshot(equipmentId: string): Promise<HealthSnapshot> {
  const { data } = await api.get<HealthSnapshot>(`/api/v1/equipments/${equipmentId}/health`)
  return data
}

export async function getHealthHistory(
  equipmentId: string,
  query: { page?: number; size?: number } = {}
): Promise<Page<HealthChange>> {
  const { data } = await api.get<Page<HealthChange>>(`/api/v1/equipments/${equipmentId}/health-history`, {
    params: cleanParams(query)
  })
  return data
}

export async function getHealthReport(equipmentId: string, windowDays = 30): Promise<HealthReport> {
  const { data } = await api.get<HealthReport>(`/api/v1/equipments/${equipmentId}/health-report`, {
    params: { windowDays }
  })
  return data
}

export async function listArchive(equipmentId: string, query: ArchiveListQuery = {}): Promise<Page<ArchiveEvent>> {
  const { data } = await api.get<Page<ArchiveEvent>>(`/api/v1/equipments/${equipmentId}/archive`, {
    params: cleanParams(query)
  })
  return data
}

// ---------------------------------------------------------------------------
// AI 诊断 / 建议
// ---------------------------------------------------------------------------
export async function createDiagnosis(payload: DiagnosisRequest): Promise<DiagnosisDetail> {
  const { data } = await api.post<DiagnosisDetail>('/api/v1/ai/diagnoses', payload)
  return data
}

export async function getDiagnosis(id: string): Promise<DiagnosisDetail> {
  const { data } = await api.get<DiagnosisDetail>(`/api/v1/ai/diagnoses/${id}`)
  return data
}

export async function listAdvices(query: AdviceListQuery = {}): Promise<Page<Advice>> {
  const { data } = await api.get<Page<Advice>>('/api/v1/ai/advices', { params: cleanParams(query) })
  return data
}

export async function getAdvice(id: string): Promise<Advice> {
  const { data } = await api.get<Advice>(`/api/v1/ai/advices/${id}`)
  return data
}

export async function generateAdvice(payload: AdviceGenerateRequest): Promise<Advice> {
  const { data } = await api.post<Advice>('/api/v1/ai/advices', payload)
  return data
}

export async function retryAdvice(id: string): Promise<Advice> {
  const { data } = await api.post<Advice>(`/api/v1/ai/advices/${id}/retry`)
  return data
}

// ---------------------------------------------------------------------------
// 问答 / 会话
// ---------------------------------------------------------------------------
export async function askQa(payload: QaAskRequest): Promise<QaAnswer> {
  const { data } = await api.post<QaAnswer>('/api/v1/ai/qa', { ...payload, webEnabled: false })
  return data
}

export async function listQaSessions(query: { page?: number; size?: number } = {}): Promise<Page<QaSession>> {
  const { data } = await api.get<Page<QaSession>>('/api/v1/ai/qa/sessions', { params: cleanParams(query) })
  return data
}

export async function createQaSession(payload: { title?: string } = {}): Promise<QaSession> {
  const { data } = await api.post<QaSession>('/api/v1/ai/qa/sessions', payload)
  return data
}

export async function getQaSession(id: string): Promise<QaSession> {
  const { data } = await api.get<QaSession>(`/api/v1/ai/qa/sessions/${id}`)
  return data
}

export async function deleteQaSession(id: string): Promise<void> {
  await api.delete(`/api/v1/ai/qa/sessions/${id}`)
}

/**
 * 消息分页：page=1 返回最新 N 条且按时间正序；page=2 为更早一页。
 * 前端只在「加载更早」时递增 page，新消息追加不重置分页。
 */
export async function listQaMessages(
  sessionId: string,
  query: { page?: number; size?: number } = {}
): Promise<Page<QaMessage>> {
  const { data } = await api.get<Page<QaMessage>>(`/api/v1/ai/qa/sessions/${sessionId}/messages`, {
    params: cleanParams(query)
  })
  return data
}

export async function feedbackQaMessage(messageId: string, payload: FeedbackRequest): Promise<QaMessage> {
  const { data } = await api.post<QaMessage>(`/api/v1/ai/qa/messages/${messageId}/feedback`, payload)
  return data
}

export async function regenerateQaMessage(messageId: string): Promise<QaAnswer> {
  const { data } = await api.post<QaAnswer>(`/api/v1/ai/qa/messages/${messageId}/regenerate`)
  return data
}

// ---------------------------------------------------------------------------
// 知识库
// ---------------------------------------------------------------------------
export async function listKnowledgeBases(query: { page?: number; size?: number } = {}): Promise<Page<KnowledgeBase>> {
  const { data } = await api.get<Page<KnowledgeBase>>('/api/v1/knowledge-bases', { params: cleanParams(query) })
  return data
}

export async function createKnowledgeBase(payload: KnowledgeBaseCreateRequest): Promise<KnowledgeBase> {
  const { data } = await api.post<KnowledgeBase>('/api/v1/knowledge-bases', payload)
  return data
}

export async function getKnowledgeBase(id: string): Promise<KnowledgeBase> {
  const { data } = await api.get<KnowledgeBase>(`/api/v1/knowledge-bases/${id}`)
  return data
}

export async function updateKnowledgeBase(id: string, payload: KnowledgeBaseUpdateRequest): Promise<KnowledgeBase> {
  const { data } = await api.put<KnowledgeBase>(`/api/v1/knowledge-bases/${id}`, payload)
  return data
}

export async function deleteKnowledgeBase(id: string): Promise<void> {
  await api.delete(`/api/v1/knowledge-bases/${id}`)
}

export async function listKnowledgeDocuments(
  kbId: string,
  query: { page?: number; size?: number } = {}
): Promise<Page<KnowledgeDocumentSummary>> {
  const { data } = await api.get<Page<KnowledgeDocumentSummary>>(`/api/v1/knowledge-bases/${kbId}/documents`, {
    params: cleanParams(query)
  })
  return data
}

export async function createKnowledgeDocument(
  kbId: string,
  payload: KnowledgeDocumentCreateRequest
): Promise<KnowledgeDocument> {
  const { data } = await api.post<KnowledgeDocument>(`/api/v1/knowledge-bases/${kbId}/documents`, payload)
  return data
}

export async function getKnowledgeDocument(kbId: string, docId: string): Promise<KnowledgeDocument> {
  const { data } = await api.get<KnowledgeDocument>(`/api/v1/knowledge-bases/${kbId}/documents/${docId}`)
  return data
}

export async function updateKnowledgeDocument(
  kbId: string,
  docId: string,
  payload: KnowledgeDocumentUpdateRequest
): Promise<KnowledgeDocument> {
  const { data } = await api.put<KnowledgeDocument>(`/api/v1/knowledge-bases/${kbId}/documents/${docId}`, payload)
  return data
}

export async function deleteKnowledgeDocument(kbId: string, docId: string): Promise<void> {
  await api.delete(`/api/v1/knowledge-bases/${kbId}/documents/${docId}`)
}

export async function searchKnowledge(payload: KnowledgeSearchRequest): Promise<KnowledgeSearchResponse> {
  const { data } = await api.post<KnowledgeSearchResponse>('/api/v1/knowledge/search', {
    ...payload,
    webEnabled: false
  })
  return data
}

/** 引用回原文：后端按 docId + 可选 chunkId 返回文档正文。 */
export async function getKnowledgeDocumentForCitation(
  docId: string,
  chunkId?: string
): Promise<KnowledgeDocument> {
  const { data } = await api.get<KnowledgeDocument>(`/api/v1/knowledge/documents/${docId}`, {
    params: cleanParams({ chunkId })
  })
  return data
}
