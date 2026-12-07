#!/usr/bin/env node
// 契约检查：frontend mock 的组织闭包/组织树/账号必须与 backend/internal/store/seed.go
// 完全一致。mock 只用于 UI 单测与本地联调，不得成为“另一个后端”。
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { ORG_CLOSURE, ORGS, USERS } from './mock-api.mjs'

const seedPath = fileURLToPath(new URL('../../backend/internal/store/seed.go', import.meta.url))
const source = readFileSync(seedPath, 'utf8')

function section(name) {
  const start = source.indexOf(`var ${name} =`)
  if (start < 0) throw new Error(`seed.go 缺少 ${name}`)
  const end = source.indexOf('\n}', start)
  if (end < 0) throw new Error(`seed.go 的 ${name} 缺少结束大括号`)
  return source.slice(start, end)
}

const orgLines = section('seedOrgs').match(/\{ID:[^\n]+\},/g) || []
const seedOrgs = orgLines.map((line) => {
  const m = line.match(
    /\{ID:\s*(\d+)(?:,\s*ParentID:\s*idPtr\((\d+)\))?,\s*Name:\s*"([^"]+)",\s*Code:\s*"([^"]+)",(?:\s*ExternalID:\s*[^,]+,\s*)?Path:\s*"([^"]+)",\s*Level:\s*(\d+)/
  )
  if (!m) throw new Error(`无法解析 seedOrgs 行：${line}`)
  return { id: m[1], parentId: m[2] || null, name: m[3], code: m[4], path: m[5], level: Number(m[6]) }
})

const userLines = section('seedUsers').match(/\{Username:[^\n]+\},/g) || []
const roleMap = {
  RoleAdmin: 'ADMIN',
  RoleDeviceManager: 'DEVICE_MANAGER',
  RoleOperator: 'OPERATOR',
  RoleMaintainer: 'MAINTAINER',
  RoleViewer: 'VIEWER'
}
const seedUsers = userLines.map((line) => {
  const m = line.match(
    /\{Username:\s*"([^"]+)",\s*DisplayName:\s*"([^"]+)",\s*OrgID:\s*(\d+),\s*Role:\s*model\.(Role\w+)(?:,\s*ExternalID:\s*"[^"]*")?\}/
  )
  if (!m) throw new Error(`无法解析 seedUsers 行：${line}`)
  if (!roleMap[m[4]]) throw new Error(`未知角色：${m[4]}`)
  return { username: m[1], displayName: m[2], orgId: m[3], role: roleMap[m[4]] }
})

const byId = new Map(seedOrgs.map((org) => [org.id, org]))
// mock 的 ORG_CLOSURE 以“可见组织 -> 后代闭包”表示；等价于 org_closure
// 中 ancestor_id 对应的全部 descendant_id。
const expectedClosure = {}
for (const org of seedOrgs) expectedClosure[org.id] = []
for (const descendant of seedOrgs) {
  let cursor = descendant
  while (cursor) {
    expectedClosure[cursor.id].push(descendant.id)
    cursor = cursor.parentId ? byId.get(cursor.parentId) : null
  }
}
for (const key of Object.keys(expectedClosure)) {
  expectedClosure[key].sort((a, b) => Number(a) - Number(b))
}

const flatten = (nodes) =>
  nodes.flatMap((node) => [
    { id: node.id, parentId: node.parentId || null, name: node.name, code: node.code, path: node.path, level: node.level },
    ...flatten(node.children || [])
  ])

const mockOrgs = flatten(ORGS).sort((a, b) => Number(a.id) - Number(b.id))
const sortedSeedOrgs = [...seedOrgs].sort((a, b) => Number(a.id) - Number(b.id))
const mockUsers = USERS.map((user) => ({
  username: user.username,
  displayName: user.displayName,
  orgId: user.orgId,
  role: user.roles[0]
})).sort((a, b) => a.username.localeCompare(b.username))
const sortedSeedUsers = [...seedUsers].sort((a, b) => a.username.localeCompare(b.username))
const normalizeClosure = (closure) =>
  Object.fromEntries(Object.keys(closure).sort((a, b) => Number(a) - Number(b)).map((key) => [key, [...closure[key]].sort((a, b) => Number(a) - Number(b))]))

const checks = [
  ['组织树', JSON.stringify(mockOrgs), JSON.stringify(sortedSeedOrgs)],
  ['账号', JSON.stringify(mockUsers), JSON.stringify(sortedSeedUsers)],
  ['组织闭包', JSON.stringify(normalizeClosure(ORG_CLOSURE)), JSON.stringify(normalizeClosure(expectedClosure))]
]

let failed = 0
for (const [name, actual, expected] of checks) {
  if (actual === expected) {
    console.log(`PASS ${name} 与 seed.go 一致`)
  } else {
    failed += 1
    console.error(`FAIL ${name} 漂移`)
    console.error(`  mock:   ${actual}`)
    console.error(`  seed.go:${expected}`)
  }
}
if (failed) process.exit(1)
console.log('MOCK_SEED_OK')
