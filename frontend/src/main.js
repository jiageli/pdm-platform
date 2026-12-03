// PDM Svelte 5 应用入口。保留 .js 扩展名以兼容 delivery.yaml 的 requiredPaths
// 与仓库 CI 的 `node --check frontend/src/*.js` 语法门禁。
import './app.css'
import { mount } from 'svelte'
import App from './App.svelte'

const target = document.getElementById('app')

if (target) {
  const app = mount(App, { target })
  window.__PDM_APP__ = app
}

export { App }
