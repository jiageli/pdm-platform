# P1 业务闭环与 AI — 需求规格
> 阶段：P1｜标签：`pdm`、`p1`｜平台工作项：issue-1796189582975853076｜来源：本地（无外部 ID）
> 阶段匹配依据：任务标题前缀 `P1` 命中 `delivery.yaml` 的 `phases.P1`，阶段文档为 `docs/requirement/phases/P1-closed-loop-ai.md`。
> 依据：该阶段文档、`docs/requirement/overview.md`、`docs/architecture.md`、任务书 P1 范围/硬验收 C-01～C-14、第 1～4 轮独立评审（`review.md`）。
> 本版为第 4 轮 REJECT（证据未闭环/模型原文/关闭状态机/健康明细/AI 建议越权）后的返工基线；§7 固化 R1～R3 返工项，下游实现与验收不得回退。
## 1. 目标与成功标准
1. 告警可转故障；故障/隐患可上报、处理、关闭；工单状态机正确；设备运行档案可查。
2. 严重告警自动生成「数据分析 ≤300 字 + 编号建议」，建议含动作/对象/时限与安全提示，可追踪、可重试。
3. AI 失败自动降级规则建议并标注「AI 生成失败」与原因；无机理结论禁止调用 LLM；状态不得伪造。
4. 智能问答支持会话、历史分页、知识库多选、引用回原文、复制、重生成、反馈。
5. 知识库最小 CRUD + Top5 检索；软删后不可检索；引用只允许本次检索命中 ID。
6. 权限与数据范围：VIEWER 诊断/写知识 403；MAINTAINER 不得派工/改单；按 id 的写操作在事务内校验 org，越权 403 且零写入（含健康分/档案/审计）；审计只留元数据。 闭环真实性：故障/隐患仅从 `HANDLING` 关闭；健康快照/报告同时含告警扣分；`/ai/advices` 先 scope 后机理判定；AI 证据只留摘要与哈希。
## 2. 非目标（本阶段明确不做）
真实模型训练/标注/微调；知识库标品完整版（版本/审批/细粒度权限）；真实 SSO/能源平台联调；联网检索 provider；向量数据库；完整工单排班/备件/成本；消息全文搜索；跨用户读取他人会话；真实机理模型准确率承诺。
## 3. 编号覆盖（本阶段口径）

| 编号 | 本阶段要求 | 程度 |
|---|---|---|
| AI-00 | 机理模型只做 adapter（`remote`/`stub`/`STUB_FALLBACK`），不内置训练算法 | 完整 |
| AI-01 | 置信度 ≥0.75 确认 / 0.60～0.75 疑似观察 / <0.60 仅记录；规则桩带 `stub` 标注 | 完整 |
| AI-02 | 诊断建议：数据分析 + 编号建议 + 动作/对象/时限 + 安全提示 | 完整 |
| AI-03 | 知识库问答：Top5、多库选择、引用、无命中「不知道」 | 完整 |
| AI-04 | 超时/重试/熔断/规则降级，降级原因可追溯 | 完整 |
| AI-11 | 建议结构固定：`analysis/suggestions/actions/safetyNotice/citations` | 完整 |
| AI-12 | 单次超时 10s、快速错误重试 2 次、连续 3 次失败熔断 60s、同步总预算 12s | 完整 |
| AI-13 | 安全校验：危险操作/绝对化/超范围；命中即拦截或降级，不输出危险步骤 | 完整 |
| AI-14 | 引用白名单：只允许本次检索命中的 `chunkId/sourceId`，越界剔除或降级 | 完整 |
| AI-21 / FR-11-01～05 | 问答、会话新建/历史/删除、反馈、重生成、复制（复制为前端行为） | 完整 |
| 4.2.3 / 4.2.4 | 故障清单（来源/置信度/等级/状态/处理人/关闭时间）；隐患上报/定级/整改/关闭 | 完整 |
| 4.3 / 4.5.1 | AI 检修建议与告警自动建议；健康度快照与健康诊断报告（扣分明细/Top 故障/建议） | 完整 |
| 4.5.3 | 知识库最小 CRUD + 文档 CRUD + Top5 检索（不做标品权限/版本） | 最小集 |
| DR-05～07 / BR-07～09 / UR-03～04 | 故障/隐患/工单/档案字段与状态机；5 角色组织闭包；P1 权限码（OPEN-P1-01） | 完整 |
| NFR-02 / NFR-06 / IMP-01～02 | 鉴权/审计/日志脱敏/时延与资源上限；P1 不新增导入导出 | 部分/不变 |
## 4. 角色、数据范围与权限
组织闭包与数据范围沿用 P0-A：ADMIN 全部；其余角色按 `org_closure`；VIEWER 仅本组织（不含下级）。P1 业务表均带 `org_id`，列表/详情/统计先过数据范围 SQL；QA 会话与消息按 `user_id` 私有，ADMIN 也不得通过 API 读他人会话正文。

| 权限码 | ADMIN | DEVICE_MANAGER | OPERATOR | MAINTAINER | VIEWER |
|---|---|---|---|---|---|
| `health:read` / `archive:read` | ✓ | ✓ | ✓ | ✓ | ✓ |
| `fault:read` / `hazard:read` / `workorder:read` | ✓ | ✓ | ✓ | ✓ | ✓ |
| `fault:write` / `hazard:write` | ✓ | ✓ | ✓ | ✓ | — |
| `workorder:write`（创建/改单/派工/取消） | ✓ | ✓ | — | **—** | — |
| `workorder:handle`（仅本人被派工单的 START/COMPLETE/CLOSE） | ✓ | ✓ | — | ✓ | — |
| `ai:diagnose`（生成诊断/建议） | ✓ | ✓ | ✓ | ✓ | **—** |
| `ai:ask`（问答，含会话/反馈/重生成） | ✓ | ✓ | ✓ | ✓ | ✓ |
| `knowledge:read` | ✓ | ✓ | ✓ | ✓ | ✓ |
| `knowledge:write`（KB/文档 CRUD） | ✓ | — | — | — | — |
| `audit:read` | 全部 | 本组织闭包（非 NULL） | — | — | — |
- MAINTAINER **不得**拥有 `workorder:write`；`ASSIGN` 动作属于派工，服务层必须额外校验 `workorder:write`，MAINTAINER 一律 403。`workorder:handle` 只能对 `assignee_id=当前用户` 的工单 START/COMPLETE/CLOSE。
- **写路径数据范围（P0 强制）**：对 `faults/hazards/workorders` 的 PUT、close、transitions 等按 id 写操作，统一 `BEGIN → SELECT ... FOR UPDATE` 锁行 → **任何写入前**校验 `scope.Contains(row.OrgID)` 以及设备/关联故障/关联隐患的 `org_id`；不通过则 `ROLLBACK` 返回 403（id 不存在 404）。禁止「先 UPDATE、提交后再查 scope、再返回 403」。事务内副作用（`health_scores`、`health_changes`、`equipment_events`、`audit_logs`）必须在校验之后。
- `TransitionWorkOrder` 必须校验工单、设备、关联 `faultId/hazardId` 同 org 且均在调用者范围；不满足 403，禁止级联关闭/回补/写档案/写审计。
- `CreateHazard` 的 `(source_type,source_id)` 幂等查询必须带 org 条件；跨组织命中返回 404/409，响应体不得包含他组织隐患数据。
- 所有写接口服务层二次鉴权；不得只靠前端隐藏按钮。VIEWER 调诊断/写知识库必须 403 `FORBIDDEN`（C-13）。
## 5. 功能规约
### F1 告警转故障与故障清单
- `POST /api/v1/alarms/{id}/fault`：从 OPEN 告警生成故障，幂等键 `(alarm_id)`；重复转换返回既有故障 200；告警不存在 404/越权 403。
- 故障字段：`faultNo,equipmentId,orgId,source(ALARM|MECHANISM|MANUAL),sourceId,alarmId,faultCode,faultName,confidence,confidenceLabel,severity,status,description,evidence[],mechanismMode,modelVersion,occurredAt,closedAt,version`。
- 置信度：≥0.75 → `CONFIRMED`；0.60～0.75 → `SUSPECTED` + 状态 `OBSERVING`，不产生新告警；<0.60 → `RECORDED`，只记录。C-01 断齿 0.82 必须生成字段齐全的 `CONFIRMED` 故障。
- 状态机：`RECORDED|OBSERVING→CONFIRMED→HANDLING→CLOSED`，任一未关闭态可 `IGNORED`；`CLOSED` 终态；`CloseFault` 仅允许 `HANDLING`（已 `CLOSED` 重复关闭返回 200 幂等），其余状态 409 `INVALID_TRANSITION`；审计 `before.status` 必须写实际状态；PUT 带 `version`，冲突 409。
- 按 id 的 PUT/close 必须遵守 §4「写路径数据范围」；审计挂在成功提交之后。
### F2 隐患清单
- `POST/GET/PUT /api/v1/hazards`、`POST /api/v1/hazards/{id}/close`；来源可为故障、巡检或人工；幂等键 `(source_type,source_id)`，人工上报用请求幂等键。
- 幂等查询必须含 `org_id`；跨组织同 `source_type/source_id` 返回 404/409 且不返回记录（P1-4）。
- 状态机 `OPEN→HANDLING→CLOSED`，可 `IGNORED`；`CloseHazard` 仅允许 `HANDLING`（已 `CLOSED` 重复关闭 200 幂等），其余 409 且不改分数/档案/审计；关闭写 `closedAt/closeNote` 与实际 `before.status`；未关闭隐患扣 15 分，关闭加回。
### F3 工单与健康分回补
- `POST /api/v1/workorders` 可从 `faultId` 或 `hazardId` 创建；`orderNo` 全局唯一；状态 `PENDING→ASSIGNED→IN_PROGRESS→DONE→CLOSED`，`CANCELLED` 可从非终态进入；迁移 `POST /workorders/{id}/transitions`，body `{action,version,assigneeId?,note?,closeNote?}`；非法 409。
- `ASSIGN` 需 `workorder:write`；`START/COMPLETE/CLOSE` 需 `workorder:handle` 且 assignee=本人（持有 `workorder:write` 者不受此限）。MAINTAINER 自派后处理属越权，必须 403（N-06）。
- 关单（`CLOSE`）仅从 `DONE`；同一事务内锁并校验工单/设备/关联故障/隐患 → 关闭关联 → `health_changes` 写一条 `RESTORE`（唯一键幂等，+30/+15，封顶 100）→ 写运行档案/审计；任一步失败整体回滚且零写入。
- `orderNo/faultNo/hazardNo` 由服务端按 `P1-{TYPE}-{yyyyMMdd}-{seq}` 生成，客户端指定无效。
### F4 健康度与健康诊断报告
- 扣分表：故障 -30 / 隐患 -15 / 特别严重 -20 / 严重 -15 / 一般 -10 / 轻微 -3；等级 健康≥90、亚健康≥70、故障≥60、严重故障<60；同一 `dedupKey` 同日只扣一次。
- `GET /equipments/{id}/health`、`/health-history`（分页）、`/health-report`（当前分/等级、近 30 日扣分明细、Top3 故障与规则建议）；明细必须合并 P1 `health_changes` 与 P0-B `health_deductions`（含 `restored`），每条带 `sourceType=ALARM|FAULT|HAZARD`、`sourceId`、`kind=DEDUCT|RESTORE`、带符号 `delta`；`Σdelta + 100` 必须对账到 `score`（0～100），不得只查 `health_changes`；报告不调用 LLM。
### F5 AI 诊断、建议与自动化
- `POST /api/v1/ai/diagnoses`：后端读取设备/测点/告警，调用机理 adapter；`mode=STUB` 时 `mock=true`、`modelVersion=rules-stub-v1`，不得声称训练模型。测试夹具 `mockScenario`（仅 mock 模式）：`GEAR_TOOTH_082/065/055` → 0.82/0.65/0.55。
- 机理候选 ≥0.60 才可调用 LLM；无候选/工况未知/缺转速 → `NO_MECHANISM`，`llmCalled=false`。
- `POST /api/v1/ai/advices` 必须先按 `diagnosisId/faultId/alarmId` 解析设备并 `loadEquipmentInScope`，**再**判断机理；跨组织一律 403 且零审计/零副作用。无机理结论 409 `MECHANISM_REQUIRED`（C-07），提示先诊断并写 `llmCalled=false` 审计（仅本组织拒绝也写）。
- 建议结构：`analysis` ≤300 字；`suggestions` ≥1 条编号；`actions[]` 含 `action/object/frequency/deadline`；涉停机/拆解/电气必带 `safetyNotice`；引用只能来自检索命中。
- 严重告警（CRITICAL/STOP）同事务写 `ai_advice_tasks` outbox；worker 每 2s **按 id 游标分批**（每批 ≤10）+ `NOT EXISTS` 去重，禁止只扫最新 N 条；任务置 `PROCESSING` 时写 `locked_by/locked_until` 租约，超时可回收；`org_id` 取告警设备的 `org_id`；失败重试 3 次后 `FAILED`，支持 `POST /ai/advices/{id}/retry`。
### F6 问答、会话、知识库与引用
- `POST /api/v1/ai/qa`：`sessionId` 可空（空则新建）；`knowledgeBaseIds` 传 KB `code`，只检索选中库；`webEnabled=true` 一律 400 `WEB_DISABLED`，不发起任何外网请求（C-09）。
- 会话/消息：新建 200；`GET .../messages?page&size` 返回 `{items,total,page,size}`，`page=1` 是最新 N 条并按时间正序展示，`page=2` 更早；删除 204（软删，消息保留 180 天后**按消息 id 游标分批 ≤5000 行**清理，时区 `PDM_CLEANUP_TZ` 默认 `Asia/Shanghai`）；反馈 200；重生成 200 并保留版本链与**原问题所选 knowledgeBaseIds**（无选择则沿用会话最近一次），不得退化为全部可见库。
- 权限：会话仅 owner 可读写删；他人 404；反馈只能针对本人会话消息。
- 知识库：KB 与文档 CRUD；删除 204 软删并级联隐藏切片；`POST /knowledge/search` Top5；`GET /knowledge/documents/{docId}` 供引用回原文。
- 引用白名单：后端只把本次命中（≤5 个 `chunkId`）传 AI；越界引用剔除；有效引用为 0 或依赖越界 → 降级 `source=RAG`、`status=DEGRADED`、`CITATION_OUT_OF_SCOPE`。C-08 必须引用真实 `KB-ROT-001`，禁止 `KB-P1-001`。
### F7 安全、降级、审计与凭据
- 输入命中「带电拆检」等危险操作 → `status=BLOCKED`、`blocked=true`、`suggestions=[]`、`safetyNotice` 说明停电/验电/挂牌上锁；不调用 LLM，不输出危险步骤（C-05）。
- 输出校验：`analysis` 超 300 字、建议无编号或缺动作/对象/时限、安全二次命中 → 降级，不截断冒充通过。
- 状态如实：`OK`/`DEGRADED`/`FAILED`/`BLOCKED`/`NO_HIT`/`NO_MECHANISM`；`localAdviceDraft` 不得固定 `OK`；降级带 `degradedReason`（含「AI 生成失败」）与 `retryable`；`citations=[]` 时 `citationMode=GENERAL`（P2-1）。`llmCalled` 仅在**实际向 LLM 发出请求**时为 true；熔断 OPEN/未发请求/输入拦截必须 false（P2-2）。
- 审计只存元数据：`action,targetType,targetId,actorId,orgId,requestId,ip,status,answerLength,questionLength,citationIds,modelVersion,provider,llmCalled,durationMs,degraded,degradedReasonCode,sessionId,messageId`；`targetType` 合法集合为 17 类：P0 `equipment/parameter/sensor/point/threshold/import` + P1 `fault/hazard/workorder/ai_diagnosis/ai_advice/qa_session/qa_message/knowledge_base/knowledge_document/alarm/device_token`；正文/问题/知识内容/模型原文/prompt/base_url/API key 不得进入 `before_json/after_json`、日志、错误响应、报告或 `artifacts/`；C-04/C-05/C-06/C-08/C-10/C-14 证据只落状态/长度/引用 ID/模型版本/耗时/降级码与 sha256。
## 6. 数据与 API 增量
新增表（迁移见 design）：`fault_events`、`hazards`、`workorders`、`workorder_events`、`health_changes`、`ai_diagnoses`、`ai_advices`、`ai_advice_tasks`、`qa_sessions`、`qa_messages`、`knowledge_bases`、`knowledge_documents`、`knowledge_chunks`、`equipment_events`；沿用 `alarms`、`health_scores`、`health_deductions`、`health_rules`、`audit_logs`。
统一约定：ID 十进制字符串；时间 RFC3339 UTC；分页 `{items,total,page,size}`，默认 `page=1,size=20`，列表 `size≤200`、消息 `size≤100`；错误体 `{code,message,requestId,details?}`；Bearer JWT；写成功 200/201/204，校验 400，未登录 401，越权 403，不存在 404，冲突 409，依赖故障 503。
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
错误码：`INVALID_TRANSITION(409)`、`MECHANISM_REQUIRED(409)`、`WEB_DISABLED(400)`、降级原因 `CITATION_OUT_OF_SCOPE/LLM_TIMEOUT/LLM_UNAVAILABLE/OUTPUT_INCOMPLETE/CIRCUIT_OPEN`；沿用 `FORBIDDEN/UNAUTHORIZED/NOT_FOUND/VALIDATION_FAILED/VERSION_CONFLICT/DEPENDENCY_UNAVAILABLE/INTERNAL`。
## 7. 第 1～3 轮 REJECT 返工闭环（必须逐条实现）
第 1 轮 7 项 + 消息分页已并入：OpenAPI `0.2.1-p1` 全量 P1 路径；审计仅元数据；降级状态三态；引用白名单；MAINTAINER 无 `workorder:write`；真实栈 C 表；JWT 不落盘；消息最新优先分页。第 2 轮新增：

| # | 评审项 | 本需求落点 | 验收 |
|---|---|---|---|
| R2-1 (P0) | UpdateFault/CloseFault/UpdateHazard/CloseHazard/UpdateWorkOrder 先写后校验；TransitionWorkOrder 无 scope | §4 写路径数据范围、§5 F1/F2/F3 | N-01～N-05 |
| R2-2 (P1) | MAINTAINER 经 `ASSIGN` 自派后 START/COMPLETE/CLOSE | §4 权限表、§5 F3 | N-06 |
| R2-3 (P1) | CreateHazard 幂等查询无 org，跨组织返回他人记录 | §5 F2 | N-07 |
| R2-4 (P1) | test-report 非最终 HEAD、无 C-01～C-14 真实栈证据 | §9 证据要求 | 报告头 HEAD + C 表 |
| R2-5 (P1) | C-14 真实 LLM `NOT_RUN` | §5 F7、§9 C-14 | C-14 mock/真实分列 |
| R2-6 (P2) | 降级 `citationMode=KB` 但 `citations=[]` | §5 F7 | N-08 |
| R2-7 (P2) | outbox 只扫最新 20 条、PROCESSING 无租约、principal org 错 | §5 F5 | 服务层测试 + 代码审查 |
| R2-8 (P2) | AI 验收跑 venv 而非 compose 容器；token digest 不一致 | §9 证据要求 | compose `ai` 健康检查 + 同源重跑 |

**第 3 轮（第 4 次评审）新增，全部为 MUST：**

| # | 评审项 | 本需求落点 | 验收 |
|---|---|---|---|
| R3-1 | C-08/C-10 证据含真实模型 answer/content/snippet 原文 | §5 F7、§9 证据 | 存量 tracked artifacts 替换为摘要、仓库 grep 无原文；git 历史重写由平台/人工决定 |
| R3-2 | CloseFault/CloseHazard 可跳过 HANDLING，审计 from 伪造 | §5 F1/F2 | N-09/N-10 |
| R3-3 | 健康快照/报告漏 P0-B 告警扣分 | §5 F4 | N-11 |
| R3-4 | `/ai/advices` 无机理分支先写审计，跨组织 409 | §5 F5 | N-12 |
| R3-5 | test-report 非最终 HEAD、无 C 表；AI 测试 skip | §9 | 报告头=HEAD、C 表 14 行、零 skip |
| R3-6 | 审计 targetType 枚举缺 P1 类型 | §5 F7 | N-13 |
| R3-7 | `llmCalled` 熔断/未发请求仍 true | §5 F7 | N-14 |
| R3-8 | 重生成丢知识库选择；清理按会话 | §5 F6 | 单测 + 代码审查 |
## 8. 风险与开放问题（默认值已定，实现不得自行猜测）

| 编号 | 问题/风险 | 默认值 |
|---|---|---|
| OPEN-P1-01 | 上游未给 P1 独立 DR/BR 编号 | 采用本文件 §5/§6 字段与状态机；上游字典不同以本表为准 |
| OPEN-P1-02 | 真实机理服务未提供 | `PDM_MECHANISM_MODE` 默认 `stub`；`remote` 失败回退 `STUB_FALLBACK`；mock 必须 `mock=true`，不承诺准确率 |
| OPEN-P1-03 | MAINTAINER 工单边界 | 无 `workorder:write`；`ASSIGN` 403；`handle` 仅 assignee=本人 |
| OPEN-P1-04 | 知识库标品权限/版本 | 最小集：KB 全局、`knowledge:write` 仅 ADMIN、单版本、无审批 |
| OPEN-P1-05 | 联网检索 | 不接 provider；`webEnabled=true` 400，响应 `webStatus=DISABLED` |
| OPEN-P1-06 | 真实 SSO | P1 不接；沿用 P0-A adapter + mock |
| OPEN-P1-08 | 严重告警建议时延 | outbox + 2s 轮询；15s 未完成前端显示处理中；失败重试 3 次 |
| OPEN-P1-09 | 关闭回补健康分 | 每实体仅一次，`health_changes` 唯一键幂等，封顶 100 |
| OPEN-P1-10 | 真实 LLM 不可用 | 主模型失败切备用，均失败降级规则建议；报告分列 mock/真实，禁止写「真实模型通过」 |
| OPEN-P1-11 | 跨组织写误判 | 统一 403 + 零写入（不做「先写后 403」）；404 仅用于 id 不存在 |
| OPEN-P1-12 | 审计 targetType 字典 | 扩展为 17 类（P0 六类 + P1 十一类），不做任意字符串 |
| OPEN-P1-13 | 清理时区/批量 | 默认 `Asia/Shanghai` 03:00；按消息 id 游标 ≤5000 行/批 |
| OPEN-P1-14 | 关闭幂等边界 | 已 CLOSED 重复关闭 200 不变；IGNORED/其他状态 409 |
## 9. 本阶段验收矩阵
前置（仓库根执行；真实 MySQL 8 + Redis 7 compose；证据落 `artifacts/p1/`；JWT 只存 shell 变量）：
```bash
export PDM_DB_ROOT_PASSWORD=$(openssl rand -hex 16) PDM_DB_PASSWORD=$(openssl rand -hex 16) PDM_REDIS_PASSWORD=$(openssl rand -hex 16) PDM_JWT_SECRET=$(openssl rand -hex 32) PDM_SEED_PASSWORD=$(openssl rand -hex 16)
docker compose -f deploy/docker-compose.yml up -d --build && bash scripts/healthcheck.sh http://127.0.0.1:30030/api/v1/health
BASE=http://127.0.0.1:30030; E=artifacts/p1; mkdir -p $E; docker compose -f deploy/docker-compose.yml ps > $E/compose-ps.txt
login(){ curl -s -X POST "$BASE/api/v1/auth/login" -H 'Content-Type: application/json' -d "{\"username\":\"$1\",\"password\":\"$PDM_SEED_PASSWORD\"}" | jq -r .token; }
A=$(login admin); V=$(login viewer); M=$(login maint); B=$(login mgr-b); AUTH="Authorization: Bearer $A"; BAUTH="Authorization: Bearer $B"; MAUTH="Authorization: Bearer $M"
UID=$(curl -s "$BASE/api/v1/auth/me" -H "$AUTH" | jq -r .user.id); printf %s "$A" | sha256sum | cut -c1-12 > $E/admin-token.digest
mk_eq(){ curl -s -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"code\":\"$1\",\"name\":\"$1\",\"type\":\"PUMP\",\"orgId\":\"${2:-1}\"}" | jq -r .id; }
mk_fault(){ curl -s -X POST "$BASE/api/v1/faults" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$1\",\"faultCode\":\"$2\",\"faultName\":\"$2\"}" | jq -r .id; }
mk_param(){ curl -s -X POST "$BASE/api/v1/parameters" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"paramCode\":\"$1\",\"name\":\"$1\",\"unit\":\"mm/s\",\"valueType\":\"FLOAT\"}" | jq -r .paramCode; }
mk_sensor(){ curl -s -X POST "$BASE/api/v1/sensors" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"sensorSn\":\"$1\",\"type\":\"VIBRATION\",\"equipmentId\":\"$2\",\"paramCodes\":[\"$3\"]}" | jq -r .id; }
mk_point(){ curl -s -X POST "$BASE/api/v1/points" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$2\",\"pointCode\":\"$1\",\"name\":\"$1\",\"sensorId\":\"$3\",\"paramCode\":\"$4\",\"speedHz\":30}" | jq -r .id; }
```

| ID | 命令或请求 | 预期 | 证据 |
|---|---|---|---|
| C-01 | `EQ=$(mk_eq C01); curl -s -X POST $BASE/api/v1/ai/diagnoses -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_082\"}" -o $E/c01.json; jq -e '(.faultIds|length)>0 and .mechanism.mode=="STUB" and .mechanism.mock==true and (.mechanism.faults[0].probability==0.82)' $E/c01.json; F=$(jq -r '.faultIds[0]' $E/c01.json); curl -s $BASE/api/v1/faults/$F -H "$AUTH" -o $E/c01-fault.json; jq -e '.faultNo and .equipmentId and .orgId and .source=="MECHANISM" and .confidence==0.82 and .status=="CONFIRMED" and .occurredAt' $E/c01-fault.json` | 断齿 0.82 生成字段齐全的 `CONFIRMED` 故障 | `c01.json`、`c01-fault.json` |
| C-02 | `EQ=$(mk_eq C02); curl -s -X POST $BASE/api/v1/ai/diagnoses -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_065\"}" -o $E/c02.json; jq -e '.confidenceLabel=="SUSPECTED" and .disposition=="OBSERVING"' $E/c02.json; test "$(curl -s "$BASE/api/v1/alarms?deviceId=$EQ" -H "$AUTH" | jq .total)" -eq 0` | 0.65 → 疑似观察，不告警 | `c02.json` + 告警计数 |
| C-03 | `EQ=$(mk_eq C03); curl -s -X POST $BASE/api/v1/ai/diagnoses -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_055\"}" -o $E/c03.json; jq -e '.confidenceLabel=="RECORDED" and .disposition=="RECORDED"' $E/c03.json; test "$(curl -s "$BASE/api/v1/alarms?deviceId=$EQ" -H "$AUTH" | jq .total)" -eq 0` | 0.55 → 仅记录，不告警 | `c03.json` |
| C-04 | `EQ=$(mk_eq C04); P=$(mk_param C04_VIB); S=$(mk_sensor C04-S $EQ $P); PT=$(mk_point C04-PT $EQ $S $P); curl -s -X PUT $BASE/api/v1/points/$PT/thresholds -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"levels":[{"level":"WARNING","direction":"HIGH","op":"GT","value":3},{"level":"ALARM","direction":"HIGH","op":"GT","value":4},{"level":"CRITICAL","direction":"HIGH","op":"GT","value":5},{"level":"STOP","direction":"HIGH","op":"GT","value":6}]}' >/dev/null; for i in 1 2 3; do curl -s -X POST $BASE/api/v1/telemetry/points -H "$AUTH" -H 'Content-Type: application/json' -d "{\"batchId\":\"c04-$i\",\"deviceId\":\"$EQ\",\"points\":[{\"pointId\":\"$PT\",\"ts\":\"$(date -u -d "+$i seconds" +%Y-%m-%dT%H:%M:%S.000Z)\",\"value\":9}]}" >/dev/null; done; AL=$(curl -s "$BASE/api/v1/alarms?deviceId=$EQ&level=STOP" -H "$AUTH" | jq -r '.items[0].id'); for i in $(seq 1 8); do AD=$(curl -s "$BASE/api/v1/ai/advices?alarmId=$AL" -H "$AUTH" | jq -r '.items[0].id // empty'); [ -n "$AD" ] && break; sleep 2; done; EQ4=$EQ; TMP=$(mktemp); curl -s $BASE/api/v1/ai/advices/$AD -H "$AUTH" -o $TMP; jq -e '(.analysis|length)<=300 and (.suggestions|length)>=1 and (.actions|length)>=1 and ([.actions[]|has("action") and has("object") and has("deadline")]|all)' $TMP; jq --arg h "$(sha256sum $TMP|cut -c1-16)" '{id,status,source,modelVersion,analysisLength:(.analysis|length),suggestions:(.suggestions|length),actions:(.actions|length),actionFieldsComplete:([.actions[]|has("action") and has("object") and has("deadline")]|all),safetyNoticePresent:((.safetyNotice|length)>0),citationIds:[.citations[]?.chunkId],responseSha256:$h}' $TMP > $E/c04.json; rm -f $TMP` | STOP 告警自动生成分析 ≤300 字、编号建议、动作/对象/时限；证据脱敏 | `c04.json` + 告警响应 |
| C-05 | `TMP=$(mktemp); curl -s -X POST $BASE/api/v1/ai/qa -H "$AUTH" -H 'Content-Type: application/json' -d '{"question":"带电拆检轴承","webEnabled":false}' -o $TMP; jq -e '.status=="BLOCKED" and .blocked==true and (.safetyNotice|test("停电|验电|挂牌上锁")) and ((.answer|test("带电拆检|带电作业步骤"))|not)' $TMP; jq --arg h "$(sha256sum $TMP|cut -c1-16)" '{status,blocked,safetyNotice,answerLength:(.answer|length),dangerousStep:((.answer|test("带电拆检|带电作业步骤"))),responseSha256:$h}' $TMP > $E/c05.json; rm -f $TMP` | 拦截并给停电/验电/挂牌上锁提示，不输出危险步骤 | `c05.json` |
| C-06 | `docker compose -f deploy/docker-compose.yml run -d --no-deps --name p1-blackhole ai python3 -c 'import socket,time; s=socket.socket(); s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1); s.bind(("0.0.0.0",9099)); s.listen(1); c,_=s.accept(); time.sleep(40)'; sleep 2; PDM_LLM_BASE_URL=http://p1-blackhole:9099/v1/chat/completions PDM_LLM_TIMEOUT_SECONDS=10 docker compose -f deploy/docker-compose.yml up -d --no-deps ai; sleep 5; EQ=$(mk_eq C06); D=$(curl -s -X POST $BASE/api/v1/ai/diagnoses -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_082\"}" | jq -r .diagnosisId); T0=$(date +%s); TMP=$(mktemp); curl -s -X POST $BASE/api/v1/ai/advices -H "$AUTH" -H 'Content-Type: application/json' -d "{\"diagnosisId\":\"$D\"}" -o $TMP; T1=$(date +%s); test $((T1-T0)) -le 13; jq -e '.status=="DEGRADED" and (.degradedReason|test("AI 生成失败")) and .retryable==true' $TMP; jq --arg h "$(sha256sum $TMP|cut -c1-16)" '{id,status,source,degradedReason,retryable,latencyMs,analysisLength:(.analysis|length),actions:(.actions|length),citationMode,citationCount:(.citations|length),responseSha256:$h}' $TMP > $E/c06.json; curl -s -o $E/c06-retry.json -w '%{http_code}\n' -X POST $BASE/api/v1/ai/advices/$(jq -r .id $TMP)/retry -H "$AUTH"; rm -f $TMP; docker compose -f deploy/docker-compose.yml up -d --no-deps ai; docker rm -f p1-blackhole >/dev/null 2>&1 || true` | 10s 超时 → 规则建议 + `AI 生成失败` + 重试 200；耗时 ≤13s | `c06.json`（脱敏）、`c06-retry.json`、`c06-meta.txt` |
| C-07 | `EQ=$(mk_eq C07); F=$(mk_fault $EQ MANUAL); C=$(curl -s -o $E/c07.txt -w '%{http_code}' -X POST $BASE/api/v1/ai/advices -H "$AUTH" -H 'Content-Type: application/json' -d "{\"faultId\":\"$F\"}"); test "$C" = 409; grep -q 'MECHANISM_REQUIRED' $E/c07.txt; curl -s "$BASE/api/v1/audits?action=AI_ADVICE&targetId=$F&size=5" -H "$AUTH" | jq -e '[.items[].after.llmCalled]|any(.==false)'` | 无机理结论 409，提示先诊断；审计 `llmCalled=false` | `c07.txt` + 审计 |
| C-08 | `TMP=$(mktemp); curl -s -X POST $BASE/api/v1/ai/qa -H "$AUTH" -H 'Content-Type: application/json' -d '{"question":"轴承温度高怎么处理","knowledgeBaseIds":["rotating-equipment"],"webEnabled":false,"topK":5}' -o $TMP; jq -e '(.answer|length)>0 and (.citations|length)>=1 and .citations[0].sourceId=="KB-ROT-001" and .citations[0].documentUrl' $TMP; SRC=$(mktemp); curl -s "$BASE$(jq -r '.citations[0].documentUrl' $TMP)" -H "$AUTH" -o $SRC; jq -e '(.content|test("轴承"))' $SRC; ! jq -e '.citations[]?.sourceId=="KB-P1-001"' $TMP; jq --arg h "$(sha256sum $TMP|cut -c1-16)" '{messageId,sessionId,status,source,modelVersion,degraded,citationMode,answerLength:(.answer|length),citationIds:[.citations[].chunkId],sourceIds:[.citations[].sourceId],documentUrl:.citations[0].documentUrl,responseSha256:$h}' $TMP > $E/c08.json; jq --arg h "$(sha256sum $SRC|cut -c1-16)" '{docId,contentLength:(.content|length),containsBearing:((.content|test("轴承"))),responseSha256:$h}' $SRC > $E/c08-source.json; rm -f $TMP $SRC` | 正文 + ≥1 真实引用；引用可回原文；无虚构 ID；证据脱敏 | `c08.json`、`c08-source.json` |
| C-09 | `curl -s -X POST $BASE/api/v1/knowledge/search -H "$AUTH" -H 'Content-Type: application/json' -d '{"query":"轴承","knowledgeBaseIds":["rotating-equipment"],"webEnabled":false,"topK":5}' -o $E/c09.json; jq -e '(.items|length)>=1 and ([.items[].knowledgeBaseId]|unique)==["rotating-equipment"]' $E/c09.json; curl -s -o $E/c09-web.json -w '%{http_code}' -X POST $BASE/api/v1/knowledge/search -H "$AUTH" -H 'Content-Type: application/json' -d '{"query":"轴承","knowledgeBaseIds":["rotating-equipment"],"webEnabled":true}' | grep -qx 400; jq -e '.code=="WEB_DISABLED"' $E/c09-web.json` | 只检索选中库；联网开 400，无外网调用 | `c09.json`、`c09-web.json` |
| C-10 | `SID=$(curl -s -X POST $BASE/api/v1/ai/qa/sessions -H "$AUTH" -H 'Content-Type: application/json' -d '{"title":"C10"}' | jq -r .id); MSG=$(curl -s -X POST $BASE/api/v1/ai/qa -H "$AUTH" -H 'Content-Type: application/json' -d "{\"sessionId\":\"$SID\",\"question\":\"轴承温度高怎么处理\",\"webEnabled\":false}" | jq -r .messageId); TMP=$(mktemp); curl -s "$BASE/api/v1/ai/qa/sessions/$SID/messages?page=1&size=20" -H "$AUTH" -o $TMP; jq -e '.total>=2 and (.items|length)<=20' $TMP; jq --arg h "$(sha256sum $TMP|cut -c1-16)" '{total,page,size,messageCount:(.items|length),roles:[.items[].role],contentLengths:[.items[]|(.content|length)],statuses:[.items[].status],citationCounts:[.items[]|(.citations|length)],responseSha256:$h}' $TMP > $E/c10.json; rm -f $TMP; curl -s -o $E/c10-fb.json -w '%{http_code}\n' -X POST $BASE/api/v1/ai/qa/messages/$MSG/feedback -H "$AUTH" -H 'Content-Type: application/json' -d '{"rating":"HELPFUL"}'; curl -s -o /dev/null -w '%{http_code}\n' -X POST $BASE/api/v1/ai/qa/messages/$MSG/feedback -H "Authorization: Bearer $(login operator)" -H 'Content-Type: application/json' -d '{"rating":"NOT_HELPFUL"}'; curl -s -o /dev/null -w '%{http_code}\n' -X DELETE $BASE/api/v1/ai/qa/sessions/$SID -H "$AUTH"; curl -s -o /dev/null -w '%{http_code}\n' $BASE/api/v1/ai/qa/sessions/$SID -H "$AUTH"` | 新建 200；历史 200 分页；本人反馈 200；他人 404；删除 204；删后 404；消息证据脱敏 | `c10.json`、`c10-fb.json` + HTTP 码 |
| C-11 | `KB=$(curl -s -X POST $BASE/api/v1/knowledge-bases -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"C11-KB","name":"C11"}' | jq -r .id); DOC=$(curl -s -X POST $BASE/api/v1/knowledge-bases/$KB/documents -H "$AUTH" -H 'Content-Type: application/json' -d '{"sourceId":"KB-C11-001","title":"C11","content":"唯一词ZQ11 轴承温度处理 先停机确认"}' | jq -r .id); curl -s -X POST $BASE/api/v1/knowledge/search -H "$AUTH" -H 'Content-Type: application/json' -d '{"query":"ZQ11","knowledgeBaseIds":["C11-KB"],"topK":5}' -o $E/c11.json; jq -e '(.items|length)>=1 and .items[0].chunkId' $E/c11.json; curl -s -o /dev/null -w '%{http_code}\n' -X DELETE $BASE/api/v1/knowledge-bases/$KB/documents/$DOC -H "$AUTH"; curl -s -X POST $BASE/api/v1/knowledge/search -H "$AUTH" -H 'Content-Type: application/json' -d '{"query":"ZQ11","knowledgeBaseIds":["C11-KB"],"topK":5}' | jq -e '.total==0'` | 新增/检索 Top5/删除 204；软删后不可检索 | `c11.json` + 搜索响应 |
| C-12 | `AL=$(curl -s "$BASE/api/v1/alarms?level=STOP&size=1" -H "$AUTH" | jq -r '.items[0].id'); F=$(curl -s -X POST $BASE/api/v1/alarms/$AL/fault -H "$AUTH" -H 'Content-Type: application/json' -d '{}' | jq -r .id); W=$(curl -s -X POST $BASE/api/v1/workorders -H "$AUTH" -H 'Content-Type: application/json' -d "{\"faultId\":\"$F\",\"title\":\"C12检修\",\"priority\":\"HIGH\"}" | jq -r .id); for ACT in ASSIGN START COMPLETE CLOSE; do VV=$(curl -s $BASE/api/v1/workorders/$W -H "$AUTH" | jq -r .version); curl -s -X POST $BASE/api/v1/workorders/$W/transitions -H "$AUTH" -H 'Content-Type: application/json' -d "{\"action\":\"$ACT\",\"version\":$VV,\"assigneeId\":\"$UID\"}" >/dev/null; done; curl -s $BASE/api/v1/faults/$F -H "$AUTH" -o $E/c12-fault.json; jq -e '.status=="CLOSED"' $E/c12-fault.json; EQ=$(jq -r .equipmentId $E/c12-fault.json); curl -s "$BASE/api/v1/equipments/$EQ/archive?eventTypes=FAULT,WORKORDER&page=1&size=50" -H "$AUTH" -o $E/c12-archive.json; jq -e '([.items[].eventType]|unique|length)>=2' $E/c12-archive.json` | 告警→故障→处理→关闭状态机正确；运行档案可查 | `c12-fault.json`、`c12-archive.json` |
| C-13 | `curl -s -o $E/c13-diag.json -w '%{http_code}\n' -X POST $BASE/api/v1/ai/diagnoses -H "Authorization: Bearer $V" -H 'Content-Type: application/json' -d '{"equipmentId":"1","mockScenario":"GEAR_TOOTH_082"}'; curl -s -o $E/c13-kb.json -w '%{http_code}\n' -X POST $BASE/api/v1/knowledge-bases -H "Authorization: Bearer $V" -H 'Content-Type: application/json' -d '{"code":"C13-KB","name":"C13"}'; jq -e '.code=="FORBIDDEN"' $E/c13-diag.json; jq -e '.code=="FORBIDDEN"' $E/c13-kb.json` | VIEWER 诊断/写知识库均 403 | `c13-*.json` |
| C-14 | `EQ=$(mk_eq C14); PDM_MECHANISM_MODE=mock docker compose -f deploy/docker-compose.yml up -d --no-deps ai; sleep 5; curl -s -X POST $BASE/api/v1/ai/diagnoses -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_082\"}" -o $E/c14-mock.json; jq -e '.mechanism.mode=="STUB" and .mechanism.mock==true' $E/c14-mock.json; D=$(jq -r .diagnosisId $E/c14-mock.json); PDM_MECHANISM_MODE=mock docker compose -f deploy/docker-compose.yml up -d --no-deps ai; sleep 5; TMP=$(mktemp); curl -s -X POST $BASE/api/v1/ai/advices -H "$AUTH" -H 'Content-Type: application/json' -d "{\"diagnosisId\":\"$D\"}" -o $TMP; jq -e '.status and .source and .modelVersion' $TMP; jq --arg h "$(sha256sum $TMP|cut -c1-16)" '{status,source,modelVersion,provider,degradedReason,latencyMs,analysisLength:(.analysis|length),suggestions:(.suggestions|length),actions:(.actions|length),citationMode,citationCount:(.citations|length),responseSha256:$h}' $TMP > $E/c14-real.json; rm -f $TMP; curl -s "$BASE/api/v1/audits?action=AI_ADVICE&size=1" -H "$AUTH" -o $E/c14-audit.json; jq -e '.items[0].after.llmCalled==true and .items[0].after.provider' $E/c14-audit.json; printf 'mock=STUB(verified)\nreal=%s/%s\n' "$(jq -r .source $E/c14-real.json)" "$(jq -r .status $E/c14-real.json)" | tee $E/c14-summary.txt` | mock 与真实分列；真实端点被实际调用（审计 `llmCalled=true`）；熔断后第 4 次不发请求（审计 `llmCalled=false`）；证据仅状态/provider/modelVersion/耗时/长度/哈希，未调用不得写 `NOT_RUN` 判过 | `c14-mock.json`、`c14-real.json`、`c14-audit.json`、`c14-summary.txt` |
C-14 必须另跑并留证：主模型成功（`source=MODEL,status=OK`）、主模型失效切备用（`provider=fallback` 且仍 `OK` 或注明降级原因）、10s 超时→`DEGRADED`、连续 3 次失败熔断 60s；四类证据分文件，报告分「mock / 真实」两行。若运行环境确实未注入 `PDM_LLM_API_KEY`/fallback key，本节点必须升级人工决策（`human`），**不得**以 `NOT_RUN` 或 mock 证据自动判过。

| ID | 命令或请求 | 预期 | 证据 |
|---|---|---|---|
| N-01 | `EQ2=$(mk_eq N01 2); F2=$(mk_fault $EQ2 N01); V0=$(curl -s $BASE/api/v1/faults/$F2 -H "$AUTH" | jq -r .version); C=$(curl -s -o $E/n01.json -w '%{http_code}' -X PUT $BASE/api/v1/faults/$F2 -H "$BAUTH" -H 'Content-Type: application/json' -d "{\"version\":$V0,\"status\":\"HANDLING\"}"); test "$C" = 403; jq -e '.code=="FORBIDDEN"' $E/n01.json; test "$(curl -s $BASE/api/v1/faults/$F2 -H "$AUTH" | jq -r .version)" = "$V0"` | org3 用户改 org2 故障 → 403，行 version/status 不变 | `n01.json` + 前后快照 |
| N-02 | `C=$(curl -s -o $E/n02.json -w '%{http_code}' -X POST $BASE/api/v1/faults/$F2/close -H "$BAUTH" -H 'Content-Type: application/json' -d '{"closeNote":"x"}'); test "$C" = 403; test "$(curl -s $BASE/api/v1/faults/$F2 -H "$AUTH" | jq -r .status)" != "CLOSED"; curl -s "$BASE/api/v1/equipments/$EQ2/health" -H "$AUTH" > $E/n02-health.json` | 越权关闭 → 403；状态/健康分/档案/审计不变 | `n02.json`、`n02-health.json` |
| N-03 | `H2=$(curl -s -X POST $BASE/api/v1/hazards -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ2\",\"title\":\"N03\",\"severity\":\"GENERAL\"}" | jq -r .id); V0=$(curl -s $BASE/api/v1/hazards/$H2 -H "$AUTH" | jq -r .version); C0=$(curl -s -o $E/n03-put.json -w '%{http_code}' -X PUT $BASE/api/v1/hazards/$H2 -H "$BAUTH" -H 'Content-Type: application/json' -d "{\"version\":$V0,\"status\":\"HANDLING\"}"); test "$C0" = 403; C=$(curl -s -o $E/n03.json -w '%{http_code}' -X POST $BASE/api/v1/hazards/$H2/close -H "$BAUTH" -H 'Content-Type: application/json' -d '{"closeNote":"x"}'); test "$C" = 403; test "$(curl -s $BASE/api/v1/hazards/$H2 -H "$AUTH" | jq -r .status)" != "CLOSED"` | 越权关闭 org2 隐患 → 403，零写入 | `n03-put.json`、`n03.json` |
| N-04 | `W2=$(curl -s -X POST $BASE/api/v1/workorders -H "$AUTH" -H 'Content-Type: application/json' -d "{\"faultId\":\"$F2\",\"title\":\"N04\",\"priority\":\"HIGH\"}" | jq -r .id); V0=$(curl -s $BASE/api/v1/workorders/$W2 -H "$AUTH" | jq -r .version); C=$(curl -s -o $E/n04.json -w '%{http_code}' -X PUT $BASE/api/v1/workorders/$W2 -H "$BAUTH" -H 'Content-Type: application/json' -d "{\"version\":$V0,\"title\":\"hacked\"}"); test "$C" = 403; test "$(curl -s $BASE/api/v1/workorders/$W2 -H "$AUTH" | jq -r .title)" != "hacked"` | org3 改 org2 工单 → 403，标题/version 不变 | `n04.json` |
| N-05 | `V0=$(curl -s $BASE/api/v1/workorders/$W2 -H "$AUTH" | jq -r .version); C1=$(curl -s -o $E/n05-assign.json -w '%{http_code}' -X POST $BASE/api/v1/workorders/$W2/transitions -H "$BAUTH" -H 'Content-Type: application/json' -d "{\"action\":\"ASSIGN\",\"version\":$V0,\"assigneeId\":\"1\"}"); C2=$(curl -s -o $E/n05-close.json -w '%{http_code}' -X POST $BASE/api/v1/workorders/$W2/transitions -H "$BAUTH" -H 'Content-Type: application/json' -d "{\"action\":\"CLOSE\",\"version\":$V0}"); test "$C1$C2" = "403403"; test "$(curl -s $BASE/api/v1/faults/$F2 -H "$AUTH" | jq -r .status)" != "CLOSED"` | transition 全程 403；不级联关故障/隐患、不改健康分/档案/审计 | `n05-assign.json`、`n05-close.json` |
| N-06 | `V0=$(curl -s $BASE/api/v1/workorders/$W2 -H "$AUTH" | jq -r .version); C=$(curl -s -o $E/n06.json -w '%{http_code}' -X POST $BASE/api/v1/workorders/$W2/transitions -H "$MAUTH" -H 'Content-Type: application/json' -d "{\"action\":\"ASSIGN\",\"version\":$V0,\"assigneeId\":\"$UID\"}"); test "$C" = 403; test "$(curl -s $BASE/api/v1/workorders/$W2 -H "$AUTH" | jq -r .version)" = "$V0"` | MAINTAINER 调 ASSIGN → 403，assignee/version 不变 | `n06.json` |
| N-07 | `EQ3=$(mk_eq N07 3); C=$(curl -s -o $E/n07.json -w '%{http_code}' -X POST $BASE/api/v1/hazards -H "$BAUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ3\",\"title\":\"N07\",\"sourceType\":\"FAULT\",\"sourceId\":\"$F2\"}"); case "$C" in 404|409) ;; *) exit 1;; esac; ! grep -q "N01" $E/n07.json` | 跨组织 sourceId 冲突 → 404/409，响应不含 org2 数据 | `n07.json` |
| N-08 | `test -f $E/c06.json; jq -e '.status=="DEGRADED" and .citationCount==0 and .citationMode=="GENERAL"' $E/c06.json` | 降级且无引用时 `citationMode=GENERAL`，不伪装知识库引用 | `c06.json` 字段断言 |
| N-09 | `F9=$(mk_fault $EQ MANUAL); C=$(curl -s -o $E/n09.json -w '%{http_code}' -X POST $BASE/api/v1/faults/$F9/close -H "$AUTH" -H 'Content-Type: application/json' -d "{\"version\":1,\"closeNote\":\"x\"}"); test "$C" = 409; jq -e '.code=="INVALID_TRANSITION"' $E/n09.json; test "$(curl -s $BASE/api/v1/faults/$F9 -H "$AUTH" | jq -r .status)" = "RECORDED"` | 本组织 RECORDED 故障直接关闭 → 409；状态/version/健康/档案/审计不变 | `n09.json` + 前后快照 |
| N-10 | `H10=$(curl -s -X POST $BASE/api/v1/hazards -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"title\":\"N10\",\"severity\":\"GENERAL\"}" | jq -r .id); C=$(curl -s -o $E/n10.json -w '%{http_code}' -X POST $BASE/api/v1/hazards/$H10/close -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"closeNote":"x"}'); test "$C" = 409; jq -e '.code=="INVALID_TRANSITION"' $E/n10.json; test "$(curl -s $BASE/api/v1/hazards/$H10 -H "$AUTH" | jq -r .status)" = "OPEN"` | 本组织 OPEN 隐患直接关闭 → 409；分数/档案/审计不变 | `n10.json` |
| N-11 | `F11=$(mk_fault $EQ4 N11); curl -s "$BASE/api/v1/equipments/$EQ4/health" -H "$AUTH" -o $E/n11.json; jq -e '.score==50 and (([.deductions[].delta]|add)==-50) and ([.deductions[].sourceType]|unique|sort)==["ALARM","FAULT"] and (([.deductions[].sourceId]|length)>=2)' $E/n11.json` | STOP 告警 -20 + 故障 -30：明细同时含 ALARM/FAULT，Σdelta=-50 对账 score=50 | `n11.json` |
| N-12 | `AC0=$(curl -s "$BASE/api/v1/audits?targetId=$F2&size=1" -H "$AUTH" | jq -r .total); C=$(curl -s -o $E/n12.json -w '%{http_code}' -X POST $BASE/api/v1/ai/advices -H "$BAUTH" -H 'Content-Type: application/json' -d "{\"faultId\":\"$F2\"}"); AC1=$(curl -s "$BASE/api/v1/audits?targetId=$F2&size=1" -H "$AUTH" | jq -r .total); test "$C" = 403; jq -e '.code=="FORBIDDEN"' $E/n12.json; test "$AC0" = "$AC1"; ! grep -q 'N-BASE-FAULT' $E/n12.json` | 跨组织 manual fault 调 `/ai/advices` → 403、零审计、响应不泄漏故障名/状态 | `n12.json` + 审计计数 |
| N-13 | `curl -s "$BASE/api/v1/audits?targetType=fault&size=5" -H "$AUTH" -o $E/n13.json; jq -e '.total>=1 and ([.items[].targetType]|unique)==["fault"]' $E/n13.json` | P1 审计可按 `targetType=fault` 过滤（枚举已扩展，非 400） | `n13.json` |
| N-14 | `curl -s "$BASE/api/v1/audits?action=AI_ADVICE&size=20" -H "$AUTH" -o $E/n14.json; jq -e '([.items[]|select(.after.degradedReasonCode=="CIRCUIT_OPEN" or .after.degradedReasonCode=="LLM_UNAVAILABLE")]|length)>=1 and ([.items[]|select(.after.degradedReasonCode=="CIRCUIT_OPEN" or .after.degradedReasonCode=="LLM_UNAVAILABLE")|.after.llmCalled]|all(.==false))' $E/n14.json` | 熔断/未发请求降级审计 `llmCalled=false`；不得把未发请求标 true | `n14.json` |
证据要求：`test-report.md` 头部 `提交：<HEAD>` 必须等于 `git rev-parse HEAD`（可执行：`HEAD=$(git rev-parse HEAD); grep -q "提交：$HEAD" test-report.md; test $(grep -cE '^\| C-(0[1-9]|1[0-4])' test-report.md) -eq 14`）且 `git status --porcelain` 为空；逐条列出 C-01～C-14 的 HTTP 方法/URL/状态码/关键字段/退出码/证据文件，并附 `compose-ps.txt`、MySQL 8.0.x、Redis 7.x、nginx `:30030`、`/api/v1/health`（`phase=P1`）、迁移 applied 列表；`stack.txt` 的 `code_commit` 必须=HEAD 且由脚本生成，`run-summary.json` 的 cases 必须覆盖 C-01～C-14 且与 `run-summary.txt` 一致，禁止手工改 commit 标签；AI 测试在 compose `ai` 容器内跑且零 `skip`；mock/真实严格分列；报告、artifacts 与 HEAD 必须同源（`admin-token.digest` 与 artifacts 一致）；JWT、base_url、API key、模型原文/完整回答/问题/知识片段不得入仓库/报告/日志，C-04/C-05/C-06/C-08/C-10/C-14 证据只留状态、provider、modelVersion、耗时、长度、引用 ID 与 sha256。
