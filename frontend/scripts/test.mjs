#!/usr/bin/env node
// 最小真实测试：验证 api.js 的成功路径与错误路径。忽略传入的额外参数（如 --run）。
import assert from 'node:assert/strict'
import { getHealth, request } from '../src/api.js'

let passed = 0
let failed = 0

async function test(name, fn) {
  try {
    await fn()
    passed += 1
    console.log(`PASS ${name}`)
  } catch (err) {
    failed += 1
    console.error(`FAIL ${name}: ${err?.message || err}`)
  }
}

await test('getHealth 命中 /api/v1/health 并回传 JSON', async () => {
  const calls = []
  globalThis.fetch = async (url, opts) => {
    calls.push({ url, opts })
    return { ok: true, status: 200, json: async () => ({ status: 'UP' }) }
  }
  const res = await getHealth()
  assert.equal(res.status, 'UP')
  assert.equal(calls.length, 1)
  assert.match(String(calls[0].url), /\/api\/v1\/health$/)
})

await test('非 2xx 抛出带状态码的错误', async () => {
  globalThis.fetch = async () => ({ ok: false, status: 503, json: async () => ({}) })
  await assert.rejects(() => request('/api/v1/health'), /HTTP 503/)
})

await test('request 带上 JSON Content-Type', async () => {
  let seen = null
  globalThis.fetch = async (url, opts) => {
    seen = opts
    return { ok: true, status: 200, json: async () => ({}) }
  }
  await request('/api/v1/x')
  assert.equal(seen.headers['Content-Type'], 'application/json')
})

console.log(`\n${passed} passed, ${failed} failed`)
if (failed > 0) process.exit(1)
