#!/usr/bin/env node
// 本地 mock API 级 smoke：用于前端联调自检，不是 A-23 的真实后端 E2E。
// mock 的种子数据/组织闭包必须与 backend/internal/store/seed.go 一致（npm run check:seed）。
import { createMockServer } from './mock-api.mjs'

let passed = 0
let failed = 0

function check(name, condition, detail = '') {
  if (condition) {
    passed += 1
    console.log(`PASS ${name}${detail ? ` :: ${detail}` : ''}`)
  } else {
    failed += 1
    console.error(`FAIL ${name}${detail ? ` :: ${detail}` : ''}`)
  }
}

async function main() {
  const server = createMockServer()
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
  const address = server.address()
  const base = `http://127.0.0.1:${address.port}`

  const request = async (method, path, { token, json, form } = {}) => {
    const headers = {}
    if (token) headers.Authorization = `Bearer ${token}`
    if (json) headers['Content-Type'] = 'application/json'
    const response = await fetch(base + path, {
      method,
      headers,
      body: json ? JSON.stringify(json) : form
    })
    const contentType = response.headers.get('content-type') || ''
    const body = contentType.includes('application/json') ? await response.json() : await response.text()
    return { status: response.status, body, headers: response.headers }
  }

  const login = await request('POST', '/api/v1/auth/login', {
    json: { username: 'admin', password: 'password123' }
  })
  check('登录 200 + JWT + 权限', login.status === 200 && login.body.token && login.body.permissions.includes('*'))
  const token = login.body.token

  const initial = await request('GET', '/api/v1/equipments?page=1&size=20', { token })
  check('种子主数据为空（与 seed.go 一致）', initial.status === 200 && initial.body.total === 0, `total=${initial.body.total}`)

  const orgs = await request('GET', '/api/v1/orgs/tree', { token })
  const flatten = (nodes) => nodes.flatMap((node) => [node, ...flatten(node.children || [])])
  const orgList = flatten(orgs.body.items || [])
  check('组织树 4 节点且 HQ→East/South→Workshop', orgs.status === 200 && orgList.length === 4 &&
    orgList.find((org) => org.id === '1')?.name === '集团总部' &&
    orgList.find((org) => org.id === '4')?.code === 'EAST-WS1')

  const eqCode = `SMOKE-EQ-${Date.now().toString(36).toUpperCase()}`
  const createdEq = await request('POST', '/api/v1/equipments', {
    token,
    json: { code: eqCode, name: 'smoke 设备', type: 'PUMP', orgId: '1' }
  })
  check('新增设备 201', createdEq.status === 201 && createdEq.body.code === eqCode)
  const eqId = createdEq.body.id

  const org3Eq = await request('POST', '/api/v1/equipments', {
    token,
    json: { code: `SMOKE-ORG3-${Date.now().toString(36).toUpperCase()}`, name: 'org3 设备', type: 'PUMP', orgId: '3' }
  })
  check('新增跨组织设备 201', org3Eq.status === 201 && org3Eq.body.orgId === '3')
  const org3EqId = org3Eq.body.id

  const list = await request('GET', '/api/v1/equipments?page=1&size=20', { token })
  check('设备列表分页', list.status === 200 && list.body.total >= 2 && list.body.items.length >= 2, `total=${list.body.total}`)

  const detail = await request('GET', `/api/v1/equipments/${eqId}`, { token })
  check('设备详情', detail.status === 200 && detail.body.code === eqCode)

  const createParam = await request('POST', '/api/v1/parameters', {
    token,
    json: {
      paramCode: `SMOKE_${Date.now().toString(36).toUpperCase()}`,
      name: 'smoke 参数',
      unit: 'mm/s',
      valueType: 'FLOAT',
      relatedModels: [{ modelCode: 'KSB-200', modelName: 'KSB 200' }]
    }
  })
  check(
    '新增参数 201 + 关联型号',
    createParam.status === 201 && createParam.body.referenceCount === 1 && createParam.body.relatedModels?.[0]?.modelCode === 'KSB-200'
  )
  const paramCode = createParam.body.paramCode

  const mgr = await request('POST', '/api/v1/auth/login', {
    json: { username: 'mgr-a', password: 'password123' }
  })
  const mgrToken = mgr.body.token
  const mgrParamWrite = await request('PUT', `/api/v1/parameters/${createParam.body.id}`, {
    token: mgrToken,
    json: { version: 1, name: 'mgr-a 越权修改' }
  })
  check('DEVICE_MANAGER 参数写 403（仅 ADMIN 可写）', mgrParamWrite.status === 403 && mgrParamWrite.body.code === 'FORBIDDEN')
  const mgrCrossOrg = await request('GET', `/api/v1/equipments/${org3EqId}`, { token: mgrToken })
  check('mgr-a 跨组织详情 403', mgrCrossOrg.status === 403 && mgrCrossOrg.body.code === 'FORBIDDEN')

  const createSensor = await request('POST', '/api/v1/sensors', {
    token,
    json: { sensorSn: `SMOKE-SN-${Date.now().toString(36).toUpperCase()}`, type: 'VIBRATION', equipmentId: eqId, paramCodes: [paramCode] }
  })
  check('新增传感器 201 + equipmentCount=1', createSensor.status === 201 && createSensor.body.equipmentCount === 1)
  const sensorId = createSensor.body.id

  const sensors = await request('GET', '/api/v1/sensors?size=20', { token })
  check('传感器列表 + equipmentCount', sensors.status === 200 && sensors.body.items[0].equipmentCount === 1)

  const createPoint = await request('POST', '/api/v1/points', {
    token,
    json: {
      equipmentId: eqId,
      pointCode: `SMOKE-PT-${Date.now().toString(36).toUpperCase()}`,
      name: 'smoke 测点',
      sensorId,
      paramCode,
      speedHz: 1
    }
  })
  check('新增测点 201 + diagnosisEligible', createPoint.status === 201 && createPoint.body.diagnosisEligible === true)
  const pointId = createPoint.body.id

  const invalidThresholds = await request('PUT', `/api/v1/points/${pointId}/thresholds`, {
    token,
    json: {
      version: 1,
      levels: [
        { level: 'WARNING', direction: 'HIGH', op: 'GT', value: 80, durationPoints: 1 },
        { level: 'ALARM', direction: 'HIGH', op: 'GT', value: 70, durationPoints: 1 },
        { level: 'CRITICAL', direction: 'HIGH', op: 'GT', value: 90, durationPoints: 1 },
        { level: 'STOP', direction: 'HIGH', op: 'GT', value: 95, durationPoints: 1 }
      ]
    }
  })
  check(
    '阈值顺序校验 400 + 冲突字段',
    invalidThresholds.status === 400 &&
      invalidThresholds.body.code === 'VALIDATION_FAILED' &&
      Boolean(invalidThresholds.body.details?.field),
    invalidThresholds.body.details?.field
  )

  const validThresholds = await request('PUT', `/api/v1/points/${pointId}/thresholds`, {
    token,
    json: {
      version: 1,
      levels: [
        { level: 'WARNING', direction: 'HIGH', op: 'GT', value: 70, durationPoints: 1 },
        { level: 'ALARM', direction: 'HIGH', op: 'GT', value: 80, durationPoints: 1 },
        { level: 'CRITICAL', direction: 'HIGH', op: 'GT', value: 90, durationPoints: 1 },
        { level: 'STOP', direction: 'HIGH', op: 'GT', value: 95, durationPoints: 1 }
      ]
    }
  })
  check('合法四级阈值 200 + version 递增', validThresholds.status === 200 && validThresholds.body.version === 2)

  const missing = new FormData()
  missing.append('file', new Blob(['mock'], { type: 'application/zip' }), 'missing-code.zip')
  const missingReport = await request('POST', '/api/v1/equipments/import/validate', { token, form: missing })
  check(
    '缺列导入 400 + rowNo/field',
    missingReport.status === 400 &&
      missingReport.body.code === 'IMPORT_HEADER_MISSING' &&
      missingReport.body.details?.rowNo === 1 &&
      Boolean(missingReport.body.details?.field)
  )

  const valid = new FormData()
  valid.append('file', new Blob(['mock'], { type: 'application/zip' }), 'valid.zip')
  const validated = await request('POST', '/api/v1/equipments/import/validate', { token, form: valid })
  check('合法导入校验 200', validated.status === 200 && validated.body.invalidRows === 0, validated.body.batchNo)
  const commit1 = await request('POST', '/api/v1/equipments/import/commit', { token, json: { batchNo: validated.body.batchNo } })
  const commit2 = await request('POST', '/api/v1/equipments/import/commit', { token, json: { batchNo: validated.body.batchNo } })
  check('导入提交第一次 inserted=1', commit1.status === 200 && commit1.body.inserted === 1)
  check('同 batchNo 幂等 inserted=0', commit2.status === 200 && commit2.body.idempotent === true && commit2.body.inserted === 0)

  const audits = await request('GET', '/api/v1/audits?action=EQUIPMENT_IMPORT_COMMIT', { token })
  const audit = audits.body.items?.[0]
  check(
    '审计含 before/after/IP/requestId',
    audits.status === 200 && Boolean(audit?.requestId) && Boolean(audit?.ip) && audit?.after !== undefined
  )

  const exportResponse = await fetch(base + '/api/v1/equipments/export?format=csv', {
    headers: { Authorization: `Bearer ${token}` }
  })
  const exportBytes = new Uint8Array(await exportResponse.arrayBuffer())
  const hasBom = exportBytes[0] === 0xef && exportBytes[1] === 0xbb && exportBytes[2] === 0xbf
  const exportText = new TextDecoder('utf-8', { ignoreBOM: true }).decode(exportBytes)
  check(
    'CSV 导出 BOM + 行数',
    exportResponse.status === 200 && hasBom && exportText.trim().split('\n').length >= 4,
    `bytes=${exportBytes.length}`
  )

  await new Promise((resolve) => server.close(resolve))
  console.log(`\n${passed} passed, ${failed} failed`)
  if (failed > 0) process.exit(1)
}

main().catch((error) => {
  console.error(error)
  process.exit(1)
})
