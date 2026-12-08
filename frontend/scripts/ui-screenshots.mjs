#!/usr/bin/env node
// 关键页面截图：优先使用本地 Playwright（不写入 package.json），失败时使用系统 Chromium。
// 用法：node scripts/ui-screenshots.mjs --base http://127.0.0.1:5173 --out ../artifacts/ui/after --tag after
import { createRequire } from 'node:module'
import { mkdir, writeFile } from 'node:fs/promises'
import { execSync } from 'node:child_process'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const require = createRequire(import.meta.url)
let chromium
try {
  ;({ chromium } = require('playwright'))
} catch {
  console.error('截图跳过：未安装 Playwright。可设置 NODE_PATH 指向包含 playwright 的 node_modules。')
  process.exit(2)
}

const args = process.argv.slice(2)
function arg(name, fallback) {
  const index = args.indexOf(`--${name}`)
  return index >= 0 && args[index + 1] ? args[index + 1] : fallback
}

const base = arg('base', 'http://127.0.0.1:5173').replace(/\/$/, '')
const out = resolve(arg('out', 'artifacts/ui/after'))
const tag = arg('tag', 'after')
function gitValue(command) {
  const env = { ...process.env }
  delete env.GIT_CONFIG_COUNT
  for (const key of Object.keys(env)) {
    if (key.startsWith('GIT_CONFIG_KEY_') || key.startsWith('GIT_CONFIG_VALUE_')) delete env[key]
  }
  try {
    return execSync(command, { cwd: dirname(fileURLToPath(import.meta.url)), env, stdio: ['ignore', 'pipe', 'ignore'] })
      .toString()
      .trim()
  } catch {
    return ''
  }
}
const codeCommit = process.env.PDM_CODE_COMMIT || gitValue('git rev-parse HEAD')
const codeBranch = process.env.PDM_CODE_BRANCH || gitValue('git rev-parse --abbrev-ref HEAD')
const password = process.env.PDM_SEED_PASSWORD || 'password123'
const pages = [
  ['dashboard', '/dashboard'],
  ['alarms', '/alarms'],
  ['faults', '/faults'],
  ['hazards', '/hazards'],
  ['monitor', '/monitor'],
  ['equipments', '/equipments'],
  ['health', '/equipments'],
  ['qa', '/ai/qa'],
  ['knowledge', '/knowledge'],
  ['algorithm', '/algorithms?tab=threshold']
]

await mkdir(out, { recursive: true })
const browser = await chromium.launch({
  headless: true,
  executablePath: process.env.PDM_CHROMIUM_EXECUTABLE || undefined,
  args: ['--no-sandbox', '--disable-dev-shm-usage']
})
const context = await browser.newContext({ viewport: { width: 1440, height: 1000 }, locale: 'zh-CN' })
const page = await context.newPage()
const index = []

try {
  await page.goto(`${base}/login`, { waitUntil: 'networkidle' })
  await page.getByTestId('login-username').fill('admin')
  await page.getByTestId('login-password').fill(password)
  await page.getByTestId('login-submit').click()
  await page.waitForURL('**/dashboard**', { timeout: 20_000 })
  await page.waitForTimeout(2500)

  const token = await page.evaluate(() => window.localStorage.getItem('pdm_token'))
  const firstEquipment = await page.evaluate(async (bearer) => {
    const response = await fetch('/api/v1/equipments?page=1&size=1', { headers: { Authorization: `Bearer ${bearer}` } })
    if (!response.ok) return ''
    const body = await response.json()
    return body.items?.[0]?.id || ''
  }, token)
  if (firstEquipment) {
    const health = pages.find(([name]) => name === 'health')
    if (health) health[1] = `/equipments/${firstEquipment}/health`
  }

  for (const [name, path] of pages) {
    await page.goto(`${base}${path}`, { waitUntil: 'networkidle' })
    await page.waitForTimeout(name === 'dashboard' ? 2500 : 1200)
    const file = `${out}/${name}.png`
    await page.screenshot({ path: file, fullPage: true })
    index.push({ name, path, file: `${tag}/${name}.png`, url: page.url(), capturedAt: new Date().toISOString() })
    console.log(`SHOT ${name} -> ${file}`)
  }
  await writeFile(
    `${out}/index.json`,
    `${JSON.stringify({ tag, base, codeCommit, codeBranch, capturedAt: new Date().toISOString(), pages: index }, null, 2)}\n`
  )
} finally {
  await context.close()
  await browser.close()
}

console.log(`截图完成：${index.length} 页 -> ${out}`)
