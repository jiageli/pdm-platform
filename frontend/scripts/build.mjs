#!/usr/bin/env node
// 最小可执行构建：校验源码存在且非空，产出 dist/index.html 与源码副本。
// P0-A 之后由 Svelte + Vite 接管，本脚本届时删除。
import { readFileSync, mkdirSync, writeFileSync, cpSync, existsSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const root = resolve(here, '..')
const srcDir = resolve(root, 'src')
const distDir = resolve(root, 'dist')

const required = ['main.js', 'api.js']
for (const name of required) {
  const file = resolve(srcDir, name)
  if (!existsSync(file)) {
    console.error(`build FAIL: 缺少 frontend/src/${name}`)
    process.exit(1)
  }
  const text = readFileSync(file, 'utf8')
  if (text.trim().length === 0) {
    console.error(`build FAIL: frontend/src/${name} 为空`)
    process.exit(1)
  }
}

mkdirSync(distDir, { recursive: true })
cpSync(srcDir, resolve(distDir, 'src'), { recursive: true })
writeFileSync(resolve(distDir, 'index.html'), `<!doctype html>
<html lang="zh-CN">
<head><meta charset="utf-8"><title>PDM</title></head>
<body><div id="app">PDM 前端骨架</div>
<script type="module" src="./src/main.js"></script>
</body></html>
`)

writeFileSync(resolve(distDir, 'build.json'), JSON.stringify({
  builtAt: new Date().toISOString(),
  sources: required,
  note: 'P0-A 骨架构建；Svelte 接管后替换'
}, null, 2) + '\n')

console.log('build OK -> dist/index.html')
