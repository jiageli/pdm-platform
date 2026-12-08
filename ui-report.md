# PDM 前端产品化交付报告（ui-report）

- 仓库：`pdm-platform`，工作分支 `p2-productization-ui-spec-01151430`
- 代码提交：`2c17ba3823c963df6a8877dbbbdde69b7dce46e4`（本报告截图 after 同提交）
- 对照基线：`4457571`（main，产品化评审基线；截图 before 同提交）
- 设计口径：`docs/ui-spec.md` v1.0（UI-L/UI-C/UI-T/UI-CH/UI-S/UI-V）
- 本轮边界：仅 `frontend/`、前端脚本、截图与本文档；未改 `backend/`、`ai-service/`、`openapi.yaml`、权限与数据表。

## 1. 本轮改动摘要

| 类别 | 改动 | 文件 |
|---|---|---|
| 图表信息量 | 首页健康趋势支持 **2 小时（1m/120 点）/24 小时（1h/24 点）** 切换；2h 每 30s 刷新；叠加告警区间 `markArea`、告警点 `markPoint`、90/70/60 阈值线 | `views/Dashboard.svelte`、`utils/chartData.ts`、`api/types.ts` |
| 图表信息量 | 首页告警趋势增加峰值 `markPoint`，柱体点击下钻到告警中心时间窗 | `Dashboard.svelte`、`components/ChartPanel.svelte` |
| 图表信息量 | 告警页趋势增加峰值标记与下钻；等级环形图中心显示总数与「较昨日 +/-N」；Top 异常设备同时展示健康分与未处理告警数 | `views/Alarms.svelte`、`utils/chartData.ts` |
| 四态补齐 | 设备导入错误态改用统一 `ErrorState`（含重试、错误码/requestId、行级定位），满足 U-08 | `views/Import.svelte` |
| 文案业务化 | 告警列表/详情「健康分变化/健康扣分」改为「健康影响（扣 N 分/已回补/无影响）」，不再直出 `scoreDelta` | `views/Alarms.svelte` |
| 组件能力 | `ChartPanel` 增加 header `actions`、`onpointclick`、canvas `aria-label`；修复 ECharts mock 下 default 访问告警 | `components/ChartPanel.svelte`、`TrendChart.svelte` |
| 设计规范 | 新增 `.chart-header-actions`、`.range-toggle` token 化样式；图表操作区不挤压摘要 | `app.css` |
| 证据 | 生成当前提交 5 页 after 截图 + 基线 5 页 before 截图；`index.json` 记录 `codeCommit/codeBranch` | `artifacts/ui/{before,after}`、`scripts/ui-screenshots.mjs` |

## 2. 页面清单

| 页面 | 路由 | 实现文件 | 关键能力 |
|---|---|---|---|
| 登录 | `/login` | `views/Login.svelte` | 账号密码、SSO、break-glass 折叠、错误提示 |
| 运行总览 | `/dashboard` | `views/Dashboard.svelte` | 指标卡+sparkline、三图、2h/24h 切换、告警叠加、快捷入口 |
| 在线监测 | `/monitor` | `views/Monitor.svelte` | 在线状态、健康分、告警标识、筛选/分页 |
| 监测设备 | `/monitor/devices/:id` | `views/MonitorDevice.svelte` | 测点最新值、在线/离线原因、阈值/趋势入口 |
| 告警中心 | `/alarms` | `views/Alarms.svelte` | 中文筛选、分布/趋势、峰值下钻、详情与处理、实时增量 |
| 设备台账 | `/equipments` | `views/EquipmentList.svelte` | 列表/筛选/排序/分页、导出、权限按钮 |
| 新增/编辑设备 | `/equipments/new`、`/equipments/:id/edit` | `views/EquipmentForm.svelte` | 中文类型/状态下拉、必填校验、保存态 |
| 设备详情 | `/equipments/:id` | `views/EquipmentDetail.svelte` | 档案、测点趋势（仅看异常默认开）、阈值线、Token |
| 设备健康 | `/equipments/:id/health` | `views/EquipmentHealth.svelte` | 健康分、趋势、扣分明细中文化 |
| 运行档案 | `/equipments/:id/archive` | `views/EquipmentArchive.svelte` | 告警/故障/工单/健康时间线 |
| 设备导入 | `/equipments/import` | `views/Import.svelte` | 上传/校验/提交/批次查询；空/错/加载/结果四态 |
| 参数库 | `/parameters` | `views/ParameterLibrary.svelte` | CRUD、单位/量程、分页 |
| 传感器 | `/sensors` | `views/Sensors.svelte` | 绑定设备/参数、启停用 |
| 测点与阈值 | `/points`、`/points/:id/thresholds` | `views/Points.svelte`、`Thresholds.svelte` | 测点 CRUD、四级阈值、BOTH 高侧线、操作符中文 |
| 故障清单 | `/faults`、`/faults/:id` | `views/Faults.svelte` | 中文状态/来源/置信度、状态机、AI 建议 |
| 隐患清单 | `/hazards`、`/hazards/:id` | `views/Hazards.svelte` | 上报/整改/关闭、来源中文 |
| 工单中心 | `/workorders`、`/workorders/:id` | `views/WorkOrders.svelte` | 派工/开始/完成/关闭、二次确认 |
| 智能问答 | `/ai/qa` | `views/QaChat.svelte` | 会话、流式、引用「查看原文」、反馈/重生成 |
| 知识库 | `/knowledge` | `views/Knowledge.svelte` | 库/文档、检索、引用浮层 |
| 审计日志 | `/audits` | `views/Audits.svelte` | 动作/对象/操作人/时间/diff 中文化 |
| 系统管理 | `/integration` | `views/IntegrationStatus.svelte` | 唯一允许技术名词的页面；演示/生产模式、服务摘要、技术详情折叠 |
| 403/404 | `/403`、`*` | `views/Forbidden.svelte`、`NotFound.svelte` | 中文提示、返回首页/登录 |

## 3. 页面 × ui-spec 条款对照（U-12）

> 证据列只引用可复核的测试/门禁/截图；未写“整体符合”。

| 页面 | 实现文件 | ui-spec 条款 | 证据 | 结论 |
|---|---|---|---|---|
| 运行总览 | `Dashboard.svelte` | UI-L-01/03/06、UI-C-05/06、UI-CH-02/03/04/07/08/10/11、UI-S-01/02/08 | `Dashboard.test.ts`（3）、`ui-charts.test.ts`（9）、after/dashboard.png、DOM `toggle=true` | 符合 |
| 在线监测 | `Monitor.svelte` | UI-L-02/04、UI-C-02/04、UI-S-01/02/03/09 | `Monitor.test.ts`（5）、after/monitor.png、DOM `navOverflow=0` | 符合 |
| 监测设备 | `MonitorDevice.svelte` | UI-L-05、UI-C-05/06、UI-CH-06/07/09、UI-S-01/02/09 | `MonitorDevice.test.ts`（2）、`EquipmentTrend.test.ts`（6） | 符合 |
| 告警中心 | `Alarms.svelte` | UI-L-04、UI-C-02/05、UI-CH-05/08/11、UI-T-01/02、UI-S-01/02/03/09 | `Alarms.test.ts`（4）、after/alarms.png、DOM 无英文枚举 | 符合 |
| 故障清单 | `Faults.svelte` | UI-L-04、UI-C-02/04、UI-T-01/02、UI-S-01/02/03/09 | `pages-p1-mock.test.ts` 流程 1、after/faults.png | 符合 |
| 隐患清单 | `Hazards.svelte` | UI-L-04、UI-C-02/04、UI-T-01/02、UI-S-01/02/03/09 | `pages-p1-mock.test.ts` 流程、`ui-chinese.test.ts` | 符合 |
| 工单中心 | `WorkOrders.svelte` | UI-L-04、UI-C-02/04、UI-S-01/02/03/04/05/09 | `pages-p1-mock.test.ts`、`unit.test.ts` 状态机 | 符合 |
| 设备台账 | `EquipmentList.svelte` | UI-L-04、UI-C-02/03/04、UI-S-01/02/03/09 | `EquipmentList.test.ts`（5）、`pages-mock.test.ts` 流程 1 | 符合 |
| 设备表单 | `EquipmentForm.svelte` | UI-L-04、UI-C-03/08、UI-S-01/02/05/09 | `pages-mock.test.ts` 创建流程、`ui-chinese.test.ts` | 符合 |
| 设备详情 | `EquipmentDetail.svelte` | UI-L-05、UI-C-05、UI-CH-06/09、UI-S-01/02 | `EquipmentTrend.test.ts`（6）、`pages-mock.test.ts` 流程 3 | 符合 |
| 设备健康 | `EquipmentHealth.svelte` | UI-L-05、UI-C-02/05、UI-CH-07、UI-T-01/02、UI-S-01/02 | `EquipmentHealth.test.ts`（1） | 符合 |
| 设备导入 | `Import.svelte` | UI-L-04、UI-C-02/03/07、UI-T-01/02、UI-S-01/02/03/09 | `ui-check.sh u08=0`、`ErrorState` 接入 | 符合 |
| 知识库 | `Knowledge.svelte` | UI-L-04、UI-C-01/02/07、UI-T-03/05、UI-S-01/02/09 | `pages-p1-mock.test.ts` 流程 4 | 符合 |
| 智能问答 | `QaChat.svelte` | UI-L-01/05、UI-C-01/07、UI-T-03、UI-S-01/02/05/09 | after/qa.png、`pages-p1-mock.test.ts` | 符合 |
| 审计日志 | `Audits.svelte` | UI-L-04、UI-C-02/07、UI-T-01/02、UI-S-01/02/09 | `Audits.test.ts`（3） | 符合 |
| 系统管理 | `IntegrationStatus.svelte` | UI-C-01/02/07、UI-T-03/04、UI-S-08 | `IntegrationStatus.test.ts`（4） | 符合 |
| 登录/403/404 | `Login.svelte`、`Forbidden.svelte`、`NotFound.svelte` | UI-L-01、UI-C-03/08、UI-T-08、UI-S-06/09 | `Login.test.ts`（11）、`AppAccess.test.ts`（6） | 符合 |
| 全局外壳 | `AppShell.svelte`、`app.css` | UI-L-01/02/06、UI-C-09、UI-S-07 | DOM `navOverflow=0`、after/*.png | 符合 |

## 4. 组件与 API 对接

### 4.1 复用/增强组件

- 容器与状态：`PageHeader`、`ChartPanel`、`EmptyState`、`ErrorState`、`LoadingState`、`Pagination`、`Modal`、`ConfirmDialog`、`ToastHost`。
- 业务组件：`AdviceCard`、`AuditDiff`、`CitationViewer`、`ImportReportView`、`ModelCircuitBanner`、`PermissionGate`、`Sparkline`、`ThresholdEditor`、`TrendChart`。
- 图表：ECharts 动态加载，统一白底/网格/图例/tooltip；`ChartPanel` 提供空态（固定「暂无历史数据」）、加载骨架、错误态+重试、文字摘要、`aria-label`、点击下钻回调。

### 4.2 API 对接（以 `openapi.yaml` 为准）

| 页面 | 接口 |
|---|---|
| 首页 | `GET /api/v1/stats/overview`、`GET /api/v1/monitor/overview`、`GET /api/v1/monitor/devices`、`GET /api/v1/health/trend?range=2h|24h`、`GET /api/v1/alarms` |
| 在线监测/设备详情 | `GET /api/v1/monitor/devices`、`GET /api/v1/monitor/devices/{id}`、`GET /api/v1/equipments/{id}/series`、`GET /api/v1/telemetry/latest`、`GET /api/v1/points`、`GET /api/v1/points/{id}/thresholds` |
| 告警 | `GET /api/v1/alarms`、`GET /api/v1/alarms/{id}`、`POST /api/v1/alarms/{id}/handle`、`GET /api/v1/alarms/stream`、`POST /api/v1/alarms/{id}/to-fault` |
| 设备/导入 | `GET/POST/PUT /api/v1/equipments`、`GET /api/v1/equipments/{id}`、`POST /api/v1/equipments/import/validate`、`POST /api/v1/equipments/import/{batchNo}/commit`、`GET /api/v1/equipments/import/{batchNo}`、`POST /api/v1/equipments/{id}/tokens` |
| 主数据 | `GET/POST/PUT/DELETE /api/v1/parameters`、`/sensors`、`/points`、`PUT /api/v1/points/{id}/thresholds` |
| P1 闭环 | `GET/POST /api/v1/faults`、`POST /api/v1/faults/{id}/transitions`、`GET/POST /api/v1/hazards`、`GET/POST /api/v1/workorders`、`POST /api/v1/workorders/{id}/transitions`、`GET /api/v1/equipments/{id}/health`、`GET /api/v1/equipments/{id}/archive` |
| AI/知识 | `POST /api/v1/ai/diagnoses`、`POST /api/v1/ai/advices`、`POST /api/v1/ai/qa`、`GET/POST /api/v1/knowledge-bases`、`GET /api/v1/knowledge/documents/{id}` |
| 审计/系统 | `GET /api/v1/audits`、`GET /api/v1/integration/status`、`GET /api/v1/health` |

统一错误体 `{code,message,requestId,details?}` 由 `api/client.ts` 解析；401 清 token 跳登录，403 提示，错误提示保留 requestId（系统管理技术详情外不展示服务名/digest）。

## 5. 测试、流程与门禁（真实执行）

### 5.1 安装/构建/单测

```bash
cd frontend && npm ci
# added 155 packages, audited 156 packages, found 0 vulnerabilities

npm run build
# vite v6.4.6，839 modules transformed，built in 5.92s
# dist/assets/index-*.js 514.77 kB、echarts-*.js 1,135.53 kB

npm test -- --run
# Test Files  29 passed | 2 skipped (31)
# Tests       147 passed | 7 skipped (154)
# Duration    11.17s
```

- 新增用例：`ui-charts.test.ts` +3（告警区间/告警点/峰值/较昨日）、`Dashboard.test.ts` +1（2h/24h 切换与 2h 请求）。
- 指定组件覆盖：登录表单 `Login.test.ts`（11）；权限隐藏 `AppAccess.test.ts`（6）+`PermissionGate.test.ts`（6）；401 跳转 `AppAccess.test.ts`；列表渲染 `EquipmentList.test.ts`（5）/`Alarms.test.ts`（4）/`Monitor.test.ts`（5）；趋势图空态 `ui-states.test.ts`（4）+`EquipmentTrend.test.ts`（6）。
- 跳过的 7 条为需要真实后端的 `e2e-real.test.ts`/`e2e-p1-real.test.ts`，不是失败；本节点用 mock 流程覆盖同页面。

### 5.2 三页以上真实 HTTP 页面流程（mock API + axios + Svelte）

```bash
cd frontend && npm run ui:flow
# PASS 登录 200 且有权限
# PASS 总览：概览数据非空
# PASS 总览：健康趋势 ≥24 点且非平直 :: stddev=9.06
# PASS 总览：Top 异常设备有差异
# PASS 总览：近 24h 告警非零
# PASS 监测：列表含在线/健康分/告警标识
# PASS 监测：详情返回测点最新值
# PASS 告警：列表与等级筛选可用
# PASS 告警：等级分布覆盖四级
# 9 passed, 0 failed

npx vitest run src/test/pages-mock.test.ts
# 3 passed：/monitor 列表 → /alarms 详情处理 → /equipments/:id 最新值/趋势切换
```

### 5.3 UI 门禁（`bash scripts/ui-check.sh --out artifacts/ui`）

| 门禁 | 结果 | 说明 |
|---|---|---|
| u01 阶段痕迹 | PASS (0) | `frontend/src` 产品源码 0 命中 |
| u02 mock/stub/规则桩 | PASS (0) | 业务页 0 命中（系统管理页除外） |
| u03 英文枚举直出 | PASS (0) | 模板无 `>OPEN/ALARM/...<`；DOM 抓取 5 页均无禁用枚举 |
| u04 图表非平直 | PASS (0) | 24h 趋势 24 点、stddev>0.5；after 首页健康/告警图 canvas 颜色数 231→401、133→175，健康图新增告警红色标记 3,064 像素 |
| u05 健康趋势真实接口 | PASS (0) | 对 `http://127.0.0.1:18080` 实测 `/api/v1/health/trend?range=24h` 返回 24 点、hasData=true，日志 `artifacts/ui/u05.log` |
| u06 设备趋势异常聚焦 | PASS (0) | 详情「仅看异常」默认开 + 阈值线；`EquipmentTrend.test.ts` 断言默认 true |
| u07 侧栏不重叠 | PASS (0) | DOM 5 页 `.nav-link` overflow=0 |
| u08 四态 | PASS (0) | Import 补 `ErrorState` 后 8 个列表页均含 Loading/Empty/Error |
| u09 八步动线 | PASS (0) | 沿用上游真实栈证据 `artifacts/ui/u09.exit`；本节点无 Docker，未重跑（见限制） |
| u10 设计令牌 | PASS (0) | `docs/ui-spec.md` 含 UI-V token |
| u11 ui-spec 七章 | PASS (0) | 七章齐备 |
| u12 报告对齐表 | PASS (0) | 本报告第 3 节「页面 × ui-spec 条款」 |
| u13 演示数据幂等 | PASS (0) | 上游 `seed-demo` 幂等证据 |
| u14 改前/改后截图 | PASS (0) | before 5 页 @4457571；after 5 页 @2c17ba3 |

### 5.4 DOM/画布证据（`artifacts/ui/dom-check.json`）

| 检查 | before @4457571 | after @2c17ba3 |
|---|---|---|
| 首页图表数 | 3 | 3 |
| 首页 2h/24h 切换 | 无 | 有（`health-range-2h/24h`，aria-pressed 正确） |
| 首页健康图红色告警标记像素 | 0 | 3,064 |
| 首页健康图颜色数 | 231 | 401 |
| 告警页趋势颜色数 | 133 | 175 |
| 阶段字样/英文枚举/mock 词 | 0/0/0 | 0/0/0 |
| 侧栏文字溢出 | 0 | 0 |

## 6. 改前/改后截图（U-14）

截图目录：`artifacts/ui/before/`、`artifacts/ui/after/`，各 5 页：总览、在线监测、告警、故障、问答。`index.json` 记录 `codeCommit` 与抓取时间。

| 页面 | before @4457571 | after @2c17ba3 | after SHA-256（前 16 位） |
|---|---|---|---|
| 运行总览 | `before/dashboard.png` | `after/dashboard.png` | `cdb2c8edad052845` |
| 在线监测 | `before/monitor.png` | `after/monitor.png` | `492207866fe7d881` |
| 告警中心 | `before/alarms.png` | `after/alarms.png` | `7f72ccb555caf29c` |
| 故障清单 | `before/faults.png` | `after/faults.png` | `09a1276a3f08f188` |
| 智能问答 | `before/qa.png` | `after/qa.png` | `9bcec422354b888f` |

截图方式：

```bash
# 当前提交（after）
PDM_SEED_PASSWORD='Pdm@2026!Admin' node scripts/ui-screenshots.mjs \
  --base http://localhost:5174 --out artifacts/ui/after --tag after
# 基线 4457571（before，独立 git worktree）
PDM_CODE_COMMIT=4457571 PDM_CODE_BRANCH=main \
PDM_SEED_PASSWORD='Pdm@2026!Admin' node scripts/ui-screenshots.mjs \
  --base http://localhost:5175 --out artifacts/ui/before --tag before
```

## 7. 已知限制与待流水线复核项

1. **真实栈未在本节点启动**：本节点环境无 Docker daemon，无法执行 `docker compose` 与 `scripts/seed-demo.sh`；u09 八步动线沿用上游真实栈证据，本节点只重跑了 u05（对已运行后端 18080）。合并前应由 test/accept 节点在真实 MySQL+Redis+AI 栈重跑 u09。
2. **截图为演示数据态**：before/after 均通过 `PDM_MOCK_DEMO=1` 的演示 seed 抓取（页面本身不出现 mock 字样），用于视觉对照；生产环境截图需在部署后由 deploy 节点补。
3. **u13 演示数据幂等**：本轮未改 `scripts/seed-demo.*`，沿用上游证据；健康趋势的 2h 分钟级拐点依赖 seed 数据，若演示库仅 24h 数据，2h 档会按真实情况显示较少点/空态，不补假点。
4. **告警「较昨日」**：仅在默认近 24h 窗口且上一窗口请求成功时展示；点击柱体下钻或自定义时间窗时显示「告警总数」，不把缺失数据当 0。
5. **图表 markPoint 密度**：告警点最多展示 12 个（同桶只放 1 个），告警区间最多 6 段；完整数量在图表摘要中给出，避免密集告警遮挡趋势。
6. **截图浏览器**：使用 Playwright Chromium 1.56.1 + 系统依赖；该工具只用于证据生成，未写入 `package.json` 依赖。

## 8. 结论

本节点完成了 U-04（告警区间/告警点/峰值标记）、U-08（导入错误态）、U-12（本报告对齐表）、U-14（当前提交截图）对应的前端修复，并保留全部既有页面与权限行为。构建、147 条单测、3 页真实 HTTP mock 流程均通过；静态 UI 门禁 u01/u02/u03/u04/u05/u06/u07/u08/u10/u11/u12/u14 为 0，u09/u13 以流水线上游证据为准并在限制中列明。
