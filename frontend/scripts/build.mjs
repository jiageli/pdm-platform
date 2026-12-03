#!/usr/bin/env node
// 构建门禁：真实调用 Vite 构建 Svelte 5 应用，保留本文件以兼容仓库契约 requiredPaths。
import { existsSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { spawnSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const root = resolve(here, '..')
const viteBin = resolve(root, 'node_modules/vite/bin/vite.js')

if (!existsSync(viteBin)) {
  console.error('build FAIL: 未安装依赖，请先执行 npm ci')
  process.exit(1)
}

const result = spawnSync(process.execPath, [viteBin, 'build'], {
  cwd: root,
  stdio: 'inherit',
  env: { ...process.env, NODE_ENV: 'production' }
})

if (result.error) {
  console.error(`build FAIL: ${result.error.message}`)
  process.exit(1)
}
process.exit(result.status ?? 1)
