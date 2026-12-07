import {
  confidenceLabelLabels,
  faultStatusLabels,
  hazardStatusLabels,
  workOrderStatusLabels,
  workOrderActionLabels,
  workOrderTypeLabels,
  workOrderPriorityLabels,
  severityLabels,
  faultSourceLabels,
  aiStatusLabels,
  aiSourceLabels,
  archiveEventLabels,
  severityDisplayLabel
} from './labels'
import type {
  AiSource,
  ArchiveEventType,
  AiStatus,
  ConfidenceLabel,
  FaultSource,
  FaultStatus,
  HazardStatus,
  WorkOrderPriority,
  WorkOrderStatus
} from '../api/types'

export {
  confidenceLabelLabels,
  faultStatusLabels,
  hazardStatusLabels,
  workOrderStatusLabels,
  workOrderActionLabels,
  workOrderTypeLabels,
  workOrderPriorityLabels,
  severityLabels,
  faultSourceLabels,
  aiStatusLabels,
  aiSourceLabels,
  archiveEventLabels,
  severityDisplayLabel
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
