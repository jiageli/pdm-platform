#!/usr/bin/env node
// PDM P0-A mock API：零依赖 Node HTTP 服务，覆盖 openapi.yaml 的主数据/导入/审计路径。
// 仅用于前端联调、组件验收与 smoke，不替代后端实现，不写真实业务库。
import http from 'node:http'
import { createHash, randomBytes, randomUUID } from 'node:crypto'

const READONLY_PERMISSIONS = [
  'equipment:read', 'parameter:read', 'sensor:read', 'point:read',
  'threshold:read', 'stats:read', 'org:read',
  'telemetry:read', 'monitor:read', 'alarm:read',
  'health:read', 'archive:read', 'fault:read', 'hazard:read', 'workorder:read',
  'ai:ask', 'knowledge:read'
]

// 与 requirement §4 一致：参数库全局共享，仅 ADMIN 可写；MAINTAINER 无 workorder:write。
const ROLE_PERMISSIONS = {
  ADMIN: ['*'],
  DEVICE_MANAGER: [
    ...READONLY_PERMISSIONS,
    'equipment:write', 'equipment:import', 'equipment:export', 'equipment:restore',
    'sensor:write', 'point:write', 'threshold:write', 'audit:read',
    'alarm:handle', 'device_token:manage',
    'fault:write', 'hazard:write', 'workorder:write', 'workorder:handle',
    'ai:diagnose'
  ],
  OPERATOR: [...READONLY_PERMISSIONS, 'fault:write', 'hazard:write', 'ai:diagnose'],
  MAINTAINER: [...READONLY_PERMISSIONS, 'alarm:handle', 'fault:write', 'hazard:write', 'workorder:handle', 'ai:diagnose'],
  VIEWER: READONLY_PERMISSIONS
}

// 与 backend/internal/store/seed.go 完全一致。任何改动都必须同步
// `npm run check:seed`（scripts/check-seed.mjs）后才能通过。
export const ORG_CLOSURE = {
  1: ['1', '2', '3', '4'],
  2: ['2', '4'],
  3: ['3'],
  4: ['4']
}

export const ORGS = [
  {
    id: '1',
    name: '集团总部',
    code: 'HQ',
    path: '/1',
    level: 1,
    children: [
      {
        id: '2',
        parentId: '1',
        name: '华东工厂',
        code: 'EAST',
        path: '/1/2',
        level: 2,
        children: [
          { id: '4', parentId: '2', name: '华东一号车间', code: 'EAST-WS1', path: '/1/2/4', level: 3, children: [] }
        ]
      },
      { id: '3', parentId: '1', name: '华南工厂', code: 'SOUTH', path: '/1/3', level: 2, children: [] }
    ]
  }
]

export const USERS = [
  { id: '1', username: 'admin', displayName: '系统管理员', orgId: '1', roles: ['ADMIN'] },
  { id: '2', username: 'mgr-a', displayName: '华东设备管理员', orgId: '2', roles: ['DEVICE_MANAGER'] },
  { id: '3', username: 'mgr-b', displayName: '华南设备管理员', orgId: '3', roles: ['DEVICE_MANAGER'] },
  { id: '4', username: 'operator', displayName: '运行人员', orgId: '2', roles: ['OPERATOR'] },
  { id: '5', username: 'maint', displayName: '检修人员', orgId: '2', roles: ['MAINTAINER'] },
  { id: '6', username: 'viewer', displayName: '访客', orgId: '2', roles: ['VIEWER'] }
]

const ORG_INDEX = new Map()
function indexOrgs(nodes) {
  for (const node of nodes) {
    ORG_INDEX.set(node.id, node)
    indexOrgs(node.children || [])
  }
}
indexOrgs(ORGS)
for (const user of USERS) user.orgName = ORG_INDEX.get(user.orgId)?.name

// P0-A 菜单不下发 orgs 项（无 /orgs 路由）；组织树仅供电设备表单下拉。
export const MENUS = [
  { id: 'dashboard', title: '运行总览', path: '/dashboard', icon: '◫', permission: 'stats:read' },
  { id: 'equipments', title: '设备台账', path: '/equipments', icon: '⚙', permission: 'equipment:read' },
  { id: 'parameters', title: '参数库', path: '/parameters', icon: '≡', permission: 'parameter:read' },
  { id: 'sensors', title: '传感器', path: '/sensors', icon: '◎', permission: 'sensor:read' },
  { id: 'points', title: '测点与阈值', path: '/points', icon: '⌁', permission: 'point:read' },
  { id: 'import', title: '批量导入', path: '/equipments/import', icon: '⇪', permission: 'equipment:import' },
  { id: 'audits', title: '审计日志', path: '/audits', icon: '☰', permission: 'audit:read' },
  { id: 'monitor', title: '在线监测', path: '/monitor', icon: '◉', permission: 'monitor:read' },
  { id: 'alarms', title: '告警中心', path: '/alarms', icon: '⚠', permission: 'alarm:read' },
  { id: 'faults', title: '故障清单', path: '/faults', icon: '⚑', permission: 'fault:read' },
  { id: 'hazards', title: '隐患清单', path: '/hazards', icon: '⚐', permission: 'hazard:read' },
  { id: 'workorders', title: '工单中心', path: '/workorders', icon: '☑', permission: 'workorder:read' },
  { id: 'qa', title: '智能问答', path: '/ai/qa', icon: '✦', permission: 'ai:ask' },
  { id: 'knowledge', title: '知识库', path: '/knowledge', icon: '▤', permission: 'knowledge:read' },
  { id: 'integration', title: '集成状态', path: '/integration', icon: '⇄', permission: 'integration:read', platformCode: 'pdm.integration', sort: 90 }
]

const now = () => new Date().toISOString()

function buildVersion() {
  return {
    service: 'pdm-backend',
    version: '0.3.0-p2',
    commit: 'mock-p2-commit',
    builtAt: now(),
    imageDigest: 'sha256:' + createHash('sha256').update('pdm-mock-p2').digest('hex'),
    phase: 'P2',
    integration: { ssoMode: 'mock', platformMode: 'mock', modelMode: 'stub', mock: true }
  }
}
const permFor = (user) => ROLE_PERMISSIONS[user.roles[0]] || []
const hasPerm = (user, permission) => permFor(user).includes('*') || permFor(user).includes(permission)

function createState() {
  // 初始业务数据与 backend/internal/store/seed.go 一致：只 seed 组织/角色/账号，
  // 设备/参数/传感器/测点/阈值/审计均为空；页面测试需自行通过 API 造数。
  return {
    equipments: [],
    parameters: [],
    sensors: [],
    points: [],
    thresholds: {},
    importBatches: new Map(),
    audits: [],
    telemetry: new Map(),
    batches: new Map(),
    latest: new Map(),
    alarms: [],
    alarmChanges: [],
    quality: [],
    health: new Map(),
    deviceTokens: new Map(),
    // P2 集成状态：显式 mock，默认 CLOSED；可用 /_mock/model/failures 注入熔断。
    ssoLastLoginAt: null,
    lastSyncBatchId: null,
    lastSyncAt: null,
    modelStatus: {
      mode: 'stub',
      circuit: 'CLOSED',
      consecutiveFailures: 0,
      lastProbeAt: null,
      lastSuccessAt: null,
      modelVersion: 'rules-stub-v1',
      mock: true,
      mockVersion: 'mock-model-v1',
      cooldownUntil: null
    },
    faults: [],
    hazards: [],
    workorders: [],
    archive: [],
    healthChanges: [],
    healthTrend: [],
    alarmHealth: [],
    diagnoses: [],
    advices: [],
    qaSessions: [],
    qaMessages: [],
    knowledgeBases: [
      {
        id: '1',
        code: 'rotating-equipment',
        name: '旋转设备知识库',
        description: 'mock 种子：轴承温度/振动处理',
        status: 'ACTIVE',
        version: 1,
        createdAt: now(),
        updatedAt: now()
      }
    ],
    documents: [
      {
        id: '1',
        kbId: '1',
        sourceId: 'KB-ROT-001',
        title: '轴承温度高处理',
        content: '轴承温度高时，先停机确认，检查润滑油位与油质，必要时更换轴承并复测振动；严禁带电拆检。\n处理完成后记录温度与振动数据，观察 30 分钟。',
        status: 'ACTIVE',
        version: 1,
        createdAt: now(),
        updatedAt: now()
      }
    ],
    chunks: [
      {
        id: '1',
        kbId: '1',
        docId: '1',
        chunkNo: 1,
        chunkId: 'CH-ROT-001-1',
        content: '轴承温度高时，先停机确认，检查润滑油位与油质，必要时更换轴承并复测振动；严禁带电拆检。',
        deletedAt: null,
        createdAt: now()
      },
      {
        id: '2',
        kbId: '1',
        docId: '1',
        chunkNo: 2,
        chunkId: 'CH-ROT-001-2',
        content: '处理完成后记录温度与振动数据，观察 30 分钟。',
        deletedAt: null,
        createdAt: now()
      }
    ],
    counters: {
      equipment: 0, parameter: 0, sensor: 0, point: 0, audit: 0, alarm: 0, change: 0, quality: 0, token: 0,
      fault: 0, hazard: 0, workorder: 0, archive: 0, healthChange: 0, diagnosis: 0, advice: 0,
      session: 0, message: 0, kb: 1, doc: 1, chunk: 2
    }
  }
}

function publicUser(user) {
  return { ...user, roles: [...user.roles] }
}

function parseBody(req) {
  return new Promise((resolve, reject) => {
    const chunks = []
    req.on('data', (chunk) => chunks.push(chunk))
    req.on('end', () => {
      const raw = Buffer.concat(chunks)
      if (!raw.length) return resolve({ raw, json: null })
      try {
        resolve({ raw, json: JSON.parse(raw.toString('utf8')) })
      } catch {
        resolve({ raw, json: null })
      }
    })
    req.on('error', reject)
  })
}

function writeCors(res) {
  res.setHeader('X-PDM-Mock', 'true')
  res.setHeader('X-PDM-Mock-Version', 'p2-mock-1')
  res.setHeader('Access-Control-Allow-Origin', '*')
  res.setHeader('Access-Control-Allow-Headers', 'Authorization, Content-Type, X-Request-ID, X-Device-Token')
  res.setHeader('Access-Control-Allow-Methods', 'GET, POST, PUT, DELETE, OPTIONS')
}

function send(res, status, body, headers = {}) {
  writeCors(res)
  if (body === undefined || body === null) {
    res.writeHead(status, headers)
    res.end()
    return
  }
  if (Buffer.isBuffer(body)) {
    res.writeHead(status, { 'Content-Type': 'application/octet-stream', ...headers })
    res.end(body)
    return
  }
  const text = JSON.stringify(body)
  res.writeHead(status, { 'Content-Type': 'application/json; charset=utf-8', ...headers })
  res.end(text)
}

function fail(res, status, code, message, details) {
  const requestId = res.req?.headers['x-request-id'] || randomUUID()
  send(res, status, { code, message, requestId, details: details || null })
}

function pageOf(items, url) {
  const page = Math.max(1, Number(url.searchParams.get('page') || 1))
  const size = Math.min(200, Math.max(1, Number(url.searchParams.get('size') || 20)))
  return { items: items.slice((page - 1) * size, page * size), total: items.length, page, size }
}

function paginated(items, url) {
  return pageOf(items, url)
}

function scopeIds(user) {
  if (user.roles.includes('ADMIN')) return null
  if (user.roles.includes('VIEWER')) return [user.orgId]
  return ORG_CLOSURE[user.orgId] || [user.orgId]
}

function inScope(user, orgId) {
  const scope = scopeIds(user)
  return scope === null || scope.includes(String(orgId))
}

function validateEquipmentPayload(state, payload, editingId, user) {
  if (!payload || typeof payload !== 'object') return { field: 'body', message: '请求体必须是 JSON 对象' }
  if (payload.healthStatus !== undefined) return { field: 'healthStatus', message: 'healthStatus 为只读字段', code: 'READ_ONLY_FIELD' }
  if (!payload.code || !/^[A-Z0-9][A-Z0-9-]{2,63}$/.test(payload.code)) {
    return { field: 'code', message: '设备编号需匹配 ^[A-Z0-9][A-Z0-9-]{2,63}$' }
  }
  if (!payload.name) return { field: 'name', message: '设备名称必填' }
  if (!payload.type) return { field: 'type', message: '设备类型必填' }
  if (!editingId && !payload.orgId) return { field: 'orgId', message: '所属组织必填' }
  if (payload.orgId && !inScope(user, payload.orgId)) return { field: 'orgId', message: '组织超出数据范围', code: 'FORBIDDEN' }
  const numericError = validateEquipmentNumbers(payload)
  if (numericError) return numericError
  const duplicate = state.equipments.find((item) => item.code === payload.code && item.id !== editingId)
  if (duplicate) return { field: 'code', message: `设备编号 ${payload.code} 已存在`, code: 'DUPLICATED' }
  return null
}

function validateEquipmentNumbers(payload) {
  const nonNegative = ['ratedPowerKw', 'ratedVoltageV', 'ratedCurrentA']
  for (const key of nonNegative) {
    const value = payload[key]
    if (value !== undefined && value !== null && (!Number.isFinite(Number(value)) || Number(value) < 0)) {
      return { field: key, message: `${key} 必须为非负数` }
    }
  }
  if (payload.ratedSpeedRpm !== undefined && payload.ratedSpeedRpm !== null && (!Number.isInteger(Number(payload.ratedSpeedRpm)) || Number(payload.ratedSpeedRpm) < 0)) {
    return { field: 'ratedSpeedRpm', message: 'ratedSpeedRpm 必须为非负整数' }
  }
  if (payload.tags !== undefined && (!Array.isArray(payload.tags) || payload.tags.length > 20 || payload.tags.some((tag) => typeof tag !== 'string' || tag.length > 32))) {
    return { field: 'tags', message: 'tags 最多 20 个且每个不超过 32 字符' }
  }
  if (payload.remark !== undefined && typeof payload.remark === 'string' && payload.remark.length > 512) {
    return { field: 'remark', message: 'remark 不能超过 512 字符' }
  }
  return null
}

function addAudit(state, user, req, action, targetType, targetId, before, after) {
  state.counters.audit += 1
  state.audits.unshift({
    id: String(state.counters.audit),
    actorId: user.id,
    actorName: user.displayName,
    action,
    targetType,
    targetId: String(targetId),
    before: before || null,
    after: after || null,
    ip: req.socket?.remoteAddress || '127.0.0.1',
    requestId: req.headers['x-request-id'] || randomUUID(),
    userAgent: req.headers['user-agent'] || 'mock',
    createdAt: now()
  })
}

function sensorView(state, sensor) {
  const equipment = state.equipments.find((item) => item.id === sensor.equipmentId && !item.deletedAt)
  const boundPoint = state.points.some((point) => point.sensorId === sensor.id && !point.deletedAt)
  return { ...sensor, equipmentName: equipment?.name || null, equipmentCount: equipment ? 1 : 0, bound: boundPoint }
}

function pointView(state, point) {
  const equipment = state.equipments.find((item) => item.id === point.equipmentId)
  const sensor = state.sensors.find((item) => item.id === point.sensorId)
  return { ...point, equipmentCode: equipment?.code, sensorSn: sensor?.sensorSn, diagnosisEligible: point.speedHz !== null && point.speedHz !== undefined }
}

function parameterView(state, parameter) {
  const points = state.points.filter((point) => point.paramCode === parameter.paramCode && !point.deletedAt)
  const sensors = state.sensors.filter((sensor) => sensor.paramCodes.includes(parameter.paramCode) && !sensor.deletedAt)
  return {
    ...parameter,
    referenceCount: points.length + sensors.length + (parameter.relatedModels?.length || 0),
    relatedModels: parameter.relatedModels || []
  }
}

function validateModels(models) {
  if (models === undefined || models === null) return { items: [] }
  if (!Array.isArray(models)) return { error: 'relatedModels 必须是数组' }
  if (models.length > 50) return { error: '关联型号最多 50 个' }
  const seen = new Set()
  const items = []
  for (const model of models) {
    if (!model || typeof model.modelCode !== 'string' || !model.modelCode.trim()) {
      return { error: 'modelCode 必填' }
    }
    const code = model.modelCode.trim()
    if (seen.has(code)) return { error: `关联型号重复：${code}` }
    seen.add(code)
    items.push({ modelCode: code, modelName: typeof model.modelName === 'string' ? model.modelName.trim() : '' })
  }
  return { items }
}

function validateThresholds(levels) {
  if (!Array.isArray(levels) || levels.length !== 4) return { field: 'levels', message: '必须恰好 4 级阈值' }
  const order = ['WARNING', 'ALARM', 'CRITICAL', 'STOP']
  if (!order.every((level) => levels.some((item) => item.level === level))) return { field: 'levels', message: '缺少阈值级别' }
  const sorted = order.map((level) => levels.find((item) => item.level === level))
  const direction = sorted[0].direction
  if (!sorted.every((item) => item.direction === direction)) return { field: 'levels', message: '四级方向必须一致' }
  for (const item of sorted) {
    if (!Number.isInteger(item.durationPoints) || item.durationPoints < 1 || item.durationPoints > 60) {
      return { field: `levels[${item.level}].durationPoints`, message: '持续点数必须在 1-60' }
    }
    if (item.direction === 'BOTH' && (!Number.isFinite(item.valueHigh) || item.value >= item.valueHigh)) {
      return { field: `levels[${item.level}].valueHigh`, message: '双侧阈值低侧值必须小于高侧值' }
    }
  }
  const check = (key, asc) => {
    for (let i = 1; i < sorted.length; i += 1) {
      const previous = sorted[i - 1][key]
      const current = sorted[i][key]
      if (asc ? previous >= current : previous <= current) {
        return { field: `levels[${sorted[i].level}].${key}`, message: `阈值顺序错误：${sorted[i - 1].level} → ${sorted[i].level}` }
      }
    }
    return null
  }
  if (direction === 'HIGH') return check('value', true)
  if (direction === 'LOW') return check('value', false)
  return check('value', false) || check('valueHigh', true)
}


const ALARM_RANK = { WARNING: 1, ALARM: 2, CRITICAL: 3, STOP: 4 }
const ALARM_DELTA = { WARNING: -3, ALARM: -10, CRITICAL: -15, STOP: -20 }

function healthLevel(score) {
  if (score >= 90) return 'HEALTHY'
  if (score >= 70) return 'SUB_HEALTHY'
  if (score >= 60) return 'FAULT'
  return 'SEVERE_FAULT'
}

function ensureHealth(state, equipmentId) {
  if (!state.health.has(equipmentId)) state.health.set(equipmentId, 100)
  return state.health.get(equipmentId)
}

function adjustHealth(state, equipmentId, delta) {
  const next = Math.max(0, Math.min(100, ensureHealth(state, equipmentId) + delta))
  state.health.set(equipmentId, next)
  const equipment = state.equipments.find((item) => item.id === equipmentId)
  if (equipment) equipment.healthStatus = healthLevel(next)
  return next
}

function dedupKey(parts) {
  return createHash('sha256').update(parts.join('|')).digest('hex')
}

function addQuality(state, req, payload) {
  state.counters.quality += 1
  state.quality.unshift({
    id: String(state.counters.quality),
    deviceId: String(payload.deviceId),
    pointId: payload.pointId ? String(payload.pointId) : null,
    type: payload.type,
    ts: payload.ts || now(),
    detail: payload.detail || null,
    requestId: req.headers['x-request-id'] || randomUUID(),
    createdAt: now()
  })
}

function alarmChange(state, alarm) {
  state.counters.change += 1
  state.alarmChanges.push({ seq: String(state.counters.change), alarm: { ...alarm }, createdAt: now() })
}

function createAlarm(state, req, payload) {
  const date = new Date(payload.ts || Date.now()).toISOString().slice(0, 10)
  const key = dedupKey([
    String(payload.deviceId),
    String(payload.pointId || 'device'),
    payload.paramCode,
    payload.type,
    payload.level,
    date
  ])
  const stamp = payload.ts || now()
  const existing = state.alarms.find((item) => item.dedupKey === key)
  if (existing) {
    existing.occurrenceCount += 1
    existing.lastTs = stamp
    existing.value = payload.value ?? existing.value
    existing.updatedAt = now()
    return existing
  }
  state.counters.alarm += 1
  const alarm = {
    id: String(state.counters.alarm),
    dedupKey: key,
    deviceId: String(payload.deviceId),
    pointId: payload.pointId ? String(payload.pointId) : null,
    paramCode: payload.paramCode,
    type: payload.type,
    level: payload.level,
    status: 'OPEN',
    value: payload.value ?? 0,
    thresholdValue: payload.thresholdValue ?? null,
    firstTs: stamp,
    lastTs: stamp,
    occurrenceCount: Math.max(1, Number(payload.occurrenceCount) || 1),
    scoreDelta: payload.scoreDelta ?? 0,
    restored: false,
    handledBy: null,
    handledAt: null,
    handleNote: null,
    createdAt: now(),
    updatedAt: now()
  }
  state.alarms.unshift(alarm)
  if (alarm.scoreDelta < 0) {
    adjustHealth(state, alarm.deviceId, alarm.scoreDelta)
    state.alarmHealth.unshift({
      sourceType: 'ALARM',
      sourceId: alarm.id,
      kind: 'DEDUCT',
      restored: false,
      ruleCode: alarm.level,
      delta: alarm.scoreDelta,
      reason: `告警 ${alarm.level} ${alarm.paramCode} 扣分`,
      reasonId: alarm.id,
      occurredAt: alarm.firstTs
    })
  }
  alarmChange(state, alarm)
  if (payload.type !== 'THRESHOLD') {
    addQuality(state, req, {
      deviceId: alarm.deviceId,
      pointId: alarm.pointId,
      type: payload.type === 'OFFLINE' ? 'OFFLINE' : 'FLAT_VALUES',
      ts: stamp,
      detail: { level: alarm.level }
    })
  }
  return alarm
}

function latestFor(state, equipmentId, pointId) {
  return state.latest.get(`${equipmentId}:${pointId}`) || null
}

function devicePoints(state, equipmentId) {
  return state.points.filter((point) => point.equipmentId === equipmentId && !point.deletedAt)
}

function conditionOf(points) {
  const speed = points.find((point) => Number.isFinite(Number(point.speedHz)))?.speedHz
  if (speed === null || speed === undefined) return 'UNKNOWN'
  const value = Number(speed)
  if (value >= 19 && value <= 21) return '20HZ'
  if (value >= 28.5 && value <= 31.5) return '30HZ'
  if (value >= 38 && value <= 42) return '40HZ'
  return 'UNKNOWN'
}

function ensureOffline(state, req, equipment) {
  const points = devicePoints(state, equipment.id)
  const entries = points.map((point) => latestFor(state, equipment.id, point.id)).filter(Boolean)
  if (entries.length === 0) return
  const lastSeen = Math.max(...entries.map((item) => new Date(item.lastSeenAt || item.ts).getTime()))
  if (Date.now() - lastSeen <= 60_000) return
  const today = new Date().toISOString().slice(0, 10)
  const exists = state.alarms.some(
    (alarm) => alarm.deviceId === equipment.id && alarm.type === 'OFFLINE' && alarm.status === 'OPEN' && alarm.createdAt.slice(0, 10) === today
  )
  if (!exists) {
    createAlarm(state, req, {
      deviceId: equipment.id,
      pointId: null,
      paramCode: 'OFFLINE',
      type: 'OFFLINE',
      level: 'ALARM',
      value: 0,
      thresholdValue: null,
      scoreDelta: 0,
      ts: new Date(lastSeen + 61_000).toISOString()
    })
  }
}

function monitorPointView(state, equipmentId, point) {
  const latest = latestFor(state, equipmentId, point.id)
  const online = Boolean(latest && Date.now() - new Date(latest.lastSeenAt || latest.ts).getTime() <= 60_000)
  const open = state.alarms.filter(
    (alarm) => alarm.deviceId === equipmentId && alarm.pointId === point.id && alarm.status === 'OPEN'
  )
  return {
    pointId: point.id,
    pointCode: point.pointCode,
    paramCode: point.paramCode,
    unit: point.unit || '',
    value: online && latest ? latest.value : null,
    ts: latest ? latest.ts : null,
    online,
    alarmFlag: open.length > 0,
    lastSeenAt: latest ? latest.lastSeenAt || latest.ts : null
  }
}

function monitorDeviceView(state, req, equipment, withPoints = false) {
  const points = devicePoints(state, equipment.id)
  ensureOffline(state, req, equipment)
  const entries = points.map((point) => latestFor(state, equipment.id, point.id)).filter(Boolean)
  const lastSeen = entries.length
    ? new Date(Math.max(...entries.map((item) => new Date(item.lastSeenAt || item.ts).getTime()))).toISOString()
    : null
  const online = Boolean(lastSeen && Date.now() - new Date(lastSeen).getTime() <= 60_000)
  const open = state.alarms.filter((alarm) => alarm.deviceId === equipment.id && alarm.status === 'OPEN')
  const highest = open.reduce(
    (best, alarm) => (!best || ALARM_RANK[alarm.level] > ALARM_RANK[best] ? alarm.level : best),
    null
  )
  const score = ensureHealth(state, equipment.id)
  const point = points[0]
  return {
    id: equipment.id,
    code: equipment.code,
    name: equipment.name,
    orgId: equipment.orgId,
    status: equipment.status,
    healthScore: score,
    healthStatus: healthLevel(score),
    online,
    lastSeenAt: lastSeen,
    alarmFlag: open.length > 0,
    highestAlarmLevel: highest,
    openAlarmCount: open.length,
    condition: conditionOf(points),
    speedHz: point?.speedHz ?? null,
    diagnosisEligible: conditionOf(points) !== 'UNKNOWN',
    updatedAt: lastSeen || equipment.updatedAt,
    ...(withPoints ? { points: points.map((item) => monitorPointView(state, equipment.id, item)) } : {})
  }
}

function visibleEquipments(state, user) {
  return state.equipments.filter((equipment) => !equipment.deletedAt && inScope(user, equipment.orgId))
}

function evaluateThresholds(state, req, equipment, point, ts) {
  const thresholdSet = state.thresholds[point.id]
  if (!thresholdSet || !Array.isArray(thresholdSet.levels) || thresholdSet.levels.length === 0) return
  const values = [...state.telemetry.values()]
    .filter((item) => item.pointId === point.id && item.equipmentId === equipment.id && item.qualityFlag !== 'OUT_OF_ORDER')
    .sort((a, b) => new Date(a.ts) - new Date(b.ts))
  const parameter = state.parameters.find((item) => item.paramCode === point.paramCode)
  const hits = (level, value) => {
    const threshold = level
    if (threshold.direction === 'HIGH') return value > threshold.value
    if (threshold.direction === 'LOW') return value < threshold.value
    return value < threshold.value || value > (threshold.valueHigh ?? threshold.value)
  }
  let matched = null
  let matchedNeed = 3
  for (const level of thresholdSet.levels) {
    if (!hits(level, Number(pointValueOrNaN(values.at(-1))))) continue
    const need = Math.max(3, Number(level.durationPoints) || 3)
    if (values.length < need) continue
    const sample = values.slice(-need)
    if (sample.every((item) => hits(level, item.value))) {
      if (!matched || ALARM_RANK[level.level] > ALARM_RANK[matched.level]) {
        matched = level
        matchedNeed = need
      }
    }
  }
  if (!matched) return
  createAlarm(state, req, {
    deviceId: equipment.id,
    pointId: point.id,
    paramCode: point.paramCode,
    type: 'THRESHOLD',
    level: matched.level,
    value: Number(values.at(-1).value),
    thresholdValue: matched.value,
    scoreDelta: ALARM_DELTA[matched.level] || 0,
    occurrenceCount: matchedNeed,
    ts
  })
  if (parameter) return parameter.paramCode
}

function pointValueOrNaN(entry) {
  return entry ? entry.value : NaN
}

function seriesView(state, equipment, pointIdOrCode, url) {
  const points = devicePoints(state, equipment.id)
  const point = points.find((item) => item.id === String(pointIdOrCode) || item.pointCode === String(pointIdOrCode))
  if (!point) return null
  const range = url.searchParams.get('range') || '24h'
  const presets = {
    '1h': { ms: 3_600_000, interval: '10s', bucket: 10_000 },
    '24h': { ms: 86_400_000, interval: '1m', bucket: 60_000 },
    '7d': { ms: 604_800_000, interval: '5m', bucket: 300_000 }
  }
  const preset = presets[range] || presets['24h']
  const to = url.searchParams.get('to') ? new Date(url.searchParams.get('to')) : new Date()
  const from = url.searchParams.get('from') ? new Date(url.searchParams.get('from')) : new Date(to.getTime() - preset.ms)
  const intervalParam = url.searchParams.get('interval') || preset.interval
  const bucket = intervalParam.endsWith('s')
    ? Number(intervalParam.slice(0, -1)) * 1000
    : intervalParam.endsWith('m')
      ? Number(intervalParam.slice(0, -1)) * 60_000
      : Number(intervalParam.slice(0, -1)) * 3_600_000
  const rows = [...state.telemetry.values()]
    .filter((item) => item.equipmentId === equipment.id && item.pointId === point.id)
    .filter((item) => {
      const ts = new Date(item.ts)
      return ts >= from && ts <= to && item.qualityFlag !== 'OUT_OF_ORDER'
    })
    .sort((a, b) => new Date(a.ts) - new Date(b.ts))
  const buckets = new Map()
  for (const row of rows) {
    const ts = new Date(row.ts).getTime()
    const key = Math.floor(ts / bucket) * bucket
    const entry = buckets.get(key) || { values: [], min: Infinity, max: -Infinity, count: 0 }
    entry.values.push(row.value)
    entry.min = Math.min(entry.min, row.value)
    entry.max = Math.max(entry.max, row.value)
    entry.count += 1
    buckets.set(key, entry)
  }
  const samples = [...buckets.entries()].map(([ts, entry]) => ({
    ts: new Date(ts).toISOString(),
    value: entry.values.reduce((sum, value) => sum + value, 0) / entry.count,
    min: entry.min,
    max: entry.max,
    count: entry.count
  }))
  const maxPoints = Math.min(5000, Math.max(1, Number(url.searchParams.get('maxPoints') || 1200)))
  return {
    deviceId: equipment.id,
    pointId: point.id,
    paramCode: point.paramCode,
    unit: point.unit || '',
    from: from.toISOString(),
    to: to.toISOString(),
    interval: intervalParam,
    samples: samples.slice(-maxPoints),
    truncated: samples.length > maxPoints,
    condition: conditionOf(points),
    diagnosisEligible: conditionOf(points) !== 'UNKNOWN'
  }
}

function handleTelemetryIngest(req, res, state, principal, json) {
  if (!json || typeof json !== 'object') return fail(res, 400, 'VALIDATION_FAILED', '请求体必须是 JSON 对象')
  if (!json.batchId || String(json.batchId).length < 8) return fail(res, 400, 'VALIDATION_FAILED', 'batchId 长度需 8–64')
  if (!Array.isArray(json.points) || json.points.length === 0) return fail(res, 400, 'VALIDATION_FAILED', 'points 不能为空')
  if (json.points.length > 1000) {
    return fail(res, 400, 'BATCH_TOO_LARGE', '单批最多 1000 点', { limit: 1000, received: json.points.length })
  }
  const equipment = state.equipments.find((item) => item.id === String(principal.equipmentId) && !item.deletedAt)
  if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
  if (String(json.deviceId) !== String(equipment.id)) return fail(res, 403, 'DEVICE_SCOPE', '设备 Token 只能绑定设备上报')

  const requestSha = createHash('sha256').update(JSON.stringify(json)).digest('hex')
  const previous = state.batches.get(String(json.batchId))
  if (previous && previous.requestSha === requestSha) {
    return send(res, 200, { ...previous.result, idempotent: true })
  }
  if (previous && previous.requestSha !== requestSha) return fail(res, 409, 'BATCH_CONFLICT', '同 batchId 请求体不一致')

  const result = {
    batchId: String(json.batchId),
    accepted: 0,
    rejected: 0,
    duplicates: 0,
    outOfOrder: 0,
    idempotent: false,
    traceId: req.headers['x-request-id'] || randomUUID(),
    rejections: []
  }
  const seen = new Set()
  const acceptedRealtime = []
  const params = new Map(state.parameters.map((item) => [item.paramCode, item]))

  json.points.forEach((point, index) => {
    const pointId = String(point?.pointId || '')
    const pointConfig = state.points.find((item) => item.id === pointId && !item.deletedAt)
    const reason = (code, message) => {
      result.rejected += 1
      result.rejections.push({ index, pointId, ts: point?.ts || '', reason: code, message })
    }
    if (!pointConfig || pointConfig.equipmentId !== equipment.id) return reason('UNKNOWN_POINT', '测点不存在或不属于该设备')
    if (point.quality === 'BAD') {
      addQuality(state, req, { deviceId: equipment.id, pointId, type: 'BAD_QUALITY', ts: point.ts, detail: { value: point.value } })
      return reason('BAD_QUALITY', '坏质量位拒绝入库')
    }
    const tsDate = new Date(point.ts)
    if (!point.ts || Number.isNaN(tsDate.getTime())) return reason('TS_INVALID', 'ts 必须是 RFC3339 UTC')
    if (!Number.isFinite(Number(point.value))) return reason('TS_INVALID', 'value 必须是有限数')
    const key = `${pointId}:${tsDate.toISOString()}`
    if (seen.has(key) || state.telemetry.has(`${equipment.id}:${key}`)) {
      result.duplicates += 1
      return reason('DUPLICATE', '同 (pointId,ts) 已入库')
    }
    seen.add(key)
    const parameter = params.get(pointConfig.paramCode)
    const value = Number(point.value)
    if (parameter && ((parameter.rangeMin !== null && parameter.rangeMin !== undefined && value < parameter.rangeMin) ||
      (parameter.rangeMax !== null && parameter.rangeMax !== undefined && value > parameter.rangeMax))) {
      addQuality(state, req, { deviceId: equipment.id, pointId, type: 'OUT_OF_RANGE', ts: point.ts, detail: { value, rangeMin: parameter.rangeMin, rangeMax: parameter.rangeMax } })
      return reason('OUT_OF_RANGE', '值超出参数库量程')
    }
    const latestKey = `${equipment.id}:${pointId}`
    const latest = state.latest.get(latestKey)
    const mode = json.mode === 'BACKFILL' ? 'BACKFILL' : 'REALTIME'
    const outOfOrder = mode === 'REALTIME' && latest && tsDate.getTime() < new Date(latest.ts).getTime() - 5000
    state.telemetry.set(`${equipment.id}:${key}`, {
      equipmentId: equipment.id,
      pointId,
      paramCode: pointConfig.paramCode,
      ts: tsDate.toISOString(),
      value,
      quality: point.quality || 'GOOD',
      qualityFlag: outOfOrder ? 'OUT_OF_ORDER' : 'OK',
      mode,
      batchId: result.batchId,
      createdAt: now()
    })
    result.accepted += 1
    if (outOfOrder) {
      result.outOfOrder += 1
      addQuality(state, req, { deviceId: equipment.id, pointId, type: 'OUT_OF_ORDER', ts: point.ts, detail: { latestTs: latest.ts } })
      return
    }
    if (mode === 'BACKFILL') return
    if (!latest || tsDate.getTime() > new Date(latest.ts).getTime()) {
      state.latest.set(latestKey, {
        deviceId: equipment.id,
        pointId,
        paramCode: pointConfig.paramCode,
        unit: pointConfig.unit || '',
        value,
        ts: tsDate.toISOString(),
        quality: point.quality || 'GOOD',
        lastSeenAt: tsDate.toISOString(),
        updatedAt: now()
      })
    } else {
      state.latest.set(latestKey, { ...latest, lastSeenAt: new Date().toISOString(), updatedAt: now() })
    }
    acceptedRealtime.push({ equipment, point: pointConfig, ts: tsDate.toISOString() })
  })

  for (const item of acceptedRealtime) {
    evaluateThresholds(state, req, item.equipment, item.point, item.ts)
  }

  state.batches.set(result.batchId, { requestSha, result })
  return send(res, 200, result)
}

function resolveDevicePrincipal(state, req) {
  const header = req.headers['x-device-token']
  if (!header || typeof header !== 'string') return null
  const hash = createHash('sha256').update(header).digest('hex')
  const found = [...state.deviceTokens.values()].find((item) => item.tokenHash === hash)
  if (!found || found.status !== 'ACTIVE') return null
  if (new Date(found.expiresAt).getTime() <= Date.now()) return null
  found.lastUsedAt = now()
  return found
}


// ---------------------------------------------------------------------------
// P1 mock helpers：编号、健康变更、档案、知识库检索、QA、AI 建议
// ---------------------------------------------------------------------------
const DANGEROUS_TERMS = ['带电拆检', '带电作业', '不停电', '短接保护', '跳过挂牌']

function userById(id) {
  return USERS.find((item) => String(item.id) === String(id)) || null
}

function nextP1No(state, key, prefix) {
  state.counters[key] += 1
  const date = new Date().toISOString().slice(0, 10).replace(/-/g, '')
  return `P1-${prefix}-${date}-${String(state.counters[key]).padStart(6, '0')}`
}

function equipmentOf(state, id) {
  return state.equipments.find((item) => String(item.id) === String(id) && !item.deletedAt) || null
}

function addArchiveEvent(state, equipmentId, eventType, refType, refId, title, summary) {
  const duplicate = state.archive.some(
    (item) => item.eventType === eventType && String(item.refId) === String(refId)
  )
  if (duplicate) return
  state.counters.archive += 1
  state.archive.push({
    seq: state.counters.archive,
    orgId: equipmentOf(state, equipmentId)?.orgId || '1',
    equipmentId: String(equipmentId),
    eventType,
    refType,
    refId: String(refId),
    title,
    summary: summary || '',
    occurredAt: now(),
    createdAt: now()
  })
}

function addHealthChange(state, equipmentId, delta, reasonType, reasonId, note) {
  const duplicate = state.healthChanges.find(
    (item) =>
      item.equipmentId === String(equipmentId) &&
      item.reasonType === reasonType &&
      String(item.reasonId) === String(reasonId)
  )
  if (duplicate) return duplicate
  state.counters.healthChange += 1
  const before = ensureHealth(state, String(equipmentId))
  const after = Math.max(0, Math.min(100, before + delta))
  state.health.set(String(equipmentId), after)
  const equipment = equipmentOf(state, equipmentId)
  if (equipment) equipment.healthStatus = healthLevel(after)
  const change = {
    id: String(state.counters.healthChange),
    equipmentId: String(equipmentId),
    scoreBefore: before,
    scoreAfter: after,
    delta,
    reasonType,
    reasonId: String(reasonId),
    note: note || '',
    createdAt: now()
  }
  state.healthChanges.unshift(change)
  addArchiveEvent(state, equipmentId, 'HEALTH', reasonType, `${reasonId}:${state.counters.healthChange}`, `健康分 ${delta >= 0 ? '+' : ''}${delta}`, note || reasonType)
  return change
}

function healthLedger(state, equipmentId) {
  const changes = state.healthChanges
    .filter((item) => item.equipmentId === String(equipmentId))
    .map((item) => {
      const sourceType = String(item.reasonType || '').startsWith('HAZARD') ? 'HAZARD' : 'FAULT'
      return {
        sourceType,
        sourceId: item.reasonId,
        kind: item.delta < 0 ? 'DEDUCT' : 'RESTORE',
        restored: item.delta > 0,
        ruleCode: item.reasonType,
        delta: item.delta,
        reason: item.note,
        reasonId: item.reasonId,
        occurredAt: item.createdAt
      }
    })
  const alarms = state.alarmHealth
    .filter((item) => String(equipmentId) === String(state.alarms.find((alarm) => String(alarm.id) === String(item.sourceId))?.deviceId))
    .map((item) => ({ ...item }))
  return [...changes, ...alarms].sort((a, b) => new Date(b.occurredAt) - new Date(a.occurredAt))
}

function scoreOfLedger(rows) {
  return rows.reduce((sum, item) => sum + Number(item.delta || 0), 0)
}

function reconciled(score, total) {
  return Math.max(0, Math.min(100, 100 + total)) === score
}

function faultView(state, fault) {
  const equipment = equipmentOf(state, fault.equipmentId)
  return { ...fault, equipmentCode: equipment?.code || '', equipmentName: equipment?.name || '' }
}

function hazardView(state, hazard) {
  const equipment = equipmentOf(state, hazard.equipmentId)
  return { ...hazard, equipmentCode: equipment?.code || '' }
}

function workOrderView(state, order) {
  const assignee = order.assigneeId ? userById(order.assigneeId) : null
  const equipment = equipmentOf(state, order.equipmentId)
  return { ...order, assigneeName: assignee?.displayName || order.assigneeName || '', equipmentCode: equipment?.code || '' }
}

function createFaultRecord(state, equipment, payload, source) {
  state.counters.fault += 1
  const confidence = Number(payload.confidence ?? 1)
  const label = payload.confidenceLabel || (confidence >= 0.75 ? 'CONFIRMED' : confidence >= 0.6 ? 'SUSPECTED' : 'RECORDED')
  const fault = {
    id: String(state.counters.fault),
    faultNo: nextP1No(state, 'fault', 'F'),
    orgId: equipment.orgId,
    equipmentId: String(equipment.id),
    source,
    sourceId: payload.sourceId ? String(payload.sourceId) : String(state.counters.fault),
    alarmId: payload.alarmId ? String(payload.alarmId) : null,
    faultCode: payload.faultCode,
    faultName: payload.faultName || payload.faultCode,
    confidence,
    confidenceLabel: label,
    severity: payload.severity || 'MINOR',
    status: payload.status || (label === 'CONFIRMED' ? 'CONFIRMED' : label === 'SUSPECTED' ? 'OBSERVING' : 'RECORDED'),
    description: payload.description || '',
    evidence: payload.evidence || [],
    mechanismMode: payload.mechanismMode || (source === 'MECHANISM' ? 'STUB' : 'MANUAL'),
    modelVersion: payload.modelVersion || '',
    occurredAt: payload.occurredAt || now(),
    closedAt: null,
    version: 1,
    createdAt: now(),
    updatedAt: now()
  }
  state.faults.unshift(fault)
  addHealthChange(state, equipment.id, -30, 'FAULT_CREATE', fault.id, `故障 ${fault.faultNo} 扣分`)
  addArchiveEvent(state, equipment.id, 'FAULT', 'fault', fault.id, `故障 ${fault.faultNo}`, fault.faultName)
  addAudit(state, state._currentUser || USERS[0], state._currentReq || { socket: {}, headers: {} }, 'FAULT_CREATE', 'fault', fault.id, null, {
    faultNo: fault.faultNo,
    equipmentId: fault.equipmentId,
    confidence: fault.confidence,
    confidenceLabel: fault.confidenceLabel,
    status: fault.status
  })
  return fault
}

function closeFaultRecord(state, fault) {
  if (fault.status === 'CLOSED') return fault
  const wasRestored = state.healthChanges.some(
    (item) => item.reasonType === 'FAULT_CLOSE' && String(item.reasonId) === String(fault.id)
  )
  if (!wasRestored) addHealthChange(state, fault.equipmentId, 30, 'FAULT_CLOSE', fault.id, `故障 ${fault.faultNo} 关闭回补`)
  fault.status = 'CLOSED'
  fault.closedAt = now()
  fault.version += 1
  fault.updatedAt = now()
  addArchiveEvent(state, fault.equipmentId, 'FAULT', 'fault_close', `${fault.id}:CLOSED`, `故障 ${fault.faultNo} 已关闭`, fault.description)
  return fault
}

function closeHazardRecord(state, hazard) {
  if (hazard.status === 'CLOSED') return hazard
  const wasRestored = state.healthChanges.some(
    (item) => item.reasonType === 'HAZARD_CLOSE' && String(item.reasonId) === String(hazard.id)
  )
  if (!wasRestored) addHealthChange(state, hazard.equipmentId, 15, 'HAZARD_CLOSE', hazard.id, `隐患 ${hazard.hazardNo} 关闭回补`)
  hazard.status = 'CLOSED'
  hazard.closedAt = now()
  hazard.version += 1
  hazard.updatedAt = now()
  addArchiveEvent(state, hazard.equipmentId, 'HAZARD', 'hazard_close', `${hazard.id}:CLOSED`, `隐患 ${hazard.hazardNo} 已关闭`, hazard.closeNote)
  return hazard
}

function createHazardRecord(state, equipment, payload) {
  state.counters.hazard += 1
  const hazard = {
    id: String(state.counters.hazard),
    hazardNo: nextP1No(state, 'hazard', 'H'),
    orgId: equipment.orgId,
    equipmentId: String(equipment.id),
    sourceType: payload.sourceType || 'MANUAL',
    sourceId: payload.sourceId ? String(payload.sourceId) : String(state.counters.hazard),
    title: payload.title,
    description: payload.description || '',
    severity: payload.severity || 'MINOR',
    status: 'OPEN',
    discoveredAt: now(),
    dueAt: payload.dueAt || null,
    closedAt: null,
    closeNote: '',
    version: 1,
    createdAt: now(),
    updatedAt: now()
  }
  state.hazards.unshift(hazard)
  addHealthChange(state, equipment.id, -15, 'HAZARD_CREATE', hazard.id, `隐患 ${hazard.hazardNo} 扣分`)
  addArchiveEvent(state, equipment.id, 'HAZARD', 'hazard', hazard.id, `隐患 ${hazard.hazardNo}`, hazard.title)
  return hazard
}

function tokenizeQuery(query) {
  const text = String(query || '').toLowerCase()
  const tokens = new Set()
  for (const word of text.match(/[a-z0-9_]{2,}/g) || []) tokens.add(word)
  const compact = text.replace(/\s+/g, '')
  for (let i = 0; i < compact.length - 1; i += 1) {
    const token = compact.slice(i, i + 2)
    if (/[\u4e00-\u9fff]/.test(token) || /[a-z0-9]/.test(token)) tokens.add(token)
  }
  return [...tokens]
}

function activeKbByCode(state, code) {
  return state.knowledgeBases.find((item) => item.code === code && item.status === 'ACTIVE') || null
}

function searchChunks(state, query, kbCodes, topK = 5) {
  const tokens = tokenizeQuery(query)
  if (tokens.length === 0) return []
  const codes = kbCodes && kbCodes.length ? kbCodes : state.knowledgeBases.filter((item) => item.status === 'ACTIVE').map((item) => item.code)
  const allowedKbs = codes.map((code) => activeKbByCode(state, code)).filter(Boolean)
  const allowedIds = new Set(allowedKbs.map((kb) => kb.id))
  if (allowedIds.size === 0) return []
  const candidates = state.chunks
    .filter((chunk) => chunk.deletedAt === null && allowedIds.has(chunk.kbId))
    .map((chunk) => {
      const content = chunk.content.toLowerCase()
      const matched = tokens.filter((token) => content.includes(token))
      const score = matched.length / tokens.length
      return { chunk, score, matched: matched.length }
    })
    .filter((item) => item.matched > 0 && item.score >= 0.2)
    .sort((a, b) => b.score - a.score)
    .slice(0, Math.min(5, Math.max(1, topK)))
  return candidates.map(({ chunk, score }) => {
    const doc = state.documents.find((item) => item.id === chunk.docId && item.status === 'ACTIVE')
    const kb = state.knowledgeBases.find((item) => item.id === chunk.kbId)
    return {
      sourceId: doc?.sourceId || '',
      chunkId: chunk.chunkId,
      title: doc?.title || '',
      snippet: chunk.content.slice(0, 180),
      score: Number(score.toFixed(3)),
      knowledgeBaseId: kb?.code || '',
      documentId: chunk.docId,
      documentUrl: `/api/v1/knowledge/documents/${chunk.docId}?chunkId=${encodeURIComponent(chunk.chunkId)}`
    }
  })
}

function docChunkCount(state, docId) {
  return state.chunks.filter((chunk) => chunk.docId === String(docId) && chunk.deletedAt === null).length
}

function kbView(state, kb) {
  const docs = state.documents.filter((doc) => doc.kbId === kb.id && doc.status === 'ACTIVE')
  const chunks = state.chunks.filter((chunk) => chunk.kbId === kb.id && chunk.deletedAt === null)
  return { ...kb, documentCount: docs.length, chunkCount: chunks.length }
}

function docSummary(state, doc) {
  return {
    id: doc.id,
    kbId: doc.kbId,
    sourceId: doc.sourceId,
    title: doc.title,
    contentLength: doc.content.length,
    chunkCount: docChunkCount(state, doc.id),
    status: doc.status,
    version: doc.version,
    createdAt: doc.createdAt,
    updatedAt: doc.updatedAt
  }
}

function reindexDocument(state, doc) {
  for (const chunk of state.chunks) {
    if (chunk.docId === doc.id && chunk.deletedAt === null) chunk.deletedAt = now()
  }
  const size = 320
  const overlap = 64
  let start = 0
  let chunkNo = 0
  while (start < doc.content.length) {
    const content = doc.content.slice(start, start + size)
    if (!content.trim()) break
    chunkNo += 1
    state.counters.chunk += 1
    state.chunks.push({
      id: String(state.counters.chunk),
      kbId: doc.kbId,
      docId: doc.id,
      chunkNo,
      chunkId: `CH-${doc.sourceId}-${chunkNo}`,
      content,
      deletedAt: null,
      createdAt: now()
    })
    if (start + size >= doc.content.length) break
    start += size - overlap
  }
}

function qaMessagePage(state, sessionId, url) {
  const all = state.qaMessages.filter((item) => item.sessionId === sessionId)
  const page = Math.max(1, Number(url.searchParams.get('page') || 1))
  const size = Math.min(100, Math.max(1, Number(url.searchParams.get('size') || 20)))
  const end = Math.max(0, all.length - (page - 1) * size)
  const start = Math.max(0, all.length - page * size)
  return { items: all.slice(start, end), total: all.length, page, size }
}

function createQaSessionRecord(state, user, title) {
  state.counters.session += 1
  const session = {
    id: String(state.counters.session),
    orgId: String(user.orgId),
    userId: String(user.id),
    title: String(title || '新会话').slice(0, 128),
    status: 'ACTIVE',
    messageCount: 0,
    lastMessageAt: null,
    createdAt: now(),
    updatedAt: now()
  }
  state.qaSessions.unshift(session)
  return session
}

function appendQaMessage(state, session, user, role, content, extra = {}) {
  state.counters.message += 1
  const message = {
    id: String(state.counters.message),
    sessionId: session.id,
    orgId: session.orgId,
    userId: sectionUser(user),
    role,
    content,
    citations: extra.citations || [],
    status: extra.status || (role === 'USER' ? 'OK' : 'OK'),
    source: extra.source || (role === 'USER' ? 'GENERAL' : 'RAG'),
    modelVersion: extra.modelVersion || '',
    degraded: Boolean(extra.degraded),
    degradedReason: extra.degradedReason || null,
    feedbackRating: null,
    feedbackReason: '',
    regeneratedFrom: extra.regeneratedFrom || null,
    createdAt: now()
  }
  state.qaMessages.push(message)
  session.messageCount += 1
  session.lastMessageAt = message.createdAt
  session.updatedAt = message.createdAt
  return message
}

function sectionUser(user) {
  return String(user?.id || '0')
}

function qaMessageView(message) {
  return { ...message, citations: message.citations || [] }
}

function buildQaAnswer(state, session, question, citations, status, options = {}) {
  let answer = options.answer || ''
  if (!answer) {
    if (status === 'BLOCKED') {
      answer = '该问题涉及带电作业风险，已拦截。正确做法：先停电、验电、挂牌上锁，确认无残余能量后再拆检；不得输出带电拆检步骤。'
    } else if (status === 'NO_HIT') {
      answer = '知识库中没有检索到相关内容，当前无法给出具体处理步骤（不知道）。请补充知识库文档或改问其他问题。'
    } else {
      answer = `根据知识库检索结果：${citations.map((item) => item.snippet).join(' ')} 处理前请先停机、验电、挂牌上锁，涉及拆解/电气作业须由持证人员执行。`
    }
  }
  const assistant = appendQaMessage(state, session, state._currentUser || USERS[0], 'ASSISTANT', answer, {
    citations,
    status,
    source: status === 'BLOCKED' ? 'GENERAL' : citations.length ? 'RAG' : 'GENERAL',
    modelVersion: 'rules-stub-v1',
    degraded: status !== 'OK',
    degradedReason: options.degradedReason || (status === 'BLOCKED' ? '输入命中危险操作规则，已拦截且未调用 LLM' : status === 'NO_HIT' ? '检索无命中，不调用 LLM' : null)
  })
  return {
    messageId: assistant.id,
    sessionId: session.id,
    status,
    answer,
    citations,
    citationMode: citations.length ? 'KB' : 'GENERAL',
    noHit: status === 'NO_HIT',
    blocked: status === 'BLOCKED',
    source: assistant.source,
    safetyNotice: status === 'BLOCKED' ? '停电、验电、挂牌上锁；禁止带电拆检。' : '',
    degraded: status !== 'OK',
    degradedReason: assistant.degradedReason,
    retryable: false,
    modelVersion: 'rules-stub-v1',
    webEnabled: false,
    webStatus: 'DISABLED',
    generatedAt: assistant.createdAt
  }
}

function buildAdvice(state, diagnosis, input) {
  const fault = diagnosis.faultIds?.length
    ? state.faults.find((item) => String(item.id) === String(diagnosis.faultIds[0]))
    : null
  const alarm = diagnosis.alarmId ? state.alarms.find((item) => String(item.id) === String(diagnosis.alarmId)) : null
  const equipmentId = diagnosis.equipmentId
  const faultName = fault?.faultName || fault?.faultCode || '设备异常'
  const citations = searchChunks(state, `${faultName} 轴承 温度`, input.knowledgeBaseIds || [], 5)
  state.counters.advice += 1
  const advice = {
    id: String(state.counters.advice),
    adviceNo: nextP1No(state, 'advice', 'A'),
    equipmentId,
    diagnosisId: diagnosis.diagnosisId,
    faultId: fault?.id || input.faultId || null,
    alarmId: alarm?.id || input.alarmId || null,
    status: 'DEGRADED',
    source: 'RULES',
    modelVersion: 'rules-stub-v1',
    analysis: `机理候选 ${faultName}，置信度 ${Number(diagnosis.confidence || 0).toFixed(2)}（${diagnosis.confidenceLabel}）。建议先停机隔离，检查润滑/振动/温度，再按检修规程复核。`,
    suggestions: [
      `1. 停机并执行停电、验电、挂牌上锁，确认设备无残余能量。`,
      `2. 检查${faultName}相关润滑、紧固与振动测点，记录温度趋势。`,
      `3. 处理完成后复测振动/温度并观察 30 分钟，超限则升级检修。`
    ],
    actions: [
      { index: 1, action: '停机隔离', object: `设备 #${equipmentId}`, frequency: '本次', deadline: '立即', text: '停电、验电、挂牌上锁' },
      { index: 2, action: '检查润滑与紧固', object: faultName, frequency: '每次检修', deadline: '4 小时内', text: '按检修规程逐项确认并拍照留档' },
      { index: 3, action: '复测振动/温度', object: '轴承/测点', frequency: '处理后 30 分钟', deadline: '当班', text: '超阈值升级处理' }
    ],
    safetyNotice: '涉及停机/拆解/电气作业必须停电、验电、挂牌上锁，由持证人员执行；禁止带电拆检。',
    citations,
    citationMode: citations.length ? 'KB' : 'GENERAL',
    degraded: true,
    degradedReason: '规则兜底：mock 环境未调用真实大模型（mock=true，modelVersion=rules-stub-v1）',
    retryable: false,
    safetyRetries: 0,
    latencyMs: 12,
    generatedAt: now(),
    createdAt: now()
  }
  state.advices.unshift(advice)
  addArchiveEvent(state, equipmentId, 'ADVICE', 'advice', advice.id, `AI 建议 ${advice.adviceNo}`, advice.status)
  addAudit(state, state._currentUser || USERS[0], state._currentReq || { socket: {}, headers: {} }, 'AI_ADVICE', 'ai_advice', advice.id, null, {
    status: advice.status,
    answerLength: advice.analysis.length,
    citationIds: citations.map((item) => item.chunkId),
    modelVersion: advice.modelVersion,
    provider: 'rules-stub',
    llmCalled: false,
    degraded: true,
    degradedReasonCode: 'MOCK_RULES'
  })
  return advice
}

/**
 * 演示数据：仅在 PDM_MOCK_DEMO=1 时注入，默认种子仍与 backend seed.go 一致（空业务表）。
 * 用于本地三页联调（总览 / 在线监测 / 告警）与视觉走查，不进入真实后端。
 */
export function seedDemoState(state) {
  const stamp = (minutesAgo) => new Date(Date.now() - minutesAgo * 60_000).toISOString()
  const eqs = [
    ['1', 'DEMO-PUMP-001', '一号循环泵', 'PUMP', 78],
    ['2', 'DEMO-MOTOR-002', '二号给水泵电机', 'MOTOR', 64],
    ['3', 'DEMO-FAN-003', '三号冷却风机', 'FAN', 91],
    ['4', 'DEMO-COMP-004', '四号空压机', 'COMPRESSOR', 96]
  ]
  for (const [id, code, name, type, healthScore] of eqs) {
    state.equipments.push({
      id,
      orgId: '2',
      code,
      name,
      type,
      status: 'RUNNING',
      healthStatus: healthScore >= 90 ? 'HEALTHY' : healthScore >= 70 ? 'SUB_HEALTHY' : 'FAULT',
      version: 1,
      createdAt: stamp(60 * 24 * 30),
      updatedAt: stamp(1)
    })
    state.health.set(id, healthScore)
    const pointId = String(100 + Number(id))
    state.points.push({
      id: pointId,
      equipmentId: id,
      pointCode: `PT-${code}`,
      name: '振动',
      sensorId: String(200 + Number(id)),
      paramCode: 'VIB',
      unit: 'mm/s',
      speedHz: 20,
      diagnosisEligible: true,
      status: 'ENABLED',
      version: 1,
      createdAt: stamp(60 * 24 * 10)
    })
    state.latest.set(`${id}:${pointId}`, {
      deviceId: id,
      pointId,
      paramCode: 'VIB',
      unit: 'mm/s',
      value: healthScore < 70 ? 88 : 61,
      ts: stamp(0),
      quality: 'GOOD',
      online: true,
      lastSeenAt: stamp(0),
      updatedAt: stamp(0)
    })
  }
  state.thresholds['102'] = {
    pointId: '102',
    version: 1,
    levels: [
      { level: 'WARNING', direction: 'HIGH', op: 'GT', value: 70, durationPoints: 3, enabled: true },
      { level: 'ALARM', direction: 'HIGH', op: 'GT', value: 80, durationPoints: 3, enabled: true },
      { level: 'CRITICAL', direction: 'HIGH', op: 'GT', value: 90, durationPoints: 3, enabled: true },
      { level: 'STOP', direction: 'HIGH', op: 'GT', value: 95, durationPoints: 3, enabled: true }
    ]
  }
  // 24h 趋势：常态 61，8~10 小时前进入 88~94 越限区间，供设备详情「仅看异常」与阈值线验证。
  for (let index = 0; index < 145; index += 1) {
    const ts = new Date(Date.now() - (144 - index) * 10 * 60_000).toISOString()
    const abnormal = index >= 80 && index <= 92
    state.telemetry.set(`2:102:${ts}`, {
      equipmentId: '2',
      pointId: '102',
      paramCode: 'VIB',
      ts,
      value: abnormal ? 88 + (index % 5) : 61,
      quality: 'GOOD',
      qualityFlag: 'OK',
      mode: 'BACKFILL',
      batchId: 'demo-seed',
      createdAt: now()
    })
  }
  const levels = ['CRITICAL', 'ALARM', 'WARNING', 'ALARM', 'STOP', 'WARNING', 'ALARM']
  levels.forEach((level, index) => {
    state.counters.alarm += 1
    const id = String(state.counters.alarm)
    const ts = stamp(20 + index * 95)
    state.alarms.unshift({
      id,
      dedupKey: `demo-${id}`,
      deviceId: String((index % 4) + 1),
      pointId: String(100 + ((index % 4) + 1)),
      paramCode: 'VIB',
      type: 'THRESHOLD',
      level,
      status: index === 0 ? 'OPEN' : index === 1 ? 'HANDLED' : 'OPEN',
      value: level === 'CRITICAL' || level === 'STOP' ? 92 : 82,
      thresholdValue: 80,
      firstTs: ts,
      lastTs: ts,
      occurrenceCount: 3 + index,
      scoreDelta: level === 'WARNING' ? -3 : level === 'ALARM' ? -10 : level === 'CRITICAL' ? -15 : -20,
      restored: false,
      createdAt: ts,
      updatedAt: ts
    })
  })
  const nowMs = Date.now()
  state.healthTrend = Array.from({ length: 24 }, (_, index) => {
    const score = index < 8 ? 94 : index < 16 ? 72 + (index % 3) : 88 + (index % 4)
    return { ts: new Date(nowMs - (23 - index) * 3600_000).toISOString(), score, samples: 2, delta: 0 }
  })
  state.faults.unshift({
    id: '1',
    faultNo: 'DEMO-F-0001',
    orgId: '2',
    equipmentId: '2',
    source: 'MECHANISM',
    sourceId: 'demo',
    alarmId: '1',
    faultCode: 'BEARING_OVERHEAT',
    faultName: '轴承过热',
    confidence: 0.86,
    confidenceLabel: 'CONFIRMED',
    severity: 'MAJOR',
    status: 'HANDLING',
    description: '振动与温度同时升高，停机检查润滑油位与轴承磨损。',
    evidence: ['振动 88 mm/s，超过严重阈值', '轴承温度连续 3 点升高'],
    mechanismMode: 'MODEL',
    modelVersion: 'demo-model-v1',
    occurredAt: stamp(45),
    closedAt: null,
    version: 1,
    createdAt: stamp(45),
    updatedAt: stamp(10)
  })
  state.hazards.unshift({
    id: '1',
    hazardNo: 'DEMO-H-0001',
    orgId: '2',
    equipmentId: '1',
    sourceType: 'MANUAL',
    sourceId: 'demo',
    title: '循环泵底座渗油',
    description: '巡检发现底座渗油，需安排检修。',
    severity: 'MINOR',
    status: 'HANDLING',
    discoveredAt: stamp(120),
    dueAt: null,
    closedAt: null,
    closeNote: '',
    version: 1,
    createdAt: stamp(120),
    updatedAt: stamp(30)
  })
  state.workorders.unshift({
    id: '1',
    orderNo: 'DEMO-W-0001',
    orgId: '2',
    equipmentId: '2',
    faultId: '1',
    hazardId: null,
    type: 'REPAIR',
    priority: 'HIGH',
    title: '更换二号给水泵电机轴承',
    description: '停机挂牌后更换轴承并复测振动。',
    status: 'IN_PROGRESS',
    assigneeId: '5',
    dueAt: null,
    startedAt: stamp(20),
    doneAt: null,
    closedAt: null,
    closeNote: '',
    version: 1,
    createdAt: stamp(30),
    updatedAt: stamp(5)
  })
  state.counters.fault = 1
  state.counters.hazard = 1
  state.counters.workorder = 1
  state.counters.session += 1
  state.qaSessions.unshift({
    id: String(state.counters.session),
    orgId: '2',
    userId: '1',
    title: '轴承温度高如何处理',
    status: 'ACTIVE',
    messageCount: 0,
    lastMessageAt: stamp(3),
    createdAt: stamp(4),
    updatedAt: stamp(3)
  })
  state.counters.equipment = 4
  state.counters.point = 4
}

export function createMockServer() {
  const state = createState()
  if (process.env.PDM_MOCK_DEMO === '1') seedDemoState(state)
  const sessions = new Map()
  const ssoStates = new Map()
  const ssoTickets = new Map()

  const server = http.createServer(async (req, res) => {
    res.req = req
    writeCors(res)
    if (req.method === 'OPTIONS') return send(res, 204)
    const url = new URL(req.url || '/', 'http://127.0.0.1')
    const path = url.pathname
    const method = req.method || 'GET'
    const body = await parseBody(req)
    const json = body.json
    const authHeader = req.headers.authorization || ''
    const token = authHeader.startsWith('Bearer ') ? authHeader.slice(7) : ''
    const user = sessions.get(token)

    try {
      if (path === '/api/v1/health' && method === 'GET') {
        return send(res, 200, { status: 'UP', service: 'pdm-mock', phase: 'P2', time: now(), components: { db: 'UP', redis: 'UP', timeseries: 'MEMORY' } })
      }
      if (path === '/api/v1/health/trend' && method === 'GET') {
        if (!user) return fail(res, 401, 'UNAUTHORIZED', '未登录或 token 已失效')
        if (!hasPerm(user, 'monitor:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const points = state.healthTrend || []
        const scores = points.map((point) => point.score)
        return send(res, 200, {
          range: url.searchParams.get('range') || '24h',
          bucket: '1h',
          generatedAt: now(),
          hasData: points.length > 0,
          points,
          summary: {
            avgScore: scores.length ? Number((scores.reduce((sum, value) => sum + value, 0) / scores.length).toFixed(1)) : 0,
            minScore: scores.length ? Math.min(...scores) : 0,
            maxScore: scores.length ? Math.max(...scores) : 0,
            change: scores.length ? Number((scores[scores.length - 1] - scores[0]).toFixed(1)) : 0,
            sampleCount: points.reduce((sum, point) => sum + (point.samples || 0), 0),
            equipmentCount: 4
          }
        })
      }
      if (path === '/api/v1/version' && method === 'GET') {
        return send(res, 200, buildVersion())
      }
      if (path === '/api/v1/_mock/model/failures' && method === 'POST') {
        const count = Math.min(10, Math.max(1, Number(json?.count || 1)))
        state.modelStatus.consecutiveFailures += count
        state.modelStatus.lastProbeAt = now()
        if (state.modelStatus.consecutiveFailures >= 3) {
          state.modelStatus.circuit = 'OPEN'
          state.modelStatus.cooldownUntil = new Date(Date.now() + 60_000).toISOString()
        }
        return send(res, 200, { ...state.modelStatus, mock: true, mockVersion: 'mock-model-v1' })
      }
      if (path === '/api/v1/_mock/model/recover' && method === 'POST') {
        state.modelStatus = {
          ...state.modelStatus,
          circuit: 'CLOSED',
          consecutiveFailures: 0,
          lastProbeAt: now(),
          lastSuccessAt: now(),
          cooldownUntil: null
        }
        return send(res, 200, { ...state.modelStatus, mock: true, mockVersion: 'mock-model-v1' })
      }
      if (path === '/api/v1/auth/login' && method === 'POST') {
        if (!json || !json.username || !json.password || json.password.length < 8) {
          return fail(res, 401, 'INVALID_CREDENTIALS', '用户名或密码错误')
        }
        const found = USERS.find((item) => item.username === json.username)
        if (!found) return fail(res, 401, 'INVALID_CREDENTIALS', '用户名或密码错误')
        const nextToken = `mock-token-${found.username}-${Date.now()}`
        sessions.set(nextToken, found)
        state.ssoLastLoginAt = now()
        const permissions = permFor(found)
        const menus = MENUS.filter((menu) => hasPerm(found, menu.permission))
        return send(res, 200, {
          token: nextToken,
          expiresAt: new Date(Date.now() + 8 * 3600 * 1000).toISOString(),
          user: publicUser(found),
          permissions,
          menus
        })
      }
      if (path === '/api/v1/auth/sso/authorize' && method === 'GET') {
        const stateHex = randomBytes(16).toString('hex')
        const nonce = randomBytes(16).toString('hex')
        const redirect = url.searchParams.get('redirect') || '/dashboard'
        ssoStates.set(stateHex, { nonce, redirect, code: null, createdAt: Date.now() })
        return send(res, 200, {
          mode: 'mock',
          authorizeUrl: `/api/v1/_mock/sso/authorize?state=${stateHex}&nonce=${nonce}`,
          state: stateHex,
          nonce,
          expiresAt: new Date(Date.now() + 300_000).toISOString(),
          mock: true,
          mockVersion: 'mock-sso-v1'
        })
      }
      if (path === '/api/v1/_mock/sso/authorize' && method === 'GET') {
        const stateHex = url.searchParams.get('state') || ''
        const nonce = url.searchParams.get('nonce') || ''
        const entry = ssoStates.get(stateHex)
        if (!entry || entry.nonce !== nonce) {
          return fail(res, 401, 'SSO_STATE_INVALID', 'state/nonce 无效（mock）')
        }
        entry.code = randomBytes(16).toString('hex')
        return send(res, 302, null, {
          Location: `/api/v1/auth/sso/callback?code=${entry.code}&state=${stateHex}`
        })
      }
      if (path === '/api/v1/auth/sso/callback' && method === 'GET') {
        const stateHex = url.searchParams.get('state') || ''
        const code = url.searchParams.get('code') || ''
        const entry = ssoStates.get(stateHex)
        if (!entry || entry.nonce === undefined) {
          return fail(res, 401, 'SSO_STATE_INVALID', 'state 无效或已消费（mock）')
        }
        if (!code || !entry.code || code !== entry.code) {
          return fail(res, 401, 'SSO_CODE_INVALID', '授权码无效（mock）')
        }
        ssoStates.delete(stateHex)
        const ticket = randomBytes(32).toString('hex')
        ssoTickets.set(ticket, { userId: '1', expiresAt: Date.now() + 60_000 })
        return send(res, 302, null, { Location: `/sso/callback?ticket=${ticket}` })
      }
      if (path === '/api/v1/auth/sso/exchange' && method === 'POST') {
        const ticket = String(json?.ticket || '')
        const entry = ssoTickets.get(ticket)
        // GETDEL：无论成功与否先删除，重放必然 401。
        if (ticket) ssoTickets.delete(ticket)
        if (!entry || entry.expiresAt < Date.now()) {
          return fail(res, 401, 'SSO_TICKET_INVALID', '登录票据无效或已过期')
        }
        const found = USERS.find((item) => item.id === entry.userId)
        if (!found) return fail(res, 403, 'SSO_USER_UNMAPPED', '平台用户未映射')
        const nextToken = `mock-sso-token-${found.username}-${Date.now()}`
        sessions.set(nextToken, found)
        state.ssoLastLoginAt = now()
        return send(res, 200, {
          token: nextToken,
          expiresAt: new Date(Date.now() + 8 * 3600 * 1000).toISOString(),
          user: publicUser(found),
          permissions: permFor(found),
          menus: MENUS.filter((menu) => hasPerm(found, menu.permission))
        })
      }
      if (path === '/api/v1/auth/break-glass' && method === 'POST') {
        return fail(res, 403, 'BREAK_GLASS_DISABLED', 'break-glass 未启用（mock 默认关闭）')
      }
      const devicePrincipal = resolveDevicePrincipal(state, req)
      if (!user && !devicePrincipal) return fail(res, 401, 'UNAUTHORIZED', '未登录或 token 已失效')
      if (user) {
        state._currentUser = user
        state._currentReq = req
      }
      if (devicePrincipal) {
        if (path === '/api/v1/telemetry/points' && method === 'POST') {
          return handleTelemetryIngest(req, res, state, devicePrincipal, json)
        }
        if (path === '/api/v1/telemetry/heartbeat' && method === 'POST') {
          if (String(json?.deviceId) !== String(devicePrincipal.equipmentId)) {
            return fail(res, 403, 'DEVICE_SCOPE', '设备 Token 只能绑定设备上报')
          }
          return send(res, 200, {
            accepted: true,
            offline: false,
            traceId: req.headers['x-request-id'] || randomUUID(),
            serverTime: now()
          })
        }
        return fail(res, 403, 'DEVICE_SCOPE', '设备 Token 仅允许上报与心跳，读取列表被拒绝')
      }
      if (path === '/api/v1/auth/logout' && method === 'POST') {
        sessions.delete(token)
        return send(res, 204)
      }
      if (path === '/api/v1/auth/me' && method === 'GET') {
        return send(res, 200, { user: publicUser(user), permissions: permFor(user), menus: MENUS.filter((menu) => hasPerm(user, menu.permission)) })
      }
      if (path === '/api/v1/menus' && method === 'GET') {
        return send(res, 200, { items: MENUS.filter((menu) => hasPerm(user, menu.permission)) })
      }
      if (path === '/api/v1/integration/status' && method === 'GET') {
        if (!hasPerm(user, 'integration:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        return send(res, 200, {
          env: 'dev',
          sso: { mode: 'mock', mock: true, lastLoginAt: state.ssoLastLoginAt },
          platform: {
            mode: 'mock',
            mock: true,
            lastSyncBatchId: state.lastSyncBatchId,
            lastSyncAt: state.lastSyncAt,
            outboxPending: 0,
            outboxFailed: 0,
            streamClients: 0
          },
          model: { ...state.modelStatus, mock: true, mockVersion: 'mock-model-v1' },
          build: buildVersion()
        })
      }
      if (path === '/api/v1/integration/model/status' && method === 'GET') {
        // 契约（requirement F5）：所有已登录角色可读，仅返回裁剪后的非敏感字段。
        // 详情页仍由 integration:read 限制；不能把该接口误收窄成 ADMIN 才能看到熔断。
        const {
          mode, circuit, consecutiveFailures, lastProbeAt, lastSuccessAt,
          modelVersion, mock, mockVersion, cooldownUntil
        } = state.modelStatus
        return send(res, 200, {
          mode, circuit, consecutiveFailures, lastProbeAt, lastSuccessAt,
          modelVersion, mock: mock ?? true, mockVersion: mockVersion || 'mock-model-v1', cooldownUntil
        })
      }
      if (path === '/api/v1/integration/model/probe' && method === 'POST') {
        if (!hasPerm(user, 'integration:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
        state.modelStatus = {
          ...state.modelStatus,
          circuit: 'CLOSED',
          consecutiveFailures: 0,
          lastProbeAt: now(),
          lastSuccessAt: now(),
          cooldownUntil: null
        }
        return send(res, 200, { ...state.modelStatus, mock: true, mockVersion: 'mock-model-v1' })
      }
      if (path === '/api/v1/orgs/tree' && method === 'GET') {
        const scope = scopeIds(user)
        const visible = (node) => scope === null || scope.includes(node.id)
        const prune = (nodes) => nodes.flatMap((node) => {
          const children = prune(node.children || [])
          return visible(node) ? [{ ...node, children }] : children
        })
        return send(res, 200, { items: prune(ORGS) })
      }
      // ------------------------------------------------------------------
      // P0-B：遥测 / 趋势 / 监测 / 告警 / 设备 Token
      // ------------------------------------------------------------------
      if (path === '/api/v1/telemetry/points' && method === 'POST') {
        if (!hasPerm(user, 'telemetry:write') && !user.roles.includes('ADMIN')) return fail(res, 403, 'FORBIDDEN', '无权限')
        return handleTelemetryIngest(req, res, state, { equipmentId: json?.deviceId }, json)
      }
      if (path === '/api/v1/telemetry/heartbeat' && method === 'POST') {
        if (!json?.deviceId) return fail(res, 400, 'VALIDATION_FAILED', 'deviceId 必填')
        const equipment = state.equipments.find((item) => item.id === String(json.deviceId) && !item.deletedAt)
        if (!equipment || !inScope(user, equipment.orgId)) return fail(res, 403, 'DEVICE_SCOPE', '设备不在数据范围')
        return send(res, 200, { accepted: true, offline: false, traceId: req.headers['x-request-id'] || randomUUID(), serverTime: now() })
      }
      if (path === '/api/v1/telemetry/latest' && method === 'GET') {
        if (!hasPerm(user, 'telemetry:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const deviceId = url.searchParams.get('deviceId')
        if (!deviceId) return fail(res, 400, 'VALIDATION_FAILED', 'deviceId 必填')
        const equipment = state.equipments.find((item) => item.id === String(deviceId) && !item.deletedAt)
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        const pointId = url.searchParams.get('pointId') || ''
        const items = [...state.latest.values()]
          .filter((item) => item.deviceId === equipment.id && (!pointId || item.pointId === pointId))
          .map((item) => ({
            ...item,
            online: Date.now() - new Date(item.lastSeenAt || item.ts).getTime() <= 60_000
          }))
        return send(res, 200, { items })
      }
      if (path === '/api/v1/telemetry/quality' && method === 'GET') {
        if (!hasPerm(user, 'telemetry:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        let items = state.quality.filter((item) => inScope(user, state.equipments.find((equipment) => equipment.id === item.deviceId)?.orgId || user.orgId))
        const deviceId = url.searchParams.get('deviceId') || ''
        const pointId = url.searchParams.get('pointId') || ''
        const type = url.searchParams.get('type') || ''
        if (deviceId) items = items.filter((item) => item.deviceId === deviceId)
        if (pointId) items = items.filter((item) => item.pointId === pointId)
        if (type) items = items.filter((item) => item.type === type)
        return send(res, 200, paginated(items, url))
      }

      if (path === '/api/v1/monitor/overview' && method === 'GET') {
        if (!hasPerm(user, 'monitor:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const devices = visibleEquipments(state, user).map((equipment) => monitorDeviceView(state, req, equipment))
        const healthAvg = devices.length ? devices.reduce((sum, item) => sum + item.healthScore, 0) / devices.length : 100
        return send(res, 200, {
          generatedAt: now(),
          deviceTotal: devices.length,
          onlineCount: devices.filter((item) => item.online).length,
          offlineCount: devices.filter((item) => !item.online).length,
          openAlarmCount: state.alarms.filter((alarm) => alarm.status === 'OPEN' && devices.some((device) => device.id === alarm.deviceId)).length,
          criticalAlarmCount: state.alarms.filter((alarm) => alarm.status === 'OPEN' && ['CRITICAL', 'STOP'].includes(alarm.level) && devices.some((device) => device.id === alarm.deviceId)).length,
          healthAvg,
          pointsTotal: devices.reduce((sum, device) => sum + devicePoints(state, device.id).length, 0)
        })
      }
      if (path === '/api/v1/monitor/devices' && method === 'GET') {
        if (!hasPerm(user, 'monitor:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const keyword = (url.searchParams.get('keyword') || '').toLowerCase()
        const onlineFilter = url.searchParams.get('online')
        const alarmLevel = url.searchParams.get('alarmLevel') || ''
        const orgId = url.searchParams.get('orgId') || ''
        let items = visibleEquipments(state, user)
          .filter((equipment) => !keyword || equipment.code.toLowerCase().includes(keyword) || equipment.name.toLowerCase().includes(keyword))
          .filter((equipment) => !orgId || equipment.orgId === orgId)
          .map((equipment) => monitorDeviceView(state, req, equipment))
        if (onlineFilter === 'true' || onlineFilter === 'false') {
          const expected = onlineFilter === 'true'
          items = items.filter((item) => item.online === expected)
        }
        if (alarmLevel) items = items.filter((item) => item.highestAlarmLevel === alarmLevel)
        items = items.sort((a, b) => new Date(b.updatedAt) - new Date(a.updatedAt))
        return send(res, 200, paginated(items, url))
      }
      const monitorDeviceMatch = path.match(/^\/api\/v1\/monitor\/devices\/(\d+)$/)
      if (monitorDeviceMatch && method === 'GET') {
        if (!hasPerm(user, 'monitor:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const equipment = state.equipments.find((item) => item.id === monitorDeviceMatch[1] && !item.deletedAt)
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        return send(res, 200, monitorDeviceView(state, req, equipment, true))
      }

      if (path === '/api/v1/alarms/changes' && method === 'GET') {
        if (!hasPerm(user, 'alarm:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const since = Number(url.searchParams.get('since') || 0)
        const limit = Math.min(500, Math.max(1, Number(url.searchParams.get('limit') || 200)))
        const changes = state.alarmChanges
          .filter((item) => Number(item.seq) > since)
          .filter((item) => inScope(user, state.equipments.find((equipment) => equipment.id === item.alarm.deviceId)?.orgId || user.orgId))
          .slice(0, limit)
        return send(res, 200, {
          items: changes.map((item) => item.alarm),
          nextCursor: changes.length ? changes[changes.length - 1].seq : String(since),
          serverTime: now(),
          hasMore: changes.length === limit
        })
      }
      if (path === '/api/v1/alarms/stream' && method === 'GET') {
        if (!hasPerm(user, 'alarm:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const since = Number(url.searchParams.get('since') || 0)
        const changes = state.alarmChanges.filter((item) => Number(item.seq) > since)
        res.writeHead(200, { 'Content-Type': 'text/event-stream; charset=utf-8', 'Cache-Control': 'no-cache', Connection: 'keep-alive' })
        res.write(': pdm mock sse\n\n')
        for (const item of changes) {
          res.write(`id: ${item.seq}\nevent: alarm\ndata: ${JSON.stringify(item.alarm)}\n\n`)
        }
        return res.end()
      }
      if (path === '/api/v1/alarms' && method === 'GET') {
        if (!hasPerm(user, 'alarm:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const deviceId = url.searchParams.get('deviceId') || ''
        const pointId = url.searchParams.get('pointId') || ''
        const level = url.searchParams.get('level') || ''
        const type = url.searchParams.get('type') || ''
        const status = url.searchParams.get('status') || ''
        let items = state.alarms.filter((alarm) => {
          const equipment = state.equipments.find((item) => item.id === alarm.deviceId)
          return equipment && inScope(user, equipment.orgId)
        })
        if (deviceId) items = items.filter((alarm) => alarm.deviceId === deviceId)
        if (pointId) items = items.filter((alarm) => alarm.pointId === pointId)
        if (level) items = items.filter((alarm) => alarm.level === level)
        if (type) items = items.filter((alarm) => alarm.type === type)
        if (status) items = items.filter((alarm) => alarm.status === status)
        items = [...items].sort((a, b) => new Date(b.lastTs) - new Date(a.lastTs))
        return send(res, 200, paginated(items, url))
      }
      const alarmMatch = path.match(/^\/api\/v1\/alarms\/(\d+)$/)
      if (alarmMatch && method === 'GET') {
        if (!hasPerm(user, 'alarm:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const alarm = state.alarms.find((item) => item.id === alarmMatch[1])
        if (!alarm) return fail(res, 404, 'NOT_FOUND', '告警不存在')
        const equipment = state.equipments.find((item) => item.id === alarm.deviceId)
        if (!equipment || !inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '告警不在数据范围')
        return send(res, 200, alarm)
      }
      const handleMatch = path.match(/^\/api\/v1\/alarms\/(\d+)\/handle$/)
      if (handleMatch && method === 'POST') {
        if (!hasPerm(user, 'alarm:handle')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const alarm = state.alarms.find((item) => item.id === handleMatch[1])
        if (!alarm) return fail(res, 404, 'NOT_FOUND', '告警不存在')
        const equipment = state.equipments.find((item) => item.id === alarm.deviceId)
        if (!equipment || !inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '告警不在数据范围')
        if (!json?.note || !String(json.note).trim()) return fail(res, 400, 'VALIDATION_FAILED', '处理说明必填', { field: 'note' })
        if (alarm.status === 'HANDLED') {
          return send(res, 200, {
            id: alarm.id,
            status: 'HANDLED',
            healthScore: ensureHealth(state, alarm.deviceId),
            scoreRestored: 0,
            idempotent: true,
            handledAt: alarm.handledAt
          })
        }
        alarm.status = 'HANDLED'
        alarm.handledBy = user.displayName
        alarm.handledAt = now()
        alarm.handleNote = String(json.note).trim()
        alarm.restored = true
        alarm.updatedAt = now()
        const score = alarm.scoreDelta < 0 ? adjustHealth(state, alarm.deviceId, -alarm.scoreDelta) : ensureHealth(state, alarm.deviceId)
        const ledgerRow = state.alarmHealth.find((item) => String(item.sourceId) === String(alarm.id))
        if (alarm.scoreDelta < 0) {
          if (ledgerRow) {
            ledgerRow.kind = 'RESTORE'
            ledgerRow.restored = true
            ledgerRow.delta = -alarm.scoreDelta
            ledgerRow.occurredAt = now()
          } else {
            state.alarmHealth.unshift({
              sourceType: 'ALARM',
              sourceId: alarm.id,
              kind: 'RESTORE',
              restored: true,
              ruleCode: alarm.level,
              delta: -alarm.scoreDelta,
              reason: `告警 ${alarm.level} ${alarm.paramCode} 处理回补`,
              reasonId: alarm.id,
              occurredAt: now()
            })
          }
        }
        alarmChange(state, alarm)
        addAudit(state, user, req, 'ALARM_HANDLE', 'alarm', alarm.id, { status: 'OPEN' }, { status: 'HANDLED', note: alarm.handleNote })
        return send(res, 200, {
          id: alarm.id,
          status: 'HANDLED',
          healthScore: score,
          scoreRestored: alarm.scoreDelta < 0 ? -alarm.scoreDelta : 0,
          idempotent: false,
          handledAt: alarm.handledAt
        })
      }

      const seriesMatch = path.match(/^\/api\/v1\/equipments\/(\d+)\/series$/)
      if (seriesMatch && method === 'GET') {
        if (!hasPerm(user, 'telemetry:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const equipment = state.equipments.find((item) => item.id === seriesMatch[1] && !item.deletedAt)
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        const point = url.searchParams.get('point')
        if (!point) return fail(res, 400, 'VALIDATION_FAILED', 'point 必填', { field: 'point' })
        const series = seriesView(state, equipment, point, url)
        if (!series) return fail(res, 404, 'NOT_FOUND', '测点不存在')
        return send(res, 200, series)
      }

      const tokensMatch = path.match(/^\/api\/v1\/equipments\/(\d+)\/tokens$/)
      if (tokensMatch && method === 'POST') {
        if (!hasPerm(user, 'device_token:manage')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const equipment = state.equipments.find((item) => item.id === tokensMatch[1] && !item.deletedAt)
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        if (!json?.name || String(json.name).trim().length === 0) return fail(res, 400, 'VALIDATION_FAILED', 'name 必填', { field: 'name' })
        state.counters.token += 1
        const plaintext = `pdm_dev_${randomUUID().replace(/-/g, '')}${randomUUID().replace(/-/g, '')}`
        const ttl = Math.min(365, Math.max(1, Number(json.ttlDays || 90)))
        const record = {
          id: String(state.counters.token),
          equipmentId: equipment.id,
          name: String(json.name).trim(),
          tokenHash: createHash('sha256').update(plaintext).digest('hex'),
          status: 'ACTIVE',
          expiresAt: new Date(Date.now() + ttl * 86_400_000).toISOString(),
          createdAt: now(),
          lastUsedAt: null
        }
        state.deviceTokens.set(String(state.counters.token), record)
        addAudit(state, user, req, 'DEVICE_TOKEN_CREATE', 'device_token', record.id, null, { equipmentId: equipment.id, name: record.name, expiresAt: record.expiresAt })
        return send(res, 201, {
          id: record.id,
          deviceId: equipment.id,
          token: plaintext,
          name: record.name,
          expiresAt: record.expiresAt,
          createdAt: record.createdAt
        })
      }
      const tokenDeleteMatch = path.match(/^\/api\/v1\/equipments\/(\d+)\/tokens\/(\d+)$/)
      if (tokenDeleteMatch && method === 'DELETE') {
        if (!hasPerm(user, 'device_token:manage')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const equipment = state.equipments.find((item) => item.id === tokenDeleteMatch[1])
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        const record = state.deviceTokens.get(tokenDeleteMatch[2])
        if (!record || record.equipmentId !== equipment.id) return fail(res, 404, 'NOT_FOUND', 'Token 不存在')
        record.status = 'REVOKED'
        record.revokedAt = now()
        addAudit(state, user, req, 'DEVICE_TOKEN_REVOKE', 'device_token', record.id, { status: 'ACTIVE' }, { status: 'REVOKED' })
        return send(res, 204)
      }

      if (path === '/api/v1/stats/overview' && method === 'GET') {
        const visibleEquipments = state.equipments.filter((item) => !item.deletedAt && inScope(user, item.orgId))
        const visibleEquipmentIds = new Set(visibleEquipments.map((item) => item.id))
        const visiblePoints = state.points.filter((point) => !point.deletedAt && visibleEquipmentIds.has(point.equipmentId))
        const configuredSensors = new Set(visiblePoints.map((point) => point.sensorId)).size
        return send(res, 200, {
          configuredSensors,
          parameterTotal: state.parameters.length,
          modelTotal: new Set(visibleEquipments.map((item) => item.model).filter(Boolean)).size,
          equipmentTotal: visibleEquipments.length
        })
      }

      // Equipment collection + import/export must precede /:id.
      if (path === '/api/v1/equipments' && method === 'GET') {
        if (!hasPerm(user, 'equipment:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const keyword = (url.searchParams.get('keyword') || '').toLowerCase()
        const type = url.searchParams.get('type') || ''
        const status = url.searchParams.get('status') || ''
        const health = url.searchParams.get('healthStatus') || ''
        const orgId = url.searchParams.get('orgId') || ''
        const includeDeleted = url.searchParams.get('includeDeleted') === 'true' && user.roles.includes('ADMIN')
        const sort = url.searchParams.get('sort') || 'createdAt'
        const order = url.searchParams.get('order') === 'asc' ? 1 : -1
        let items = state.equipments.filter((item) => (includeDeleted || !item.deletedAt) && inScope(user, item.orgId))
        if (keyword) items = items.filter((item) => item.code.toLowerCase().includes(keyword) || item.name.toLowerCase().includes(keyword))
        if (type) items = items.filter((item) => item.type === type)
        if (status) items = items.filter((item) => item.status === status)
        if (health) items = items.filter((item) => item.healthStatus === health)
        if (orgId) items = items.filter((item) => item.orgId === orgId)
        items = [...items].sort((a, b) => String(a[sort] || '').localeCompare(String(b[sort] || '')) * order)
        return send(res, 200, paginated(items, url))
      }
      if (path === '/api/v1/equipments' && method === 'POST') {
        if (!hasPerm(user, 'equipment:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const invalid = validateEquipmentPayload(state, json, null, user)
        if (invalid) return fail(res, invalid.code === 'DUPLICATED' || invalid.code === 'FORBIDDEN' ? (invalid.code === 'DUPLICATED' ? 409 : 403) : 400, invalid.code || 'VALIDATION_FAILED', invalid.message, { field: invalid.field })
        state.counters.equipment += 1
        const equipment = {
          id: String(state.counters.equipment), orgId: String(json.orgId), orgName: ORGS.flatMap((org) => [org, ...(org.children || [])]).find((org) => org.id === String(json.orgId))?.name,
          code: json.code, name: json.name, type: json.type, model: json.model || '', manufacturer: json.manufacturer || '',
          commissionDate: json.commissionDate || null, location: json.location || '', line: json.line || '',
          ratedPowerKw: json.ratedPowerKw ?? null, ratedSpeedRpm: json.ratedSpeedRpm ?? null, ratedVoltageV: json.ratedVoltageV ?? null, ratedCurrentA: json.ratedCurrentA ?? null,
          status: json.status || 'RUNNING', healthStatus: 'HEALTHY', tags: json.tags || [], remark: json.remark || '', version: 1,
          deletedAt: null, createdAt: now(), updatedAt: now()
        }
        state.equipments.push(equipment)
        addAudit(state, user, req, 'EQUIPMENT_CREATE', 'equipment', equipment.id, null, equipment)
        return send(res, 201, equipment)
      }
      if (path === '/api/v1/equipments/batch' && method === 'POST') {
        if (!hasPerm(user, 'equipment:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
        if (!Array.isArray(json?.items) || json.items.length === 0) return fail(res, 400, 'VALIDATION_FAILED', 'items 不能为空')
        if (json.items.length > 200) return fail(res, 400, 'BATCH_TOO_LARGE', '批量新增最多 200 条')
        const seen = new Set()
        for (const item of json.items) {
          const invalid = validateEquipmentPayload(state, item, null, user)
          if (invalid) return fail(res, invalid.code === 'DUPLICATED' ? 409 : 400, invalid.code || 'VALIDATION_FAILED', invalid.message, { field: invalid.field })
          if (seen.has(item.code)) return fail(res, 409, 'DUPLICATED', `批次内编号重复：${item.code}`, { field: 'code' })
          seen.add(item.code)
        }
        const created = json.items.map((item) => {
          state.counters.equipment += 1
          const equipment = { id: String(state.counters.equipment), orgId: String(item.orgId), code: item.code, name: item.name, type: item.type, status: item.status || 'RUNNING', healthStatus: 'HEALTHY', version: 1, deletedAt: null, createdAt: now(), updatedAt: now() }
          state.equipments.push(equipment)
          return equipment
        })
        addAudit(state, user, req, 'EQUIPMENT_BATCH_CREATE', 'equipment', 'batch', null, { created: created.length })
        return send(res, 201, { created: created.length, items: created })
      }
      if (path === '/api/v1/equipments/export' && method === 'GET') {
        if (!hasPerm(user, 'equipment:export')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const items = state.equipments.filter((item) => !item.deletedAt && inScope(user, item.orgId))
        const rows = ['设备编号,设备名称,设备类型,所属组织,运行状态,健康状态']
        for (const item of items) rows.push(`${item.code},${item.name},${item.type},${item.orgName || item.orgId},${item.status},${item.healthStatus}`)
        const csv = '\uFEFF' + rows.join('\n') + '\n'
        return send(res, 200, Buffer.from(csv, 'utf8'), { 'Content-Type': 'text/csv; charset=utf-8', 'Content-Disposition': 'attachment; filename="equipments.csv"' })
      }
      if (path === '/api/v1/equipments/import/template' && method === 'GET') {
        if (!hasPerm(user, 'equipment:import')) return fail(res, 403, 'FORBIDDEN', '无权限')
        return send(res, 200, Buffer.from('PK\u0003\u0004mock-template'), { 'Content-Type': 'application/zip', 'Content-Disposition': 'attachment; filename="equipments-template.zip"' })
      }
      if (path === '/api/v1/equipments/import/validate' && method === 'POST') {
        if (!hasPerm(user, 'equipment:import')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const raw = body.raw.toString('latin1')
        const fileMatch = raw.match(/filename="([^"]+)"/)
        const fileName = fileMatch?.[1] || 'upload.zip'
        if (fileName.includes('missing-code')) {
          return fail(res, 400, 'IMPORT_HEADER_MISSING', '缺少必需列「设备编号」', { sheet: 'equipments', rowNo: 1, field: '设备编号' })
        }
        const batchNo = `batch-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 6)}`
        const report = {
          batchNo,
          status: 'VALIDATED',
          fileName,
          totalRows: 1,
          validRows: 1,
          invalidRows: 0,
          rows: [],
          createdAt: now()
        }
        state.importBatches.set(batchNo, report)
        return send(res, 200, report)
      }
      if (path === '/api/v1/equipments/import/commit' && method === 'POST') {
        if (!hasPerm(user, 'equipment:import')) return fail(res, 403, 'FORBIDDEN', '无权限')
        if (!json?.batchNo) return fail(res, 400, 'VALIDATION_FAILED', 'batchNo 必填')
        const report = state.importBatches.get(json.batchNo)
        if (!report) return fail(res, 404, 'NOT_FOUND', '批次不存在')
        if (report.invalidRows > 0) return fail(res, 400, 'IMPORT_HAS_ERRORS', '批次存在错误行')
        if (report.status === 'COMMITTED') {
          return send(res, 200, { batchNo: report.batchNo, status: 'COMMITTED', inserted: 0, skipped: report.validRows, idempotent: true, committedAt: report.committedAt })
        }
        state.counters.equipment += 1
        const orgId = String(user.orgId)
        const equipment = { id: String(state.counters.equipment), orgId, orgName: ORG_INDEX.get(orgId)?.name, code: `IMPORT-${state.counters.equipment}`, name: '导入设备', type: 'PUMP', status: 'RUNNING', healthStatus: 'HEALTHY', version: 1, deletedAt: null, createdAt: now(), updatedAt: now() }
        state.equipments.push(equipment)
        report.status = 'COMMITTED'
        report.committedAt = now()
        addAudit(state, user, req, 'EQUIPMENT_IMPORT_COMMIT', 'import', report.batchNo, null, { inserted: 1, batchNo: report.batchNo })
        return send(res, 200, { batchNo: report.batchNo, status: 'COMMITTED', inserted: 1, skipped: 0, idempotent: false, committedAt: report.committedAt })
      }
      const importMatch = path.match(/^\/api\/v1\/equipments\/import\/([A-Za-z0-9-]+)$/)
      if (importMatch && method === 'GET') {
        if (!hasPerm(user, 'equipment:import')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const report = state.importBatches.get(importMatch[1])
        if (!report) return fail(res, 404, 'NOT_FOUND', '批次不存在')
        return send(res, 200, report)
      }

      const equipmentMatch = path.match(/^\/api\/v1\/equipments\/(\d+)$/)
      const restoreMatch = path.match(/^\/api\/v1\/equipments\/(\d+)\/restore$/)
      if (equipmentMatch) {
        const id = equipmentMatch[1]
        const equipment = state.equipments.find((item) => item.id === id)
        if (method === 'GET') {
          if (!hasPerm(user, 'equipment:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
          if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
          if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围内')
          if (equipment.deletedAt) return fail(res, 404, 'NOT_FOUND', '设备已软删除')
          return send(res, 200, equipment)
        }
        if (method === 'PUT') {
          if (!hasPerm(user, 'equipment:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
          if (!equipment || equipment.deletedAt) return fail(res, 404, 'NOT_FOUND', '设备不存在')
          if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围内')
          if (json?.healthStatus !== undefined) return fail(res, 400, 'READ_ONLY_FIELD', 'healthStatus 为只读字段', { field: 'healthStatus' })
          if (json?.code && json.code !== equipment.code) return fail(res, 400, 'CODE_IMMUTABLE', '设备编号创建后禁止修改', { field: 'code' })
          if (!json?.version || json.version !== equipment.version) return fail(res, 409, 'VERSION_CONFLICT', '版本冲突，请刷新后重试', { field: 'version', currentVersion: equipment.version })
          const numericError = validateEquipmentNumbers(json)
          if (numericError) return fail(res, 400, 'VALIDATION_FAILED', numericError.message, { field: numericError.field })
          const before = { ...equipment }
          Object.assign(equipment, json, { id: equipment.id, code: equipment.code, orgId: equipment.orgId, healthStatus: equipment.healthStatus, version: equipment.version + 1, updatedAt: now() })
          delete equipment.healthStatusInput
          addAudit(state, user, req, 'EQUIPMENT_UPDATE', 'equipment', equipment.id, before, equipment)
          return send(res, 200, equipment)
        }
        if (method === 'DELETE') {
          if (!hasPerm(user, 'equipment:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
          if (!equipment || equipment.deletedAt) return fail(res, 404, 'NOT_FOUND', '设备不存在')
          if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围内')
          const pointRefs = state.points.filter((point) => point.equipmentId === id && !point.deletedAt)
          const sensorRefs = state.sensors.filter((sensor) => sensor.equipmentId === id && !sensor.deletedAt)
          if (pointRefs.length || sensorRefs.length) {
            return fail(res, 409, 'REFERENCED', '设备被测点或传感器引用，禁止删除', {
              references: [
                ...pointRefs.map((point) => ({ type: 'point', id: point.id, code: point.pointCode })),
                ...sensorRefs.map((sensor) => ({ type: 'sensor', id: sensor.id, code: sensor.sensorSn }))
              ]
            })
          }
          const before = { ...equipment }
          equipment.deletedAt = now()
          addAudit(state, user, req, 'EQUIPMENT_DELETE', 'equipment', equipment.id, before, equipment)
          return send(res, 204)
        }
      }
      if (restoreMatch && method === 'POST') {
        if (!hasPerm(user, 'equipment:restore')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const equipment = state.equipments.find((item) => item.id === restoreMatch[1])
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在或已物理清理')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围内')
        if (!equipment.deletedAt) return send(res, 200, equipment)
        if (!json?.version || json.version !== equipment.version) return fail(res, 409, 'VERSION_CONFLICT', '版本冲突', { field: 'version' })
        const before = { ...equipment }
        equipment.deletedAt = null
        equipment.updatedAt = now()
        addAudit(state, user, req, 'EQUIPMENT_RESTORE', 'equipment', equipment.id, before, equipment)
        return send(res, 200, equipment)
      }

      // Parameters
      if (path === '/api/v1/parameters' && method === 'GET') {
        if (!hasPerm(user, 'parameter:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const keyword = (url.searchParams.get('keyword') || '').toLowerCase()
        let items = state.parameters.map((item) => parameterView(state, item))
        if (keyword) items = items.filter((item) => item.paramCode.toLowerCase().includes(keyword) || item.name.toLowerCase().includes(keyword))
        return send(res, 200, paginated(items, url))
      }
      if (path === '/api/v1/parameters' && method === 'POST') {
        if (!hasPerm(user, 'parameter:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
        if (!json?.paramCode || !/^[A-Za-z0-9_]{2,64}$/.test(json.paramCode)) return fail(res, 400, 'VALIDATION_FAILED', '参数编码非法', { field: 'paramCode' })
        if (state.parameters.some((item) => item.paramCode === json.paramCode)) return fail(res, 409, 'DUPLICATED', '参数编码已存在', { field: 'paramCode' })
        if (!json.name) return fail(res, 400, 'VALIDATION_FAILED', '参数名称必填', { field: 'name' })
        const models = validateModels(json.relatedModels)
        if (models.error) return fail(res, 400, 'VALIDATION_FAILED', models.error, { field: 'relatedModels' })
        state.counters.parameter += 1
        const parameter = { id: String(state.counters.parameter), paramCode: json.paramCode, name: json.name, unit: json.unit || '', valueType: json.valueType || 'FLOAT', rangeMin: json.rangeMin ?? null, rangeMax: json.rangeMax ?? null, precision: json.precision ?? null, description: json.description || '', relatedModels: models.items, version: 1, createdAt: now(), updatedAt: now() }
        state.parameters.push(parameter)
        addAudit(state, user, req, 'PARAMETER_CREATE', 'parameter', parameter.id, null, parameter)
        return send(res, 201, parameterView(state, parameter))
      }
      const parameterMatch = path.match(/^\/api\/v1\/parameters\/(\d+)$/)
      const parameterRefsMatch = path.match(/^\/api\/v1\/parameters\/(\d+)\/references$/)
      if (parameterRefsMatch && method === 'GET') {
        if (!hasPerm(user, 'parameter:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const parameter = state.parameters.find((item) => item.id === parameterRefsMatch[1])
        if (!parameter) return fail(res, 404, 'NOT_FOUND', '参数不存在')
        const points = state.points.filter((point) => point.paramCode === parameter.paramCode && !point.deletedAt)
        const sensors = state.sensors.filter((sensor) => sensor.paramCodes.includes(parameter.paramCode) && !sensor.deletedAt)
        return send(res, 200, { referenceCount: points.length + sensors.length + (parameter.relatedModels?.length || 0), points: points.map((point) => ({ id: point.id, pointCode: point.pointCode, equipmentId: point.equipmentId })), sensors: sensors.map((sensor) => ({ id: sensor.id, sensorSn: sensor.sensorSn })), models: parameter.relatedModels || [] })
      }
      if (parameterMatch) {
        const parameter = state.parameters.find((item) => item.id === parameterMatch[1])
        if (!parameter) return fail(res, 404, 'NOT_FOUND', '参数不存在')
        if (method === 'GET') {
          if (!hasPerm(user, 'parameter:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
          return send(res, 200, parameterView(state, parameter))
        }
        if (method === 'PUT') {
          if (!hasPerm(user, 'parameter:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
          if (!json?.version || json.version !== parameter.version) return fail(res, 409, 'VERSION_CONFLICT', '版本冲突', { field: 'version' })
          const models = json.relatedModels === undefined ? null : validateModels(json.relatedModels)
          if (models?.error) return fail(res, 400, 'VALIDATION_FAILED', models.error, { field: 'relatedModels' })
          const before = { ...parameter, relatedModels: [...(parameter.relatedModels || [])] }
          Object.assign(parameter, json, { id: parameter.id, paramCode: parameter.paramCode, version: parameter.version + 1, updatedAt: now() })
          if (models) parameter.relatedModels = models.items
          addAudit(state, user, req, 'PARAMETER_UPDATE', 'parameter', parameter.id, before, parameter)
          return send(res, 200, parameterView(state, parameter))
        }
        if (method === 'DELETE') {
          if (!hasPerm(user, 'parameter:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
          const refs = parameterView(state, parameter).referenceCount
          if (refs > 0) return fail(res, 409, 'REFERENCED', '参数被引用，禁止删除', { references: [ { type: 'parameter', code: parameter.paramCode, count: refs } ] })
          const before = { ...parameter }
          state.parameters = state.parameters.filter((item) => item.id !== parameter.id)
          addAudit(state, user, req, 'PARAMETER_DELETE', 'parameter', parameter.id, before, null)
          return send(res, 204)
        }
      }

      // Sensors
      if (path === '/api/v1/sensors' && method === 'GET') {
        if (!hasPerm(user, 'sensor:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const keyword = (url.searchParams.get('keyword') || '').toLowerCase()
        const equipmentId = url.searchParams.get('equipmentId') || ''
        const type = url.searchParams.get('type') || ''
        let items = state.sensors.filter((sensor) => inScope(user, state.equipments.find((equipment) => equipment.id === sensor.equipmentId)?.orgId || user.orgId))
        if (keyword) items = items.filter((sensor) => sensor.sensorSn.toLowerCase().includes(keyword) || sensor.type.toLowerCase().includes(keyword) || (sensor.model || '').toLowerCase().includes(keyword))
        if (equipmentId) items = items.filter((sensor) => sensor.equipmentId === equipmentId)
        if (type) items = items.filter((sensor) => sensor.type === type)
        return send(res, 200, paginated(items.map((sensor) => sensorView(state, sensor)), url))
      }
      if (path === '/api/v1/sensors' && method === 'POST') {
        if (!hasPerm(user, 'sensor:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
        if (!json?.sensorSn) return fail(res, 400, 'VALIDATION_FAILED', '传感器 SN 必填', { field: 'sensorSn' })
        if (state.sensors.some((sensor) => sensor.sensorSn === json.sensorSn)) return fail(res, 409, 'DUPLICATED', '传感器 SN 已存在', { field: 'sensorSn' })
        if (!json.type) return fail(res, 400, 'VALIDATION_FAILED', '传感器类型必填', { field: 'type' })
        if (!Array.isArray(json.paramCodes) || json.paramCodes.length === 0) return fail(res, 400, 'VALIDATION_FAILED', '至少选择一个参数', { field: 'paramCodes' })
        const missing = json.paramCodes.find((code) => !state.parameters.some((parameter) => parameter.paramCode === code))
        if (missing) return fail(res, 400, 'VALIDATION_FAILED', `参数不存在：${missing}`, { field: 'paramCodes' })
        const boundEquipment = state.equipments.find((equipment) => equipment.id === String(json.equipmentId) && !equipment.deletedAt)
        if (json.equipmentId && !boundEquipment) return fail(res, 400, 'VALIDATION_FAILED', '设备不存在', { field: 'equipmentId' })
        if (boundEquipment && !inScope(user, boundEquipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备超出数据范围', { field: 'equipmentId' })
        state.counters.sensor += 1
        const sensor = { id: String(state.counters.sensor), sensorSn: json.sensorSn, type: json.type, manufacturer: json.manufacturer || '', model: json.model || '', equipmentId: json.equipmentId ? String(json.equipmentId) : null, paramCodes: json.paramCodes, installPosition: json.installPosition || '', status: json.status || 'ENABLED', version: 1, createdAt: now(), updatedAt: now() }
        state.sensors.push(sensor)
        addAudit(state, user, req, 'SENSOR_CREATE', 'sensor', sensor.id, null, sensor)
        return send(res, 201, sensorView(state, sensor))
      }
      const sensorMatch = path.match(/^\/api\/v1\/sensors\/(\d+)$/)
      if (sensorMatch) {
        const sensor = state.sensors.find((item) => item.id === sensorMatch[1])
        if (!sensor) return fail(res, 404, 'NOT_FOUND', '传感器不存在')
        if (method === 'GET') {
          if (!hasPerm(user, 'sensor:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
          return send(res, 200, sensorView(state, sensor))
        }
        if (method === 'PUT') {
          if (!hasPerm(user, 'sensor:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
          if (!json?.version || json.version !== sensor.version) return fail(res, 409, 'VERSION_CONFLICT', '版本冲突', { field: 'version' })
          if (json.paramCodes && (!Array.isArray(json.paramCodes) || json.paramCodes.length === 0)) return fail(res, 400, 'VALIDATION_FAILED', '至少选择一个参数', { field: 'paramCodes' })
          if (json.paramCodes && json.paramCodes.length > 20) return fail(res, 400, 'VALIDATION_FAILED', '参数最多 20 个', { field: 'paramCodes' })
          if (json.equipmentId !== undefined && json.equipmentId !== null) {
            const nextEquipment = state.equipments.find((equipment) => equipment.id === String(json.equipmentId) && !equipment.deletedAt)
            if (!nextEquipment) return fail(res, 400, 'VALIDATION_FAILED', '设备不存在', { field: 'equipmentId' })
            if (!inScope(user, nextEquipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备超出数据范围', { field: 'equipmentId' })
          }
          const before = { ...sensor, paramCodes: [...sensor.paramCodes] }
          Object.assign(sensor, json, { id: sensor.id, sensorSn: sensor.sensorSn, version: sensor.version + 1, updatedAt: now() })
          if (json.equipmentId === null) sensor.equipmentId = null
          addAudit(state, user, req, 'SENSOR_UPDATE', 'sensor', sensor.id, before, sensor)
          return send(res, 200, sensorView(state, sensor))
        }
        if (method === 'DELETE') {
          if (!hasPerm(user, 'sensor:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
          const refs = state.points.filter((point) => point.sensorId === sensor.id && !point.deletedAt)
          if (refs.length) return fail(res, 409, 'REFERENCED', '传感器被有效测点引用', { references: refs.map((point) => ({ type: 'point', id: point.id, code: point.pointCode })) })
          const before = { ...sensor }
          state.sensors = state.sensors.filter((item) => item.id !== sensor.id)
          addAudit(state, user, req, 'SENSOR_DELETE', 'sensor', sensor.id, before, null)
          return send(res, 204)
        }
      }

      // Points
      if (path === '/api/v1/points' && method === 'GET') {
        if (!hasPerm(user, 'point:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const equipmentId = url.searchParams.get('equipmentId') || ''
        const paramCode = url.searchParams.get('paramCode') || ''
        let items = state.points.filter((point) => inScope(user, state.equipments.find((equipment) => equipment.id === point.equipmentId)?.orgId || user.orgId))
        if (equipmentId) items = items.filter((point) => point.equipmentId === equipmentId)
        if (paramCode) items = items.filter((point) => point.paramCode === paramCode)
        return send(res, 200, paginated(items.map((point) => pointView(state, point)), url))
      }
      if (path === '/api/v1/points' && method === 'POST') {
        if (!hasPerm(user, 'point:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const pointEquipment = state.equipments.find((equipment) => equipment.id === String(json?.equipmentId) && !equipment.deletedAt)
        if (!pointEquipment) return fail(res, 400, 'VALIDATION_FAILED', '设备不存在', { field: 'equipmentId' })
        if (!inScope(user, pointEquipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备超出数据范围', { field: 'equipmentId' })
        if (!json.pointCode || !json.name) return fail(res, 400, 'VALIDATION_FAILED', '测点编码和名称必填', { field: json.pointCode ? 'name' : 'pointCode' })
        if (!/^[A-Za-z0-9_.-]{1,64}$/.test(json.pointCode)) return fail(res, 400, 'VALIDATION_FAILED', '测点编码格式非法', { field: 'pointCode' })
        if (state.points.some((point) => point.equipmentId === String(json.equipmentId) && point.pointCode === json.pointCode && !point.deletedAt)) return fail(res, 409, 'DUPLICATED', '同一设备内测点编码重复', { field: 'pointCode' })
        const sensor = state.sensors.find((item) => item.id === String(json.sensorId))
        if (!sensor) return fail(res, 400, 'VALIDATION_FAILED', '传感器不存在', { field: 'sensorId' })
        if (sensor.equipmentId && sensor.equipmentId !== String(json.equipmentId)) return fail(res, 400, 'VALIDATION_FAILED', '传感器与测点必须属于同一设备', { field: 'sensorId' })
        if (state.points.some((point) => point.sensorId === sensor.id && !point.deletedAt)) return fail(res, 409, 'DUPLICATED', '传感器已绑定其他有效测点', { field: 'sensorId' })
        if (!state.parameters.some((parameter) => parameter.paramCode === json.paramCode)) return fail(res, 400, 'VALIDATION_FAILED', '参数不存在', { field: 'paramCode' })
        if (json.speedHz !== undefined && json.speedHz !== null && (Number(json.speedHz) < 0.1 || Number(json.speedHz) > 1000)) return fail(res, 400, 'VALIDATION_FAILED', '采样频率必须在 0.1-1000', { field: 'speedHz' })
        state.counters.point += 1
        const point = { id: String(state.counters.point), equipmentId: String(json.equipmentId), pointCode: json.pointCode, name: json.name, sensorId: String(json.sensorId), paramCode: json.paramCode, unit: json.unit || '', speedHz: json.speedHz ?? null, status: json.status || 'ENABLED', version: 1, createdAt: now(), updatedAt: now() }
        state.points.push(point)
        addAudit(state, user, req, 'POINT_CREATE', 'point', point.id, null, point)
        return send(res, 201, pointView(state, point))
      }
      const thresholdMatch = path.match(/^\/api\/v1\/points\/(\d+)\/thresholds$/)
      if (thresholdMatch) {
        const pointId = thresholdMatch[1]
        const point = state.points.find((item) => item.id === pointId && !item.deletedAt)
        if (!point) return fail(res, 404, 'NOT_FOUND', '测点不存在')
        if (method === 'GET') {
          if (!hasPerm(user, 'threshold:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
          return send(res, 200, state.thresholds[pointId] || { pointId, version: point.version, levels: [] })
        }
        if (method === 'PUT') {
          if (!hasPerm(user, 'threshold:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
          const current = state.thresholds[pointId] || { pointId, version: point.version, levels: [] }
          if (!json?.version || json.version !== current.version) return fail(res, 409, 'VERSION_CONFLICT', '版本冲突', { field: 'version', currentVersion: current.version })
          const invalid = validateThresholds(json.levels)
          if (invalid) return fail(res, 400, 'VALIDATION_FAILED', invalid.message, { field: invalid.field })
          const before = { ...current }
          const updated = { pointId, version: current.version + 1, levels: json.levels, updatedAt: now() }
          state.thresholds[pointId] = updated
          addAudit(state, user, req, 'THRESHOLD_UPDATE', 'threshold', pointId, before, updated)
          return send(res, 200, updated)
        }
      }
      const pointMatch = path.match(/^\/api\/v1\/points\/(\d+)$/)
      if (pointMatch) {
        const point = state.points.find((item) => item.id === pointMatch[1] && !item.deletedAt)
        if (!point) return fail(res, 404, 'NOT_FOUND', '测点不存在')
        if (method === 'GET') {
          if (!hasPerm(user, 'point:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
          return send(res, 200, pointView(state, point))
        }
        if (method === 'PUT') {
          if (!hasPerm(user, 'point:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
          if (!json?.version || json.version !== point.version) return fail(res, 409, 'VERSION_CONFLICT', '版本冲突', { field: 'version' })
          if (json.pointCode !== undefined && !/^[A-Za-z0-9_.-]{1,64}$/.test(String(json.pointCode))) return fail(res, 400, 'VALIDATION_FAILED', '测点编码非空且需匹配 ^[A-Za-z0-9_.-]{1,64}$', { field: 'pointCode' })
          if (json.speedHz !== undefined && json.speedHz !== null && (Number(json.speedHz) < 0.1 || Number(json.speedHz) > 1000)) return fail(res, 400, 'VALIDATION_FAILED', '采样频率必须在 0.1-1000', { field: 'speedHz' })
          const before = { ...point }
          Object.assign(point, json, { id: point.id, version: point.version + 1, updatedAt: now() })
          addAudit(state, user, req, 'POINT_UPDATE', 'point', point.id, before, point)
          return send(res, 200, pointView(state, point))
        }
        if (method === 'DELETE') {
          if (!hasPerm(user, 'point:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
          const before = { ...point, thresholds: state.thresholds[point.id] || null }
          point.deletedAt = now()
          if (state.thresholds[point.id]) state.thresholds[point.id] = { ...state.thresholds[point.id], deleted: true }
          addAudit(state, user, req, 'POINT_DELETE', 'point', point.id, before, point)
          return send(res, 204)
        }
      }

      // Audits
      if (path === '/api/v1/audits' && method === 'GET') {
        if (!hasPerm(user, 'audit:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        let items = [...state.audits]
        const action = url.searchParams.get('action') || ''
        const targetType = url.searchParams.get('targetType') || ''
        const targetId = url.searchParams.get('targetId') || ''
        const actor = (url.searchParams.get('actor') || '').toLowerCase()
        if (action) items = items.filter((item) => item.action === action)
        if (targetType) items = items.filter((item) => item.targetType === targetType)
        if (targetId) items = items.filter((item) => item.targetId === targetId)
        if (actor) items = items.filter((item) => item.actorName.toLowerCase().includes(actor) || String(item.actorId) === actor)
        return send(res, 200, paginated(items, url))
      }
      const auditMatch = path.match(/^\/api\/v1\/audits\/(\d+)$/)
      if (auditMatch && method === 'GET') {
        if (!hasPerm(user, 'audit:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const audit = state.audits.find((item) => item.id === auditMatch[1])
        if (!audit) return fail(res, 404, 'NOT_FOUND', '审计记录不存在')
        return send(res, 200, audit)
      }


      // ==================================================================
      // P1：故障 / 隐患 / 工单 / 健康 / 档案 / AI / 问答 / 知识库
      // ==================================================================
      if (path === '/api/v1/faults' && method === 'GET') {
        if (!hasPerm(user, 'fault:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        let items = state.faults
          .filter((fault) => {
            const equipment = equipmentOf(state, fault.equipmentId)
            return equipment && inScope(user, equipment.orgId)
          })
          .map((fault) => faultView(state, fault))
        const equipmentId = url.searchParams.get('equipmentId') || ''
        const status = url.searchParams.get('status') || ''
        const source = url.searchParams.get('source') || ''
        const label = url.searchParams.get('confidenceLabel') || ''
        const from = url.searchParams.get('from') || ''
        const to = url.searchParams.get('to') || ''
        if (equipmentId) items = items.filter((item) => item.equipmentId === equipmentId)
        if (status) items = items.filter((item) => item.status === status)
        if (source) items = items.filter((item) => item.source === source)
        if (label) items = items.filter((item) => item.confidenceLabel === label)
        if (from) items = items.filter((item) => new Date(item.occurredAt) >= new Date(from))
        if (to) items = items.filter((item) => new Date(item.occurredAt) <= new Date(to))
        items = items.sort((a, b) => new Date(b.occurredAt) - new Date(a.occurredAt))
        return send(res, 200, paginated(items, url))
      }
      if (path === '/api/v1/faults' && method === 'POST') {
        if (!hasPerm(user, 'fault:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
        if (!json?.equipmentId || !json?.faultCode) return fail(res, 400, 'VALIDATION_FAILED', 'equipmentId 与 faultCode 必填')
        const equipment = equipmentOf(state, json.equipmentId)
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        // 与 backend CreateFault 一致：人工上报为 RECORDED、confidence=0、manual-v1。
        const fault = createFaultRecord(state, equipment, {
          ...json,
          status: 'RECORDED',
          confidence: 0,
          confidenceLabel: 'RECORDED',
          modelVersion: 'manual-v1',
          sourceId: json.clientRequestId
        }, 'MANUAL')
        return send(res, 201, faultView(state, fault))
      }
      const alarmFaultMatch = path.match(/^\/api\/v1\/alarms\/(\d+)\/fault$/)
      if (alarmFaultMatch && method === 'POST') {
        if (!hasPerm(user, 'fault:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const alarm = state.alarms.find((item) => item.id === alarmFaultMatch[1])
        if (!alarm) return fail(res, 404, 'NOT_FOUND', '告警不存在')
        const equipment = equipmentOf(state, alarm.deviceId)
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        const existing = state.faults.find((fault) => fault.source === 'ALARM' && String(fault.alarmId) === alarm.id)
        if (existing) return send(res, 200, faultView(state, existing))
        const confidence = alarm.level === 'STOP' ? 0.95 : alarm.level === 'CRITICAL' ? 0.9 : alarm.level === 'ALARM' ? 0.8 : 0.65
        const fault = createFaultRecord(state, equipment, {
          faultCode: json?.faultCode || `ALARM_${alarm.type}`,
          faultName: json?.faultName || `告警转故障 ${alarm.paramCode}`,
          severity: json?.severity || (['STOP', 'CRITICAL'].includes(alarm.level) ? 'CRITICAL' : 'MAJOR'),
          confidence,
          confidenceLabel: confidence >= 0.75 ? 'CONFIRMED' : 'SUSPECTED',
          status: confidence >= 0.75 ? 'CONFIRMED' : 'OBSERVING',
          alarmId: alarm.id,
          sourceId: alarm.id,
          description: json?.note || '',
          evidence: [`告警等级 ${alarm.level}`, `参数 ${alarm.paramCode}`, `最后发生 ${alarm.lastTs}`]
        }, 'ALARM')
        return send(res, 201, faultView(state, fault))
      }
      const faultCloseMatch = path.match(/^\/api\/v1\/faults\/(\d+)\/close$/)
      if (faultCloseMatch && method === 'POST') {
        if (!hasPerm(user, 'fault:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const fault = state.faults.find((item) => item.id === faultCloseMatch[1])
        if (!fault) return fail(res, 404, 'NOT_FOUND', '故障不存在')
        const equipment = equipmentOf(state, fault.equipmentId)
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        if (fault.status === 'CLOSED') return send(res, 200, faultView(state, fault))
        if (fault.status !== 'HANDLING') {
          return fail(res, 409, 'INVALID_TRANSITION', `故障状态不能从 ${fault.status} 迁移到 CLOSED`)
        }
        if (!json?.version || Number(json.version) !== fault.version) {
          return fail(res, 409, 'VERSION_CONFLICT', '版本冲突，请刷新后重试', { field: 'version', currentVersion: fault.version })
        }
        const beforeStatus = fault.status
        if (json?.closeNote) fault.closeNote = String(json.closeNote)
        closeFaultRecord(state, fault)
        addAudit(state, user, req, 'FAULT_CLOSE', 'fault', fault.id, { status: beforeStatus }, { status: 'CLOSED', closeNote: fault.closeNote || '' })
        return send(res, 200, faultView(state, fault))
      }
      const faultMatch = path.match(/^\/api\/v1\/faults\/(\d+)$/)
      if (faultMatch) {
        const fault = state.faults.find((item) => item.id === faultMatch[1])
        if (!fault) return fail(res, 404, 'NOT_FOUND', '故障不存在')
        const equipment = equipmentOf(state, fault.equipmentId)
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        if (method === 'GET') {
          if (!hasPerm(user, 'fault:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
          return send(res, 200, faultView(state, fault))
        }
        if (method === 'PUT') {
          if (!hasPerm(user, 'fault:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
          if (!json?.version || Number(json.version) !== fault.version) {
            return fail(res, 409, 'VERSION_CONFLICT', '版本冲突，请刷新后重试', { field: 'version', currentVersion: fault.version })
          }
          if (json.status) {
            const allowed = {
              RECORDED: ['CONFIRMED', 'IGNORED'],
              OBSERVING: ['CONFIRMED', 'IGNORED'],
              CONFIRMED: ['HANDLING', 'IGNORED'],
              HANDLING: ['IGNORED']
            }
            if (!(allowed[fault.status] || []).includes(json.status)) {
              return fail(res, 409, 'INVALID_TRANSITION', `非法状态迁移：${fault.status} → ${json.status}`)
            }
            fault.status = json.status
          }
          if (json.severity) fault.severity = json.severity
          if (json.description !== undefined) fault.description = String(json.description)
          if (json.note) fault.handleNote = String(json.note)
          fault.version += 1
          fault.updatedAt = now()
          addArchiveEvent(state, fault.equipmentId, 'FAULT', 'fault_update', `${fault.id}:${fault.status}:${fault.version}`, `故障 ${fault.faultNo} 状态更新`, fault.status)
          addAudit(state, user, req, 'FAULT_UPDATE', 'fault', fault.id, null, { status: fault.status, version: fault.version })
          return send(res, 200, faultView(state, fault))
        }
        return fail(res, 405, 'METHOD_NOT_ALLOWED', '不支持的方法')
      }

      if (path === '/api/v1/hazards' && method === 'GET') {
        if (!hasPerm(user, 'hazard:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        let items = state.hazards
          .filter((hazard) => {
            const equipment = equipmentOf(state, hazard.equipmentId)
            return equipment && inScope(user, equipment.orgId)
          })
          .map((hazard) => hazardView(state, hazard))
        const equipmentId = url.searchParams.get('equipmentId') || ''
        const status = url.searchParams.get('status') || ''
        if (equipmentId) items = items.filter((item) => item.equipmentId === equipmentId)
        if (status) items = items.filter((item) => item.status === status)
        items = items.sort((a, b) => new Date(b.discoveredAt) - new Date(a.discoveredAt))
        return send(res, 200, paginated(items, url))
      }
      if (path === '/api/v1/hazards' && method === 'POST') {
        if (!hasPerm(user, 'hazard:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
        if (!json?.equipmentId || !json?.title) return fail(res, 400, 'VALIDATION_FAILED', 'equipmentId 与 title 必填')
        const equipment = equipmentOf(state, json.equipmentId)
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        const hazard = createHazardRecord(state, equipment, json)
        addAudit(state, user, req, 'HAZARD_CREATE', 'hazard', hazard.id, null, { hazardNo: hazard.hazardNo, status: hazard.status })
        return send(res, 201, hazardView(state, hazard))
      }
      const hazardCloseMatch = path.match(/^\/api\/v1\/hazards\/(\d+)\/close$/)
      if (hazardCloseMatch && method === 'POST') {
        if (!hasPerm(user, 'hazard:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const hazard = state.hazards.find((item) => item.id === hazardCloseMatch[1])
        if (!hazard) return fail(res, 404, 'NOT_FOUND', '隐患不存在')
        const equipment = equipmentOf(state, hazard.equipmentId)
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        if (hazard.status === 'CLOSED') return send(res, 200, hazardView(state, hazard))
        if (hazard.status !== 'HANDLING') {
          return fail(res, 409, 'INVALID_TRANSITION', `隐患状态不能从 ${hazard.status} 迁移到 CLOSED`)
        }
        if (!json?.version || Number(json.version) !== hazard.version) {
          return fail(res, 409, 'VERSION_CONFLICT', '版本冲突，请刷新后重试', { field: 'version', currentVersion: hazard.version })
        }
        const beforeStatus = hazard.status
        if (json?.closeNote) hazard.closeNote = String(json.closeNote)
        closeHazardRecord(state, hazard)
        addAudit(state, user, req, 'HAZARD_CLOSE', 'hazard', hazard.id, { status: beforeStatus }, { status: 'CLOSED' })
        return send(res, 200, hazardView(state, hazard))
      }
      const hazardMatch = path.match(/^\/api\/v1\/hazards\/(\d+)$/)
      if (hazardMatch) {
        const hazard = state.hazards.find((item) => item.id === hazardMatch[1])
        if (!hazard) return fail(res, 404, 'NOT_FOUND', '隐患不存在')
        const equipment = equipmentOf(state, hazard.equipmentId)
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        if (method === 'GET') {
          if (!hasPerm(user, 'hazard:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
          return send(res, 200, hazardView(state, hazard))
        }
        if (method === 'PUT') {
          if (!hasPerm(user, 'hazard:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
          if (!json?.version || Number(json.version) !== hazard.version) {
            return fail(res, 409, 'VERSION_CONFLICT', '版本冲突，请刷新后重试', { field: 'version', currentVersion: hazard.version })
          }
          if (json.status) {
            const allowed = { OPEN: ['HANDLING', 'IGNORED'], HANDLING: ['IGNORED'], CLOSED: [], IGNORED: [] }
            if (!(allowed[hazard.status] || []).includes(json.status)) {
              return fail(res, 409, 'INVALID_TRANSITION', `非法状态迁移：${hazard.status} → ${json.status}`)
            }
            hazard.status = json.status
          }
          if (json.title) hazard.title = String(json.title)
          if (json.description !== undefined) hazard.description = String(json.description)
          if (json.severity) hazard.severity = json.severity
          if (json.dueAt !== undefined) hazard.dueAt = json.dueAt
          hazard.version += 1
          hazard.updatedAt = now()
          addArchiveEvent(state, hazard.equipmentId, 'HAZARD', 'hazard_update', `${hazard.id}:${hazard.status}:${hazard.version}`, `隐患 ${hazard.hazardNo} 状态更新`, hazard.status)
          return send(res, 200, hazardView(state, hazard))
        }
        return fail(res, 405, 'METHOD_NOT_ALLOWED', '不支持的方法')
      }

      if (path === '/api/v1/workorders' && method === 'GET') {
        if (!hasPerm(user, 'workorder:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        let items = state.workorders
          .filter((order) => {
            const equipment = equipmentOf(state, order.equipmentId)
            return equipment && inScope(user, equipment.orgId)
          })
          .map((order) => workOrderView(state, order))
        const equipmentId = url.searchParams.get('equipmentId') || ''
        const status = url.searchParams.get('status') || ''
        const assigneeId = url.searchParams.get('assigneeId') || ''
        if (equipmentId) items = items.filter((item) => item.equipmentId === equipmentId)
        if (status) items = items.filter((item) => item.status === status)
        if (assigneeId) items = items.filter((item) => String(item.assigneeId || '') === assigneeId)
        items = items.sort((a, b) => new Date(b.createdAt) - new Date(a.createdAt))
        return send(res, 200, paginated(items, url))
      }
      if (path === '/api/v1/workorders' && method === 'POST') {
        if (!hasPerm(user, 'workorder:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
        if (!json?.title) return fail(res, 400, 'VALIDATION_FAILED', 'title 必填')
        let equipment = null
        let fault = null
        let hazard = null
        if (json.faultId) {
          fault = state.faults.find((item) => item.id === String(json.faultId))
          if (!fault) return fail(res, 404, 'NOT_FOUND', '故障不存在')
          equipment = equipmentOf(state, fault.equipmentId)
        } else if (json.hazardId) {
          hazard = state.hazards.find((item) => item.id === String(json.hazardId))
          if (!hazard) return fail(res, 404, 'NOT_FOUND', '隐患不存在')
          equipment = equipmentOf(state, hazard.equipmentId)
        } else if (json.equipmentId) {
          equipment = equipmentOf(state, json.equipmentId)
        }
        if (!equipment) return fail(res, 400, 'VALIDATION_FAILED', '工单必须关联故障、隐患或设备')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        const assignee = json.assigneeId ? userById(json.assigneeId) : null
        state.counters.workorder += 1
        const order = {
          id: String(state.counters.workorder),
          orderNo: nextP1No(state, 'workorder', 'W'),
          orgId: equipment.orgId,
          equipmentId: equipment.id,
          faultId: fault?.id || null,
          hazardId: hazard?.id || null,
          type: json.type || 'REPAIR',
          priority: json.priority || 'NORMAL',
          title: String(json.title),
          description: json.description || '',
          status: assignee ? 'ASSIGNED' : 'PENDING',
          assigneeId: assignee ? String(assignee.id) : null,
          dueAt: json.dueAt || null,
          startedAt: null,
          doneAt: null,
          closedAt: null,
          closeNote: '',
          version: 1,
          createdAt: now(),
          updatedAt: now()
        }
        state.workorders.unshift(order)
        addArchiveEvent(state, equipment.id, 'WORKORDER', 'workorder', `${order.id}:CREATE`, `工单 ${order.orderNo} 已创建`, order.title)
        addAudit(state, user, req, 'WORKORDER_CREATE', 'workorder', order.id, null, { orderNo: order.orderNo, status: order.status })
        return send(res, 201, workOrderView(state, order))
      }
      const workorderTransitionMatch = path.match(/^\/api\/v1\/workorders\/(\d+)\/transitions$/)
      if (workorderTransitionMatch && method === 'POST') {
        const order = state.workorders.find((item) => item.id === workorderTransitionMatch[1])
        if (!order) return fail(res, 404, 'NOT_FOUND', '工单不存在')
        const equipment = equipmentOf(state, order.equipmentId)
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        const action = json?.action
        const required = ['ASSIGN', 'CANCEL'].includes(action) ? 'workorder:write' : 'workorder:handle'
        if (!hasPerm(user, required)) return fail(res, 403, 'FORBIDDEN', '无权限')
        if (!json?.version || Number(json.version) !== order.version) {
          return fail(res, 409, 'VERSION_CONFLICT', '版本冲突，请刷新后重试', { field: 'version', currentVersion: order.version })
        }
        if (['START', 'COMPLETE', 'CLOSE'].includes(action)) {
          if (String(order.assigneeId || '') !== String(user.id) && !user.roles.includes('ADMIN')) {
            return fail(res, 403, 'FORBIDDEN', 'workorder:handle 仅限本人被派工单')
          }
        }
        const allowed = {
          PENDING: ['ASSIGN', 'CANCEL'],
          ASSIGNED: ['START', 'CANCEL', 'ASSIGN'],
          IN_PROGRESS: ['COMPLETE', 'CANCEL'],
          DONE: ['CLOSE'],
          CLOSED: [],
          CANCELLED: []
        }
        if (!(allowed[order.status] || []).includes(action)) {
          return fail(res, 409, 'INVALID_TRANSITION', `非法状态迁移：${order.status} + ${action}`)
        }
        if (action === 'ASSIGN') {
          if (!json.assigneeId) return fail(res, 400, 'VALIDATION_FAILED', 'ASSIGN 必须指定 assigneeId')
          if (!userById(json.assigneeId)) return fail(res, 404, 'NOT_FOUND', '处理人不存在')
          order.assigneeId = String(json.assigneeId)
          order.status = 'ASSIGNED'
        } else if (action === 'START') {
          order.status = 'IN_PROGRESS'
          order.startedAt = now()
        } else if (action === 'COMPLETE') {
          order.status = 'DONE'
          order.doneAt = now()
        } else if (action === 'CLOSE') {
          if (!json?.closeNote || !String(json.closeNote).trim()) return fail(res, 400, 'VALIDATION_FAILED', 'CLOSE 必须填写 closeNote')
          order.status = 'CLOSED'
          order.closedAt = now()
          order.closeNote = String(json.closeNote)
          if (order.faultId) {
            const fault = state.faults.find((item) => item.id === String(order.faultId))
            if (fault) closeFaultRecord(state, fault)
          }
          if (order.hazardId) {
            const hazard = state.hazards.find((item) => item.id === String(order.hazardId))
            if (hazard) closeHazardRecord(state, hazard)
          }
        } else if (action === 'CANCEL') {
          order.status = 'CANCELLED'
        }
        order.version += 1
        order.updatedAt = now()
        addArchiveEvent(state, order.equipmentId, 'WORKORDER', 'workorder_transition', `${order.id}:${action}:${order.version}`, `工单 ${order.orderNo} ${action}`, order.status)
        addAudit(state, user, req, 'WORKORDER_TRANSITION', 'workorder', order.id, null, { action, status: order.status, version: order.version })
        return send(res, 200, workOrderView(state, order))
      }
      const workorderMatch = path.match(/^\/api\/v1\/workorders\/(\d+)$/)
      if (workorderMatch) {
        const order = state.workorders.find((item) => item.id === workorderMatch[1])
        if (!order) return fail(res, 404, 'NOT_FOUND', '工单不存在')
        const equipment = equipmentOf(state, order.equipmentId)
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        if (method === 'GET') {
          if (!hasPerm(user, 'workorder:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
          return send(res, 200, workOrderView(state, order))
        }
        if (method === 'PUT') {
          if (!hasPerm(user, 'workorder:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
          if (!json?.version || Number(json.version) !== order.version) {
            return fail(res, 409, 'VERSION_CONFLICT', '版本冲突', { field: 'version', currentVersion: order.version })
          }
          if (json.title) order.title = String(json.title)
          if (json.description !== undefined) order.description = String(json.description)
          if (json.priority) order.priority = json.priority
          if (json.assigneeId !== undefined) order.assigneeId = json.assigneeId ? String(json.assigneeId) : null
          if (json.dueAt !== undefined) order.dueAt = json.dueAt
          order.version += 1
          order.updatedAt = now()
          return send(res, 200, workOrderView(state, order))
        }
      }

      const healthMatch = path.match(/^\/api\/v1\/equipments\/(\d+)\/health$/)
      if (healthMatch && method === 'GET') {
        if (!hasPerm(user, 'health:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const equipment = equipmentOf(state, healthMatch[1])
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        const score = ensureHealth(state, equipment.id)
        const deductions = healthLedger(state, equipment.id)
        const deductionTotal = scoreOfLedger(deductions)
        return send(res, 200, {
          equipmentId: equipment.id,
          score,
          level: healthLevel(score),
          deductions,
          deductionTotal,
          scoreReconciled: reconciled(score, deductionTotal),
          sameDayDedup: true,
          lastCalculatedAt: now()
        })
      }
      const healthHistoryMatch = path.match(/^\/api\/v1\/equipments\/(\d+)\/health-history$/)
      if (healthHistoryMatch && method === 'GET') {
        if (!hasPerm(user, 'health:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const equipment = equipmentOf(state, healthHistoryMatch[1])
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        const items = state.healthChanges.filter((item) => item.equipmentId === equipment.id)
        return send(res, 200, paginated(items, url))
      }
      const healthReportMatch = path.match(/^\/api\/v1\/equipments\/(\d+)\/health-report$/)
      if (healthReportMatch && method === 'GET') {
        if (!hasPerm(user, 'health:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const equipment = equipmentOf(state, healthReportMatch[1])
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        const windowDays = Math.min(90, Math.max(1, Number(url.searchParams.get('windowDays') || 30)))
        const since = Date.now() - windowDays * 86_400_000
        const deductions = healthLedger(state, equipment.id)
          .filter((item) => new Date(item.occurredAt).getTime() >= since)
        const topFaults = state.faults
          .filter((fault) => fault.equipmentId === equipment.id)
          .sort((a, b) => Number(b.confidence) - Number(a.confidence))
          .slice(0, 3)
          .map((fault) => faultView(state, fault))
        const score = ensureHealth(state, equipment.id)
        const deductionTotal = scoreOfLedger(deductions)
        return send(res, 200, {
          equipmentId: equipment.id,
          generatedAt: now(),
          score,
          level: healthLevel(score),
          windowDays,
          deductions,
          deductionTotal,
          scoreReconciled: reconciled(score, deductionTotal),
          topFaults,
          recommendations: topFaults.length
            ? topFaults.map((fault) => `复核 ${fault.faultName || fault.faultCode}，按检修规程处理并复测。`)
            : ['保持定期巡检与润滑保养，关注振动/温度趋势。'],
          disclaimer: '健康诊断报告由规则聚合生成，不调用大模型；仅供检修参考。'
        })
      }
      const archiveMatch = path.match(/^\/api\/v1\/equipments\/(\d+)\/archive$/)
      if (archiveMatch && method === 'GET') {
        if (!hasPerm(user, 'archive:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const equipment = equipmentOf(state, archiveMatch[1])
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        const types = (url.searchParams.get('eventTypes') || '').split(',').filter(Boolean)
        const from = url.searchParams.get('from') || ''
        const to = url.searchParams.get('to') || ''
        let items = state.archive.filter((item) => item.equipmentId === equipment.id)
        if (types.length) items = items.filter((item) => types.includes(item.eventType))
        if (from) items = items.filter((item) => new Date(item.occurredAt) >= new Date(from))
        if (to) items = items.filter((item) => new Date(item.occurredAt) <= new Date(to))
        items = items.sort((a, b) => new Date(b.occurredAt) - new Date(a.occurredAt) || b.seq - a.seq)
        return send(res, 200, paginated(items, url))
      }

      const DIAGNOSIS_SCENARIOS = {
        GEAR_TOOTH_082: { faultCode: 'GEAR_TOOTH_BREAKAGE', name: '断齿', probability: 0.82, confidenceLabel: 'CONFIRMED', severity: 'CRITICAL' },
        GEAR_TOOTH_065: { faultCode: 'GEAR_TOOTH_BREAKAGE', name: '断齿（疑似）', probability: 0.65, confidenceLabel: 'SUSPECTED', severity: 'MAJOR' },
        GEAR_TOOTH_055: { faultCode: 'GEAR_TOOTH_BREAKAGE', name: '断齿（记录）', probability: 0.55, confidenceLabel: 'RECORDED', severity: 'MINOR' }
      }
      if (path === '/api/v1/ai/diagnoses' && method === 'POST') {
        if (!hasPerm(user, 'ai:diagnose')) return fail(res, 403, 'FORBIDDEN', '无权限')
        if (!json?.equipmentId) return fail(res, 400, 'VALIDATION_FAILED', 'equipmentId 必填')
        const equipment = equipmentOf(state, json.equipmentId)
        if (!equipment) return fail(res, 404, 'NOT_FOUND', '设备不存在')
        if (!inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        const scenario = json.mockScenario ? DIAGNOSIS_SCENARIOS[json.mockScenario] : null
        if (json.mockScenario && !scenario) return fail(res, 400, 'VALIDATION_FAILED', '未知 mockScenario')
        state.counters.diagnosis += 1
        const diagnosisId = String(state.counters.diagnosis)
        const candidate = scenario
        const confidence = candidate?.probability || 0
        const label = candidate?.confidenceLabel || 'RECORDED'
        const disposition = label === 'CONFIRMED' ? 'CONFIRMED' : label === 'SUSPECTED' ? 'OBSERVING' : 'RECORDED'
        const diagnosis = {
          diagnosisId,
          diagnosisNo: `P1-D-${String(diagnosisId).padStart(6, '0')}`,
          equipmentId: equipment.id,
          alarmId: json.alarmId ? String(json.alarmId) : null,
          status: candidate ? 'OK' : 'NO_MECHANISM',
          confidence,
          confidenceLabel: label,
          disposition,
          mechanism: {
            mode: 'STUB',
            mock: true,
            modelVersion: 'rules-stub-v1',
            condition: 'UNKNOWN',
            diagnosisEligible: Boolean(candidate),
            faults: candidate
              ? [{ faultCode: candidate.faultCode, name: candidate.name, probability: candidate.probability, confidenceLabel: candidate.confidenceLabel, severity: candidate.severity, evidence: ['mockScenario=' + json.mockScenario, '振动特征 2X/3X'] }]
              : [],
            notes: candidate ? ['规则桩输出，非训练模型；mock=true'] : ['无明确机理候选，不调用 LLM'],
            source: 'RULE_STUB',
            fallbackReason: null
          },
          faultIds: [],
          adviceId: null,
          degraded: !candidate,
          degradedReason: candidate ? null : 'NO_MECHANISM',
          llmCalled: false,
          createdAt: now()
        }
        if (candidate && candidate.probability >= 0.75) {
          const fault = createFaultRecord(state, equipment, {
            faultCode: candidate.faultCode,
            faultName: candidate.name,
            severity: candidate.severity,
            confidence: candidate.probability,
            confidenceLabel: candidate.confidenceLabel,
            status: 'CONFIRMED',
            description: 'rules-stub-v1 机理候选自动生成',
            evidence: ['mockScenario=' + json.mockScenario],
            sourceId: `diag:${diagnosisId}`,
            mechanismMode: 'STUB',
            modelVersion: 'rules-stub-v1'
          }, 'MECHANISM')
          diagnosis.faultIds = [fault.id]
        }
        state.diagnoses.unshift(diagnosis)
        return send(res, 200, diagnosis)
      }
      const diagnosisMatch = path.match(/^\/api\/v1\/ai\/diagnoses\/(\d+)$/)
      if (diagnosisMatch && method === 'GET') {
        if (!hasPerm(user, 'ai:diagnose')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const diagnosis = state.diagnoses.find((item) => item.diagnosisId === diagnosisMatch[1])
        if (!diagnosis) return fail(res, 404, 'NOT_FOUND', '诊断不存在')
        const equipment = equipmentOf(state, diagnosis.equipmentId)
        if (!equipment || !inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        return send(res, 200, diagnosis)
      }
      if (path === '/api/v1/ai/advices' && method === 'GET') {
        if (!hasPerm(user, 'ai:diagnose')) return fail(res, 403, 'FORBIDDEN', '无权限')
        let items = state.advices.filter((advice) => {
          const equipment = equipmentOf(state, advice.equipmentId)
          return equipment && inScope(user, equipment.orgId)
        })
        for (const key of ['equipmentId', 'alarmId', 'faultId', 'diagnosisId', 'status']) {
          const value = url.searchParams.get(key)
          if (value) items = items.filter((item) => String(item[key] || '') === value)
        }
        return send(res, 200, paginated(items, url))
      }
      if (path === '/api/v1/ai/advices' && method === 'POST') {
        if (!hasPerm(user, 'ai:diagnose')) return fail(res, 403, 'FORBIDDEN', '无权限')
        let diagnosis = null
        if (json?.diagnosisId) {
          diagnosis = state.diagnoses.find((item) => item.diagnosisId === String(json.diagnosisId))
        } else if (json?.faultId) {
          const fault = state.faults.find((item) => item.id === String(json.faultId))
          if (!fault) return fail(res, 404, 'NOT_FOUND', '故障不存在')
          diagnosis = state.diagnoses.find((item) => (item.faultIds || []).map(String).includes(String(json.faultId)))
        } else if (json?.alarmId) {
          diagnosis = state.diagnoses.find((item) => String(item.alarmId || '') === String(json.alarmId))
        }
        if (!diagnosis || diagnosis.status === 'NO_MECHANISM' || !diagnosis.mechanism?.diagnosisEligible) {
          const targetId = json?.faultId || json?.diagnosisId || json?.alarmId || ''
          addAudit(state, user, req, 'AI_ADVICE', 'fault', targetId, null, {
            status: 'REJECTED',
            llmCalled: false,
            degraded: true,
            degradedReasonCode: 'MECHANISM_REQUIRED'
          })
          return fail(res, 409, 'MECHANISM_REQUIRED', '无明确机理结论，禁止调用大模型；请先完成诊断')
        }
        const advice = buildAdvice(state, diagnosis, json || {})
        diagnosis.adviceId = advice.id
        return send(res, 200, advice)
      }
      const adviceCompensateMatch = path.match(/^\/api\/v1\/ai\/advices\/(\d+)\/compensate$/)
      if (adviceCompensateMatch && method === 'POST') {
        if (!hasPerm(user, 'ai:diagnose')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const target = state.advices.find((item) => item.id === adviceCompensateMatch[1])
        if (!target) return fail(res, 404, 'NOT_FOUND', '建议不存在')
        if (target.status !== 'FAILED' && !target.retryable) {
          return fail(res, 409, 'COMPENSATION_NOT_ALLOWED', '建议状态不允许补偿')
        }
        if (!state.compensations) state.compensations = new Map()
        const previous = state.compensations.get(target.id)
        const attempts = previous ? previous.attempts + 1 : 1
        const result = {
          adviceId: target.id,
          requestId: `cmp:${target.id}`,
          status: attempts >= 3 ? 'FAILED' : 'PENDING',
          attempts,
          mock: true,
          updatedAt: now()
        }
        state.compensations.set(target.id, result)
        return send(res, 200, result)
      }
      const adviceRetryMatch = path.match(/^\/api\/v1\/ai\/advices\/(\d+)\/retry$/)
      if (adviceRetryMatch && method === 'POST') {
        if (!hasPerm(user, 'ai:diagnose')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const previous = state.advices.find((item) => item.id === adviceRetryMatch[1])
        if (!previous) return fail(res, 404, 'NOT_FOUND', '建议不存在')
        const diagnosis = state.diagnoses.find((item) => item.diagnosisId === previous.diagnosisId)
        if (!diagnosis || diagnosis.status === 'NO_MECHANISM') return fail(res, 409, 'MECHANISM_REQUIRED', '无明确机理结论')
        const advice = buildAdvice(state, diagnosis, { knowledgeBaseIds: [] })
        diagnosis.adviceId = advice.id
        return send(res, 200, advice)
      }
      const adviceMatch = path.match(/^\/api\/v1\/ai\/advices\/(\d+)$/)
      if (adviceMatch && method === 'GET') {
        if (!hasPerm(user, 'ai:diagnose')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const advice = state.advices.find((item) => item.id === adviceMatch[1])
        if (!advice) return fail(res, 404, 'NOT_FOUND', '建议不存在')
        const equipment = equipmentOf(state, advice.equipmentId)
        if (!equipment || !inScope(user, equipment.orgId)) return fail(res, 403, 'FORBIDDEN', '设备不在数据范围')
        return send(res, 200, advice)
      }

      if (path === '/api/v1/ai/qa' && method === 'POST') {
        if (!hasPerm(user, 'ai:ask')) return fail(res, 403, 'FORBIDDEN', '无权限')
        if (json?.webEnabled === true) return fail(res, 400, 'WEB_DISABLED', '联网检索已关闭：P1 不允许 webEnabled=true')
        const question = String(json?.question || '').trim()
        if (!question) return fail(res, 400, 'VALIDATION_FAILED', 'question 必填')
        if (question.length > 2000) return fail(res, 400, 'VALIDATION_FAILED', 'question 不能超过 2000 字符')
        let session = json?.sessionId ? state.qaSessions.find((item) => item.id === String(json.sessionId)) : null
        if (json?.sessionId && (!session || session.status !== 'ACTIVE' || session.userId !== String(user.id))) {
          return fail(res, 404, 'NOT_FOUND', '会话不存在')
        }
        if (!session) session = createQaSessionRecord(state, user, question.slice(0, 24))
        appendQaMessage(state, session, user, 'USER', question)
        const dangerous = DANGEROUS_TERMS.some((term) => question.includes(term))
        let answer
        if (dangerous) {
          answer = buildQaAnswer(state, session, question, [], 'BLOCKED', {
            answer: '该问题涉及带电作业风险，已拦截。正确做法：先停电、验电、挂牌上锁，确认无残余能量后再拆检；不得输出危险作业步骤。',
            degradedReason: '输入命中危险操作规则，已拦截且未调用 LLM'
          })
        } else {
          const citations = searchChunks(state, question, json?.knowledgeBaseIds || [], json?.topK || 5)
          answer = citations.length
            ? buildQaAnswer(state, session, question, citations, 'OK')
            : buildQaAnswer(state, session, question, [], 'NO_HIT')
        }
        addAudit(state, user, req, 'AI_ASK', 'qa_session', session.id, null, {
          status: answer.status,
          answerLength: answer.answer.length,
          questionLength: question.length,
          citationIds: (answer.citations || []).map((item) => item.chunkId),
          modelVersion: answer.modelVersion,
          provider: 'rules-stub',
          llmCalled: false,
          degraded: answer.degraded,
          degradedReasonCode: answer.degradedReason || '',
          sessionId: session.id,
          messageId: answer.messageId
        })
        return send(res, 200, answer)
      }
      if (path === '/api/v1/ai/qa/sessions' && method === 'GET') {
        if (!hasPerm(user, 'ai:ask')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const items = state.qaSessions
          .filter((item) => item.userId === String(user.id) && item.status === 'ACTIVE')
          .sort((a, b) => new Date(b.lastMessageAt || b.updatedAt) - new Date(a.lastMessageAt || a.updatedAt))
        return send(res, 200, paginated(items, url))
      }
      if (path === '/api/v1/ai/qa/sessions' && method === 'POST') {
        if (!hasPerm(user, 'ai:ask')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const session = createQaSessionRecord(state, user, json?.title || '新会话')
        return send(res, 200, session)
      }
      const qaMessagesMatch = path.match(/^\/api\/v1\/ai\/qa\/sessions\/(\d+)\/messages$/)
      if (qaMessagesMatch && method === 'GET') {
        if (!hasPerm(user, 'ai:ask')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const session = state.qaSessions.find((item) => item.id === qaMessagesMatch[1])
        if (!session || session.status !== 'ACTIVE' || session.userId !== String(user.id)) {
          return fail(res, 404, 'NOT_FOUND', '会话不存在')
        }
        const pageData = qaMessagePage(state, session.id, url)
        return send(res, 200, { ...pageData, items: pageData.items.map(qaMessageView) })
      }
      const qaFeedbackMatch = path.match(/^\/api\/v1\/ai\/qa\/messages\/(\d+)\/feedback$/)
      if (qaFeedbackMatch && method === 'POST') {
        if (!hasPerm(user, 'ai:ask')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const message = state.qaMessages.find((item) => item.id === qaFeedbackMatch[1])
        if (!message) return fail(res, 404, 'NOT_FOUND', '消息不存在')
        const session = state.qaSessions.find((item) => item.id === message.sessionId)
        if (!session || session.status !== 'ACTIVE' || session.userId !== String(user.id)) {
          return fail(res, 404, 'NOT_FOUND', '消息不存在')
        }
        if (!['HELPFUL', 'NOT_HELPFUL'].includes(json?.rating)) return fail(res, 400, 'VALIDATION_FAILED', 'rating 非法')
        message.feedbackRating = json.rating
        message.feedbackReason = json.reason ? String(json.reason) : ''
        return send(res, 200, qaMessageView(message))
      }
      const qaRegenerateMatch = path.match(/^\/api\/v1\/ai\/qa\/messages\/(\d+)\/regenerate$/)
      if (qaRegenerateMatch && method === 'POST') {
        if (!hasPerm(user, 'ai:ask')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const message = state.qaMessages.find((item) => item.id === qaRegenerateMatch[1])
        if (!message) return fail(res, 404, 'NOT_FOUND', '消息不存在')
        const session = state.qaSessions.find((item) => item.id === message.sessionId)
        if (!session || session.status !== 'ACTIVE' || session.userId !== String(user.id)) {
          return fail(res, 404, 'NOT_FOUND', '消息不存在')
        }
        if (message.role !== 'ASSISTANT') return fail(res, 409, 'INVALID_TRANSITION', '只能对助手消息重新生成')
        const all = state.qaMessages.filter((item) => item.sessionId === session.id)
        const index = all.findIndex((item) => item.id === message.id)
        const questionMessage = [...all.slice(0, index)].reverse().find((item) => item.role === 'USER')
        const question = questionMessage?.content || ''
        const dangerous = DANGEROUS_TERMS.some((term) => question.includes(term))
        const citations = dangerous ? [] : searchChunks(state, question, [], 5)
        const answer = dangerous
          ? buildQaAnswer(state, session, question, [], 'BLOCKED', { degradedReason: '输入命中危险操作规则' })
          : citations.length
            ? buildQaAnswer(state, session, question, citations, 'OK')
            : buildQaAnswer(state, session, question, [], 'NO_HIT')
        answer.messageId = String(state.qaMessages[state.qaMessages.length - 1].id)
        state.qaMessages[state.qaMessages.length - 1].regeneratedFrom = message.id
        addAudit(state, user, req, 'AI_REGENERATE', 'qa_message', message.id, null, {
          status: answer.status,
          answerLength: answer.answer.length,
          citationIds: (answer.citations || []).map((item) => item.chunkId),
          modelVersion: answer.modelVersion,
          llmCalled: false,
          degraded: answer.degraded,
          degradedReasonCode: answer.degradedReason || '',
          sessionId: session.id,
          messageId: answer.messageId
        })
        return send(res, 200, answer)
      }
      const qaSessionMatch = path.match(/^\/api\/v1\/ai\/qa\/sessions\/(\d+)$/)
      if (qaSessionMatch) {
        if (!hasPerm(user, 'ai:ask')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const session = state.qaSessions.find((item) => item.id === qaSessionMatch[1])
        if (!session || session.status !== 'ACTIVE' || session.userId !== String(user.id)) {
          return fail(res, 404, 'NOT_FOUND', '会话不存在')
        }
        if (method === 'GET') return send(res, 200, session)
        if (method === 'DELETE') {
          session.status = 'DELETED'
          session.deletedAt = now()
          return send(res, 204)
        }
      }

      if (path === '/api/v1/knowledge-bases' && method === 'GET') {
        if (!hasPerm(user, 'knowledge:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const items = state.knowledgeBases.filter((item) => item.status === 'ACTIVE').map((kb) => kbView(state, kb))
        return send(res, 200, paginated(items, url))
      }
      if (path === '/api/v1/knowledge-bases' && method === 'POST') {
        if (!hasPerm(user, 'knowledge:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const code = String(json?.code || '')
        if (!/^[A-Za-z0-9][A-Za-z0-9_-]{2,63}$/.test(code)) return fail(res, 400, 'VALIDATION_FAILED', 'code 非法', { field: 'code' })
        if (!json?.name) return fail(res, 400, 'VALIDATION_FAILED', 'name 必填')
        if (state.knowledgeBases.some((item) => item.code === code)) return fail(res, 409, 'DUPLICATED', '知识库 code 已存在')
        state.counters.kb += 1
        const kb = {
          id: String(state.counters.kb),
          code,
          name: String(json.name),
          description: json.description || '',
          status: 'ACTIVE',
          version: 1,
          createdAt: now(),
          updatedAt: now()
        }
        state.knowledgeBases.push(kb)
        addAudit(state, user, req, 'KB_CREATE', 'knowledge_base', kb.id, null, { code: kb.code, status: kb.status })
        return send(res, 201, kbView(state, kb))
      }
      const kbDocumentsMatch = path.match(/^\/api\/v1\/knowledge-bases\/(\d+)\/documents$/)
      if (kbDocumentsMatch && method === 'GET') {
        if (!hasPerm(user, 'knowledge:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const kb = state.knowledgeBases.find((item) => item.id === kbDocumentsMatch[1] && item.status === 'ACTIVE')
        if (!kb) return fail(res, 404, 'NOT_FOUND', '知识库不存在')
        const items = state.documents
          .filter((doc) => doc.kbId === kb.id && doc.status === 'ACTIVE')
          .map((doc) => docSummary(state, doc))
        return send(res, 200, paginated(items, url))
      }
      if (kbDocumentsMatch && method === 'POST') {
        if (!hasPerm(user, 'knowledge:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const kb = state.knowledgeBases.find((item) => item.id === kbDocumentsMatch[1] && item.status === 'ACTIVE')
        if (!kb) return fail(res, 404, 'NOT_FOUND', '知识库不存在')
        const sourceId = String(json?.sourceId || '')
        if (!/^KB-[A-Z0-9-]{2,64}$/.test(sourceId)) return fail(res, 400, 'VALIDATION_FAILED', 'sourceId 需匹配 ^KB-[A-Z0-9-]{2,64}$')
        if (!json?.title || !json?.content) return fail(res, 400, 'VALIDATION_FAILED', 'title 与 content 必填')
        if (String(json.content).length > 200000) return fail(res, 400, 'VALIDATION_FAILED', 'content 超过 200000 字符')
        const duplicate = state.documents.some((doc) => doc.kbId === kb.id && doc.status === 'ACTIVE' && doc.sourceId === sourceId)
        if (duplicate) return fail(res, 409, 'DUPLICATED', 'sourceId 在库内已存在')
        state.counters.doc += 1
        const doc = {
          id: String(state.counters.doc),
          kbId: kb.id,
          sourceId,
          title: String(json.title),
          content: String(json.content),
          status: 'ACTIVE',
          version: 1,
          createdAt: now(),
          updatedAt: now()
        }
        state.documents.push(doc)
        reindexDocument(state, doc)
        addAudit(state, user, req, 'KB_DOC_CREATE', 'knowledge_document', doc.id, null, { sourceId: doc.sourceId, kbId: doc.kbId, contentLength: doc.content.length })
        return send(res, 201, { ...docSummary(state, doc), content: doc.content })
      }
      const kbDocMatch = path.match(/^\/api\/v1\/knowledge-bases\/(\d+)\/documents\/(\d+)$/)
      if (kbDocMatch) {
        if (!hasPerm(user, 'knowledge:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const kb = state.knowledgeBases.find((item) => item.id === kbDocMatch[1] && item.status === 'ACTIVE')
        if (!kb) return fail(res, 404, 'NOT_FOUND', '知识库不存在')
        const doc = state.documents.find((item) => item.id === kbDocMatch[2] && item.kbId === kb.id && item.status === 'ACTIVE')
        if (!doc) return fail(res, 404, 'NOT_FOUND', '文档不存在')
        if (method === 'GET') return send(res, 200, { ...docSummary(state, doc), content: doc.content })
        if (method === 'PUT') {
          if (!hasPerm(user, 'knowledge:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
          if (!json?.version || Number(json.version) !== doc.version) return fail(res, 409, 'VERSION_CONFLICT', '版本冲突', { field: 'version', currentVersion: doc.version })
          if (json.title) doc.title = String(json.title)
          if (json.content !== undefined) doc.content = String(json.content)
          doc.version += 1
          doc.updatedAt = now()
          reindexDocument(state, doc)
          return send(res, 200, { ...docSummary(state, doc), content: doc.content })
        }
        if (method === 'DELETE') {
          if (!hasPerm(user, 'knowledge:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
          doc.status = 'DELETED'
          doc.deletedAt = now()
          for (const chunk of state.chunks) if (chunk.docId === doc.id && chunk.deletedAt === null) chunk.deletedAt = now()
          addAudit(state, user, req, 'KB_DOC_DELETE', 'knowledge_document', doc.id, null, { sourceId: doc.sourceId, status: 'DELETED' })
          return send(res, 204)
        }
      }
      const kbMatch = path.match(/^\/api\/v1\/knowledge-bases\/(\d+)$/)
      if (kbMatch) {
        if (!hasPerm(user, 'knowledge:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const kb = state.knowledgeBases.find((item) => item.id === kbMatch[1] && item.status === 'ACTIVE')
        if (!kb) return fail(res, 404, 'NOT_FOUND', '知识库不存在')
        if (method === 'GET') return send(res, 200, kbView(state, kb))
        if (method === 'PUT') {
          if (!hasPerm(user, 'knowledge:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
          if (!json?.version || Number(json.version) !== kb.version) return fail(res, 409, 'VERSION_CONFLICT', '版本冲突', { field: 'version' })
          if (json.name) kb.name = String(json.name)
          if (json.description !== undefined) kb.description = String(json.description)
          kb.version += 1
          kb.updatedAt = now()
          return send(res, 200, kbView(state, kb))
        }
        if (method === 'DELETE') {
          if (!hasPerm(user, 'knowledge:write')) return fail(res, 403, 'FORBIDDEN', '无权限')
          kb.status = 'DELETED'
          kb.deletedAt = now()
          for (const doc of state.documents) {
            if (doc.kbId === kb.id && doc.status === 'ACTIVE') {
              doc.status = 'DELETED'
              doc.deletedAt = now()
            }
          }
          for (const chunk of state.chunks) {
            if (chunk.kbId === kb.id && chunk.deletedAt === null) chunk.deletedAt = now()
          }
          addAudit(state, user, req, 'KB_DELETE', 'knowledge_base', kb.id, null, { code: kb.code, status: 'DELETED' })
          return send(res, 204)
        }
      }
      if (path === '/api/v1/knowledge/search' && method === 'POST') {
        if (!hasPerm(user, 'knowledge:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        if (json?.webEnabled === true) return fail(res, 400, 'WEB_DISABLED', '联网检索已关闭：P1 不允许 webEnabled=true')
        const query = String(json?.query || '').trim()
        if (!query) return fail(res, 400, 'VALIDATION_FAILED', 'query 必填')
        const items = searchChunks(state, query, json?.knowledgeBaseIds || [], json?.topK || 5)
        const codes = json?.knowledgeBaseIds?.length
          ? json.knowledgeBaseIds
          : state.knowledgeBases.filter((item) => item.status === 'ACTIVE').map((item) => item.code)
        return send(res, 200, {
          query,
          items,
          total: items.length,
          searchedKnowledgeBaseIds: codes,
          webEnabled: false,
          webStatus: 'DISABLED'
        })
      }
      const citationDocMatch = path.match(/^\/api\/v1\/knowledge\/documents\/(\d+)$/)
      if (citationDocMatch && method === 'GET') {
        if (!hasPerm(user, 'knowledge:read')) return fail(res, 403, 'FORBIDDEN', '无权限')
        const doc = state.documents.find((item) => item.id === citationDocMatch[1])
        if (!doc) return fail(res, 404, 'NOT_FOUND', '文档不存在')
        return send(res, 200, { ...docSummary(state, doc), content: doc.content })
      }

      return fail(res, 404, 'NOT_FOUND', `mock 未实现：${method} ${path}`)
    } catch (error) {
      return fail(res, 500, 'INTERNAL', error instanceof Error ? error.message : 'mock 内部错误')
    }
  })

  server.state = state
  server.sessions = sessions
  return server
}

if (import.meta.url === `file://${process.argv[1]}`) {
  const port = Number(process.env.PDM_MOCK_PORT || 18080)
  const server = createMockServer()
  server.listen(port, '127.0.0.1', () => {
    console.log(`PDM mock API listening on http://127.0.0.1:${port}`)
    console.log('accounts: admin / mgr-a / mgr-b / operator / maint / viewer (any password >= 8 chars)')
  })
}
