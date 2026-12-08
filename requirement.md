# P1 业务闭环与 AI — 前端原型对齐需求（仅前端）

> 阶段匹配依据：任务标题「前端原型对齐：按 PRD 蓝图实现界面（仅前端）」不含 `P0-A/P0-B/P1/P2` 前缀；按分支 `p1-frontend-prototype-alignment-12081710` 与内容（10 页界面覆盖健康诊断、智能问答、算法管理，均属 P1 业务闭环）唯一命中 `phases.P1`（title=业务闭环与 AI，doc=`docs/requirement/phases/P1-closed-loop-ai.md`）；P2 文档仅覆盖集成/部署，不匹配。
> 平台工作项：`issue-1796721057939363033`｜来源：本地｜外部 ID：无。
> 边界：只改 `frontend/`、`docs/ui-spec.md`、`ui-report.md`、`artifacts/`；`backend/`、`ai/`、迁移、接口语义冻结；接口不足只在 `ui-report.md` 记录缺口。

## 1. 目标与成功标准

1. **布局范式**：应用壳改为顶部横向导航（品牌 + 首页 / 设备管理▾ / 检测预警▾ / 智能诊断▾ / 算法管理▾ / 知识库管理），删除左侧深色竖栏；背景 `#f5f7fb`，白卡圆角 12，边框 `#e8edf5`。
2. **十页对齐**：总览、告警、故障、隐患、在线监测、设备管理、健康诊断、智能问答、知识库、算法管理逐区块按 `docs/prototypes/blueprints/*.md` 实现；`docs/prototypes/imageN.png` 为唯一视觉基准。
3. **设计令牌**：主蓝 `#2563eb`、危险 `#dc2626`、警告 `#d97706`、成功 `#16a34a`、中性 `#64748b`；字号仅 20/16/14/12 四档；间距为 8 的倍数。
4. **文案**：状态/等级/类型/来源全中文；业务页 0 处英文枚举，0 处 `requestId/dedupKey/modelVersion/版本链/owner/page` 等技术词。
5. **四态**：每个列表/详情页具备加载、空、错误、无权限四态；图表无数据显示「暂无历史数据」，禁止画假线。
6. **可复核**：`ui-report.md` 含十页「原型区块 → 实现文件:行」对照；每页至少 1 张截图；构建与前端单测通过。

## 2. 非目标（本阶段不做）

- 不改 `backend/`、`ai/`、`openapi.yaml` 之外的运行代码；不新增迁移、表、权限码、接口语义。
- 不重做业务模型与状态机；不改现有页面 URL；不做移动端/4K 专项适配（桌面 ≥1280px）。
- 不实现蓝图中的后端缺口能力（多套阈值方案、健康权重在线配置、故障反馈提交、告警观察中/已忽略持久化），只在 `ui-report.md` 记缺口。
- 不重跑真实 MySQL/Redis/AI 栈；不把未执行的部署/长稳写成已完成。

### 2.1 不可接受项（红线，任一命中即阻断）

- 界面出现 `P0/P1/P2/阶段/Phase/mock/stub/规则桩/TODO/待实现/占位` 等字样；出现 `版本链/owner/page/requestId/dedupKey/modelVersion` 技术词。
- 保留左侧深色竖栏，或把顶部导航做成左侧栏；一级导航少于/多于 6 项。
- 状态/等级/类型/来源直出英文枚举；除「系统管理」页外暴露服务名、组件名。
- 列表页缺四态；图表无数据画假线/补假点；图表无拐点、分布无差异、Top 无排序。
- 改动 `backend/`、`ai/` 任一行；改动现有页面 URL 语义；删除既有权限过滤。
- 文档/截图把未执行项写成通过；截图与当前提交不一致仍标 PASS。

## 3. 编号覆盖（本阶段口径）

| 类别 | 编号 | 本阶段要求 | 程度 |
|---|---|---|---|
| FR-U | FR-U01～FR-U12 | 顶部导航、十页区块、四态、中文词表、图表、对照报告、截图；不新增后端 FR | 完整 |
| BR | BR-01～BR-05 | 告警四级、健康分区间 90/70/60、状态机、组织闭包、去重/幂等沿用现有规则，不改语义 | 沿用 |
| DR | DR-01～DR-04 | 中文展示映射、时间格式、空值 `—`、金额/百分比/健康分 1 位小数 | 完整 |
| AI | AI-01～AI-02 | 无机理结论不调用模型、失败降级必须标注；前端只展示降级态，不伪造模型输出 | 沿用 |
| IMP | IMP-01～IMP-03 | 仅前端文档/视图/样式/测试；无迁移；无新依赖（ECharts/Svelte 已有） | 完整 |
| UR | UR-01～UR-04 | 顶部导航可达性、键盘焦点、表格排序/分页、错误可重试 | 完整 |
| NFR | NFR-02、NFR-06、NFR-U01～NFR-U03 | 列表 p95≤300ms、趋势 p95≤500ms；构建≤180s；单测全绿；首屏无阻塞请求 | 沿用/完整 |

> OPEN-P1-01：上游未提供独立 UI 编号字典；FR-U/DR-0x/NFR-U 为本轮本地编号，映射关系以本表为准，下游不得另起编号。

## 4. 角色、数据范围与场景

| 角色 | 数据范围 | 本阶段可见/可操作 |
|---|---|---|
| 管理员 ADMIN | 本组织及下级闭包 | 全部页面；算法管理保存阈值；系统管理仅此角色可见技术详情 |
| 设备管理员 DEVICE_MANAGER | `org_closure` | 设备台账/详情/导入、阈值、告警处理、故障/隐患/工单 |
| 运行 OPERATOR | `org_closure` | 总览、在线监测、告警查看/处理、问答、知识库只读 |
| 检修 MAINTAINER | `org_closure` | 故障/隐患处理、工单流转、健康诊断、问答 |
| 访客 VIEWER | `org_closure` 只读 | 总览/监测/清单只读；无写按钮；越权跳 `/403` |

数据范围：人类接口先过 `org_closure` SQL；前端只做权限可见性收敛，最终拦截在后端。无 token → `/login`；无权限 → `/403`；页面不存在 → 404。

| 场景 | 入口→动作 | 后端接口 | 落库/副作用 | 成功反馈 | 失败提示 |
|---|---|---|---|---|---|
| S-01 总览巡检 | 首页→看三栏与告警 | `GET /stats/overview`、`/health/trend`、`/alarms`、`/monitor/devices` | 只读 | 仪表盘/环形图/趋势/告警表有数 | 区块错误态+重试；空态「暂无数据」 |
| S-02 告警筛选 | 检测预警→告警清单→四条件查询 | `GET /alarms` | 只读 | 列表/分页更新 | 400 中文筛选提示；403 无权限页 |
| S-03 告警处理 | 告警行→处理→填备注→确认 | `POST /alarms/{id}/handle` | `alarms`、`alarm_changes`、健康回补、审计 | 「已处理」+健康影响 | 403 无权；重复提交幂等提示 |
| S-04 告警转故障 | 告警抽屉→转故障 | `POST /alarms/{id}/fault` | `faults`、健康扣分（同链一次）、审计 | 生成故障单号并跳故障清单 | 409 已转换→提示已有故障；403 |
| S-05 故障处理 | 故障清单→行→详情抽屉→转工单 | `GET /faults/{id}`、`POST /workorders` | `workorders`、事件、审计 | 工单号+状态 toast | 422 必填；409 非法状态；403 |
| S-06 故障关闭 | 故障详情→关闭→二次确认 | `POST /faults/{id}/close` | 故障状态、健康回补、审计 | 「已关闭」+健康分回升 | 409 状态冲突；重复关闭不重复回补 |
| S-07 隐患转故障 | 隐患清单→详情→转故障 | `POST /hazards/{id}/close`、故障创建接口 | `hazards`、`faults`、审计 | 状态更新+跳转 | 403；非法状态 409 |
| S-08 在线监测 | 检测预警→在线监测→设备卡→详情 | `GET /monitor/overview`、`/monitor/devices`、`/equipments/{id}/series` | 只读 | 卡片/测点/趋势阈值线 | 无采样「暂无历史数据」；设备不存在 404 |
| S-09 设备台账 | 设备管理→台账→筛选/分页→详情 | `GET /equipments`、`/equipments/{id}` | 只读 | 7 列表格+8 分区详情 | 空态引导新增；错误重试 |
| S-10 设备维护 | 设备管理→新增/编辑→保存 | `POST/PUT /equipments` | `equipments`、审计 | toast「已保存」并回列表 | 422 字段错误定位；403 |
| S-11 健康诊断 | 智能诊断→健康诊断→切时间→反馈 | `GET /equipments/{id}/health`、`/health-history`、`/health-report` | 反馈缺口：无写接口（OPEN-P1-06） | 分数/等级/趋势/扣分明细 | 无账本「暂无历史数据」；提交入口按缺口处理 |
| S-12 智能问答 | 智能诊断→问答→提问→引用 | `POST /ai/qa`、`/ai/qa/sessions*`、`/knowledge/documents/{docId}` | `qa_sessions/messages`、引用、审计 | 流式回答+引用原文+反馈 | 超时/降级中文提示；引用缺失「未找到原文」 |
| S-13 知识库维护 | 知识库管理→选库→新建/编辑文档 | `POST/PUT /knowledge-bases/{id}/documents` | 文档、审计 | 保存成功+列表刷新 | 来源编号格式 422；403；空库引导 |
| S-14 算法管理 | 算法管理→阈值 Tab→改四级阈值→保存 | `GET/PUT /points/{pointId}/thresholds` | `thresholds`、审计 | 「已生效，新数据按新阈值判定」 | 下限≥上限即时提示；级间倒置 422 |

## 5. 功能规约

### 5.1 全局应用壳（FR-U01）

- 顶部导航固定 64px：左侧品牌「设备预测性维护」，右侧 6 个一级项；▾ 项用可键盘操作的弹出菜单，当前项蓝色下划线。
- 二级入口：设备管理→台账/参数库/传感器/测点与阈值/批量导入；检测预警→在线监测/告警清单/故障清单/隐患清单/工单中心；智能诊断→健康诊断/智能问答/运行档案；算法管理→阈值管理/健康评估/故障反馈优化；知识库管理→知识库。
- 审计日志、系统管理放入右上角用户菜单，保留现有 URL；`/integration` 技术详情默认折叠。
- 内容区最大宽 1440px、内边距 24px；卡片圆角 12、边框 `#e8edf5`、阴影 `0 1px 2px rgba(16,32,56,.06)`。

### 5.2 十页规约（FR-U02～FR-U11）

| 页面 | 路由（保持现有） | 必须区块/交互 | 权限 |
|---|---|---|---|
| 总览 | `/dashboard` | 1.05fr/1.55fr/0.9fr 三栏；开机率半圆仪表；健康 2×2+环形；待处理预警≤6 行；在线监测横卡；告警三 Tab+8 列+分页；右侧 AI 问答面板 | `stats:read` |
| 告警清单 | `/alarms` | 筛选卡（设备/状态/等级/时间/查询/重置）→8 列表格→分页；查看/处理；四色徽标 | `alarm:read`；处理需 `alarm:handle` |
| 故障清单 | `/faults`、`/faults/:id` | 5 项筛选→9 列表格；详情抽屉含来源+处理时间轴+转工单 | `fault:read`/`fault:write` |
| 隐患清单 | `/hazards` | 4 项筛选→8 列表格；抽屉含附件+转故障；状态三值 | `hazard:read`/`hazard:write` |
| 在线监测 | `/monitor`、`/monitor/devices/:id` | 左侧设备树 220px+卡片网格；详情测点表+参数 Tab+趋势阈值线+告警抽屉三段 | `monitor:read` |
| 设备管理 | `/equipments`、`/equipments/:id` | 设备树+7 列表格+新增/导入/导出/查询/重置；详情 8 分区+档案时间轴+资料+跳监测 | `equipment:read`/`:write` |
| 健康诊断 | `/equipments/:id/health` | 设备树→健康总览→趋势（7/30/90 天）→扣分明细 6 列→诊断报告三段→反馈修正 | `health:read` |
| 智能问答 | `/ai/qa` | 290px 会话列表（独立滚动）+对话区；消息状态徽标+引用区+复制/重生成/有用/无用；知识库下拉多选 | `ai:ask` |
| 知识库 | `/knowledge` | 260px 库列表+文档表格（标题/来源编号/更新时间/操作）+编辑弹窗；编号 `KB-xxx` 校验 | `knowledge:read`/`:write` |
| 算法管理 | `/algorithms`（本轮唯一新增，OPEN-P1-04） | 三 Tab：阈值（四级别+上下限+即时校验+生效提示）；健康评估（固定规则只读）；故障反馈（缺口只读） | `threshold:read`/`:write` |

### 5.3 四态与文案（FR-U12、DR-01）

| 态 | 统一文案 | 要求 |
|---|---|---|
| 加载 | 「正在加载…」 | 骨架 ≥3 行，不闪空态；请求超过 8s 显示「加载较慢，请稍候」 |
| 空 | 列表「暂无数据」+下一步引导；图表「暂无历史数据」 | 不渲染假行/假线；空态按钮直达新增或导入 |
| 错误 | 「加载失败，请重试」+原因中文 | 保留重试；不显示 requestId/错误码；断网不展示旧数据 |
| 无权限 | 「无权访问该页面」+返回首页 | 403 页；隐藏无权操作按钮，不靠点击后报错 |

### 5.4 中文词表（DR-02，唯一映射源 `frontend/src/utils/labels.ts`）

| 类别 | 词表 |
|---|---|
| 告警等级 | 预警 / 报警 / 严重 / 停机 |
| 告警状态 | 待处理 / 已处理（观察中、已忽略为后端缺口，见 OPEN-P1-05） |
| 故障状态 | 观察中 / 待处理 / 处理中 / 已关闭 / 已忽略 |
| 隐患状态 | 待处理 / 处理中 / 已处理 |
| 工单状态 | 待派工 / 已派工 / 处理中 / 已完成 / 已关闭 / 已取消 |
| 健康等级 | 健康 / 亚健康 / 故障 / 严重故障 |
| 来源 | 告警转换 / 隐患转换 / 巡检发现 / 人工上报 |
| 类型 | 泵 / 电机 / 压缩机 / 风机 / 其他；阈值告警 / 离线告警 / 恒值异常 |

时间 `YYYY-MM-DD HH:mm`（详情到秒）；空值 `—`；健康分 1 位小数；禁止 `undefined/null/NaN`。

## 6. 数据与 API 增量

- **无迁移、无新表、无写入语义变化**；沿用 `equipments/points/thresholds/alarms/faults/hazards/workorders/health_changes/qa_sessions/qa_messages/knowledge_*`。
- `openapi.yaml` 本轮只**补文档**9 条已实现只读/处理路由：`/alarms`、`/alarms/changes`、`/alarms/stream`、`/alarms/{id}`、`/alarms/{id}/handle`、`/monitor/overview`、`/monitor/devices`、`/monitor/devices/{id}`、`/equipments/{id}/series`；79→88 paths，不改请求/响应语义。
- 统一错误体 `{code,message,requestId,details?}`；分页 `{items,total,page,size}`（page=1、size=20、size≤200）；鉴权 Bearer JWT；写 200/201，参数 400/422，未登录 401，越权 403，不存在 404，冲突 409，依赖故障 503。
- 十页调用清单与契约状态：上表 9 条 ✅；`/stats/overview`、`/faults*`、`/hazards*`、`/workorders*`、`/equipments*`、`/points*`、`/ai/*`、`/knowledge*` ✅ 已在 79 条基线内；`POST /telemetry/points`、`POST /telemetry/heartbeat` 为采集端接口，前端不调用，保持 OPEN-P1-02。

## 7. 演示数据与证据

- 演示数据沿用 `scripts/seed-demo.sh`（幂等、可重复）：24h 健康 100→82→64→71；四级告警各 ≥1；故障/隐患/工单/问答/知识库各 ≥1。
- 截图：`artifacts/ui/after/<page>.png`，10 页各 ≥1；`index.json` 记录 `codeCommit`，必须等于当前 HEAD。
- 门禁日志：`artifacts/p1/A-xx.log` + `A-xx.exit`；`ui-report.md` 链接截图与日志。

## 8. 风险与开放问题（默认值已定，实现不得自行猜测）

| 编号 | 风险/未决 | 默认值 |
|---|---|---|
| OPEN-P1-01 | 上游无独立 UI 编号字典 | 使用本文件 FR-U/DR-0x/NFR-U 本地编号，不新增业务 FR |
| OPEN-P1-02 | 采集端 telemetry 接口不在本阶段页面调用 | 不扩写契约；保持既有 79 条 + 本轮 9 条=88；若平台要全量另开变更 |
| OPEN-P1-03 | 告警「观察中/已忽略」无后端枚举（仅 OPEN/HANDLED） | 筛选保留四值但两值置灰并提示「暂不支持」；`ui-report.md` 记缺口，不伪造数据 |
| OPEN-P1-04 | 算法管理无现有 URL | 新增 `/algorithms`，Tab 用 `?tab=threshold\|health\|feedback`；其余页面 URL 不变 |
| OPEN-P1-05 | 多套阈值方案（正常/特殊工况）后端未建模 | 只展示并保存「默认方案」；多方案记缺口，不做假切换 |
| OPEN-P1-06 | 健康权重在线配置、故障反馈提交无接口 | 只读展示固定规则；提交入口禁用并说明「由平台统一维护」，记缺口 |
| OPEN-P1-07 | 蓝图要求设备实物图，仓库无图片资产 | 用统一设备类型图标占位（非空白/非破图），不引入外部图片域名；截图可复核 |
| OPEN-P1-08 | 截图工具离线不可用 | 优先 Playwright/系统 Chromium；均不可用则该页标 UNVERIFIED 并阻断 A-10，不得用占位图 |
| OPEN-P1-09 | 真实栈不可用导致四态/分页无法真实复现 | 前端单测覆盖四态；真实栈动线由 accept 节点重跑，未跑标 UNVERIFIED |
| OPEN-P1-10 | `docs/ui-spec.md` v1.0 仍写侧栏 240px | 本轮同步升级为顶部导航 v1.1；ui-report 以 v1.1 对照，旧条款作废 |

## 9. 本阶段验收矩阵

> 仓库根执行；V2 判定：十页蓝图清单逐项 PASS/GAP；GAP 仅限 `ui-report.md` 已记录的后端缺口（算法管理 3 项 + 告警两状态），其余项必须 PASS。
> 证据目录：`artifacts/p1/A-xx.{log,exit}`；截图 `artifacts/ui/after/`。

| ID | 命令或请求（仓库根） | 预期 | 证据 |
|---|---|---|---|
| A-01 | `cd frontend && npm ci && npm run build` | exit 0；`dist/index.html` 存在；无 TS/Svelte 编译错误 | `A-01.exit`、`frontend/dist/index.html` |
| A-02 | `cd frontend && npm test -- --run` | exit 0；全部单测通过，0 failed | `A-02.log`、`A-02.exit` |
| A-03 | `for f in overview alarms faults hazards monitor equipment health qa knowledge algorithm; do test -s docs/prototypes/blueprints/$f.md; done` | exit 0；10 份蓝图存在且非空 | `A-03.exit` |
| A-04 | `! grep -q '<aside' frontend/src/components/AppShell.svelte && for n in 首页 设备管理 检测预警 智能诊断 算法管理 知识库管理; do grep -q "$n" frontend/src/components/AppShell.svelte || exit 1; done` | exit 0；无侧栏，6 个一级导航 | `A-04.exit` |
| A-05 | `for c in 2563eb dc2626 d97706 16a34a f5f7fb; do grep -qi "$c" frontend/src/app.css || exit 1; done` | exit 0；主色/语义色/背景齐备 | `A-05.log`、`A-05.exit` |
| A-06 | `python3 -c "import pathlib,re;t=pathlib.Path('ui-report.md').read_text();assert t.count('原型区块')>=10;assert len(re.findall(r'\w+\.svelte:\d+',t))>=10"` | exit 0；十页对照且含文件:行 | `A-06.exit` |
| A-07 | `! grep -rniE 'requestId|dedupKey|modelVersion|版本链|owner|>page<' frontend/src/views frontend/src/components --exclude='*.test.ts'` | exit 0；业务页 0 技术词 | `A-07.log`、`A-07.exit` |
| A-08 | `bash scripts/ui-check.sh --only u03 && bash scripts/ui-check.sh --only u08` | 两次 exit 0；无英文枚举；8 个列表页四态齐 | `A-08.log`、`A-08.exit` |
| A-09 | `bash scripts/ui-check.sh --only u12 && bash scripts/ui-check.sh --only u14` | 两次 exit 0；报告对齐表+截图存在 | `A-09.exit` |
| A-10 | `for p in dashboard alarms faults hazards monitor equipments health qa knowledge algorithm; do test -f artifacts/ui/after/$p.png || exit 1; done` | exit 0；10 页各 ≥1 张 PNG | `A-10.log`、`A-10.exit` |
| A-11 | `python3 -c "import pathlib;t=pathlib.Path('docs/ui-spec.md').read_text();assert all(k in t for k in ['布局栅格','组件清单','文案规范','图表规范','状态与交互','配色与字号','页面级检查清单'])"` | exit 0；ui-spec 七章齐备 | `A-11.exit` |
| A-12 | `python3 scripts/contract.py check` | exit 0；`CONTRACT_OK` | `A-12.log`、`A-12.exit` |
| A-13 | `python3 -c "import yaml;d=yaml.safe_load(open('openapi.yaml'));assert d['openapi'].startswith('3.');p=d['paths'];assert len(p)==88;assert all(x in p for x in ['/api/v1/alarms','/api/v1/alarms/{id}/handle','/api/v1/monitor/overview','/api/v1/monitor/devices','/api/v1/equipments/{id}/series'])"` | exit 0；88 paths 且 9 条新增可检出 | `A-13.exit` |
| A-14 | `bash scripts/ui-check.sh --only u01 && bash scripts/ui-check.sh --only u02` | 两次 exit 0；无阶段痕迹/mock 字样 | `A-14.exit` |
| A-15 | `test -z "$(git status --porcelain backend ai)"` | exit 0；后端/AI 0 改动 | `A-15.log`、`A-15.exit` |
| A-16 | `PDM_SEED_PASSWORD="${PDM_SEED_PASSWORD:?需由验收环境注入}" bash scripts/seed-demo.sh && PDM_SEED_PASSWORD="${PDM_SEED_PASSWORD:?}" node frontend/scripts/ui-screenshots.mjs --out artifacts/ui/after --tag after` | exit 0；演示数据幂等；10 页截图 `codeCommit`=HEAD | `A-16.log`、`artifacts/ui/after/index.json` |
