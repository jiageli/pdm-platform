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

  const request = async (method, path, { token, json, form, headers: extraHeaders } = {}) => {
    const headers = { ...(extraHeaders || {}) }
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

  // P0-B：设备 Token → 1 Hz 上报 → 连续 3 点告警 → 监测/趋势 → 幂等处理
  const tokenResponse = await request('POST', `/api/v1/equipments/${eqId}/tokens`, {
    token,
    json: { name: 'smoke collector', ttlDays: 1 }
  })
  check(
    'P0-B 创建设备 Token 201 + 明文只返回一次',
    tokenResponse.status === 201 &&
      String(tokenResponse.body.token).startsWith('pdm_dev_') &&
      Boolean(tokenResponse.body.id) &&
      Boolean(tokenResponse.body.expiresAt)
  )
  const deviceToken = tokenResponse.body.token

  const deviceRead = await request('GET', '/api/v1/alarms', {
    headers: { 'X-Device-Token': deviceToken }
  })
  check('P0-B 设备 Token 读告警列表 401/403（B-14）', [401, 403].includes(deviceRead.status))

  const baseTs = Date.now() - 10_000
  const pushPoint = async (seq, value, quality = 'GOOD') => {
    const ts = new Date(baseTs + seq * 1000).toISOString()
    return request('POST', '/api/v1/telemetry/points', {
      headers: { 'X-Device-Token': deviceToken },
      json: {
        batchId: `smoke-b06-${seq}-${baseTs}`,
        mode: 'REALTIME',
        deviceId: eqId,
        points: [{ pointId, ts, value, quality }]
      }
    })
  }

  const p1 = await pushPoint(1, 85)
  const p2 = await pushPoint(2, 85)
  check(
    'P0-B 连续 2 点越限不生成告警（B-05）',
    p1.status === 200 && p1.body.accepted === 1 && p2.status === 200 && p2.body.accepted === 1
  )
  const earlyAlarms = await request('GET', `/api/v1/alarms?deviceId=${eqId}&type=THRESHOLD`, { token })
  check('P0-B 连续 2 点越限时告警列表仍为 0（B-05）', earlyAlarms.status === 200 && earlyAlarms.body.total === 0)

  const p3 = await pushPoint(3, 85)
  check('P0-B 第 3 点接收 accepted=1', p3.status === 200 && p3.body.accepted === 1)

  const alarmList = await request('GET', `/api/v1/alarms?deviceId=${eqId}&type=THRESHOLD`, { token })
  check(
    'P0-B 连续 3 点生成 1 条 ALARM（B-06）',
    alarmList.status === 200 &&
      alarmList.body.total === 1 &&
      alarmList.body.items[0].level === 'ALARM' &&
      alarmList.body.items[0].occurrenceCount >= 3
  )
  const alarmId = alarmList.body.items[0]?.id

  const changes = await request('GET', '/api/v1/alarms/changes?since=0', { token })
  check(
    'P0-B 增量推送含 ALARM 且 dedupKey 非空（B-08/B-10）',
    changes.status === 200 &&
      changes.body.items.some((item) => item.level === 'ALARM') &&
      changes.body.items.every((item) => Boolean(item.dedupKey))
  )

  const overview = await request('GET', '/api/v1/monitor/overview', { token })
  check(
    'P0-B 首页概览含在线/告警/健康均值（B-13）',
    overview.status === 200 &&
      overview.body.deviceTotal >= 2 &&
      overview.body.onlineCount >= 1 &&
      overview.body.openAlarmCount >= 1 &&
      typeof overview.body.healthAvg === 'number'
  )

  const monitorList = await request('GET', `/api/v1/monitor/devices?keyword=${eqCode}&page=1&size=20`, { token })
  check(
    'P0-B 在线监测设备含健康分/告警标识/最后更新时间（B-13）',
    monitorList.status === 200 &&
      monitorList.body.total === 1 &&
      monitorList.body.items[0].healthScore === 90 &&
      monitorList.body.items[0].alarmFlag === true &&
      Boolean(monitorList.body.items[0].lastSeenAt)
  )

  const monitorDetail = await request('GET', `/api/v1/monitor/devices/${eqId}`, { token })
  check(
    'P0-B 设备监测详情测点在线且带最新值',
    monitorDetail.status === 200 &&
      monitorDetail.body.points.length === 1 &&
      monitorDetail.body.points[0].online === true &&
      monitorDetail.body.points[0].value === 85
  )

  const series = await request('GET', `/api/v1/equipments/${eqId}/series?point=${pointId}&range=1h`, { token })
  check(
    'P0-B 趋势返回降采样样本与均值/极值/计数（B-04）',
    series.status === 200 &&
      series.body.samples.length >= 1 &&
      series.body.samples.reduce((sum, sample) => sum + sample.count, 0) >= 3 &&
      typeof series.body.samples[0].min === 'number' &&
      series.body.truncated === false,
    JSON.stringify(series.body)
  )

  const series24 = await request(
    'GET',
    `/api/v1/equipments/${eqId}/series?point=${pointId}&range=24h&maxPoints=1500`,
    { token }
  )
  check(
    'P0-B 24h 趋势 maxPoints=1500、1m 桶且返回最新桶（P0-3）',
    series24.status === 200 &&
      series24.body.interval === '1m' &&
      series24.body.samples.length >= 1 &&
      series24.body.truncated === false,
    JSON.stringify({ interval: series24.body.interval, samples: series24.body.samples.length })
  )

  const series7d = await request(
    'GET',
    `/api/v1/equipments/${eqId}/series?point=${pointId}&range=7d&maxPoints=2100`,
    { token }
  )
  check(
    'P0-B 7d 趋势 maxPoints=2100、5m 桶且返回最新桶（P0-3）',
    series7d.status === 200 &&
      series7d.body.interval === '5m' &&
      series7d.body.samples.length >= 1 &&
      series7d.body.truncated === false,
    JSON.stringify({ interval: series7d.body.interval, samples: series7d.body.samples.length })
  )

  const badQuality = await request('POST', '/api/v1/telemetry/points', {
    headers: { 'X-Device-Token': deviceToken },
    json: {
      batchId: `smoke-d01-${baseTs}`,
      mode: 'REALTIME',
      deviceId: eqId,
      points: [{ pointId, ts: new Date(baseTs + 4000).toISOString(), value: 1, quality: 'BAD' }]
    }
  })
  check(
    'P0-B 坏质量位被拒绝并返回原因（D-01）',
    badQuality.status === 200 &&
      badQuality.body.rejected === 1 &&
      badQuality.body.rejections[0].reason === 'BAD_QUALITY'
  )

  const handled = await request('POST', `/api/v1/alarms/${alarmId}/handle`, {
    token,
    json: { note: 'smoke 已处理' }
  })
  check(
    'P0-B 处理告警 HANDLED + 回补健康度（B-09）',
    handled.status === 200 &&
      handled.body.status === 'HANDLED' &&
      handled.body.scoreRestored === 10 &&
      handled.body.healthScore === 100 &&
      handled.body.idempotent === false
  )
  const handledAgain = await request('POST', `/api/v1/alarms/${alarmId}/handle`, {
    token,
    json: { note: 'smoke 重复处理' }
  })
  check(
    'P0-B 重复处理幂等、不重复回补（B-09）',
    handledAgain.status === 200 &&
      handledAgain.body.idempotent === true &&
      handledAgain.body.scoreRestored === 0
  )

  const quality = await request('GET', `/api/v1/telemetry/quality?deviceId=${eqId}&type=BAD_QUALITY`, { token })
  check('P0-B 质量事件可查询（D-01）', quality.status === 200 && quality.body.total >= 1)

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
