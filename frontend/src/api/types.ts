export type RoleCode = 'ADMIN' | 'DEVICE_MANAGER' | 'OPERATOR' | 'MAINTAINER' | 'VIEWER'
export type EquipmentType = 'PUMP' | 'MOTOR' | 'COMPRESSOR' | 'FAN' | 'OTHER'
export type EquipmentStatus = 'RUNNING' | 'STOPPED' | 'MAINTENANCE' | 'RETIRED'
export type HealthStatus = 'HEALTHY' | 'SUB_HEALTHY' | 'FAULT' | 'SEVERE_FAULT'
export type SensorStatus = 'ENABLED' | 'DISABLED'
export type PointStatus = 'ENABLED' | 'DISABLED'
export type ValueType = 'FLOAT' | 'INT' | 'BOOL'
export type ThresholdLevel = 'WARNING' | 'ALARM' | 'CRITICAL' | 'STOP'
export type ThresholdDirection = 'HIGH' | 'LOW' | 'BOTH'
export type ThresholdOp = 'GT' | 'GE' | 'LT' | 'LE' | 'OUTSIDE' | 'INSIDE'
export type AuditTargetType =
  | 'equipment'
  | 'parameter'
  | 'sensor'
  | 'point'
  | 'threshold'
  | 'import'
  | 'fault'
  | 'hazard'
  | 'workorder'
  | 'ai_diagnosis'
  | 'ai_advice'
  | 'qa_session'
  | 'qa_message'
  | 'knowledge_base'
  | 'knowledge_document'
  | 'alarm'
  | 'device_token'
export type AlarmLevel = 'WARNING' | 'ALARM' | 'CRITICAL' | 'STOP'
export type AlarmType = 'THRESHOLD' | 'OFFLINE' | 'FLAT_VALUES'
export type AlarmStatus = 'OPEN' | 'HANDLED'
export type SeriesRange = '1h' | '24h' | '7d'
export type ConditionCode = '20HZ' | '30HZ' | '40HZ' | 'UNKNOWN'
export type QualityEventType =
  | 'OUT_OF_ORDER'
  | 'OUT_OF_RANGE'
  | 'BAD_QUALITY'
  | 'FLAT_VALUES'
  | 'WINDOW_SKIPPED_MISSING'
  | 'OFFLINE'

export interface Page<T> {
  items: T[]
  total: number
  page: number
  size: number
}

export interface ApiErrorBody {
  code: string
  message: string
  requestId: string
  details?: Record<string, unknown> | null
}

export interface User {
  id: string
  username: string
  displayName: string
  orgId: string
  orgName?: string
  roles: RoleCode[]
}

export interface MenuItem {
  id: string
  code?: string
  parentCode?: string | null
  title: string
  path?: string
  icon?: string
  sort?: number
  permission: string
  platformCode?: string
  visible?: boolean
  children?: MenuItem[]
}

export interface SsoAuthorizeResponse {
  mode: 'mock' | 'oidc'
  authorizeUrl: string
  state: string
  nonce: string
  expiresAt: string
  mock: boolean
  mockVersion?: string
}

export interface BreakGlassRequest {
  username: string
  password: string
  reason: string
}

export interface Session {
  token: string
  expiresAt: string
  user: User
  permissions: string[]
  menus: MenuItem[]
}

export interface MeResponse {
  user: User
  permissions: string[]
  menus: MenuItem[]
}

export interface OrgNode {
  id: string
  parentId?: string | null
  name: string
  code: string
  path?: string
  level: number
  children?: OrgNode[]
}

export interface HealthTrendPoint {
  ts: string
  score: number
  samples: number
  delta: number
}

export interface HealthTrendSummary {
  avgScore: number
  minScore: number
  maxScore: number
  change: number
  sampleCount: number
  equipmentCount: number
}

export type HealthTrendRange = '2h' | '6h' | '24h' | '7d'

export interface HealthTrendResponse {
  range: HealthTrendRange
  bucket: string
  generatedAt: string
  hasData: boolean
  points: HealthTrendPoint[]
  summary: HealthTrendSummary
}

export interface HealthResponse {
  status: 'UP' | 'DOWN'
  service: string
  phase?: string
  time: string
  components: {
    db: 'UP' | 'DOWN'
    redis: 'UP' | 'DOWN' | 'MEMORY'
    timeseries?: 'UP' | 'DOWN' | 'MEMORY'
  }
}

export interface Equipment {
  id: string
  orgId: string
  orgName?: string
  code: string
  name: string
  type: EquipmentType
  model?: string
  manufacturer?: string
  commissionDate?: string | null
  location?: string
  line?: string
  ratedPowerKw?: number | null
  ratedSpeedRpm?: number | null
  ratedVoltageV?: number | null
  ratedCurrentA?: number | null
  status: EquipmentStatus
  healthStatus: HealthStatus
  tags?: string[]
  remark?: string
  version: number
  deletedAt?: string | null
  createdAt?: string
  updatedAt?: string
}

export interface EquipmentCreate {
  orgId: string
  code: string
  name: string
  type: EquipmentType
  model?: string
  manufacturer?: string
  commissionDate?: string
  location?: string
  line?: string
  ratedPowerKw?: number
  ratedSpeedRpm?: number
  ratedVoltageV?: number
  ratedCurrentA?: number
  status?: EquipmentStatus
  tags?: string[]
  remark?: string
}

export interface EquipmentUpdate extends Partial<Omit<EquipmentCreate, 'orgId' | 'code'>> {
  version: number
  code?: string
}

export interface EquipmentBatchCreate {
  items: EquipmentCreate[]
}

export interface EquipmentListQuery {
  keyword?: string
  page?: number
  size?: number
  orgId?: string
  type?: EquipmentType | ''
  status?: EquipmentStatus | ''
  healthStatus?: HealthStatus | ''
  includeDeleted?: boolean
  sort?: 'createdAt' | 'updatedAt' | 'code' | 'name'
  order?: 'asc' | 'desc'
}

export interface Parameter {
  id: string
  paramCode: string
  name: string
  unit: string
  valueType: ValueType
  rangeMin?: number | null
  rangeMax?: number | null
  precision?: number | null
  description?: string
  referenceCount: number
  relatedModels: ModelRef[]
  version: number
  deletedAt?: string | null
  createdAt?: string
  updatedAt?: string
}

export interface ModelRef {
  modelCode: string
  modelName?: string
}

export interface ParameterCreate {
  paramCode: string
  name: string
  unit: string
  valueType: ValueType
  rangeMin?: number
  rangeMax?: number
  precision?: number
  description?: string
  relatedModels?: ModelRef[]
}

export interface ParameterUpdate extends Partial<Omit<ParameterCreate, 'paramCode' | 'rangeMin' | 'rangeMax' | 'precision'>> {
  version: number
  rangeMin?: number | null
  rangeMax?: number | null
  precision?: number | null
  relatedModels?: ModelRef[]
}

export interface ParameterReferences {
  referenceCount: number
  points: Array<{ id: string; pointCode: string; equipmentId: string }>
  sensors: Array<{ id: string; sensorSn: string }>
  models: ModelRef[]
}

export interface Sensor {
  id: string
  sensorSn: string
  type: string
  manufacturer?: string
  model?: string
  equipmentId?: string | null
  equipmentName?: string | null
  paramCodes: string[]
  installPosition?: string
  status: SensorStatus
  equipmentCount: number
  version: number
  deletedAt?: string | null
  createdAt?: string
  updatedAt?: string
}

export interface SensorCreate {
  sensorSn: string
  type: string
  manufacturer?: string
  model?: string
  equipmentId?: string
  paramCodes: string[]
  installPosition?: string
  status?: SensorStatus
}

export interface SensorUpdate extends Partial<Omit<SensorCreate, 'sensorSn' | 'equipmentId'>> {
  version: number
  equipmentId?: string | null
}

export interface SensorListQuery {
  equipmentId?: string
  type?: string
  keyword?: string
  page?: number
  size?: number
}

export interface Point {
  id: string
  equipmentId: string
  equipmentCode?: string
  pointCode: string
  name: string
  sensorId: string
  sensorSn?: string
  paramCode: string
  unit?: string
  speedHz?: number | null
  diagnosisEligible: boolean
  status: PointStatus
  version: number
  deletedAt?: string | null
  createdAt?: string
  updatedAt?: string
}

export interface PointCreate {
  equipmentId: string
  pointCode: string
  name: string
  sensorId: string
  paramCode: string
  unit?: string
  speedHz?: number
  status?: PointStatus
}

export interface PointUpdate extends Partial<Omit<PointCreate, 'equipmentId' | 'speedHz'>> {
  version: number
  equipmentId?: string
  speedHz?: number | null
}

export interface PointListQuery {
  equipmentId?: string
  paramCode?: string
  page?: number
  size?: number
}

export interface Threshold {
  level: ThresholdLevel
  direction: ThresholdDirection
  op: ThresholdOp
  value: number
  valueHigh?: number | null
  durationPoints: number
  enabled?: boolean
}

export interface ThresholdSet {
  pointId: string
  version: number
  levels: Threshold[]
  updatedAt?: string
}

export interface ThresholdUpdateRequest {
  version: number
  levels: Threshold[]
}

export interface AuditLog {
  id: string
  actorId: string
  actorName: string
  action: string
  targetType: AuditTargetType
  targetId: string
  before?: Record<string, unknown> | null
  after?: Record<string, unknown> | null
  ip: string
  requestId: string
  userAgent?: string
  createdAt: string
}

export interface AuditListQuery {
  actor?: string
  action?: string
  targetType?: AuditTargetType | ''
  targetId?: string
  from?: string
  to?: string
  page?: number
  size?: number
}

export interface ImportRowError {
  rowNo: number
  sheet: string
  field: string
  value?: string | null
  errorCode: string
  message: string
}

export interface ImportReport {
  batchNo: string
  status: 'VALIDATED' | 'COMMITTED' | 'FAILED'
  fileName: string
  totalRows: number
  validRows: number
  invalidRows: number
  rows: ImportRowError[]
  createdAt: string
}

export interface ImportCommitResult {
  batchNo: string
  status: 'COMMITTED' | 'FAILED'
  inserted: number
  skipped: number
  idempotent: boolean
  committedAt?: string
}

export interface StatsOverview {
  configuredSensors: number
  parameterTotal: number
  modelTotal: number
  equipmentTotal?: number
}

// ---------------------------------------------------------------------------
// P0-B：在线监测 / 告警 / 时序 / 数据质量 / 设备 Token
// 字段与 workspace 根 openapi.yaml 的 P0-B 增量一致；P0-A 类型保持兼容。
// ---------------------------------------------------------------------------

export interface MonitorOverview {
  generatedAt: string
  deviceTotal: number
  onlineCount: number
  offlineCount: number
  openAlarmCount: number
  criticalAlarmCount: number
  healthAvg: number
  pointsTotal: number
}

export interface MonitorPoint {
  pointId: string
  pointCode: string
  paramCode: string
  unit: string
  value?: number | null
  ts?: string | null
  online: boolean
  alarmFlag: boolean
  lastSeenAt?: string | null
}

export interface MonitorDevice {
  id: string
  code: string
  name: string
  orgId: string
  status: EquipmentStatus
  healthScore: number
  healthStatus: HealthStatus
  online: boolean
  lastSeenAt?: string | null
  alarmFlag: boolean
  highestAlarmLevel?: AlarmLevel | null
  openAlarmCount: number
  condition: ConditionCode
  speedHz?: number | null
  diagnosisEligible: boolean
  updatedAt: string
  points?: MonitorPoint[]
}

export interface MonitorDevicePage {
  items: MonitorDevice[]
  total: number
  page: number
  size: number
}

export interface MonitorDeviceQuery {
  keyword?: string
  online?: boolean | ''
  alarmLevel?: AlarmLevel | ''
  orgId?: string
  page?: number
  size?: number
}

export interface Alarm {
  id: string
  dedupKey: string
  deviceId: string
  pointId?: string | null
  paramCode: string
  type: AlarmType
  level: AlarmLevel
  status: AlarmStatus
  value?: number
  thresholdValue?: number | null
  firstTs: string
  lastTs: string
  occurrenceCount: number
  scoreDelta: number
  restored: boolean
  handledBy?: string | null
  handledAt?: string | null
  handleNote?: string | null
  createdAt: string
  updatedAt: string
}

export interface AlarmQuery {
  deviceId?: string
  pointId?: string
  level?: AlarmLevel | ''
  type?: AlarmType | ''
  status?: AlarmStatus | ''
  from?: string
  to?: string
  page?: number
  size?: number
}

export interface AlarmChangePage {
  items: Alarm[]
  nextCursor: string
  serverTime: string
  hasMore: boolean
}

export interface AlarmHandleResult {
  id: string
  status: AlarmStatus
  healthScore: number
  scoreRestored: number
  idempotent: boolean
  handledAt: string
}

export interface SeriesSample {
  ts: string
  value: number
  min: number
  max: number
  count: number
}

export interface SeriesResponse {
  deviceId: string
  pointId: string
  paramCode?: string
  unit?: string
  from: string
  to: string
  interval: string
  samples: SeriesSample[]
  truncated: boolean
  condition: ConditionCode
  diagnosisEligible: boolean
}

export interface SeriesQuery {
  point: string
  range?: SeriesRange
  from?: string
  to?: string
  interval?: string
  maxPoints?: number
}

export interface TelemetryLatestItem {
  deviceId: string
  pointId: string
  paramCode: string
  unit: string
  value: number
  ts: string
  quality: 'GOOD' | 'BAD'
  online: boolean
  lastSeenAt?: string | null
  updatedAt: string
}

export interface TelemetryLatestResponse {
  items: TelemetryLatestItem[]
}

export interface QualityEvent {
  id: string
  deviceId: string
  pointId?: string | null
  type: QualityEventType
  ts: string
  detail?: Record<string, unknown> | null
  requestId?: string
  createdAt: string
}

export interface QualityEventQuery {
  deviceId?: string
  pointId?: string
  type?: QualityEventType | ''
  from?: string
  to?: string
  page?: number
  size?: number
}

export interface DeviceTokenCreateRequest {
  name: string
  ttlDays?: number
}

export interface DeviceTokenCreated {
  id: string
  deviceId: string
  token: string
  name: string
  expiresAt: string
  createdAt: string
}

export interface TelemetryPointIn {
  pointId: string
  ts: string
  value: number
  quality?: 'GOOD' | 'BAD'
}

export interface TelemetryBatchRequest {
  batchId: string
  mode: 'REALTIME' | 'BACKFILL'
  deviceId: string
  points: TelemetryPointIn[]
}

export interface TelemetryRejection {
  index: number
  pointId: string
  ts: string
  reason: string
  message: string
}

export interface TelemetryIngestResult {
  batchId: string
  accepted: number
  rejected: number
  duplicates: number
  outOfOrder: number
  idempotent: boolean
  traceId: string
  rejections?: TelemetryRejection[]
}

export interface CollectorHeartbeatResponse {
  accepted: boolean
  offline: boolean
  traceId: string
  serverTime: string
}

// ---------------------------------------------------------------------------
// P1：故障 / 隐患 / 工单 / 健康 / 档案 / AI 诊断建议 / 问答 / 知识库
// 字段严格对齐 workspace 根 openapi.yaml（0.2.0-p1）。
// ---------------------------------------------------------------------------

export type ConfidenceLabel = 'CONFIRMED' | 'SUSPECTED' | 'RECORDED'
export type FaultStatus = 'RECORDED' | 'OBSERVING' | 'CONFIRMED' | 'HANDLING' | 'CLOSED' | 'IGNORED'
export type HazardStatus = 'OPEN' | 'HANDLING' | 'CLOSED' | 'IGNORED'
export type WorkOrderStatus = 'PENDING' | 'ASSIGNED' | 'IN_PROGRESS' | 'DONE' | 'CLOSED' | 'CANCELLED'
export type WorkOrderAction = 'ASSIGN' | 'START' | 'COMPLETE' | 'CLOSE' | 'CANCEL'
export type WorkOrderType = 'REPAIR' | 'INSPECTION' | 'PREVENTIVE'
export type WorkOrderPriority = 'URGENT' | 'HIGH' | 'NORMAL' | 'LOW'
export type Severity = 'CRITICAL' | 'MAJOR' | 'MINOR' | 'INFO'
export type AiStatus = 'OK' | 'DEGRADED' | 'FAILED' | 'BLOCKED' | 'NO_HIT' | 'NO_MECHANISM'
export type AiSource = 'MODEL' | 'RULES' | 'RAG' | 'GENERAL'
export type CitationMode = 'KB' | 'GENERAL'
export type FeedbackRating = 'HELPFUL' | 'NOT_HELPFUL'
export type ArchiveEventType = 'ALARM' | 'FAULT' | 'HAZARD' | 'WORKORDER' | 'HEALTH' | 'ADVICE'
export type FaultSource = 'ALARM' | 'MECHANISM' | 'MANUAL'
export type HazardSourceType = 'FAULT' | 'INSPECTION' | 'MANUAL'

export interface Citation {
  sourceId: string
  chunkId: string
  title?: string
  snippet?: string
  score?: number
  knowledgeBaseId?: string
  documentId?: string
  documentUrl?: string
}

export interface FaultEvent {
  id: string
  faultNo: string
  orgId?: string
  equipmentId: string
  equipmentCode?: string
  source: FaultSource
  sourceId?: string
  alarmId?: string | null
  faultCode: string
  faultName?: string
  confidence?: number
  confidenceLabel: ConfidenceLabel
  severity?: Severity
  status: FaultStatus
  description?: string
  evidence?: string[]
  mechanismMode?: 'MODEL' | 'STUB' | 'STUB_FALLBACK' | 'MANUAL'
  modelVersion?: string
  occurredAt: string
  closedAt?: string | null
  version?: number
  createdAt?: string
  updatedAt?: string
}

export interface FaultListQuery {
  equipmentId?: string
  status?: FaultStatus | ''
  source?: FaultSource | ''
  confidenceLabel?: ConfidenceLabel | ''
  from?: string
  to?: string
  page?: number
  size?: number
}

export interface FaultCreateRequest {
  equipmentId: string
  faultCode: string
  faultName?: string
  severity?: Severity
  description?: string
  evidence?: string[]
  clientRequestId?: string
}

export interface FaultUpdateRequest {
  version: number
  status?: 'CONFIRMED' | 'HANDLING' | 'IGNORED'
  severity?: Severity
  description?: string
  handlerId?: string
  note?: string
}

export interface FaultCloseRequest {
  version: number
  closeNote?: string
}

export interface AlarmToFaultRequest {
  faultCode?: string
  faultName?: string
  severity?: Severity
  note?: string
}

export interface Hazard {
  id: string
  hazardNo: string
  orgId?: string
  equipmentId: string
  equipmentCode?: string
  sourceType: HazardSourceType
  sourceId?: string
  title: string
  description?: string
  severity?: Severity
  status: HazardStatus
  discoveredAt: string
  dueAt?: string | null
  closedAt?: string | null
  closeNote?: string
  version: number
  createdAt?: string
  updatedAt?: string
}

export interface HazardListQuery {
  equipmentId?: string
  status?: HazardStatus | ''
  from?: string
  to?: string
  page?: number
  size?: number
}

export interface HazardCreateRequest {
  equipmentId: string
  title: string
  description?: string
  severity?: Severity
  sourceType?: HazardSourceType
  sourceId?: string
  dueAt?: string
  clientRequestId?: string
}

export interface HazardUpdateRequest {
  version: number
  title?: string
  description?: string
  severity?: Severity
  status?: 'HANDLING' | 'IGNORED'
  dueAt?: string
}

export interface HazardCloseRequest {
  version: number
  closeNote?: string
}

export interface WorkOrder {
  id: string
  orderNo: string
  orgId?: string
  equipmentId: string
  equipmentCode?: string
  faultId?: string | null
  hazardId?: string | null
  type?: WorkOrderType
  priority?: WorkOrderPriority
  title: string
  description?: string
  status: WorkOrderStatus
  assigneeId?: string | null
  assigneeName?: string
  dueAt?: string | null
  startedAt?: string | null
  doneAt?: string | null
  closedAt?: string | null
  closeNote?: string
  version: number
  createdAt?: string
  updatedAt?: string
}

export interface WorkOrderListQuery {
  equipmentId?: string
  status?: WorkOrderStatus | ''
  assigneeId?: string
  from?: string
  to?: string
  page?: number
  size?: number
}

export interface WorkOrderCreateRequest {
  title: string
  equipmentId?: string
  faultId?: string
  hazardId?: string
  description?: string
  type?: WorkOrderType
  priority?: WorkOrderPriority
  assigneeId?: string
  dueAt?: string
}

export interface WorkOrderUpdateRequest {
  version: number
  title?: string
  description?: string
  priority?: WorkOrderPriority
  assigneeId?: string
  dueAt?: string
}

export interface WorkOrderTransitionRequest {
  action: WorkOrderAction
  version: number
  assigneeId?: string
  note?: string
  closeNote?: string
}

export interface ArchiveEvent {
  seq: number
  eventType: ArchiveEventType
  refType?: string
  refId: string
  title: string
  summary?: string
  occurredAt: string
}

export interface ArchiveListQuery {
  eventTypes?: string
  from?: string
  to?: string
  page?: number
  size?: number
}

export type HealthSourceType = 'ALARM' | 'FAULT' | 'HAZARD'
export type HealthDeductionKind = 'DEDUCT' | 'RESTORE'

/** 统一健康台账行：合并 P1 health_changes 与 P0-B health_deductions。 */
export interface HealthDeduction {
  sourceType: HealthSourceType
  sourceId?: string
  kind: HealthDeductionKind
  restored?: boolean
  ruleCode: string
  /** 带符号：扣分为负、回补为正。 */
  delta: number
  reason?: string
  reasonId?: string
  occurredAt: string
}

export interface HealthSnapshot {
  equipmentId: string
  score: number
  level: HealthStatus
  deductions?: HealthDeduction[]
  /** Σdelta（含扣分与回补）。 */
  deductionTotal: number
  /** 明细加总与 score 是否一致。 */
  scoreReconciled: boolean
  sameDayDedup?: boolean
  lastCalculatedAt: string
}

export interface HealthChange {
  id: string
  scoreBefore: number
  scoreAfter: number
  delta: number
  reasonType?: string
  reasonId?: string
  note?: string
  createdAt: string
}

export interface HealthReport {
  equipmentId: string
  generatedAt: string
  score: number
  level: HealthStatus
  windowDays: number
  deductions?: HealthDeduction[]
  deductionTotal: number
  scoreReconciled: boolean
  topFaults?: FaultEvent[]
  recommendations?: string[]
  disclaimer?: string
}

export interface MechanismCandidate {
  faultCode: string
  name?: string
  probability: number
  confidenceLabel: ConfidenceLabel
  evidence?: string[]
  severity?: Severity
}

export interface MechanismResult {
  mode: 'MODEL' | 'STUB' | 'STUB_FALLBACK'
  mock: boolean
  modelVersion?: string
  condition?: string
  diagnosisEligible: boolean
  faults: MechanismCandidate[]
  notes?: string[]
  source?: 'MODEL' | 'RULE_STUB'
  fallbackReason?: string | null
}

export interface DiagnosisRequest {
  equipmentId: string
  alarmId?: string
  includeAdvice?: boolean
  mockScenario?: 'GEAR_TOOTH_082' | 'GEAR_TOOTH_065' | 'GEAR_TOOTH_055'
  knowledgeBaseIds?: string[]
}

export interface DiagnosisDetail {
  diagnosisId: string
  diagnosisNo?: string
  equipmentId: string
  alarmId?: string | null
  status: AiStatus
  confidence?: number
  confidenceLabel: ConfidenceLabel
  disposition?: 'CONFIRMED' | 'OBSERVING' | 'RECORDED'
  mechanism: MechanismResult
  faultIds?: string[]
  adviceId?: string | null
  degraded?: boolean
  degradedReason?: string | null
  llmCalled?: boolean
  createdAt: string
}

export interface SuggestionAction {
  index: number
  action: string
  object: string
  frequency: string
  deadline: string
  text: string
}

export interface Advice {
  id: string
  adviceNo?: string
  equipmentId?: string
  diagnosisId?: string | null
  faultId?: string | null
  alarmId?: string | null
  status: AiStatus
  source?: AiSource
  modelVersion?: string
  analysis: string
  suggestions: string[]
  actions: SuggestionAction[]
  safetyNotice?: string
  citations?: Citation[]
  citationMode?: CitationMode
  degraded?: boolean
  degradedReason?: string | null
  retryable?: boolean
  safetyRetries?: number
  latencyMs?: number
  generatedAt?: string
  createdAt: string
}

export interface AdviceListQuery {
  equipmentId?: string
  alarmId?: string
  faultId?: string
  diagnosisId?: string
  status?: AiStatus | ''
  page?: number
  size?: number
}

export interface AdviceGenerateRequest {
  diagnosisId?: string
  faultId?: string
  alarmId?: string
  knowledgeBaseIds?: string[]
}

export interface QaAskRequest {
  question: string
  sessionId?: string
  knowledgeBaseIds?: string[]
  webEnabled?: boolean
  topK?: number
}

export interface QaAnswer {
  messageId: string
  sessionId: string
  status: AiStatus
  answer: string
  citations?: Citation[]
  citationMode?: CitationMode
  noHit?: boolean
  blocked?: boolean
  source?: AiSource
  safetyNotice?: string
  degraded?: boolean
  degradedReason?: string | null
  retryable?: boolean
  modelVersion?: string
  webEnabled?: boolean
  webStatus?: 'DISABLED'
  generatedAt: string
}

export interface QaSession {
  id: string
  title: string
  messageCount: number
  lastMessageAt?: string | null
  createdAt: string
  updatedAt: string
}

export interface QaMessage {
  id: string
  sessionId: string
  role: 'USER' | 'ASSISTANT'
  content: string
  citations?: Citation[]
  status?: AiStatus
  source?: AiSource
  modelVersion?: string
  degraded?: boolean
  degradedReason?: string | null
  feedbackRating?: FeedbackRating | null
  feedbackReason?: string
  regeneratedFrom?: string | null
  createdAt: string
}

export interface FeedbackRequest {
  rating: FeedbackRating
  reason?: string
}

export interface KnowledgeBase {
  id: string
  code: string
  name: string
  description?: string
  documentCount?: number
  chunkCount?: number
  status: 'ACTIVE' | 'DELETED'
  version: number
  createdAt?: string
  updatedAt?: string
}

export interface KnowledgeBaseCreateRequest {
  code: string
  name: string
  description?: string
}

export interface KnowledgeBaseUpdateRequest {
  version: number
  name?: string
  description?: string
}

export interface KnowledgeDocumentSummary {
  id: string
  kbId: string
  sourceId: string
  title: string
  contentLength?: number
  chunkCount?: number
  status?: 'ACTIVE' | 'DELETED'
  version: number
  createdAt?: string
  updatedAt?: string
}

export interface KnowledgeDocument extends KnowledgeDocumentSummary {
  content: string
}

export interface KnowledgeDocumentCreateRequest {
  sourceId: string
  title: string
  content: string
}

export interface KnowledgeDocumentUpdateRequest {
  version: number
  title?: string
  content?: string
}

export interface KnowledgeSearchRequest {
  query: string
  knowledgeBaseIds?: string[]
  webEnabled?: boolean
  topK?: number
}

export interface KnowledgeSearchResponse {
  query: string
  items: Citation[]
  total: number
  searchedKnowledgeBaseIds?: string[]
  webEnabled?: boolean
  webStatus?: 'DISABLED'
}

// ---------------------------------------------------------------------------
// P2：SSO / 菜单挂载 / 集成状态 / 模型熔断 / 补偿 / 构建版本
// 字段严格对齐 workspace 根 openapi.yaml（0.3.0-p2）。
// ---------------------------------------------------------------------------

export interface VersionResponse {
  service: string
  version: string
  commit: string
  builtAt: string
  imageDigest: string
  phase: string
  integration?: {
    ssoMode: 'mock' | 'oidc'
    platformMode: 'mock' | 'real'
    modelMode: 'stub' | 'remote'
    mock: boolean
  }
}

export type ModelCircuitState = 'CLOSED' | 'OPEN' | 'HALF_OPEN'

export interface ModelStatus {
  mode: 'stub' | 'remote'
  circuit: ModelCircuitState
  consecutiveFailures: number
  lastProbeAt?: string | null
  lastSuccessAt?: string | null
  modelVersion?: string
  mock: boolean
  mockVersion?: string
  cooldownUntil?: string | null
}

export interface IntegrationStatus {
  env: 'dev' | 'prod'
  sso: {
    mode: 'mock' | 'oidc'
    mock: boolean
    lastLoginAt?: string | null
  }
  platform: {
    mode: 'mock' | 'real'
    mock: boolean
    lastSyncBatchId?: string | null
    lastSyncAt?: string | null
    outboxPending: number
    outboxFailed: number
    streamClients?: number
  }
  model: ModelStatus
  build: VersionResponse
}

export interface CompensateResponse {
  adviceId: string
  requestId: string
  status: 'PENDING' | 'SENT' | 'FAILED'
  attempts: number
  mock: boolean
  updatedAt?: string
}
