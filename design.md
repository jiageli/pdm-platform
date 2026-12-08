# P1 前端原型对齐 — 技术设计（仅前端）

> 阶段：P1（匹配依据见 `requirement.md` 首段）｜平台工作项：`issue-1796721057939363033`｜视觉基准：`docs/prototypes/imageN.png` + 十份蓝图。
> 边界：只改 `frontend/`、`docs/ui-spec.md`、`ui-report.md`、`artifacts/`；`backend/`（Go Kratos + GORM + MySQL 8 + Redis 7）、`ai/`（FastAPI）冻结，不新增表/迁移/接口语义。

## 1. 架构与边界

```text
浏览器（桌面 ≥1280px）
  └─ Svelte 5 + TS + Vite + ECharts 前端（nginx 容器 :80，对外 :30030）
       ├─ REST /api/v1/*（Bearer JWT，统一 client.ts 注入/401 跳登录/错误归一）
       └─ SSE /api/v1/alarms/stream（fetch + ReadableStream，断线游标续传）
            ▼
       backend :8080（Kratos/GORM）── MySQL 8 业务库 + Redis 7 缓存/去重
            └─ ai :8090（FastAPI，机理优先/失败降级，前端只展示降级态）
```

- 本轮是**表现层重构**：路由语义、权限码、API 契约、数据模型不变；只替换应用壳与十页视图的组织方式。
- 不允许前端直接连库/直连 AI；所有数据经 `frontend/src/api/*`。
- 不允许在前端计算健康分/告警等级等业务判定；只做展示映射与排序。

## 2. 前端模块划分

| 模块 | 文件 | 职责 | 本轮动作 |
|---|---|---|---|
| 应用壳 | `components/AppShell.svelte` | 品牌、顶部导航、用户菜单、内容容器 | 由左侧栏改顶部导航；保留权限过滤与 `activePath` |
| 导航配置 | `utils/navigation.ts` | 6 个一级项 + 二级项 + 权限码 | 新增/重排；URL 不变 |
| 路由 | `router/index.ts` | 路径匹配、权限判定、403/404 | 仅新增 `/algorithms`；其余不动 |
| 总览 | `views/Dashboard.svelte` | 三栏、仪表、环形、预警、监测卡、告警表、AI 面板 | 按蓝图重排区块 |
| 告警 | `views/Alarms.svelte` | 筛选、8 列表格、详情抽屉、处理 | 对齐列序/四色徽标/分页 |
| 故障 | `views/Faults.svelte`、`FaultDetailDrawer.svelte` | 5 筛选、9 列、详情抽屉、转工单 | 对齐抽屉分区 |
| 隐患 | `views/Hazards.svelte` | 4 筛选、8 列、抽屉、转故障 | 状态三值 |
| 监测 | `views/Monitor.svelte`、`MonitorDevice.svelte` | 设备树、卡片网格、测点/趋势/告警抽屉 | 左树+卡片+阈值线 |
| 设备 | `views/EquipmentList.svelte`、`EquipmentDetail.svelte`、`EquipmentForm.svelte` | 台账 7 列、详情 8 分区、表单 | 设备树+分区 |
| 健康 | `views/EquipmentHealth.svelte` | 总览、趋势、扣分明细、报告、反馈 | 时间窗 7/30/90 天 |
| 问答 | `views/QaChat.svelte` | 会话列表、消息、引用、反馈 | 两栏独立滚动 |
| 知识库 | `views/Knowledge.svelte` | 库列表、文档表格、编辑弹窗 | 两栏+编号校验 |
| 算法 | `views/Algorithm.svelte`（新增） | 三 Tab：阈值/健康评估/故障反馈 | 新页面，阈值复用现有接口 |
| 通用组件 | `PageHeader/ChartPanel/EmptyState/ErrorState/LoadingState/PermissionGate/ConfirmDialog/ToastHost/Pagination` | 页头、图表框、四态、权限、确认、提示、分页 | 复用，不重写 |
| 标签 | `utils/labels.ts` | 中文词表唯一来源 | 补告警/故障/隐患/工单状态词组 |
| 令牌 | `app.css` | 颜色/字号/间距/圆角 | 增加顶部导航与三栏令牌，删除侧栏令牌 |

## 3. 全局布局与导航（FR-U01）

- 顶栏高 64px，白底，底部 1px `#e8edf5`；品牌区宽 220px；导航项高 40px、间距 4px、当前项蓝色下划线 2px。
- 一级项固定 6 个：首页 `/dashboard`；设备管理▾；检测预警▾；智能诊断▾；算法管理▾；知识库管理 `/knowledge`。
- 下拉用 `details/summary` 或 button+menu（键盘 Enter/Space/Esc 可用），点击外部关闭；移动端不承诺，窄于 1280px 横向滚动。
- 二级项与现有 URL 一一对应：设备管理→`/equipments`、`/parameters`、`/sensors`、`/points`、`/equipments/import`；检测预警→`/monitor`、`/alarms`、`/faults`、`/hazards`、`/workorders`；智能诊断→`/equipments/:id/health`、`/ai/qa`、`/equipments/:id/archive`；算法管理→`/algorithms?tab=threshold|health|feedback`；知识库管理→`/knowledge`。
- 用户菜单放「审计日志 `/audits`」「系统管理 `/integration`」「退出登录」；`/integration` 仍只对 `integration:read` 可见。
- 内容区：`max-width:1440px; margin:0 auto; padding:24px`；页面背景 `#f5f7fb`；卡片 `border-radius:12px; border:1px solid #e8edf5; background:#fff`。
- 令牌：`--color-primary:#2563eb`、`--color-danger:#dc2626`、`--color-warning:#d97706`、`--color-success:#16a34a`、`--color-neutral:#64748b`、`--color-bg:#f5f7fb`、`--font-size-lg:20px`、`--font-size-md:16px`、`--font-size-sm:14px`、`--font-size-xs:12px`；间距 4/8/12/16/24/32。
- 删除 `--sidebar-width` 及 `.sidebar/.nav-section-label/.brand-sub` 等侧栏样式；`.app-shell` 改纵向 flex，`main` 滚动。

## 4. 页面级设计

### 4.1 总览 `/dashboard`（FR-U02）

- 栅格：`grid-template-columns:1.05fr 1.55fr 0.9fr; gap:16px`；左栏=设备运行情况+待处理预警；中栏=健康度统计+在线监测+告警清单；右栏=AI 问答常驻。
- 组件：半圆仪表（ECharts gauge 或 CSS 半圆）、健康 2×2 数字块+环形图、预警行（徽标+设备·描述+时间+去处理）、横向设备卡（图标/双徽标/健康度%）、告警三 Tab+8 列表格+分页、AI 推荐问题 3 条+输入框。
- 交互：卡片/行点击进对应详情；「查看更多」进 `/monitor`；Tab 切换数据源；分页 20 条/页；AI 发送后展示回答并保留来源。
- 四态：每区块独立加载/空/错误；图空显示「暂无历史数据」；无 `stats:read` 不渲染整页。
- 权限：`stats:read`；AI 面板额外要求 `ai:ask`，无权限隐藏面板不占位。

### 4.2 告警清单 `/alarms`（FR-U03）

- 栅格：单列；筛选卡（4 字段+查询/重置）→表格卡（8 列）→右对齐分页。
- 列序：负责人｜设备分类｜设备名称｜告警名称｜告警等级｜告警时间｜处理状态｜操作（查看/处理）。
- 交互：筛选提交重置 page=1；等级/状态四色徽标；行「查看」开抽屉，「处理」开确认（备注选填）；处理后刷新列表与健康影响；10s 轮询/Sse 增量按 `dedupKey` 去重（不在 UI 展示）。
- 四态：加载骨架 5 行；空「暂无告警」+「调整筛选」；错误「加载失败，请重试」；无 `alarm:read` 跳 403；无 `alarm:handle` 隐藏「处理」。
- 缺口：观察中/已忽略无后端枚举，筛选置灰并提示（OPEN-P1-03）。

### 4.3 故障清单 `/faults`（FR-U04）

- 栅格：单列；筛选卡（设备/状态/上报人/时间/查询重置）→9 列表格→分页。
- 列序：上报人｜设备分类｜设备名称｜故障类型｜故障描述｜故障来源｜故障等级｜上报时间｜操作。
- 交互：行点击开右侧抽屉（基础信息+描述+来源+处理时间轴）；「转工单」仅待处理可见，二次确认后跳工单详情；状态按「观察中/待处理/处理中/已关闭/已忽略」词组筛选。
- 四态：同上；无 `fault:write` 不渲染转工单/关闭按钮。
- 权限：`fault:read`；写操作 `fault:write`。

### 4.4 隐患清单 `/hazards`（FR-U05）

- 栅格：单列；筛选（设备/状态三值/上报人/时间）→8 列表格→分页。
- 列序：上报人｜设备分类｜设备名称｜隐患类型｜隐患描述｜隐患等级｜上报时间｜操作。
- 交互：抽屉展示描述+附件+处理记录；「转故障」二次确认后调用故障创建/隐患关闭；状态映射 OPEN→待处理、HANDLING→处理中、CLOSED→已处理，IGNORED 仅展示。
- 四态/权限：同故障页；`hazard:write` 控制写按钮。

### 4.5 在线监测 `/monitor`、`/monitor/devices/:id`（FR-U06）

- 栅格：左设备树 220px（可折叠）+右内容；卡片 `repeat(auto-fill,minmax(300px,1fr)); gap:14px`；详情两栏（主 2/3 图表、侧 1/3 摘要）。
- 组件：树（组织/设备，选中高亮）、筛选（运行状态/健康状态/查询/重置/导出）、设备卡（名称+型号、生产运行/停机+告警图标、实物图位、健康度%）、测点表（名称/参数/当前值/阈值/告警图标）、参数 Tab、趋势图（阈值线+告警区间底色）、告警抽屉三段（预警/趋势/建议）。
- 交互：卡片进详情；告警图标开抽屉；参数 Tab 切序列；时间窗 1h/24h/7d；分页/总数显示；「仅看异常」默认开。
- 四态：树空、卡片空、测点空、图空分别文案；设备 404 显示「设备不存在或已删除」；无 `monitor:read` 403。
- 实物图缺口：统一设备类型图标占位（OPEN-P1-07）。

### 4.6 设备管理 `/equipments`、`/equipments/:id`（FR-U07）

- 台账栅格：左树 220px+右列表；工具条「新增/导入/导出/查询/重置」；7 列表格（缩略图/编号/名称/分类/使用状态/负责人/操作）+分页 20。
- 详情 8 分区：头部（图/名/编号/状态）、基础信息、使用信息、补充信息、技术参数、运行档案时间轴（可按告警/故障/隐患/工单/健康筛选）、设备资料（上传/下载）、跳转在线监测。
- 交互：行查看/编辑；保存回列表；导入走 `/equipments/import`；导出下载 CSV；时间轴分页加载。
- 四态：空「暂无设备」+「新增设备」；错误重试；无 `equipment:read` 403；无 `equipment:write` 隐藏新增/编辑。
- 资料上传若后端无接口：按钮禁用并说明「由平台统一维护」，记缺口（OPEN-P1-06 同类）。

### 4.7 健康诊断 `/equipments/:id/health`（FR-U08）

- 栅格：左设备树 220px+右主区；主区依次总览卡（大字分数+等级徽标+四项计数）→趋势卡→扣分明细表→诊断报告卡→反馈修正。
- 组件：时间窗切换 7/30/90 天；折线+90/70/60 阈值线+事件标记；明细 6 列（时间/事件类型/等级/扣分/说明/关联）；报告三段（数据分析/故障原因/维护建议）；反馈按钮。
- 交互：切设备/时间窗重查；事件点悬浮看详情；反馈弹窗选等级+备注；保存失败保留输入。
- 口径：分数/趋势/明细/报告必须同源 `health_changes`；无账本统一「暂无历史数据」。
- 四态/权限：`health:read`；反馈无接口时禁用并说明（OPEN-P1-06）。

### 4.8 智能问答 `/ai/qa`（FR-U09）

- 栅格：左会话列表 290px（自身 `overflow:auto`）+右对话区（消息滚动、输入区固定）。
- 组件：会话项（标题省略+消息数·最后时间）、消息卡（状态徽标+时间+正文）、引用区（KB 编号+标题+匹配度+查看原文）、操作（复制/重新生成/有用/无用）、输入区（多行+知识库下拉多选+发送）。
- 交互：新建会话；切换会话加载消息；发送后追加；重生成替换；反馈幂等；引用开原文抽屉。
- 空态：「你可以这样问我」+3 条推荐问题，点击填入输入框；错误保留已发送问题并可重试；无 `ai:ask` 403。
- 禁止文案：版本链/owner/page/requestId。

### 4.9 知识库 `/knowledge`（FR-U10）

- 栅格：库列表 260px+文档区；文档区工具条（上传/新建/搜索）→表格（标题/来源编号/更新时间/操作）→分页。
- 组件：库项（名称+文档数）、编辑弹窗（来源编号/标题/内容）、删除确认、查看抽屉。
- 交互：新建库；选库刷新文档；编号 `^KB-[A-Za-z0-9-]+$` 即时校验；保存后刷新；删除二次确认。
- 四态：空库「暂无知识库，先新建」；空文档「暂无文档，上传或新建」；错误重试；无 `knowledge:read` 403，无 `:write` 隐藏写按钮。

### 4.10 算法管理 `/algorithms`（FR-U11，新增路由）

- 栅格：单列；页头+三 Tab（阈值管理/健康评估/故障反馈优化）。
- 阈值 Tab：设备分类+方案（仅默认方案）→参数阈值表（参数/预警/报警/严重/停机 × 上限/下限）→保存；校验下限<上限、级间递增；保存成功「已生效，新数据按新阈值判定」；失败定位到格。
- 健康评估 Tab：只读展示故障 -30、隐患 -15、告警 -3/-10/-15/-20、区间 90/70/60；保存按钮禁用并说明「由平台统一维护」。
- 故障反馈 Tab：只读诊断结果列表；标记/提交入口禁用并说明缺口。
- 四态/权限：`threshold:read`；保存 `threshold:write`；无接口项记 `ui-report.md` 缺口，不伪造成功。

## 5. 时序、告警、健康度与 AI 数据流（本轮只读展示）

- **时序**：采集端 `POST /telemetry/points`（1Hz，批量）→ MySQL 分区时序表/TSDB 接口；前端经 `GET /equipments/{id}/series?point=&range=` 读取降采样序列，不在浏览器聚合原始点。
- **告警**：后端按「设备+测点+参数+类型+等级+日」去重并落 `alarms`；前端列表读 `/alarms`，增量用 `/alarms/changes` 或 `/alarms/stream`，按事件 id 续传、按去重键在内存合并，不展示技术键。
- **健康度**：`health_changes` 为唯一账本；扣分固定 故障 -30、隐患 -15、告警 轻微 -3/一般 -10/严重 -15/特别严重 -20，区间 90/70/60；前端只读展示，不本地重算。
- **AI**：`POST /ai/diagnoses`/`/ai/advices`/`/ai/qa` 由后端遵守「无机理不调用模型、失败降级必须标注」；前端展示 `OK/DEGRADED/NO_MECHANISM` 对应中文徽标，不伪造模型输出。

## 6. 数据模型（本轮不改）


| 表 | 本轮用途 | 读/写 |
|---|---|---|
| `equipments` | 台账/详情/监测卡 | 读（既有写接口不新增） |
| `points`、`thresholds` | 测点、四级阈值 | 读；算法页经既有 PUT 写 |
| `alarms`、`alarm_changes` | 告警清单/抽屉/处理 | 读；处理经既有 POST |
| `faults`、`hazards`、`workorders` | 三清单/闭环 | 读；写经既有接口 |
| `health_changes` | 健康趋势/明细 | 只读 |
| `qa_sessions`、`qa_messages` | 问答 | 既有读写 |
| `knowledge_bases`、`knowledge_documents` | 知识库 | 既有读写 |
| `audit_logs` | 系统管理/审计 | 只读 |

无新增字段/索引/迁移编号；既有迁移 `000001`～`000025`，本轮不新增 `000026`；沿用 `org_closure` 数据范围与既有唯一键（告警去重、批次、补偿 requestId）。

## 7. API 契约摘要（`openapi.yaml` 3.0.3，88 paths）

- 统一：`Authorization: Bearer <JWT>`；错误 `{code,message,requestId,details?}`；分页 `{items,total,page,size}`（page=1/size=20/size≤200）；ID 十进制字符串；时间 RFC3339 UTC。
- 本轮补文档 9 条：`GET /alarms`、`GET /alarms/changes`、`GET /alarms/stream`（SSE）、`GET /alarms/{id}`、`POST /alarms/{id}/handle`、`GET /monitor/overview`、`GET /monitor/devices`、`GET /monitor/devices/{id}`、`GET /equipments/{id}/series`。
- 页面复用基线：`/stats/overview`、`/health/trend`、`/equipments*`、`/points*`、`/faults*`、`/hazards*`、`/workorders*`、`/ai/*`、`/knowledge*`。
- 示例（处理告警）：请求 `POST /api/v1/alarms/1024/handle`，体 `{"status":"HANDLED","note":"已更换轴承"}`；响应 `{"id":"1024","status":"HANDLED","healthScore":82.0,"scoreRestored":3.0,"idempotent":false,"handledAt":"2026-12-08T10:00:00Z"}`；重复提交 `idempotent=true` 且 `scoreRestored=0`。
- 示例（错误）：`{"code":"FORBIDDEN","message":"无权处理该告警","requestId":"req-7f3c"}`；前端只展示 `message` 的中文文案，不展示 `requestId`。
- 分页示例：`GET /api/v1/alarms?page=2&size=20` → `{"items":[],"total":41,"page":2,"size":20}`。
- 幂等键：告警处理按 `alarmId`、告警转故障按 `alarm_id`、补偿按 `cmp:<adviceId>`；前端不生成/展示这些键。
- 错误码沿用：`VALIDATION_FAILED/FORBIDDEN/UNAUTHORIZED/NOT_FOUND/CONFLICT/DEPENDENCY_UNAVAILABLE`；SSE 断线用 `Last-Event-ID` 续传。
- 不新增幂等键；告警处理/故障转换沿用后端既有幂等。

## 8. 权限落点

1. **路由层**：`router/index.ts` 的 `permission` 未满足 → `/403`；未登录 → `/login?redirect=`。
2. **组件层**：`PermissionGate`/`hasPermission` 隐藏无权按钮，不靠点击报错；后端仍是最终拦截点。
3. **数据层**：所有人类读接口在 backend 用 `org_closure` 过滤；前端不拼接跨组织 ID。
4. **审计**：写操作由后端记 `audit_logs`；前端只提示结果，不展示原始审计字段。
5. **技术信息**：`/integration` 技术详情仅 `integration:read`；其他页面 0 技术服务名/枚举。

## 9. 状态机（展示口径，语义不变）

| 实体 | 状态 | 动作 | 权限 | 副作用 |
|---|---|---|---|---|
| 告警 | 待处理→已处理 | 处理（备注） | `alarm:handle` | 健康回补、审计；重复幂等 |
| 告警 | 待处理→故障 | 转故障 | `fault:write` | 生成故障、同链扣分一次 |
| 故障 | 观察中/待处理→处理中→已关闭 | 更新/关闭 | `fault:write` | 关闭回补健康分、审计 |
| 隐患 | 待处理→处理中→已处理 | 更新/关闭/转故障 | `hazard:write` | 关联合成、审计 |
| 工单 | 待派工→已派工→处理中→已完成→已关闭 | 派工/开始/完成/关闭/取消 | `workorder:handle` | 事件+审计；非法迁移 409 |
| 健康 | 健康≥90 / 亚健康≥70 / 故障≥60 / 严重故障<60 | 只读 | `health:read` | 无 |

## 10. 图表与指标口径（FR-U12）

| 图表 | 指标/窗口 | 颜色/阈值 | 空态 | 信息量要求 |
|---|---|---|---|---|
| 开机率仪表 | 运行设备/总数，实时 | 蓝/灰 | 「暂无设备」 | 中心大字+运行/停机两列 |
| 健康环形 | 四等级设备数，实时 | 红/橙/黄/蓝 | 「暂无数据」 | 中心总数+分段差异 |
| 健康趋势 | `health_changes` AVG，2h/24h | 蓝线+90/70/60 线+红色告警区间/点 | 「暂无历史数据」 | 有拐点、≥8 点、方差>0.5 |
| 告警趋势 | 按小时四级堆叠，24h | 四级语义色+峰值标记 | 「暂无告警」 | 非全零、峰值可下钻 |
| 告警分布 | 等级环形，24h | 四级语义色 | 「暂无告警」 | 中心总数+较昨日 |
| Top 异常设备 | 未处理告警数+健康分，Top5 | 红→黄渐变 | 「暂无异常设备」 | 条形宽度有排序 |
| 设备趋势 | 测点值，1h/24h/7d | 蓝线+阈值参考线+告警区间 | 「暂无历史数据」 | 越阈点可定位、仅看异常 |
| 问答引用 | 不画图 | — | 「未找到原文」 | 引用可点开原文 |

禁止客户端补点/画假线；空数组传 `[]`，不传占位。

## 11. 部署拓扑

```text
nginx（frontend 容器 :80，宿主 30030）
  ├─ /            → 静态 dist/
  └─ /api/        → backend:8080
                       ├─ mysql:3306（MySQL 8，业务库+分区时序）
                       ├─ redis:6379（缓存/去重/会话）
                       └─ ai:8090（FastAPI，健康/诊断/问答）
```

本轮不改 Dockerfile/compose/nginx；构建产物仍由 `frontend/scripts/build.mjs` 生成 `dist/`；端口唯一口径 `delivery.yaml.ports`（对外 30030）。

## 12. 性能、安全与可观测

- 性能：首屏只发首屏必要请求；列表 p95≤300ms、趋势 p95≤500ms（沿用 NFR-02）；图表按窗口降采样（2h=1m/120 点、24h=1h/24 点），最多 168 点；分页 size≤200。
- 安全：不改权限码；越权由后端 403；前端不缓存敏感数据；不在 URL/日志输出 token；`localStorage` 只存 JWT（沿用现状）。
- 可观测：错误横幅展示中文原因+重试，不展示 requestId；前端不新增埋点后端；构建/单测日志进 `artifacts/p1/`。
- 可访问性：导航 `aria-current`、弹菜单键盘可达、图表 `aria-label`、对比度≥4.5:1。

## 13. 风险与限制

| 风险 | 影响 | 缓解/默认值 |
|---|---|---|
| 后端告警状态仅 OPEN/HANDLED | 蓝图四值筛选无法完整 | 两值置灰+记缺口（OPEN-P1-03），不伪造 |
| 多套阈值方案/权重配置/故障反馈无接口 | 算法管理 3 项无法真实提交 | 只读+禁用说明，记缺口（OPEN-P1-05/06） |
| 无设备实物图资产 | 卡片视觉与原型有差异 | 统一类型图标占位，不用外链（OPEN-P1-07） |
| 真实栈/截图工具不可用 | 四态/截图证据不足 | 单测覆盖四态；截图不可用标 UNVERIFIED 并阻断（OPEN-P1-08） |
| 旧 `docs/ui-spec.md` 写侧栏 | 评审口径冲突 | 同步升级 v1.1 顶部导航，旧条款作废（OPEN-P1-10） |
| 十页一次性改动大 | 回归风险 | 保留既有 api 客户端与权限码；按页提交、逐页对照；单轮 diff 目标 ≤30 文件 |
| 现有告警 SSE/轮询复杂 | 改造易回归 | 本轮只改布局与展示，不动 `stores/alarmFeed.ts` 协议逻辑 |
