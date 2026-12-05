import type {
  AiSource,
  AiStatus,
  ArchiveEventType,
  ConfidenceLabel,
  FaultSource,
  FaultStatus,
  HazardStatus,
  Severity,
  WorkOrderAction,
  WorkOrderPriority,
  WorkOrderStatus,
  WorkOrderType
} from '../api/types'

export const confidenceLabelLabels: Record<ConfidenceLabel, string> = {
  CONFIRMED: '确认',
  SUSPECTED: '疑似',
  RECORDED: '仅记录'
}

export const faultStatusLabels: Record<FaultStatus, string> = {
  RECORDED: '已记录',
  OBSERVING: '观察中',
  CONFIRMED: '已确认',
  HANDLING: '处理中',
  CLOSED: '已关闭',
  IGNORED: '已忽略'
}

export const hazardStatusLabels: Record<HazardStatus, string> = {
  OPEN: '待处理',
  HANDLING: '整改中',
  CLOSED: '已关闭',
  IGNORED: '已忽略'
}

export const workOrderStatusLabels: Record<WorkOrderStatus, string> = {
  PENDING: '待派工',
  ASSIGNED: '已派工',
  IN_PROGRESS: '处理中',
  DONE: '已完成',
  CLOSED: '已关闭',
  CANCELLED: '已取消'
}

export const workOrderActionLabels: Record<WorkOrderAction, string> = {
  ASSIGN: '派工',
  START: '开始',
  COMPLETE: '完成',
  CLOSE: '关闭',
  CANCEL: '取消'
}

export const workOrderTypeLabels: Record<WorkOrderType, string> = {
  REPAIR: '检修',
  INSPECTION: '巡检',
  PREVENTIVE: '预防性维护'
}

export const workOrderPriorityLabels: Record<WorkOrderPriority, string> = {
  URGENT: '紧急',
  HIGH: '高',
  NORMAL: '普通',
  LOW: '低'
}

// openapi 的 Severity 枚举为 CRITICAL/MAJOR/MINOR/INFO；当前后端实现仍返回
// CRITICAL/HIGH/MEDIUM/LOW。UI 展示层同时识别两套值，请求层见 api/p1.ts 的兼容映射。
export const severityLabels: Record<string, string> = {
  CRITICAL: '特别严重',
  MAJOR: '严重',
  MINOR: '一般',
  INFO: '提示',
  HIGH: '严重',
  MEDIUM: '一般',
  LOW: '提示'
}

/** openapi → 当前后端实际枚举；后端对齐 openapi 后调用方会回退原值。 */
const severityToWire: Record<string, string> = {
  MAJOR: 'HIGH',
  MINOR: 'MEDIUM',
  INFO: 'LOW'
}

export function severityWireValue(severity?: string | null): string | undefined {
  if (!severity) return undefined
  return severityToWire[severity] || severity
}

export function severityDisplayLabel(severity?: string | null): string {
  if (!severity) return severityLabels.INFO
  return severityLabels[severity] || severity
}

export const faultSourceLabels: Record<FaultSource, string> = {
  ALARM: '告警转换',
  MECHANISM: '机理诊断',
  MANUAL: '人工上报'
}

export const aiStatusLabels: Record<AiStatus, string> = {
  OK: '生成成功',
  DEGRADED: '已降级',
  FAILED: '生成失败',
  BLOCKED: '安全拦截',
  NO_HIT: '无命中',
  NO_MECHANISM: '无机理结论'
}

export const aiSourceLabels: Record<AiSource, string> = {
  MODEL: '大模型',
  RULES: '规则建议',
  RAG: '知识库摘录',
  GENERAL: '通用建议'
}

export const archiveEventLabels: Record<ArchiveEventType, string> = {
  ALARM: '告警',
  FAULT: '故障',
  HAZARD: '隐患',
  WORKORDER: '工单',
  HEALTH: '健康',
  ADVICE: 'AI 建议'
}

export function severityClass(severity?: string | null): string {
  if (severity === 'CRITICAL') return 'badge-purple'
  if (severity === 'MAJOR' || severity === 'HIGH') return 'badge-red'
  if (severity === 'MINOR' || severity === 'MEDIUM') return 'badge-amber'
  return 'badge-gray'
}

export function faultStatusClass(status?: FaultStatus | null): string {
  if (status === 'CLOSED') return 'badge-green'
  if (status === 'HANDLING') return 'badge-blue'
  if (status === 'CONFIRMED') return 'badge-red'
  if (status === 'OBSERVING') return 'badge-amber'
  if (status === 'IGNORED') return 'badge-gray'
  return 'badge-teal'
}

export function hazardStatusClass(status?: HazardStatus | null): string {
  if (status === 'CLOSED') return 'badge-green'
  if (status === 'HANDLING') return 'badge-blue'
  if (status === 'IGNORED') return 'badge-gray'
  return 'badge-amber'
}

export function workOrderStatusClass(status?: WorkOrderStatus | null): string {
  if (status === 'CLOSED') return 'badge-green'
  if (status === 'DONE') return 'badge-teal'
  if (status === 'IN_PROGRESS') return 'badge-blue'
  if (status === 'ASSIGNED') return 'badge-amber'
  if (status === 'CANCELLED') return 'badge-gray'
  return 'badge-gray'
}

export function aiStatusClass(status?: AiStatus | null): string {
  if (status === 'OK') return 'badge-green'
  if (status === 'DEGRADED') return 'badge-amber'
  if (status === 'FAILED') return 'badge-red'
  if (status === 'BLOCKED') return 'badge-purple'
  if (status === 'NO_MECHANISM') return 'badge-gray'
  return 'badge-gray'
}

export function priorityClass(priority?: WorkOrderPriority | null): string {
  if (priority === 'URGENT') return 'badge-purple'
  if (priority === 'HIGH') return 'badge-red'
  if (priority === 'NORMAL') return 'badge-blue'
  return 'badge-gray'
}

export function confidenceClass(label?: ConfidenceLabel | null): string {
  if (label === 'CONFIRMED') return 'badge-red'
  if (label === 'SUSPECTED') return 'badge-amber'
  return 'badge-gray'
}

export function eventTypeClass(type: ArchiveEventType): string {
  return (
    {
      ALARM: 'badge-red',
      FAULT: 'badge-purple',
      HAZARD: 'badge-amber',
      WORKORDER: 'badge-blue',
      HEALTH: 'badge-green',
      ADVICE: 'badge-teal'
    }[type] || 'badge-gray'
  )
}

/** 危险操作在 UI 侧也做一次提示；后端才是最终拦截点。 */
export const DANGEROUS_TERMS = ['带电拆检', '带电作业', '不停电', '跳过挂牌', '短接保护']

export function hasDangerousTerm(text: string): boolean {
  return DANGEROUS_TERMS.some((term) => text.includes(term))
}
