import type {
  AiSource,
  AiStatus,
  AlarmLevel,
  AlarmStatus,
  AlarmType,
  ArchiveEventType,
  AuditTargetType,
  ConditionCode,
  ConfidenceLabel,
  EquipmentStatus,
  EquipmentType,
  FaultSource,
  FaultStatus,
  HazardStatus,
  HealthStatus,
  PointStatus,
  QualityEventType,
  SensorStatus,
  Severity,
  ThresholdDirection,
  ThresholdLevel,
  ThresholdOp,
  ValueType,
  WorkOrderAction,
  WorkOrderPriority,
  WorkOrderStatus,
  WorkOrderType
} from '../api/types'

/**
 * 面向用户的状态/等级/类型/来源中文映射唯一来源（ui-spec UI-T-01/02）。
 * 页面不得直接渲染英文枚举；新增枚举先在这里补中文。
 */
export const equipmentTypeLabels: Record<EquipmentType, string> = {
  PUMP: '泵',
  MOTOR: '电机',
  COMPRESSOR: '压缩机',
  FAN: '风机',
  OTHER: '其他'
}

export const equipmentStatusLabels: Record<EquipmentStatus, string> = {
  RUNNING: '运行',
  STOPPED: '停机',
  MAINTENANCE: '检修',
  RETIRED: '退役'
}

export const healthStatusLabels: Record<HealthStatus, string> = {
  HEALTHY: '健康',
  SUB_HEALTHY: '亚健康',
  FAULT: '故障',
  SEVERE_FAULT: '严重故障'
}

export const sensorStatusLabels: Record<SensorStatus, string> = {
  ENABLED: '启用',
  DISABLED: '停用'
}
/** 传感器类型自由文本的展示映射；未登记类型统一显示「其他」，避免英文直出。 */
export const sensorTypeLabels: Record<string, string> = {
  VIBRATION: '振动',
  TEMPERATURE: '温度',
  PRESSURE: '压力',
  SPEED: '转速',
  CURRENT: '电流',
  VOLTAGE: '电压',
  FLOW: '流量',
  DISPLACEMENT: '位移',
  OTHER: '其他'
}

export function sensorTypeLabel(value?: string | null): string {
  if (!value) return '—'
  // 已中文化的自定义类型原样展示；英文/编码类型走词表，未知值不直出英文。
  if (/[\u4e00-\u9fa5]/.test(value)) return value
  return sensorTypeLabels[value.toUpperCase()] || '其他'
}

export const hazardSourceLabels: Record<string, string> = {
  FAULT: '故障转换',
  INSPECTION: '巡检发现',
  MANUAL: '人工上报',
  ALARM: '告警转换'
}

export function hazardSourceLabel(value?: string | null): string {
  if (!value) return '—'
  return hazardSourceLabels[value.toUpperCase()] || '其他来源'
}

export const importStatusLabels: Record<string, string> = {
  VALIDATED: '已校验',
  COMMITTED: '已提交',
  FAILED: '校验失败'
}

export function importStatusLabel(value?: string | null): string {
  if (!value) return '—'
  return importStatusLabels[value.toUpperCase()] || '处理中'
}

/** 系统管理页模式：业务措辞统一为演示/生产。 */
export function platformModeLabel(mock?: boolean | null): string {
  return mock ? '演示模式' : '生产模式'
}

export const pointStatusLabels: Record<PointStatus, string> = {
  ENABLED: '启用',
  DISABLED: '停用'
}

export const valueTypeLabels: Record<ValueType, string> = {
  FLOAT: '浮点',
  INT: '整数',
  BOOL: '布尔'
}

export const thresholdLevelLabels: Record<ThresholdLevel, string> = {
  WARNING: '预警',
  ALARM: '报警',
  CRITICAL: '严重',
  STOP: '停机'
}

export const thresholdDirectionLabels: Record<ThresholdDirection, string> = {
  HIGH: '上限',
  LOW: '下限',
  BOTH: '双侧'
}

export const thresholdOpLabels: Record<ThresholdOp, string> = {
  GT: '>',
  GE: '≥',
  LT: '<',
  LE: '≤',
  OUTSIDE: '区间外',
  INSIDE: '区间内'
}

export const alarmLevelLabels: Record<AlarmLevel, string> = {
  WARNING: '预警',
  ALARM: '报警',
  CRITICAL: '严重',
  STOP: '停机'
}

export const alarmTypeLabels: Record<AlarmType, string> = {
  THRESHOLD: '阈值告警',
  OFFLINE: '离线告警',
  FLAT_VALUES: '恒值异常'
}

export const alarmStatusLabels: Record<AlarmStatus, string> = {
  OPEN: '待处理',
  HANDLED: '已处理'
}

export const conditionLabels: Record<ConditionCode, string> = {
  '20HZ': '20 Hz 工况',
  '30HZ': '30 Hz 工况',
  '40HZ': '40 Hz 工况',
  UNKNOWN: '工况未知'
}

export const qualityEventLabels: Record<QualityEventType, string> = {
  OUT_OF_ORDER: '乱序',
  OUT_OF_RANGE: '超量程',
  BAD_QUALITY: '坏质量位',
  FLAT_VALUES: '恒值',
  WINDOW_SKIPPED_MISSING: '缺失窗口',
  OFFLINE: '离线'
}

export const confidenceLabelLabels: Record<ConfidenceLabel, string> = {
  CONFIRMED: '已确认',
  SUSPECTED: '疑似',
  RECORDED: '已记录'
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

export const severityLabels: Record<string, string> = {
  CRITICAL: '严重',
  MAJOR: '较严重',
  MINOR: '一般',
  INFO: '提示',
  HIGH: '严重',
  MEDIUM: '一般',
  LOW: '提示'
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

export const auditTargetTypeLabels: Record<AuditTargetType, string> = {
  equipment: '设备',
  parameter: '参数',
  sensor: '传感器',
  point: '测点',
  threshold: '阈值',
  import: '批量导入',
  fault: '故障',
  hazard: '隐患',
  workorder: '工单',
  ai_diagnosis: '智能诊断',
  ai_advice: '智能建议',
  qa_session: '问答会话',
  qa_message: '问答消息',
  knowledge_base: '知识库',
  knowledge_document: '知识文档',
  alarm: '告警',
  device_token: '设备令牌'
}

/** 审计动作中文名；页面不直出动作码。 */
export const auditActionLabels: Record<string, string> = {
  EQUIPMENT_CREATE: '新增设备',
  EQUIPMENT_UPDATE: '更新设备',
  EQUIPMENT_DELETE: '删除设备',
  EQUIPMENT_RESTORE: '恢复设备',
  EQUIPMENT_IMPORT_COMMIT: '导入提交',
  THRESHOLD_UPDATE: '更新阈值',
  PARAMETER_DELETE: '删除参数',
  SENSOR_DELETE: '删除传感器',
  FAULT_CREATE: '新增故障',
  FAULT_CLOSE: '关闭故障',
  HAZARD_CREATE: '新增隐患',
  HAZARD_CLOSE: '关闭隐患',
  WORKORDER_CREATE: '创建工单',
  WORKORDER_TRANSITION: '工单流转',
  AI_DIAGNOSE: '智能诊断',
  AI_ADVICE: '生成建议',
  AI_ASK: '智能问答',
  AI_REGENERATE: '重新生成',
  KB_CREATE: '新建知识库',
  KB_DOC_CREATE: '新增文档',
  SSO_LOGIN: '平台登录',
  SSO_LOGIN_FAILED: '登录失败',
  INTEGRATION_SYNC: '组织同步',
  INTEGRATION_MENU_SYNC: '菜单同步',
  INTEGRATION_OUTBOX_RETRY: '告警出站重试'
}

export function auditActionLabel(value?: string | null): string {
  if (!value) return '业务操作'
  return auditActionLabels[value] || '业务操作'
}

/** 审计对象类型全集（17 类）；筛选与展示共用。 */
export const auditTargetTypes: AuditTargetType[] = [
  'equipment',
  'parameter',
  'sensor',
  'point',
  'threshold',
  'import',
  'fault',
  'hazard',
  'workorder',
  'ai_diagnosis',
  'ai_advice',
  'qa_session',
  'qa_message',
  'knowledge_base',
  'knowledge_document',
  'alarm',
  'device_token'
]

/** 系统管理页技术状态；业务页面不得渲染。 */
export const serviceStatusLabels: Record<string, string> = {
  UP: '正常',
  DOWN: '异常',
  MEMORY: '降级',
  DEGRADED: '降级',
  MOCK: '模拟'
}

/** 机理推理模式：业务页面只显示中文来源。 */
export const mechanismModeLabels: Record<string, string> = {
  MODEL: '模型推理',
  RULE_STUB: '规则推理',
  STUB: '规则推理',
  STUB_FALLBACK: '规则兜底'
}

/** 严重度展示兜底：未知枚举不直出英文。 */
export function severityDisplayLabel(severity?: string | null): string {
  if (!severity) return severityLabels.INFO
  return severityLabels[severity] || '未知'
}

/** 审计 targetType 兜底。 */
export function auditTargetTypeLabel(value?: string | null): string {
  if (!value) return '—'
  return auditTargetTypeLabels[value as AuditTargetType] || '其他对象'
}
