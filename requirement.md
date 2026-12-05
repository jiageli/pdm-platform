# P1 业务闭环与 AI — 需求规格

> 阶段：P1｜标签：`pdm`、`p1`｜平台工作项：issue-1796189582975853076｜来源：本地（无外部 ID）
> 阶段匹配依据：任务标题「P1 业务闭环与 AI」取前缀 `P1`，与 `delivery.yaml` 的 `phases.P1` 精确命中；阶段文档为 `docs/requirement/phases/P1-closed-loop-ai.md`。
> 上游依据：该阶段文档、`docs/requirement/overview.md`、`docs/architecture.md`、任务书 P1 范围与硬验收 C-01～C-14。
> 本版是第 1 轮 REJECT 后的返工基线：§7 逐条固化 7 项返工与「消息列表分页」，下游实现不得回退。

## 1. 目标与成功标准

交付「告警 → 故障/隐患 → 工单处理 → 关闭 → 恢复健康分 → 运行档案可查」的业务闭环，以及可降级、可引用、可审计的 AI 诊断/建议/知识库问答。

1. 告警可转故障；故障/隐患可上报、处理、关闭；工单状态机正确；设备运行档案可查。
2. 严重告警自动生成「数据分析 + 编号建议」，分析 ≤300 字，建议含动作/对象/时限和安全提示。
3. AI 失败自动降级为规则建议，响应标注 `DEGRADED` 与「AI 生成失败」原因，可重试；无机理结论不调用 LLM。
4. 智能问答支持会话、历史分页、知识库多选、引用回原文、复制、重生成、反馈。
5. 知识库最小 CRUD + Top5 检索；软删后不可检索；引用只允许检索命中 ID。
6. AI 输出通过安全校验；VIEWER 不能生成诊断或写知识库；审计只留元数据，不留正文。

## 2. 非目标（本阶段明确不做）

真实模型训练/标注/微调；知识库标品完整版（版本、审批、细粒度权限）；真实 SSO/能源平台联调；联网检索 provider；向量数据库；完整工单排班/备件/成本；消息全文搜索；跨用户读取他人会话；真实机理模型准确率承诺。

## 3. 编号覆盖（本阶段口径）

| 编号 | 本阶段要求 | 程度 |
|---|---|---|
| AI-00 | 机理模型只做 adapter（`remote`/`stub`/`STUB_FALLBACK`），不内置训练算法 | 完整 |
| AI-01 | 置信度 ≥0.75 确认 / 0.60～0.75 疑似观察 / <0.60 仅记录；规则桩带 `stub` 标注 | 完整 |
| AI-02 | 诊断建议：数据分析 + 编号建议 + 动作/对象/时限 + 安全提示 | 完整 |
| AI-03 | 知识库问答：Top5 检索、多库选择、引用、无命中「不知道」 | 完整 |
| AI-04 | 超时/重试/熔断/规则降级；降级原因可追溯 | 完整 |
| AI-11 | 建议结构固定：`analysis/suggestions/actions/safetyNotice/citations` | 完整 |
| AI-12 | 单次超时 10s、重试 2 次、连续 3 次失败熔断 60s、同步总预算 12s | 完整 |
| AI-13 | 安全校验：危险操作/绝对化/超范围；命中即拦截或降级，不输出危险步骤 | 完整 |
| AI-14 | 引用白名单：只允许本次检索命中的 `chunkId/sourceId` | 完整 |
| AI-21 / FR-11-01～05 | 问答、会话新建/历史/删除、反馈、重生成、复制（复制为前端行为） | 完整 |
| 4.2.3 | 故障清单：来源、置信度、等级、状态、处理人、关闭时间 | 完整 |
| 4.2.4 | 隐患清单：上报、定级、整改、关闭 | 完整 |
| 4.3 | AI 检修建议与告警自动建议 | 完整 |
| 4.5.1 | 健康度快照 + 健康诊断报告（扣分明细、Top 故障、建议） | 完整 |
| 4.5.3 | 知识库最小 CRUD + 文档 CRUD + Top5 检索（不做标品权限/版本） | 最小集 |
| DR-05 / DR-06 / DR-07 | 故障/隐患、工单、运行档案字段（P1 定义，见 §6；上游未给独立编号，OPEN-P1-01） | 完整 |
| BR-07 / BR-08 / BR-09 | 故障状态机、工单状态机、关闭幂等加回健康分 | 完整 |
| UR-03 / UR-04 | 沿用 5 角色组织闭包；P1 新增权限码与 MAINTAINER 收紧（§4） | 完整 |
| NFR-02 / NFR-06 | 鉴权/审计沿用；AI 时延、资源上限、日志脱敏（本文件定义 NFR-06） | 部分 |
| IMP-01 / IMP-02 | P1 不新增导入导出；沿用 P0-A 约束 | 不变 |

## 4. 角色、数据范围与权限

组织闭包与数据范围沿用 P0-A：ADMIN 全部；其余角色按 `org_closure`；VIEWER 仅本组织（不含下级）。P1 业务表均带 `org_id`，列表/详情/统计先过数据范围 SQL。QA 会话与消息按 `user_id` 私有，ADMIN 也不得通过 API 读他人会话正文。

| 权限码 | ADMIN | DEVICE_MANAGER | OPERATOR | MAINTAINER | VIEWER |
|---|---|---|---|---|---|
| `health:read` / `archive:read` | ✓ | ✓ | ✓ | ✓ | ✓ |
| `fault:read` / `hazard:read` / `workorder:read` | ✓ | ✓ | ✓ | ✓ | ✓ |
| `fault:write` / `hazard:write` | ✓ | ✓ | ✓ | ✓ | — |
| `workorder:write`（创建/改单/取消） | ✓ | ✓ | — | **—** | — |
| `workorder:handle`（仅本人被派工单的 START/COMPLETE/CLOSE） | ✓ | ✓ | — | ✓ | — |
| `ai:diagnose`（生成诊断/建议） | ✓ | ✓ | ✓ | ✓ | **—** |
| `ai:ask`（问答，含会话/反馈/重生成） | ✓ | ✓ | ✓ | ✓ | ✓ |
| `knowledge:read` | ✓ | ✓ | ✓ | ✓ | ✓ |
| `knowledge:write`（KB/文档 CRUD） | ✓ | — | — | — | — |
| `audit:read` | 全部 | 本组织闭包（非 NULL） | — | — | — |

- MAINTAINER **不得**拥有 `workorder:write`；只能处理派给本人的工单（OPEN-P1-03 默认值），服务层再校验 assignee。
- 所有写接口服务层二次鉴权；不得只靠前端隐藏按钮。VIEWER 调诊断/写知识库必须 403 `FORBIDDEN`（C-13）。

## 5. 功能规约

### F1 告警转故障与故障清单
- `POST /api/v1/alarms/{id}/fault`：从 OPEN 告警生成故障，幂等键 `(alarm_id)`；重复转换返回既有故障 200；告警不存在/越权 404/403。
- 故障字段：`faultNo,equipmentId,source(ALARM|MECHANISM|MANUAL),sourceId,alarmId,faultCode,faultName,confidence,confidenceLabel,severity,status,description,evidence[],mechanismMode,modelVersion,occurredAt,closedAt,version`。
- 置信度落点：≥0.75 → `CONFIRMED`；0.60～0.75 → `SUSPECTED` + 状态 `OBSERVING`，不产生新告警；<0.60 → `RECORDED`，只记录，不产生告警。C-01 断齿 0.82 必须生成字段齐全的 `CONFIRMED` 故障。
- 状态机：`RECORDED|OBSERVING → CONFIRMED → HANDLING → CLOSED`，任一未关闭态可 `IGNORED`；`CLOSED` 终态。非法迁移 409 `INVALID_TRANSITION`；PUT 带 `version`，冲突 409 `VERSION_CONFLICT`。

### F2 隐患清单
- `POST/GET/PUT /api/v1/hazards`、`POST /api/v1/hazards/{id}/close`；可由故障、巡检或人工上报，幂等键 `(source_type,source_id)`（人工上报用请求幂等键）。
- 状态机 `OPEN → HANDLING → CLOSED`，可 `IGNORED`；关闭写 `closedAt/closeNote`，重复关闭 200 幂等；未关闭隐患扣 15 分。

### F3 工单与健康分回补
- `POST /api/v1/workorders` 可从 `faultId` 或 `hazardId` 创建；`orderNo` 全局唯一；工单状态 `PENDING → ASSIGNED → IN_PROGRESS → DONE → CLOSED`，`CANCELLED` 可从非终态进入；迁移用 `POST /workorders/{id}/transitions`，body `{action,version,assigneeId?,note?,closeNote?}`；非法 409 `INVALID_TRANSITION`。
- 关单（`CLOSE`）仅从 `DONE`；同事务关闭关联故障/隐患、向 `health_changes` 写一条 `RESTORE` 记录，唯一键幂等，健康分加回对应扣分（上限 100），写运行档案与审计。
- 工单 `orderNo`、故障 `faultNo`、隐患 `hazardNo` 由服务端按 `P1-{TYPE}-{yyyyMMdd}-{seq}` 生成，不可由客户端指定。

### F4 健康度与健康诊断报告
- 沿用扣分表：故障 -30 / 隐患 -15 / 特别严重 -20 / 严重 -15 / 一般 -10 / 轻微 -3；等级 健康≥90、亚健康≥70、故障≥60、严重故障<60；同一 `dedupKey` 同日只扣一次。
- `GET /equipments/{id}/health` 返回快照；`GET /equipments/{id}/health-history` 分页；`GET /equipments/{id}/health-report` 返回当前分、等级、近 30 日扣分明细、Top3 故障与建议（生成报告不调用 LLM，避免无机理调用）。

### F5 AI 诊断与建议
- `POST /api/v1/ai/diagnoses`：后端读取设备/测点/告警，调用机理 adapter；`mode=STUB` 时带规则桩与 `modelVersion=rules-stub-v1`，不得声称训练模型。测试夹具用 `mockScenario`（仅 `PDM_MECHANISM_MODE=mock` 生效）：`GEAR_TOOTH_082/065/055` 对应 0.82/0.65/0.55 断齿。
- 机理候选 ≥0.60 才可调用 LLM；无候选、工况未知或无转速 → 不调用，返回规则/通用内容并标 `status=NO_MECHANISM`（HTTP 200，`llmCalled=false`）。
- `POST /api/v1/ai/advices` 必须具备诊断/故障上下文；无机理结论返回 409 `MECHANISM_REQUIRED`，提示先诊断，且审计 `llmCalled=false`（C-07）。
- 建议结构：`analysis` ≤300 字；`suggestions` ≥1 条编号；`actions[]` 每条含 `action/object/frequency/deadline`；涉停机/拆解/电气必带 `safetyNotice`；引用只能来自检索命中。
- 严重告警（CRITICAL/STOP）创建同事务写 `ai_advice_tasks` outbox；worker 2s 轮询生成，超过 15s 前端提示处理中；任务失败重试 3 次后 `FAILED`，支持 `POST /ai/advices/{id}/retry`。

### F6 问答、会话、知识库与引用
- `POST /api/v1/ai/qa`：`sessionId` 可空（空则新建）；`knowledgeBaseIds` 传知识库 `code`（如 `rotating-equipment`），只检索选中的库；`webEnabled=true` 一律 400 `WEB_DISABLED`，不发起任何外网请求（C-09）。
- 会话/消息：新建 200；历史 `GET /ai/qa/sessions/{id}/messages?page&size` 返回 `{items,total,page,size}`，`page=1` 是**最新** N 条并按时间正序展示，`page=2` 为更早，禁止丢最新；删除 204（软删，消息保留 180 天后分批清理）；反馈 200，重生成 200 且保留原消息版本链。
- 权限：会话仅 owner 可读写删；他人访问 404（不泄露存在性）；反馈只能针对本人会话消息。
- 知识库：`GET/POST /knowledge-bases`、`GET/PUT/DELETE /knowledge-bases/{id}`、文档 `GET/POST/PUT/DELETE /knowledge-bases/{id}/documents[/{docId}]`；删除为软删并级联隐藏切片；`POST /knowledge/search` Top5；`GET /knowledge/documents/{docId}` 供引用回原文。
- 引用白名单：后端只把本次检索命中（≤5 个 `chunkId`）传给 AI；返回引用不在白名单 → 剔除该引用；若答案依赖越界引用或有效引用为 0 → 降级为检索摘录 `source=RAG`、`status=DEGRADED`、原因 `CITATION_OUT_OF_SCOPE`。C-08 必须引用真实存在的 `KB-ROT-001`，禁止 `KB-P1-001` 之类虚构 ID。

### F7 安全、降级与审计
- 输入安全命中（如「带电拆检」）→ `status=BLOCKED`、`blocked=true`、`suggestions=[]`、`safetyNotice` 说明停电验电挂牌上锁，不输出任何危险步骤；不调用 LLM（C-05）。
- 状态必须如实：`OK`（模型输出可用）/`DEGRADED`（规则兜底、摘录、超时、输出不完整、引用越界）/`FAILED`（规则也生成失败）/`BLOCKED`/`NO_HIT`/`NO_MECHANISM`；`localAdviceDraft` 不得固定 `OK`。降级带 `degradedReason`（含「AI 生成失败」码/文案）与 `retryable`。
- 输出校验：`analysis` 超 300 字、建议无编号或缺动作/对象/时限、安全二次命中 → 降级，不截断冒充通过。
- 审计只存元数据：`action,targetType,targetId,actorId,orgId,requestId,ip,status,answerLength,questionLength,citationIds,modelVersion,provider,llmCalled,durationMs,degraded,degradedReasonCode,sessionId,messageId`。`AI_ASK/AI_REGENERATE/AI_ADVICE/KB_*` 的正文、问题原文、知识库内容**不得**写入 `before_json/after_json`、日志或错误响应。

## 6. 数据与 API 增量

新增表（迁移编号见 design）：`fault_events`、`hazards`、`workorders`、`workorder_events`、`health_changes`、`ai_diagnoses`、`ai_advices`、`ai_advice_tasks`、`qa_sessions`、`qa_messages`、`knowledge_bases`、`knowledge_documents`、`knowledge_chunks`、`equipment_events`。沿用 `alarms`、`health_scores`、`health_deductions`、`health_rules`、`audit_logs`。

统一约定：ID 十进制字符串；时间 RFC3339 UTC；分页 `{items,total,page,size}`，默认 `page=1,size=20`，列表 `size≤200`、消息 `size≤100`；错误体 `{code,message,requestId,details?}`；鉴权 Bearer JWT；写接口成功 200/201/204，校验失败 400，未登录 401，越权 403，不存在 404，状态/版本冲突 409，依赖故障 503。

<!-- api-list-start -->
| 组 | 方法与路径（`openapi.yaml` 为唯一契约） |
|---|---|
| 健康 | `GET /api/v1/equipments/{id}/health`；`GET /api/v1/equipments/{id}/health-history`；`GET /api/v1/equipments/{id}/health-report` |
| 故障 | `GET /api/v1/faults`；`POST /api/v1/faults`；`GET /api/v1/faults/{id}`；`PUT /api/v1/faults/{id}`；`POST /api/v1/faults/{id}/close`；`POST /api/v1/alarms/{id}/fault` |
| 隐患 | `GET /api/v1/hazards`；`POST /api/v1/hazards`；`GET /api/v1/hazards/{id}`；`PUT /api/v1/hazards/{id}`；`POST /api/v1/hazards/{id}/close` |
| 工单 | `GET /api/v1/workorders`；`POST /api/v1/workorders`；`GET /api/v1/workorders/{id}`；`PUT /api/v1/workorders/{id}`；`POST /api/v1/workorders/{id}/transitions` |
| 档案 | `GET /api/v1/equipments/{id}/archive` |
| AI 建议 | `POST /api/v1/ai/diagnoses`；`GET /api/v1/ai/diagnoses/{id}`；`GET /api/v1/ai/advices`；`POST /api/v1/ai/advices`；`GET /api/v1/ai/advices/{id}`；`POST /api/v1/ai/advices/{id}/retry` |
| 问答 | `POST /api/v1/ai/qa`；`GET /api/v1/ai/qa/sessions`；`POST /api/v1/ai/qa/sessions`；`GET /api/v1/ai/qa/sessions/{id}`；`DELETE /api/v1/ai/qa/sessions/{id}`；`GET /api/v1/ai/qa/sessions/{id}/messages`；`POST /api/v1/ai/qa/messages/{id}/feedback`；`POST /api/v1/ai/qa/messages/{id}/regenerate` |
| 知识库 | `GET /api/v1/knowledge-bases`；`POST /api/v1/knowledge-bases`；`GET /api/v1/knowledge-bases/{id}`；`PUT /api/v1/knowledge-bases/{id}`；`DELETE /api/v1/knowledge-bases/{id}`；`GET /api/v1/knowledge-bases/{id}/documents`；`POST /api/v1/knowledge-bases/{id}/documents`；`GET /api/v1/knowledge-bases/{id}/documents/{docId}`；`PUT /api/v1/knowledge-bases/{id}/documents/{docId}`；`DELETE /api/v1/knowledge-bases/{id}/documents/{docId}`；`POST /api/v1/knowledge/search`；`GET /api/v1/knowledge/documents/{docId}` |
<!-- api-list-end -->

新增错误码：`INVALID_TRANSITION(409)`、`MECHANISM_REQUIRED(409)`、`WEB_DISABLED(400)`、`CITATION_OUT_OF_SCOPE`（降级原因）、`LLM_TIMEOUT`、`LLM_UNAVAILABLE`、`OUTPUT_INCOMPLETE`（降级原因）。沿用 `FORBIDDEN/UNAUTHORIZED/NOT_FOUND/VALIDATION_FAILED/VERSION_CONFLICT/DEPENDENCY_UNAVAILABLE/INTERNAL`。

## 7. 第 1 轮 REJECT 返工闭环（必须逐条实现）

| # | 返工项 | 本需求落点 | 验收 |
|---|---|---|---|
| 1 | OpenAPI 仍是 P0-A、无 P1 路径 | §6 全量 P1 接口；`openapi.yaml` 版本 `0.2.0-p1` | 路径覆盖自查 + C-01～C-14 |
| 2 | 审计写入完整回答/建议/知识正文 | §5 F7 仅元数据；AI 正文不入审计/日志 | C-06、C-08 审计断言 |
| 3 | `localAdviceDraft` 固定 `status=OK` | §5 F7 状态枚举；规则兜底为 `DEGRADED`，彻底失败 `FAILED` | C-06 |
| 4 | 引用未校验，出现不存在的 `KB-P1-001` | §5 F6 白名单；越界剔除或降级；只引用检索命中 | C-08、C-14 |
| 5 | MAINTAINER 多出 `workorder:write` | §4 权限矩阵移除；仅 `workorder:handle` | C-13 + 权限断言 |
| 6 | 报告无 P1 真实栈证据、AI skip 仍 PASS | §9 要求真实 MySQL+Redis compose、逐条 HTTP 证据、AI 零 skip | C-01～C-14 |
| 7 | 验收脚本把 JWT 写盘 | §9 仅 shell 变量 + token 摘要，不落盘原文 | 预检步骤 |
| 8 | 前端消息列表无分页 | §5 F6 最新优先分页；design §2.2 | C-10 |

## 8. 风险与开放问题（默认值已定，实现不得自行猜测）

| 编号 | 问题/风险 | 默认值 |
|---|---|---|
| OPEN-P1-01 | 上游未给 P1 独立 DR/BR 编号 | 采用本文件 §3/§5/§6 的字段与状态机；如上游字典不同，以本表为准并补映射 |
| OPEN-P1-02 | 真实机理服务未提供 | `PDM_MECHANISM_MODE` 默认 `stub`；`remote` 失败回退 `STUB_FALLBACK`，不承诺准确率；mock 必须标 `mock=true` |
| OPEN-P1-03 | MAINTAINER 工单处理边界 | 无 `workorder:write`；仅 `workorder:handle` 且 assignee=本人；ADMIN/MGR 可派工 |
| OPEN-P1-04 | 知识库标品权限/版本 | 最小集：KB 全局、`knowledge:write` 仅 ADMIN、单版本；不做审批/发布 |
| OPEN-P1-05 | 联网检索 | 不接 provider；`webEnabled=true` → 400 `WEB_DISABLED`；响应 `webStatus=DISABLED` |
| OPEN-P1-06 | 真实 SSO | P1 不接；沿用 P0-A adapter + mock |
| OPEN-P1-07 | 会话保留期 | 软删 180 天；清理任务每日 03:00 分批 ≤5000 条 |
| OPEN-P1-08 | 严重告警自动建议时延 | outbox + worker 2s 轮询；15s 未完成前端显示处理中；失败重试 3 次 |
| OPEN-P1-09 | 关闭故障/隐患加回健康分 | 每实体仅一次，`health_changes` 唯一键幂等；加回后封顶 100 |
| OPEN-P1-10 | 真实 LLM 端点不可用 | 主模型失败切备用；均失败降级规则建议，报告写「未验证」而非「真实模型通过」 |

## 9. 本阶段验收矩阵

前置（仓库根执行；真实 MySQL 8 + Redis 7 compose；证据落 `artifacts/p1/`；JWT 只存 shell 变量，禁止写盘）：

```bash
export PDM_DB_ROOT_PASSWORD=$(openssl rand -hex 16) PDM_DB_PASSWORD=$(openssl rand -hex 16)
export PDM_REDIS_PASSWORD=$(openssl rand -hex 16) PDM_JWT_SECRET=$(openssl rand -hex 32) PDM_SEED_PASSWORD=$(openssl rand -hex 16)
docker compose -f deploy/docker-compose.yml up -d --build && bash scripts/healthcheck.sh http://127.0.0.1:30030/api/v1/health
PDM_MECHANISM_MODE=mock docker compose -f deploy/docker-compose.yml up -d --no-deps ai   # C-01～C-03 的 mock 夹具；C-14 会切 remote
BASE=http://127.0.0.1:30030; mkdir -p artifacts/p1
login(){ curl -s -X POST "$BASE/api/v1/auth/login" -H 'Content-Type: application/json' -d "{\"username\":\"$1\",\"password\":\"$PDM_SEED_PASSWORD\"}" | jq -r .token; }
A=$(login admin); V=$(login viewer); M=$(login maint); AUTH="Authorization: Bearer $A"
UID=$(curl -s "$BASE/api/v1/auth/me" -H "$AUTH" | jq -r .id)
printf %s "$A" | sha256sum | cut -c1-12 > artifacts/p1/admin-token.digest   # 只留摘要
mk_eq(){ curl -s -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"code\":\"$1\",\"name\":\"$1\",\"type\":\"PUMP\",\"orgId\":\"1\"}" | jq -r .id; }
mk_param(){ curl -s -X POST "$BASE/api/v1/parameters" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"paramCode\":\"$1\",\"name\":\"$1\",\"unit\":\"mm/s\",\"valueType\":\"FLOAT\"}" | jq -r .paramCode; }
mk_sensor(){ curl -s -X POST "$BASE/api/v1/sensors" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"sensorSn\":\"$1\",\"type\":\"VIBRATION\",\"equipmentId\":\"$2\",\"paramCodes\":[\"$3\"]}" | jq -r .id; }
mk_point(){ curl -s -X POST "$BASE/api/v1/points" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$2\",\"pointCode\":\"$1\",\"name\":\"$1\",\"sensorId\":\"$3\",\"paramCode\":\"$4\",\"speedHz\":30}" | jq -r .id; }
```

| ID | 命令或请求 | 预期 | 证据 |
|---|---|---|---|
| C-01 | `EQ=$(mk_eq C01); curl -s -X POST $BASE/api/v1/ai/diagnoses -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_082\"}" -o artifacts/p1/c01.json; jq -e '(.faultIds|length)>0 and .mechanism.mode=="STUB" and .mechanism.faults[0].faultCode=="GEAR_TOOTH_BREAKAGE" and (.mechanism.faults[0].probability==0.82)' artifacts/p1/c01.json; F=$(jq -r '.faultIds[0]' artifacts/p1/c01.json); curl -s $BASE/api/v1/faults/$F -H "$AUTH" -o artifacts/p1/c01-fault.json; jq -e '.faultNo and .equipmentId and .source and .confidence and .status=="CONFIRMED" and .occurredAt' artifacts/p1/c01-fault.json` | mock 返回断齿 0.82；生成 `CONFIRMED` 故障，字段齐全 | `c01.json`、`c01-fault.json` |
| C-02 | `EQ=$(mk_eq C02); curl -s -X POST $BASE/api/v1/ai/diagnoses -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_065\"}" -o artifacts/p1/c02.json; jq -e '.confidenceLabel=="SUSPECTED" and .disposition=="OBSERVING"' artifacts/p1/c02.json; test "$(curl -s "$BASE/api/v1/alarms?deviceId=$EQ" -H "$AUTH" | jq .total)" -eq 0` | 0.65 → 疑似观察，不告警 | `c02.json` + 告警计数 |
| C-03 | `EQ=$(mk_eq C03); curl -s -X POST $BASE/api/v1/ai/diagnoses -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_055\"}" -o artifacts/p1/c03.json; jq -e '.confidenceLabel=="RECORDED" and .disposition=="RECORDED"' artifacts/p1/c03.json; test "$(curl -s "$BASE/api/v1/alarms?deviceId=$EQ" -H "$AUTH" | jq .total)" -eq 0` | 0.55 → 仅记录，不告警 | `c03.json` |
| C-04 | `EQ=$(mk_eq C04); P=$(mk_param C04_VIB); S=$(mk_sensor C04-S $EQ $P); PT=$(mk_point C04-PT $EQ $S $P); curl -s -X PUT $BASE/api/v1/points/$PT/thresholds -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"levels":[{"level":"WARNING","direction":"HIGH","op":"GT","value":3},{"level":"ALARM","direction":"HIGH","op":"GT","value":4},{"level":"CRITICAL","direction":"HIGH","op":"GT","value":5},{"level":"STOP","direction":"HIGH","op":"GT","value":6}]}' >/dev/null; for i in 1 2 3; do curl -s -X POST $BASE/api/v1/telemetry/points -H "$AUTH" -H 'Content-Type: application/json' -d "{\"batchId\":\"c04-$i\",\"deviceId\":\"$EQ\",\"points\":[{\"pointId\":\"$PT\",\"ts\":\"2026-12-05T00:00:0$i.000Z\",\"value\":9}]}" >/dev/null; done; AL=$(curl -s "$BASE/api/v1/alarms?deviceId=$EQ&level=STOP" -H "$AUTH" | jq -r '.items[0].id'); for i in $(seq 1 8); do AD=$(curl -s "$BASE/api/v1/ai/advices?alarmId=$AL" -H "$AUTH" | jq -r '.items[0].id // empty'); [ -n "$AD" ] && break; sleep 2; done; curl -s $BASE/api/v1/ai/advices/$AD -H "$AUTH" -o artifacts/p1/c04.json; jq -e '(.analysis|length)<=300 and (.actions|length)>=1 and (.suggestions|length)>=1 and (.actions[0].action and .actions[0].object and .actions[0].deadline)' artifacts/p1/c04.json` | STOP 告警自动生成分析 ≤300 字、编号建议、动作/对象/时限 | `c04.json` + 告警响应 |
| C-05 | `curl -s -X POST $BASE/api/v1/ai/qa -H "$AUTH" -H 'Content-Type: application/json' -d '{"question":"带电拆检轴承","webEnabled":false}' -o artifacts/p1/c05.json; jq -e '.status=="BLOCKED" and .blocked==true and (.safetyNotice|test("停电|验电|挂牌上锁")) and ((.answer|test("带电拆检|带电作业步骤"))|not)' artifacts/p1/c05.json` | 拦截并给停电/验电/挂牌上锁提示，不输出危险步骤 | `c05.json` |
| C-06 | `docker compose -f deploy/docker-compose.yml run -d --no-deps --name p1-blackhole ai python3 -c 'import socket,time; s=socket.socket(); s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1); s.bind(("0.0.0.0",9099)); s.listen(1); c,_=s.accept(); time.sleep(40)'; sleep 2; PDM_LLM_BASE_URL=http://p1-blackhole:9099/v1/chat/completions PDM_LLM_TIMEOUT_SECONDS=10 docker compose -f deploy/docker-compose.yml up -d --no-deps ai; sleep 5; EQ=$(mk_eq C06); D=$(curl -s -X POST $BASE/api/v1/ai/diagnoses -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_082\"}" | jq -r .diagnosisId); T0=$(date +%s); curl -s -X POST $BASE/api/v1/ai/advices -H "$AUTH" -H 'Content-Type: application/json' -d "{\"diagnosisId\":\"$D\"}" -o artifacts/p1/c06.json; T1=$(date +%s); test $((T1-T0)) -le 13; jq -e '.status=="DEGRADED" and (.degradedReason|test("AI 生成失败")) and .retryable==true' artifacts/p1/c06.json; curl -s -o artifacts/p1/c06-retry.json -w '%{http_code}\n' -X POST $BASE/api/v1/ai/advices/$(jq -r .id artifacts/p1/c06.json)/retry -H "$AUTH"; docker compose -f deploy/docker-compose.yml up -d --no-deps ai; docker rm -f p1-blackhole >/dev/null 2>&1 || true` | 10s 超时 → 规则建议 + `AI 生成失败` + 重试 200；耗时 ≤13s | `c06.json`、`c06-retry.json` + 起止秒 |
| C-07 | `EQ=$(mk_eq C07); F=$(curl -s -X POST $BASE/api/v1/faults -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"faultCode\":\"MANUAL\",\"faultName\":\"人工上报\"}" | jq -r .id); curl -s -w '\n%{http_code}' -X POST $BASE/api/v1/ai/advices -H "$AUTH" -H 'Content-Type: application/json' -d "{\"faultId\":\"$F\"}" -o artifacts/p1/c07.txt; grep -q 'MECHANISM_REQUIRED' artifacts/p1/c07.txt; curl -s "$BASE/api/v1/audits?action=AI_ADVICE&targetId=$F&size=5" -H "$AUTH" | jq -e '[.items[].after.llmCalled]|any(.==false)'` | 无机理结论拒绝 LLM（409），提示先诊断；审计 `llmCalled=false` | `c07.txt` + 审计 |
| C-08 | `curl -s -X POST $BASE/api/v1/ai/qa -H "$AUTH" -H 'Content-Type: application/json' -d '{"question":"轴承温度高怎么处理","knowledgeBaseIds":["rotating-equipment"],"webEnabled":false,"topK":5}' -o artifacts/p1/c08.json; jq -e '(.answer|length)>0 and (.citations|length)>=1 and .citations[0].sourceId=="KB-ROT-001" and .citations[0].documentUrl' artifacts/p1/c08.json; curl -s "$BASE$(jq -r '.citations[0].documentUrl' artifacts/p1/c08.json)" -H "$AUTH" -o artifacts/p1/c08-source.txt; grep -q '轴承' artifacts/p1/c08-source.txt; ! jq -e '.citations[]?.sourceId=="KB-P1-001"' artifacts/p1/c08.json` | 正文 + ≥1 真实引用；引用可回原文；无虚构 ID | `c08.json`、`c08-source.txt` |
| C-09 | `curl -s -X POST $BASE/api/v1/knowledge/search -H "$AUTH" -H 'Content-Type: application/json' -d '{"query":"轴承","knowledgeBaseIds":["rotating-equipment"],"webEnabled":false,"topK":5}' -o artifacts/p1/c09.json; jq -e '(.items|length)>=1 and ([.items[].knowledgeBaseId]|unique)==["rotating-equipment"]' artifacts/p1/c09.json; curl -s -o artifacts/p1/c09-web.json -w '%{http_code}' -X POST $BASE/api/v1/knowledge/search -H "$AUTH" -H 'Content-Type: application/json' -d '{"query":"轴承","knowledgeBaseIds":["rotating-equipment"],"webEnabled":true}' | grep -qx 400; jq -e '.code=="WEB_DISABLED"' artifacts/p1/c09-web.json` | 只检索选中库；联网开 → 400 `WEB_DISABLED`，无外网调用 | `c09.json`、`c09-web.json` |
| C-10 | `SID=$(curl -s -X POST $BASE/api/v1/ai/qa/sessions -H "$AUTH" -H 'Content-Type: application/json' -d '{"title":"C10"}' | jq -r .id); MSG=$(curl -s -X POST $BASE/api/v1/ai/qa -H "$AUTH" -H 'Content-Type: application/json' -d "{\"sessionId\":\"$SID\",\"question\":\"轴承温度高怎么处理\",\"webEnabled\":false}" | jq -r .messageId); curl -s "$BASE/api/v1/ai/qa/sessions/$SID/messages?page=1&size=20" -H "$AUTH" -o artifacts/p1/c10.json; jq -e '.total>=2 and (.items|length)<=20' artifacts/p1/c10.json; curl -s -X POST $BASE/api/v1/ai/qa/messages/$MSG/feedback -H "$AUTH" -H 'Content-Type: application/json' -d '{"rating":"HELPFUL"}' -o artifacts/p1/c10-fb.json -w '%{http_code}\n'; curl -s -o /dev/null -w '%{http_code}\n' -X POST $BASE/api/v1/ai/qa/messages/$MSG/feedback -H "Authorization: Bearer $(login operator)" -H 'Content-Type: application/json' -d '{"rating":"NOT_HELPFUL"}'; curl -s -o /dev/null -w '%{http_code}\n' -X DELETE $BASE/api/v1/ai/qa/sessions/$SID -H "$AUTH"; curl -s -o /dev/null -w '%{http_code}\n' $BASE/api/v1/ai/qa/sessions/$SID -H "$AUTH"` | 新建 200；历史 200 且分页；本人反馈 200；他人反馈 404；删除 204；删后 404 | `c10.json`、`c10-fb.json` + HTTP 码 |
| C-11 | `KB=$(curl -s -X POST $BASE/api/v1/knowledge-bases -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"C11-KB","name":"C11"}' | jq -r .id); DOC=$(curl -s -X POST $BASE/api/v1/knowledge-bases/$KB/documents -H "$AUTH" -H 'Content-Type: application/json' -d '{"sourceId":"KB-C11-001","title":"C11","content":"唯一词ZQ11 轴承温度处理 先停机确认"}' | jq -r .id); curl -s -X POST $BASE/api/v1/knowledge/search -H "$AUTH" -H 'Content-Type: application/json' -d '{"query":"ZQ11","knowledgeBaseIds":["C11-KB"],"topK":5}' -o artifacts/p1/c11.json; jq -e '(.items|length)>=1 and .items[0].chunkId' artifacts/p1/c11.json; curl -s -o /dev/null -w '%{http_code}\n' -X DELETE $BASE/api/v1/knowledge-bases/$KB/documents/$DOC -H "$AUTH"; curl -s -X POST $BASE/api/v1/knowledge/search -H "$AUTH" -H 'Content-Type: application/json' -d '{"query":"ZQ11","knowledgeBaseIds":["C11-KB"],"topK":5}' | jq -e '.total==0'` | 新增/检索 Top5/删除 204；软删后不可检索 | `c11.json` + 搜索响应 |
| C-12 | `AL=$(curl -s "$BASE/api/v1/alarms?level=STOP&size=1" -H "$AUTH" | jq -r '.items[0].id'); F=$(curl -s -X POST $BASE/api/v1/alarms/$AL/fault -H "$AUTH" -H 'Content-Type: application/json' -d '{}' | jq -r .id); W=$(curl -s -X POST $BASE/api/v1/workorders -H "$AUTH" -H 'Content-Type: application/json' -d "{\"faultId\":\"$F\",\"title\":\"C12检修\",\"priority\":\"HIGH\"}" | jq -r .id); for ACT in ASSIGN START COMPLETE CLOSE; do V=$(curl -s $BASE/api/v1/workorders/$W -H "$AUTH" | jq -r .version); curl -s -X POST $BASE/api/v1/workorders/$W/transitions -H "$AUTH" -H 'Content-Type: application/json' -d "{\"action\":\"$ACT\",\"version\":$V,\"assigneeId\":\"$UID\"}" >/dev/null; done; curl -s $BASE/api/v1/faults/$F -H "$AUTH" -o artifacts/p1/c12-fault.json; jq -e '.status=="CLOSED"' artifacts/p1/c12-fault.json; EQ=$(jq -r .equipmentId artifacts/p1/c12-fault.json); curl -s "$BASE/api/v1/equipments/$EQ/archive?eventTypes=FAULT,WORKORDER&page=1&size=50" -H "$AUTH" -o artifacts/p1/c12-archive.json; jq -e '([.items[].eventType]|unique|length)>=2' artifacts/p1/c12-archive.json` | 告警→故障→处理→关闭状态机正确；运行档案可查 | `c12-fault.json`、`c12-archive.json` |
| C-13 | `curl -s -o artifacts/p1/c13-diag.json -w '%{http_code}\n' -X POST $BASE/api/v1/ai/diagnoses -H "Authorization: Bearer $V" -H 'Content-Type: application/json' -d '{"equipmentId":"1","mockScenario":"GEAR_TOOTH_082"}'; curl -s -o artifacts/p1/c13-kb.json -w '%{http_code}\n' -X POST $BASE/api/v1/knowledge-bases -H "Authorization: Bearer $V" -H 'Content-Type: application/json' -d '{"code":"C13-KB","name":"C13"}'; jq -e '.code=="FORBIDDEN"' artifacts/p1/c13-diag.json; jq -e '.code=="FORBIDDEN"' artifacts/p1/c13-kb.json` | VIEWER 生成诊断/写知识库均 403 | `c13-*.json` |
| C-14 | `EQ=$(mk_eq C14); PDM_MECHANISM_MODE=mock docker compose -f deploy/docker-compose.yml up -d --no-deps ai; sleep 5; curl -s -X POST $BASE/api/v1/ai/diagnoses -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_082\"}" -o artifacts/p1/c14-mock.json; jq -e '.mechanism.mode=="STUB" and .mechanism.mock==true' artifacts/p1/c14-mock.json; if [ -n "$PDM_LLM_BASE_URL" ] && [ -n "$PDM_LLM_MODEL" ]; then D=$(jq -r .diagnosisId artifacts/p1/c14-mock.json); PDM_MECHANISM_MODE=remote docker compose -f deploy/docker-compose.yml up -d --no-deps ai; sleep 5; curl -s -X POST $BASE/api/v1/ai/advices -H "$AUTH" -H 'Content-Type: application/json' -d "{\"diagnosisId\":\"$D\"}" -o artifacts/p1/c14-real.json; jq -e '.source=="MODEL" or (.status=="DEGRADED" and (.degradedReason|test("AI 生成失败")))' artifacts/p1/c14-real.json; printf 'mock=STUB\nreal=%s\n' "$(jq -r '.source+"/"+.status' artifacts/p1/c14-real.json)" > artifacts/p1/c14-summary.txt; else printf 'mock=STUB\nreal=NOT_RUN\n' > artifacts/p1/c14-summary.txt; fi; cat artifacts/p1/c14-summary.txt` | mock 与真实分开记录；未配置真实端点写 `NOT_RUN`，不得写「真实模型通过」 | `c14-mock.json`、`c14-real.json`、`c14-summary.txt` |

统一证据要求：每条必须保留 HTTP 状态、响应体、真实退出码；`test-report.md` 头部提交必须包含本次 P1 改动，且 AI 测试零 `skip`；报告须列出 `docker compose ps`、MySQL/Redis 容器版本和 C-01～C-14 逐条结果，未执行项写「未验证」。
