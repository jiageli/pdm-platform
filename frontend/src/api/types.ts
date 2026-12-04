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
export type AuditTargetType = 'equipment' | 'parameter' | 'sensor' | 'point' | 'threshold' | 'import'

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
  title: string
  path?: string
  icon?: string
  permission: string
  children?: MenuItem[]
}

export interface SsoAuthorizeResponse {
  mode: 'mock'
  authorizeUrl: string
  state?: string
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

export interface HealthResponse {
  status: 'UP' | 'DOWN'
  service: string
  phase?: string
  time: string
  components: { db: 'UP' | 'DOWN'; redis: 'UP' | 'DOWN' | 'MEMORY' }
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
