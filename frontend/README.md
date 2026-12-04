# PDM 前端（P0-B）

Svelte 5 + TypeScript + Vite + Axios + ECharts，测试使用 Vitest + `@testing-library/svelte`（jsdom）。
P0-A「基座与主数据」保持兼容；P0-B 增量交付在线监测、告警中心、测点趋势（1 h/24 h/7 d）、数据质量与设备 Token 页面能力。
AI 问答、故障/隐患完整闭环与健康快照仍属 P1，本阶段不伪造结论。

## 快速开始

```bash
cd frontend
npm ci
npm run dev          # 默认 http://localhost:5173
```

开发代理：`/api` 默认转发到 `http://127.0.0.1:8080`，可通过环境变量覆盖（见下）。
构建与测试：

```bash
npm run build        # Vite 生产构建 -> dist/
npm test -- --run    # Vitest 单次运行
npm run check        # svelte-check 类型/模板检查
```

## 环境变量

| 变量 | 默认值 | 用途 |
|---|---|---|
| `VITE_API_BASE_URL` | 空（同源 `/api`） | 构建/运行时 API 根地址 |
| `PDM_API_PROXY` / `VITE_API_PROXY` | `http://127.0.0.1:8080` | Vite 开发代理目标 |
| `PDM_FRONTEND_DEV_PORT` / `VITE_DEV_PORT` | `5173` | 开发端口 |
| `PDM_FRONTEND_PORT` | `30030` | `vite preview` 端口 |
| `PDM_MOCK_PORT` | `18080` | mock API 端口 |

浏览器运行时也可注入 `window.__PDM_ENV__.apiBase`；优先级：`VITE_API_BASE_URL` > `window.__PDM_ENV__` > 同源。

## 测试策略与自测

```bash
npm test -- --run    # Vitest + Testing Library；无需后端，覆盖登录/守卫/列表/空态/403/权限隐藏
npm run check        # svelte-check 类型/模板检查
npm run check:seed   # 校验 mock 的组织树/闭包/账号与 backend/internal/store/seed.go 完全一致
npm run smoke        # 本地 mock API 级流程自检（38 项，含 P0-B 遥测/告警/趋势 maxPoints，不作为真实后端 E2E 证据）
```

真实后端 E2E 必须显式提供地址与种子密码；未设置 `PDM_E2E_BASE_URL` 时该用例 skip：

```bash
PDM_E2E_BASE_URL=http://127.0.0.1:18080 \
PDM_SEED_PASSWORD='<PDM_SEED_PASSWORD>' \
npm run test:e2e
```

E2E 覆盖：登录 → 设备列表 → 无效 token 401 跳登录 → mgr-a 跨组织详情 403（含 requestId）。
`src/test/pages-mock.test.ts` 另用同一套 mock API + 真实 HTTP/axios 跑通 3 个页面流程：在线监测、告警详情/处理、设备详情最新值/趋势切换。
mock 仅用于 UI 单测/本地联调，初始主数据为空；账号 `admin`、`mgr-a`、`mgr-b`、`operator`、`maint`、`viewer`，密码任意 ≥8 位（仅 mock）。

## 目录

```text
src/
  api/          axios 客户端、统一错误、按 openapi 分域的 API 模块与类型
  stores/       auth（JWT/me/权限/菜单）、notifications
  router/       轻量 history 路由、匹配、权限守卫、401 跳转
  views/        登录、总览、在线监测/监测详情、告警中心、设备列表/详情/编辑/导入、参数、传感器、测点、阈值、审计
  components/   AppShell、DataTable 周边、Modal/Confirm、Toast、TrendChart、ThresholdEditor、AuditDiff
  utils/        格式化、权限码、阈值顺序校验、diff
  test/         Vitest 组件/路由/API 用例；e2e-real.test.ts 连真实后端（PDM_E2E_BASE_URL）
scripts/
  build.mjs     调用 Vite 构建（contract requiredPaths 保留）
  test.mjs      调用 Vitest
  mock-api.mjs  零依赖 mock API（种子与 backend seed.go 对齐）
  check-seed.mjs mock 种子漂移检查
  flow-smoke.mjs 本地 mock API 级 smoke
```

## 错误与权限约定

- 统一错误体 `{code,message,requestId,details?}`；UI 展示 message，并在错误态/提示中附带 `requestId`。
- `401`：清 token 并跳 `/login?redirect=<当前地址>`；登录接口自身的 401 不触发全局跳转。
- `403`：全局 toast「无权限」，路由级无权限渲染 403 页面；按钮按 `permissions` 隐藏。
- 设备编号创建后禁用输入；编辑不提交 `code`/`healthStatus`；更新携带 `version`。
- 删除被引用返回 409 `REFERENCED`，页面展示 `details.references`。
- 导入校验与提交两阶段；同 `batchNo` 重复提交展示 `idempotent=true`。

## 已知限制

- P0-B 趋势依赖后端 `GET /equipments/{id}/series` 与 `TimeSeriesStore`；无数据时 TrendChart 只展示空态，不初始化 ECharts。
- 趋势按范围显式传 `maxPoints`（1 h=1200、24 h=1500、7 d=2100）；服务端 `CapSamples` 必须保留最新桶（尾部截断）。页面不客户端截断，也不补造缺失桶。
- 在线监测/告警使用 3 s / 10 s 轮询；SSE 以 fetch + ReadableStream 携带 Bearer 头，EventSource 无法自定义 Authorization，故未使用 EventSource。
- 首页“健康度趋势”是本次会话按 3 s 轮询 `/monitor/overview` 的真实均值采样；按日健康快照属 P1，页面不补造历史点。
- 设备 Token 明文只保留当前页面内存；OpenAPI 未提供 Token 列表接口，因此只能吊销本会话刚创建的 Token。
- 仓库根 `openapi.yaml` 保持 P0-A 且本节点不改契约；P0-B 前端类型对齐运行工作区根的 P0-B `openapi.yaml`。
- SSO 仅 mock adapter；真实 IdP 在 P2 接入。
- 前端未调用批量新增 `/equipments/batch`（API 客户端已就绪，P0-A UI 以 zip 导入为主）。
- 导出/模板下载依赖浏览器 Blob 下载能力；jsdom 测试不校验真实文件落盘。
- 真实后端 P0-B E2E 依赖显式 `PDM_E2E_BASE_URL` 与 `PDM_SEED_PASSWORD`；当前 checkout 无 P0-B 后端端点时按规则 skip/使用 mock 页面流程。
