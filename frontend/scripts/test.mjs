#!/usr/bin/env node
// 测试门禁：真实调用 Vitest；兼容 `npm test -- --run` 与 `npm test -- <file>`。
import { existsSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { spawnSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const root = resolve(here, '..')
const vitestBin = resolve(root, 'node_modules/vitest/vitest.mjs')

if (!existsSync(vitestBin)) {
  console.error('test FAIL: 未安装依赖，请先执行 npm ci')
  process.exit(1)
}

const forwarded = process.argv.slice(2).filter((arg) => arg !== '--run')
const result = spawnSync(process.execPath, [vitestBin, 'run', ...forwarded], {
  cwd: root,
  stdio: 'inherit',
  env: { ...process.env, CI: '1' }
})

if (result.error) {
  console.error(`test FAIL: ${result.error.message}`)
  process.exit(1)
}
process.exit(result.status ?? 1)
