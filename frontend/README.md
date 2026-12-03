# PDM 前端（P0-A）

Svelte 5 + TypeScript + Vite + Axios + ECharts，测试使用 Vitest + `@testing-library/svelte`（jsdom）。
本目录只实现 P0-A「基座与主数据」范围；时序、告警、健康度、AI 与知识库页面在后续阶段接入。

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
npm run check:seed   # 校验 mock 的组织树/闭包/账号与 backend/internal/store/seed.go 完全一致
npm run smoke        # 本地 mock API 级流程自检（21 项，不作为真实后端 E2E 证据）
```

真实后端 E2E 必须显式提供地址与种子密码；未设置 `PDM_E2E_BASE_URL` 时该用例 skip：

```bash
PDM_E2E_BASE_URL=http://127.0.0.1:18080 \
PDM_SEED_PASSWORD='<PDM_SEED_PASSWORD>' \
npm run test:e2e
```

E2E 覆盖：登录 → 设备列表 → 无效 token 401 跳登录 → mgr-a 跨组织详情 403（含 requestId）。
mock 仅用于 UI 单测/本地联调，初始主数据为空；账号 `admin`、`mgr-a`、`mgr-b`、`operator`、`maint`、`viewer`，密码任意 ≥8 位（仅 mock）。

## 目录

```text
src/
  api/          axios 客户端、统一错误、按 openapi 分域的 API 模块与类型
  stores/       auth（JWT/me/权限/菜单）、notifications
  router/       轻量 history 路由、匹配、权限守卫、401 跳转
  views/        登录、总览、设备列表/详情/编辑/导入、参数、传感器、测点、阈值、审计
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

- P0-A 不接 1Hz 时序：TrendChart/健康度图为空态容器，阈值线配置已传入 ECharts 但无数据时不初始化图表。
- SSO 仅 mock adapter；真实 IdP 在 P2 接入。
- 前端未调用批量新增 `/equipments/batch`（API 客户端已就绪，P0-A UI 以 zip 导入为主）。
- 导出/模板下载依赖浏览器 Blob 下载能力；jsdom 测试不校验真实文件落盘。
- P0-A 不下发 `/orgs` 菜单/路由；组织树只供电设备表单下拉，避免与后端菜单漂移。
- 真实后端 E2E 依赖显式 `PDM_E2E_BASE_URL` 与 `PDM_SEED_PASSWORD`；CI 未提供服务时按 A-23 规则 skip。
