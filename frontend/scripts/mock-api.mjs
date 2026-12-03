#!/usr/bin/env node
// PDM P0-A mock API：零依赖 Node HTTP 服务，覆盖 openapi.yaml 的主数据/导入/审计路径。
// 仅用于前端联调、组件验收与 smoke，不替代后端实现，不写真实业务库。
import http from 'node:http'
import { randomUUID } from 'node:crypto'

const READONLY_PERMISSIONS = [
  'equipment:read', 'parameter:read', 'sensor:read', 'point:read',
  'threshold:read', 'stats:read', 'org:read'
]

// 与 requirement §4 一致：参数库全局共享，仅 ADMIN 可写；其余角色只读。
const ROLE_PERMISSIONS = {
  ADMIN: ['*'],
  DEVICE_MANAGER: [
    'equipment:read', 'equipment:write', 'equipment:import', 'equipment:export', 'equipment:restore',
    'parameter:read', 'sensor:read', 'sensor:write', 'point:read', 'point:write',
    'threshold:read', 'threshold:write', 'audit:read', 'stats:read', 'org:read'
  ],
  OPERATOR: READONLY_PERMISSIONS,
  MAINTAINER: READONLY_PERMISSIONS,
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
  { id: 'audits', title: '审计日志', path: '/audits', icon: '☰', permission: 'audit:read' }
]

const now = () => new Date().toISOString()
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
    counters: { equipment: 0, parameter: 0, sensor: 0, point: 0, audit: 0 }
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
  res.setHeader('Access-Control-Allow-Origin', '*')
  res.setHeader('Access-Control-Allow-Headers', 'Authorization, Content-Type, X-Request-ID')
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

export function createMockServer() {
  const state = createState()
  const sessions = new Map()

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
        return send(res, 200, { status: 'UP', service: 'pdm-mock', phase: 'P0-A', time: now(), components: { db: 'UP', redis: 'UP' } })
      }
      if (path === '/api/v1/auth/login' && method === 'POST') {
        if (!json || !json.username || !json.password || json.password.length < 8) {
          return fail(res, 401, 'INVALID_CREDENTIALS', '用户名或密码错误')
        }
        const found = USERS.find((item) => item.username === json.username)
        if (!found) return fail(res, 401, 'INVALID_CREDENTIALS', '用户名或密码错误')
        const nextToken = `mock-token-${found.username}-${Date.now()}`
        sessions.set(nextToken, found)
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
        return send(res, 200, { mode: 'mock', authorizeUrl: 'https://sso.mock.local/authorize?client=pdm', state: 'mock-state' })
      }
      if (!user) return fail(res, 401, 'UNAUTHORIZED', '未登录或 token 已失效')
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
      if (path === '/api/v1/orgs/tree' && method === 'GET') {
        const scope = scopeIds(user)
        const visible = (node) => scope === null || scope.includes(node.id)
        const prune = (nodes) => nodes.flatMap((node) => {
          const children = prune(node.children || [])
          return visible(node) ? [{ ...node, children }] : children
        })
        return send(res, 200, { items: prune(ORGS) })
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
