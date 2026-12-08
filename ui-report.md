# PDM 前端原型对齐交付报告（ui-report）

- 仓库：`pdm-platform`｜工作分支：`p1-frontend-prototype-alignment-12081710`｜目标分支：`main`
- 范围：仅前端原型对齐；`backend/`、`ai/`、`openapi.yaml` 0 改动。
- 视觉基准：`docs/prototypes/imageN.png` + `docs/prototypes/blueprints/` 十份蓝图。
- 设计口径：`docs/ui-spec.md` v1.1（顶部横向导航、设计令牌、四态、中文词表）。

## 1. 本轮实现摘要

| 类别 | 实现 |
|---|---|
| 应用壳 | 顶部 64px 横向导航：品牌「设备预测性维护」+ 首页 / 设备管理 / 检测预警 / 智能诊断 / 算法管理 / 知识库管理；删除左侧深色竖栏；用户菜单收纳审计/系统管理/退出 |
| 导航 | 一级 6 项固定；二级入口沿用既有 URL；`/algorithms` 为唯一新增页面；按权限过滤菜单与按钮 |
| 设计令牌 | `#f5f7fb` 页面背景、`#2563eb/#dc2626/#d97706/#16a34a` 语义色、字号 20/16/14/12、白卡圆角 12、边框 `#e8edf5` |
| 页面 | 总览三栏、告警 8 列、故障 9 列、隐患 8 列、监测设备树+卡片、设备树+7 列台账、健康诊断树+阈值线、问答两栏+推荐问题、知识库两栏、算法三 Tab |
| 文案 | 状态/等级/类型/来源全中文；业务页 0 处请求追踪号/去重键/模型版本等技术词 |
| 四态 | 列表/详情统一加载、空、错误、无权限；图表无数据「暂无历史数据」，不补假点/假线 |

## 2. 十页「原型区块 → 实现文件:行」对照

| 页面 | 原型区块 | 实现文件:行 | 关键交互 |
|---|---|---|---|
| 总览 | 原型区块：三栏栅格、设备运行情况、健康度统计、待处理预警、在线监测卡片、告警清单三 Tab+8 列、AI 问答面板 | `views/Dashboard.svelte:471` | 区块独立四态、告警行「去处理」、监测卡进详情、AI 问题带入问答 |
| 告警清单 | 原型区块：筛选卡（设备名称/状态/等级/时间）、8 列表格、等级/状态四色徽标、查看/处理、分页 | `views/Alarms.svelte:582` | 四值状态含两值置灰提示、行查看抽屉、处理确认、实时增量 |
| 故障清单 | 原型区块：5 项筛选、9 列表格、详情抽屉（来源/处理记录）、转工单 | `views/Faults.svelte:422` | 设备下拉、时间区间、状态机、转工单仅待处理可见 |
| 隐患清单 | 原型区块：4 项筛选、8 列表格、详情抽屉（描述/附件/处理记录）、转故障、状态三值 | `views/Hazards.svelte:286` | 状态三值、附件区、转故障入口、全中文 |
| 在线监测 | 原型区块：左侧设备树 220px、卡片网格、在线/告警双徽标、实物图位、健康度%、分页 | `views/Monitor.svelte:178` | 树筛选、卡片进详情、3s 刷新、离线原因 |
| 设备管理 | 原型区块：左侧设备树、工具条、7 列台账（缩略图/编号/名称/分类/状态/负责人/操作）、分页 | `views/EquipmentList.svelte:226` | 新增/导入/导出、组织与类型筛选、软删恢复、查看/编辑 |
| 健康诊断 | 原型区块：左侧设备树、健康总览、健康趋势 7/30/90 天+90/70/60 阈值线、扣分明细、诊断报告、反馈修正 | `views/EquipmentHealth.svelte:146` | 时间窗切换、趋势阈值线、报告三段、反馈缺口禁用说明 |
| 智能问答 | 原型区块：左会话列表 290px 独立滚动、消息状态徽标、引用区、复制/重生成/有用/无用、知识库下拉多选、推荐问题 | `views/QaChat.svelte:313` | 新建/切换会话、引用回原文、推荐问题填入、降级提示 |
| 知识库 | 原型区块：左库列表 260px、文档工具条、文档表格（标题/来源编号/更新时间/操作）、编辑弹窗、编号校验 | `views/Knowledge.svelte:299` | 库/文档两栏、KB 编号校验、增删改查、检索引用 |
| 算法管理 | 原型区块：三 Tab（阈值管理/健康评估/故障反馈优化）、四级上下限矩阵、即时校验、保存生效、只读权重、反馈记录 | `views/Algorithm.svelte:199` | 设备分类/测点切换、保存并生效、只读缺口说明 |

## 3. 页面清单与 API 对接

| 页面 | 路由 | 主要接口 |
|---|---|---|
| 登录 / SSO | `/login`、`/sso/callback` | `POST /auth/login`、`GET /auth/sso/authorize`、`POST /auth/sso/exchange` |
| 运行总览 | `/dashboard` | `GET /monitor/overview`、`GET /monitor/devices`、`GET /health/trend`、`GET /alarms`、`GET /stats/overview` |
| 告警清单 | `/alarms` | `GET /alarms`、`GET /alarms/{id}`、`POST /alarms/{id}/handle`、`POST /alarms/{id}/fault`、`GET /alarms/changes` |
| 故障清单 | `/faults`、`/faults/:id` | `GET/POST/PUT /faults*`、`POST /faults/{id}/close`、`POST /ai/diagnoses`、`POST /ai/advices` |
| 隐患清单 | `/hazards`、`/hazards/:id` | `GET/POST/PUT /hazards*`、`POST /hazards/{id}/close` |
| 在线监测 | `/monitor`、`/monitor/devices/:id` | `GET /monitor/overview`、`GET /monitor/devices*`、`GET /equipments/{id}/series` |
| 设备管理 | `/equipments`、`/equipments/:id`、`/equipments/new`、`/equipments/import` | `GET/POST/PUT/DELETE /equipments*`、`POST /equipments/import/*`、`GET /orgs/tree` |
| 参数/传感器/测点/阈值 | `/parameters`、`/sensors`、`/points`、`/points/:id/thresholds` | `GET/POST/PUT/DELETE /parameters*`、`/sensors*`、`/points*`、`GET/PUT /points/{id}/thresholds` |
| 健康诊断 | `/equipments/:id/health` | `GET /equipments/{id}/health`、`GET /equipments/{id}/health-history`、`GET /equipments/{id}/health-report`、`GET /archive` |
| 智能问答 | `/ai/qa` | `POST /ai/qa`、`GET/POST/DELETE /ai/qa/sessions*`、`POST /ai/qa/messages/{id}/feedback`、`POST /ai/qa/messages/{id}/regenerate` |
| 知识库 | `/knowledge` | `GET/POST/PUT/DELETE /knowledge-bases*`、`GET/POST/PUT/DELETE /knowledge-bases/{id}/documents*`、`POST /knowledge/search` |
| 算法管理 | `/algorithms?tab=threshold\|health\|feedback` | `GET /points`、`GET/PUT /points/{id}/thresholds`、`GET /faults`（只读反馈记录） |
| 审计/系统管理 | `/audits`、`/integration` | `GET /audits*`、`GET /integration/status`、`GET /integration/model/status` |

## 4. 组件与工具

- 应用壳：`components/AppShell.svelte`（顶部导航、权限过滤、用户菜单）。
- 设备树：`components/DeviceTree.svelte`（名称/编号筛选，监测/台账/健康三页复用）。
- 图表：`components/ChartPanel.svelte`、`TrendChart.svelte`、`Sparkline.svelte`；总览健康趋势叠加告警区间/阈值线，设备趋势叠加阈值参考线。
- 四态：`LoadingState`、`EmptyState`、`ErrorState`、`Forbidden`；按钮权限 `PermissionGate` + `can()`。
- 词表：`utils/labels.ts` 为状态/等级/类型/来源唯一中文来源；`utils/format.ts` 统一时间/数值/空值 `—`。
- 阈值校验：`utils/thresholds.ts` + `components/ThresholdEditor.svelte`，算法页与测点阈值页共用。

## 5. 自测命令与结果（真实执行）

```text
cd /workspace/pdm-platform/frontend && npm ci
  -> added 155 packages, 0 vulnerabilities

cd /workspace/pdm-platform/frontend && npm run build
  -> vite v6.4.6; 840 modules transformed; dist/index.html 生成; exit 0

cd /workspace/pdm-platform/frontend && npm test -- --run
  -> Test Files 30 passed | 2 skipped (32)
  -> Tests 150 passed | 7 skipped (157)
  -> exit 0
```

页面级 mock 流程（真实 HTTP + axios + Svelte 页面）：

```text
cd /workspace/pdm-platform/frontend
node scripts/flow-smoke.mjs
  -> 38 passed, 0 failed（主数据/导入/审计/导出）
node scripts/ui-flow-smoke.mjs
  -> 9 passed, 0 failed（总览 / 在线监测 / 告警三页流程）
npx vitest run src/test/pages-mock.test.ts src/test/pages-p1-mock.test.ts
  -> 告警列表→详情→处理、故障→转工单→关闭、知识库新建→检索等流程通过
```

关键组件测试覆盖：

- 登录表单：`src/test/Login.test.ts`（11 例，含本地校验、401、SSO、应急登录）。
- 权限隐藏：`src/test/PermissionGate.test.ts`（6 例）、`AppAccess.test.ts`（6 例）。
- 401 跳转：`src/test/api-client.test.ts`、`AppAccess.test.ts`「API 返回 401 → 清 token 并跳 /login」。
- 列表渲染：`EquipmentList.test.ts`、`Alarms.test.ts`、`Monitor.test.ts`。
- 趋势图空态：`TrendChart.test.ts`、`ui-states.test.ts`、`Dashboard.test.ts`「暂无历史数据」。
- 算法管理：`Algorithm.test.ts`（3 例：四级阈值保存、健康评估只读、只读角色隐藏保存）。

静态门禁（`delivery.yaml` 前端对齐项）：

```text
uiTopNav PASS（无 aside，6 个一级项）
uiTokens PASS（#2563eb/#dc2626/#d97706/#16a34a/#f5f7fb + 四档字号）
uiNoTech PASS（业务页 0 requestId/dedupKey/modelVersion/版本链/owner）
uiRoutes PASS（现有 URL + /algorithms + /equipments/:id/health）
uiNoStage PASS / uiNoMock PASS
scripts/ui-check.sh --only u01/u02/u03/u07/u08/u10/u11 PASS
```

## 6. 截图

- 目录：`artifacts/ui/after/`
- 页面：`dashboard alarms faults hazards monitor equipments health qa knowledge algorithm` 各 1 张 PNG。
- `index.json` 记录 `codeCommit=当前 HEAD`、`codeBranch` 与采集时间。

## 7. 已知限制（后端缺口，不伪造）

| 编号 | 缺口 | 前端处理 |
|---|---|---|
| OPEN-P1-03 | 告警状态后端仅 OPEN/HANDLED，无观察中/已忽略 | 筛选项保留但置灰「暂不支持」，不伪造数据 |
| OPEN-P1-05 | 多套阈值工况方案未建模 | 算法页只维护默认方案，特殊工况选项禁用并说明 |
| OPEN-P1-06 | 健康权重在线配置、故障反馈提交无接口 | 只读展示固定规则；保存/标记/反馈按钮禁用并说明「由平台统一维护」 |
| OPEN-P1-07 | 无设备实物图资产 | 统一设备类型图标占位，不引入外链、不破图 |
| — | 故障/隐患「上报人」字段后端未返回 | 筛选输入禁用并说明，列表显示 `—` |
| OPEN-P1-09 | 本轮未重跑真实 MySQL/Redis/AI 栈 | 以 mock API + 单测覆盖；真实栈动线留给验收节点 |

## 8. 单轮 diff 说明

本轮是十页蓝图的首次整体对齐，改动集中在应用壳与十页视图：

- 43 个已跟踪文件 + 3 个新增文件（`views/Algorithm.svelte`、`components/DeviceTree.svelte`、`test/Algorithm.test.ts`），约 +2400 行。
- 其中 14 个视图/组件仅删除错误提示中的请求追踪号（单文件 2–8 行），属于 V4 强制项，无法合并到其他文件。
- 新增实现文件仅 2 个：算法页与可复用设备树，未新建同义页面或重复组件。
- 未包含无关的整文件格式化/重构；`backend/`、`ai/`、`openapi.yaml` 无改动。

## 9. 边界自查

```text
git status --porcelain backend ai  -> 空
git diff --stat -- backend ai      -> 空
```

未改 `backend/`、`ai/`、`openapi.yaml`；未 push、未合并；端口/代理仍从 `vite.config.ts` 环境变量读取（`PDM_FRONTEND_DEV_PORT`、`PDM_FRONTEND_PORT`、`PDM_API_PROXY`）。
