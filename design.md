# P1 业务闭环与 AI — 技术设计

> 对应需求：`requirement.md`｜契约：`openapi.yaml`、`delivery.yaml`｜阶段：P1
> 技术栈沿用：Go 1.23 + Kratos v2 + GORM + MySQL 8 + Redis 7；Svelte 5 + TS + Vite + ECharts；Python 3.11 FastAPI。
> 本设计只描述 P1 增量，不重写 P0-A/P0-B；端口唯一口径 `:30030`（nginx），backend `:8080`、ai `:8090` 仅回环。

## 1. 架构与关键决策

```text
浏览器 ──:30030──> nginx ──/api/──> backend(Kratos :8080) ──> MySQL 8(pdm)
                      │                    │                 ├─ Redis 7(cache/denylist/outbox锁)
                      └── SPA 静态资源      ├─ JWT/RBAC/OrgScope
                                           ├─ fault/hazard/workorder/health/archive
                                           ├─ knowledge retrieval(MySQL ngram, Top5)
                                           ├─ audit(metadata only)
                                           └──internal HTTP──> ai(FastAPI :8090)
                                                                  ├─ mechanism adapter(remote/stub)
                                                                  ├─ LLM primary/fallback + circuit
                                                                  ├─ safety + citation whitelist
                                                                  └─ QA/diagnosis generation
```

| 决策 | 取值 | 依据 |
|---|---|---|
| 公共入口 | 仅 backend `/api/v1/*`；ai 不直接暴露给浏览器 | 统一鉴权/数据范围/审计 |
| 机理模型 | adapter 三态 `MODEL/STUB/STUB_FALLBACK`；不做训练 | AI-00、OPEN-P1-02 |
| 置信度 | ≥0.75 确认；0.60～0.75 疑似观察；<0.60 仅记录 | P1 阶段文档、C-01～C-03 |
| 无机理不调 LLM | 诊断无 `probability≥0.60` 或工况未知 → 直接规则内容 | AI-04/C-07 |
| 降级 | `OK/DEGRADED/FAILED/BLOCKED/NO_HIT/NO_MECHANISM`，规则兜底不得标 OK | 返工 #3 |
| 引用 | 只允许本次检索 ≤5 个 `chunkId/sourceId`；越界剔除或降级 | 返工 #4、AI-14 |
| 审计 | 只写元数据；正文/问题/建议/知识内容永不入审计/日志 | 返工 #2 |
| 权限 | MAINTAINER 无 `workorder:write`，仅 `workorder:handle` | 返工 #5 |
| 写路径数据范围 | 按 id 写操作事务内 `FOR UPDATE` 锁行 → scope/org 校验 → 再写入；越权 403 且零写入 | 第 2 轮 P0（review.md） |
| 派工 | `ASSIGN` 需 `workorder:write`，MAINTAINER 一律 403 | 第 2 轮 P1-1 |
| 关闭状态机 | `CloseFault/CloseHazard` 仅 `HANDLING`；已 `CLOSED` 重复关闭 200 幂等；其他 409，审计 `before.status` 写实际值 | 第 4 轮 P1-3 |
| 健康明细 | 合并 P1 `health_changes` 与 P0-B `health_deductions`（含 `restored`），`sourceType/kind/带符号 delta`，`Σdelta+100` 对账 `score` | 第 4 轮 P1-4 |
| AI 建议边界 | 先解析设备并 `loadEquipmentInScope`，再判机理/写审计；跨组织 403 零审计/零副作用 | 第 4 轮 P1-5 |
| 审计字典 | `targetType` 扩展 P1 类型；AI 审计仅元数据 | 第 4 轮 P2-1 |
| 证据脱敏 | 所有 AI artifacts 只留状态/长度/引用 ID/耗时/sha256；test-report 头=HEAD 且 C 表 14 行 | 第 4 轮 P1-1/P1-2 |
| 知识库 | MySQL 持久化 + ngram 检索；AI 只接收 Top5 片段 | 4.5.3、内存上限 |
| 会话 | owner 私有；消息分页，`page=1` 为最新 | 返工 #8 |
| 时序 | 沿用 MySQL 分区 + TSDB 接口；P1 不改时序存储 | overview |

## 2. 模块划分

### 2.1 后端（新增包，沿用 `backend/internal`）
- `api/p1_fault.go`、`p1_hazard.go`、`p1_workorder.go`、`p1_health.go`、`p1_archive.go`、`p1_ai.go`、`p1_qa.go`、`p1_knowledge.go`：只做解码/鉴权/响应，复用 `authed(perm, handler)`。
- `service/fault`、`service/hazard`、`service/workorder`：状态机、幂等键、乐观锁、同事务写 `equipment_events`/`health_changes`/`audit_logs`。
- `service/health`：在现有 `alarms` 扣分之上增加 P1 故障/隐患扣分、关闭回补、报告聚合；单设备事务，禁止全表扫描。
- `service/aiadvice`：诊断/建议编排；调用 `ai.Client`；输出校验、引用白名单、降级状态；severity=CRITICAL/STOP 时消费 outbox。
- `service/qa`：会话/消息/反馈/重生成；消息 keyset/offset 分页（size≤100），只允许 owner。
- `service/knowledge`：KB/文档 CRUD、切片（320 字/64 重叠）、ngram 检索 Top5、软删级联。
- `service/archive`：`equipment_events` 游标分页，事件类型过滤；P0-B 告警投影见 §6.4。
- `internal/aiadvice/client.go`：内部 HTTP 客户端，Bearer `PDM_AI_API_TOKEN`，超时 12s；只传必要上下文，不传全表。
- `internal/knowledge/seed`：`go:generate` 从 `ai/knowledge/**/*.md` 生成 `seed.json` 并嵌入；启动时分批 upsert，CI 校验源文件哈希，避免双份漂移。
- `internal/worker/advice.go`：outbox worker，`SELECT ... FOR UPDATE SKIP LOCKED LIMIT 10`，每任务独立事务。

### 2.2 前端（新增路由/视图）
- 路由：`/equipments/:id/health`、`/faults`、`/faults/:id`、`/hazards`、`/workorders`、`/workorders/:id`、`/equipments/:id/archive`、`/ai/qa`、`/knowledge`。
- 设备详情增加「健康度 / 故障 / 隐患 / 工单 / 运行档案」页签；严重告警行展示「AI 建议」入口与生成状态。
- `views/qa/QaChat.svelte`：消息列表**分页**：首次 `GET .../messages?page=1&size=20` 取最新 20 条并按时间正序渲染；「加载更早」递增 page；新消息追加后不重置分页；复制按钮 `navigator.clipboard` 仅前端行为。
- 引用渲染为可点击 chip，点击打开 `documentUrl`（后端鉴权）并定位 `chunkId`；无引用显示「通用建议」。
- 反馈按钮（有用/无用）调 feedback；重生成替换当前答案并保留版本标记；VIEWER 不渲染诊断/知识库写按钮，`can(permission)` 与后端 403 双重兜底。

### 2.3 AI 服务（P1 增量）
- 开启 `PDM_AI_ENABLE_V1=true` + `PDM_AI_API_TOKEN`（仅环境变量）；`/v1/*` 仍只在内网。
- `router.py` 增加 `documents[]`（≤5 个片段、每段 ≤400 字）输入；诊断/问答只基于该上下文与 `webEnabled=false`。
- `llm.py` 使用完整端点：`PDM_LLM_BASE_URL` 已含 `/v1/chat/completions`，**不再拼接**；主模型 `PDM_LLM_MODEL` 失败切 `PDM_LLM_FALLBACK_*`。
- `safety.py` 保留三类规则；输入命中返回 `BLOCKED`；输出两次命中降级。`citations` 由后端白名单二次校验，AI 侧也要过滤未知 ID。
- 日志/响应/错误只允许白名单字段；不记录 prompt/answer/question、URL、Key、Authorization。

## 3. 数据模型（迁移 000014～000019，全部 append-only）

| 迁移 | 表 | 关键字段/索引/约束 |
|---|---|---|
| `000014_fault_hazard` | `fault_events` | `id,fault_no uk,org_id,equipment_id,source,source_id,alarm_id,mechanism_mode,model_version,fault_code,fault_name,confidence decimal(4,3),confidence_label,severity,status,description,evidence_json,occurred_at,closed_at,version,created_by,created_at,updated_at`；`uk(alarm_id,source)` 幂等；`idx(equipment_id,occurred_at)`、`idx(org_id,status,occurred_at)`；CHECK confidence 0～1 |
| | `hazards` | `id,hazard_no uk,org_id,equipment_id,source_type,source_id,title,description,severity,status,discovered_at,due_at,closed_at,close_note,version,created_by`；`uk(source_type,source_id)`（人工用幂等键）；`idx(org_id,status,discovered_at)` |
| `000015_workorder` | `workorders` | `id,order_no uk,org_id,equipment_id,fault_id,hazard_id,type,priority,status,title,description,assignee_id,due_at,started_at,done_at,closed_at,close_note,version,created_by`；`idx(org_id,status,due_at)`、`idx(assignee_id,status)`、`idx(equipment_id,created_at)` |
| | `workorder_events` | `seq,workorder_id,action,from_status,to_status,actor_id,note,created_at`；`idx(workorder_id,seq)` |
| `000016_ai_advice` | `ai_diagnoses` | `id,diagnosis_no uk,org_id,equipment_id,alarm_id,mechanism_mode,model_version,condition,diagnosis_eligible,confidence,confidence_label,status,fault_ids_json,degraded,degraded_reason,llm_called,created_by,created_at` |
| | `ai_advices` | `id,advice_no uk,org_id,equipment_id,diagnosis_id,fault_id,alarm_id,status,source,model_version,analysis text,suggestions_json,actions_json,safety_notice,citation_ids_json,citation_mode,degraded_reason,retryable,latency_ms,output_hash,created_at,updated_at`；不存 prompt/原始响应 |
| | `ai_advice_tasks` | `id,alarm_id uk,equipment_id,status,attempts,next_run_at,last_error_code,created_at,updated_at`；`idx(status,next_run_at)` |
| `000017_qa` | `qa_sessions` | `id,org_id,user_id,title,status,message_count,last_message_at,created_at,updated_at,deleted_at`；`idx(user_id,deleted_at,updated_at)` |
| | `qa_messages` | `id,session_id,org_id,user_id,role,content text,citations_json,status,source,model_version,degraded,degraded_reason,feedback_rating,feedback_reason,regenerated_from,created_at`；`idx(session_id,created_at,id)`、`idx(user_id,created_at)` |
| `000018_knowledge` | `knowledge_bases` | `id,code uk,name,description,status,version,created_by,created_at,updated_at,deleted_at` |
| | `knowledge_documents` | `id,kb_id,source_id,title,content mediumtext,content_length,status,version,created_by,created_at,updated_at,deleted_at`；生成列 `active_source_id=IF(deleted_at IS NULL,source_id,NULL)` + `uk(kb_id,active_source_id)` |
| | `knowledge_chunks` | `id,kb_id,doc_id,chunk_no,chunk_id uk,content varchar(400),ngram_text text,deleted_at,created_at`；`FULLTEXT ft_ngram(ngram_text) WITH PARSER ngram`；`idx(kb_id,doc_id)` |
| `000019_events_health` | `health_changes` | `id,equipment_id,org_id,delta,score_before,score_after,reason_type,reason_id,dedup_key uk,note,created_at`；`idx(equipment_id,created_at)` |
| | `equipment_events` | `seq bigint,org_id,equipment_id,event_type,ref_type,ref_id,title,summary,occurred_at,created_at`；`uk(event_type,ref_id)`；`idx(equipment_id,occurred_at,seq)`；只 INSERT |
- 沿用 `health_scores`、`health_deductions`、`health_rules`（FAULT -30 / HIDDEN -15 已种子）；P1 新扣分同时写 `health_scores` 与 `health_changes`，告警扣分仍由 P0-B 写 `health_deductions`。
- `audit_logs` 不改结构；AI 元数据写入 `after_json` 白名单，`before_json` 为 null。
- 迁移均幂等（`IF NOT EXISTS`），不修改历史迁移；新增索引避免全表扫描。

### 3.1 一致性/状态机
- 乐观锁统一 `UPDATE ... WHERE id=? AND version=?`；0 行且存在 → 409 `VERSION_CONFLICT`。
- **按 id 写流程（第 2 轮 P0 强制）**：`BEGIN → SELECT ... FOR UPDATE WHERE id=?`（行缺失 404）→ 立即校验 `scope.Contains(row.OrgID)`、设备 `org_id`、关联 fault/hazard `org_id`（不通过 403 + `ROLLBACK`）→ 之后才允许状态/健康分/`health_changes`/`equipment_events`/`audit_logs` 写入 → `COMMIT`。禁止 `tx.Save` 先落库再在函数末尾 `loadEquipmentInScope`，更禁止提交后返回 403。
- `TransitionWorkOrder` 三个对象都要校验：工单 `org_id`、工单设备 `org_id`、关联 `fault_id/hazard_id` 的 `org_id` 必须一致且都在 scope 内；任一不满足 403，不得级联关闭、回补健康分、写档案或审计。
- 故障：`RECORDED|OBSERVING→CONFIRMED→HANDLING→CLOSED`；`IGNORED` 可从非终态；工单：`PENDING→ASSIGNED→IN_PROGRESS→DONE→CLOSED`，`CANCELLED` 从非终态；非法迁移 409 `INVALID_TRANSITION`。
- 关闭规则：`CloseFault/CloseHazard` 先 `FOR UPDATE` 锁行并 scope 校验，再要求 `cur.Status==HANDLING`；已 `CLOSED` 直接返回既有记录 200（幂等），`IGNORED`/`RECORDED`/`OBSERVING`/`CONFIRMED`/`OPEN` 一律 409 `INVALID_TRANSITION` 且零副作用；`FAULT_CLOSE/HAZARD_CLOSE` 审计 `before.status` 取实际 `cur.Status`，禁止硬编码 `HANDLING`。
- 健康台账：`health_deductions`（P0-B 告警，`restored` 标记）与 `health_changes`（P1 故障/隐患/回补）统一映射为 `HealthDeductionOut{sourceType,sourceId,kind,delta,reason,occurredAt,restored}`；`restored=true` 的告警行映射为 `kind=RESTORE, delta=+|原值|`，`health_changes` 正/负值直接映射 `RESTORE/DEDUCT`；`Σdelta + 100` 必须等于 `score`（0～100），否则报告 `scoreReconciled=false` 并记指标。
- 关闭工单事务：锁工单 + 关联故障/隐患 → 写 `workorder_events`、`equipment_events`、`health_changes`（唯一键幂等 +30/+15）→ 更新 `health_scores`、状态 → 写审计；任一步失败整体回滚。
- 编号生成：`P1-{F|H|W}-{yyyyMMdd}-{6位seq}`，DB 序列表或 `MAX+1` 加行锁；客户端提交的编号忽略。

## 4. API 契约摘要

- 唯一契约：`openapi.yaml`（OpenAPI 3.0.3，版本 `0.2.1-p1`，共 58 path（P0-A 27 + P1 31）。本设计不另立字段。
- 鉴权：全局 `bearerAuth`；P1 全部接口需 JWT，无匿名写接口。
- 分页：`{items,total,page,size}`；默认 `page=1,size=20`；业务列表 `size≤200`；消息 `size≤100`，`page=1` 为最新 N 条（倒序取数、正序展示），禁止截断丢最新。
- 错误体 `{code,message,requestId,details?}`；新增 `INVALID_TRANSITION/MECHANISM_REQUIRED/WEB_DISABLED`，降级原因码 `LLM_TIMEOUT/LLM_UNAVAILABLE/OUTPUT_INCOMPLETE/CITATION_OUT_OF_SCOPE/CIRCUIT_OPEN`。
- 建议/问答为业务降级：HTTP 200 + `status/degraded/degradedReason/retryable`；输入拦截同为 200 `BLOCKED`；参数错误 400、无机理 409、越权 403。
- 引用对象：`{sourceId,title,snippet,score,knowledgeBaseId,chunkId,documentId,documentUrl}`；`documentUrl` 指向 `GET /api/v1/knowledge/documents/{docId}?chunkId=...`。
- 知识库：KB `code` 创建后不可改；文档 `sourceId` 在库内唯一；删除 204 软删；检索 `topK` 上限 5，`webEnabled=true` 400。

## 5. 权限落点（中间件 + SQL 数据范围）

请求链：`requestID → recover → accessLog → auth(JWT) → RBAC(permission) → orgScope → handler`。
- 新增权限码：`health:read`、`archive:read`、`fault:read/write`、`hazard:read/write`、`workorder:read/write/handle`、`ai:diagnose`、`ai:ask`、`knowledge:read/write`。
- 角色映射严格按 requirement §4：ADMIN 全量；DEVICE_MANAGER 除 `knowledge:write` 外业务写；OPERATOR 可上报故障/隐患、问答、诊断；MAINTAINER 可上报、问答、诊断、`workorder:handle`，**无** `workorder:write`；VIEWER 只读 + `ai:ask`。
- 服务层二次校验：`workorder:handle` 必须 `assignee_id=当前用户`；`knowledge:write` 仅 ADMIN；QA 会话/消息 owner 校验，他人 404。
- 数据范围：`orgScope` 注入 `org_id IN (SELECT descendant_id FROM org_closure WHERE ancestor_id=:orgId)`；VIEWER 用 `org_id=:orgId`；ADMIN 不加条件。知识库为全局字典（无 org_id），读所有登录角色，写 ADMIN。
- 详情越权返回 403；不存在 404；QA 会话为隐私资源，非 owner 一律 404（不暴露存在性）。
- 审计范围沿用：ADMIN 全部；DEVICE_MANAGER 本组织闭包且 `org_id IS NOT NULL`；AI 审计元数据同组织可见（正文不入审计，故不泄露跨用户内容）。

### 5.1 写路径事务内数据范围（第 2 轮 P0）

```go
func (s *Service) lockScopedFault(tx *gorm.DB, id model.ID, sc OrgScope) (*model.FaultEvent, error) {
    var cur model.FaultEvent
    if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&cur).Error; err != nil {
        return nil, ErrNotFound // 404
    }
    if !sc.Contains(cur.OrgID) { return nil, ErrForbidden } // 403，事务回滚，零写入
    var eq model.Equipment
    if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", cur.EquipmentID).First(&eq).Error; err != nil {
        return nil, ErrNotFound
    }
    if !sc.Contains(eq.OrgID) { return nil, ErrForbidden }
    return &cur, nil
}
```

- 六个入口 `UpdateFault/CloseFault/UpdateHazard/CloseHazard/UpdateWorkOrder/TransitionWorkOrder` 必须复用同一 `lockScopedX` 模式；`CloseFault/CloseHazard` 的 +30/+15、档案、审计全部在校验后的同一事务内。
- `TransitionWorkOrder`：锁工单 → 校验工单 org → 锁设备校验 org → 有 `fault_id/hazard_id` 时逐个锁行并校验 `org_id == workorder.org_id`；不通过 403 且不产生任何级联副作用。
- `ASSIGN` 在服务层要求 `p.Has(auth.PermWorkOrderWrite)`；`START/COMPLETE/CLOSE` 走 `canHandle`（`handle` + `assignee=p.UserID`，或 `write`）。MAINTAINER 调 `ASSIGN` 一律 403。
- `POST /ai/advices` 顺序固定：解析 `diagnosisId/faultId/alarmId` → 查设备 `org_id` → `loadEquipmentInScope`（越权 403，事务/审计尚未开始）→ 判断机理（无候选 409）→ 生成建议 → 最后写 `AI_ADVICE` 审计。跨组织 manual fault 必须 403，禁止返回 409 或写全局审计行（`org_id IS NULL`）。
- `CreateHazard` 幂等查询改为 `WHERE source_type=? AND source_id=? AND org_id=?`（org 取目标设备 org）；命中他组织记录返回 404/409，响应体不含该记录；事务提交前仍做设备 scope 校验。

## 6. 时序/告警/健康/档案闭环

### 6.1 告警→故障
1. P0-B ingest 创建 `alarms`（OPEN）；P1 新增 `POST /alarms/{id}/fault`：校验数据范围 → 锁告警 → `uk(alarm_id,source)` 幂等插入 `fault_events` → 写 `equipment_events(FAULT)`、审计 → 返回故障。
2. 置信度落点由 `domain.ConfidenceLabel` 统一：`≥0.75 CONFIRMED`；`0.60～0.75 SUSPECTED + OBSERVING`；`<0.60 RECORDED`；后两者不创建新告警、不升级告警等级。
3. 严重告警（CRITICAL/STOP）创建同事务写 `ai_advice_tasks`；worker 2s 轮询，按 `id` 游标分批（每批 ≤10）+ `NOT EXISTS` 过滤已建任务，禁止 `ORDER BY last_ts DESC LIMIT 20` 只扫最新；领取时置 `PROCESSING` 并写 `locked_by/locked_until` 租约，过期回收；`org_id` 取告警设备的 `org_id`；成功/失败均更新任务与 `equipment_events`，前端轮询 `GET /ai/advices?alarmId=`。

### 6.2 故障/隐患→工单→关闭→健康回补
- 工单从 `faultId`/`hazardId` 创建；`transitions` 先按 §5.1 锁行并校验 scope/org，再原子更新状态并写 `workorder_events`；`CLOSE` 仅 `DONE`；`ASSIGN` 需 `workorder:write`。
- 关闭时：`health_changes` 插入 `RESTORE`（`dedup_key=FAULT:{id}:RESTORE`，唯一键），`delta=+30`/`+15`，`score_after=min(100,score_before+delta)`；同事务更新 `health_scores.level`；重复关闭返回既有结果，不重复加分。
- 健康等级：≥90 HEALTHY、≥70 SUB_HEALTHY、≥60 FAULT、<60 SEVERE_FAULT；扣分同日同键只一次。

### 6.3 健康报告
`GET /health-report` 聚合：当前分/等级、近 30 日**统一健康台账**（`health_changes` 与 `health_deductions` 合并，按 `(created_at,id)` 倒序分页，≤500 行，禁止全表）、`fault_events` Top3（按 confidence desc）、规则建议（故障模板，不调 LLM）。快照同理：`deductions[]` 同时含 ALARM/FAULT/HAZARD；`Σdelta+100=score` 校验失败时 `scoreReconciled=false`，不得静默丢告警扣分。

### 6.4 运行档案
`equipment_events` 为唯一读模型，写侧事务内追加；P0-B 历史告警由一次性 backfill（游标 `(occurred_at,id)`，每批 ≤2 万行、每批事务、`uk(event_type,ref_id)` 幂等）投影，不一次性读全表。`GET /archive` 按 `(occurred_at,seq)` 游标/offset 分页，`eventTypes` 过滤，返回 `alarm/fault/hazard/workorder/health/advice`。

## 7. AI 方案（诊断/建议/问答/知识库）

### 7.1 诊断
后端组装 ≤40 个测点最新值 + 告警 + 设备工况 → `POST /v1/diagnose`；AI 先执行 mechanism adapter：
- `PDM_MECHANISM_MODE=stub` 或未配置远程：规则桩，`mode=STUB`，`mock=true`，`modelVersion=rules-stub-v1`；测试 `mockScenario` 仅该模式生效。
- `remote`：`PDM_MODEL_SERVICE_URL` 超时 10s；失败 `STUB_FALLBACK` + `fallbackReason=MODEL_SERVICE_UNAVAILABLE`，不泄露上游地址。
- 无候选/工况 UNKNOWN/缺转速 → `NO_MECHANISM`，不调 LLM；保存 `ai_diagnoses`，置信度与 fault candidates 落库，≥0.75 自动生成故障事件（`source=MECHANISM`）。

### 7.2 建议与降级
1. 输入安全校验（危险操作/绝对化/超范围）→ `BLOCKED`，`suggestions=[]`，`safetyNotice`，`llmCalled=false`。
2. 有机理结论才调 LLM；主模型 `PDM_LLM_MODEL`，失败切 `PDM_LLM_FALLBACK_MODEL`；单次 timeout 10s，快速错误重试 2 次，**超时不重试**；同步总预算 12s。
3. 输出校验：`analysis` 字符数 ≤300；`suggestions` 编号且非空；每条 `actions` 含 action/object/frequency/deadline；安全二次命中 → 降级。
4. 通过 → `status=OK`、`source=MODEL`；规则模板通过校验 → `DEGRADED` + `LLM_TIMEOUT/LLM_UNAVAILABLE/OUTPUT_INCOMPLETE`；规则也不可用 → `FAILED`，`retryable=true`。
5. `localAdviceDraft` 初始状态由结果决定，禁止默认 `OK`；规则降级且 `citations=[]` 时强制 `citationMode=GENERAL`（不得标 KB）；重试新建 `ai_advices` 版本并保留旧记录，重试幂等键 `(diagnosis_id, attempt)`；`llmCalled` 只由 AI client 的 `requestSent/attempted` 决定，熔断 OPEN、输入拦截、未发 HTTP 必须 false。

### 7.3 问答/RAG/知识库
- 检索：`knowledgeBaseIds` 传 KB `code`（如 `rotating-equipment`），后端解析为数字 id；`knowledge_chunks` 按选中 `kb_id` + `deleted_at IS NULL`，`MATCH(ngram_text) AGAINST(...)`，`LIMIT 5`；查询 token 覆盖率 <20% → `NO_HIT`（明确「不知道」，不调 LLM）。
- 上下文：只把 Top5 片段（≤400 字/段）以 `documents[]` 传 AI；AI 基于片段生成，引用只能来自片段；后端校验 `chunkId/sourceId` 白名单，越界剔除；有效引用为 0 → 降级 `source=RAG`、`status=DEGRADED`、`CITATION_OUT_OF_SCOPE`。
- `webEnabled=true` → 400 `WEB_DISABLED`；响应恒 `webStatus=DISABLED`；不 import/不调用任何网络检索 provider。
- 会话：`POST /ai/qa` 无 session 时创建；消息成对落库（USER/ASSISTANT）；历史分页最新优先；删除软删会话并级联隐藏消息；反馈/重生成仅 owner；重生成保留 `regenerated_from` 链并复用原消息/会话的 `knowledgeBaseIds`（无选择才全库），不得丢失多库上下文；180 天清理按 `qa_messages.id` 游标每批 ≤5000 行、每批事务，时区 `PDM_CLEANUP_TZ` 默认 `Asia/Shanghai` 03:00。
- KB：写文档时同事务切片（320/64）写 `knowledge_chunks`；更新文档先软删旧切片再插入新切片；删除 KB 级联软删文档/切片；检索过滤 `deleted_at` 与 `status=ACTIVE`。

### 7.4 审计（返工 #2）
- `AI_ASK/AI_REGENERATE/AI_ADVICE/KB_*` 只写 `after_json` 元数据：`status,answerLength,questionLength,citationIds,modelVersion,provider,llmCalled,durationMs,degraded,degradedReasonCode,sessionId,messageId,retryable`；`before_json=null`；409 拒绝也写一条（`status=REJECTED`，`targetId`=关联 fault/diagnosis，`llmCalled=false`），供 C-07 追溯；`targetType` 合法集合扩展为 `equipment/parameter/sensor/point/threshold/import/fault/hazard/workorder/ai_diagnosis/ai_advice/qa_session/qa_message/knowledge_base/knowledge_document/alarm/device_token`。
- 正文、问题、知识内容、prompt、模型原始响应、base_url、API key 一律不入审计、日志、错误响应、报告；日志字段白名单与 `ai/AI-CONTRACT.md` §7 一致。
- 跨用户：QA 正文仅 owner API 可读；审计元数据同组织可见但无正文；ADMIN 也不能通过 audit 读回答。
- C-04/C-05/C-06/C-08/C-10/C-14 证据只落 `status/source/modelVersion/provider/llmCalled/durationMs/degradedReasonCode/citationIds/answerLength/responseSha256`（引用回原文另存 `docId/contentLength/sha256`）；`answer/content/snippet/analysis/suggestions/question` 原文不得进 `artifacts/`、报告或 git；C-14 只落状态、provider、modelVersion、耗时与响应哈希。

## 8. 部署拓扑与配置

```text
宿主机 :30030 ──> frontend(nginx:1.27) ──/api/──> backend(:8080) ──> mysql:8.0 / redis:7
                                                      └── ai(:8090，内网)
migrate（一次性）──> mysql；backend worker 与 backend 同进程/单实例
```
- compose 服务不变：`mysql`、`redis`、`migrate`、`backend`、`ai`、`frontend`；仅 `30030` 对外，`8080/8090` 绑 `127.0.0.1`；mysql/redis 不映射宿主端口。
- 资源：`backend mem_limit=512m`、`ai mem_limit=256m`、`pids_limit` 有限；RAG 不加载全量文档，≤5 片段上下文；会话/档案分页；禁止无界 `Find/SELECT *`。
- 新增环境变量：`PDM_AI_API_TOKEN`、`PDM_LLM_BASE_URL`（完整 chat/completions）、`PDM_LLM_API_KEY`、`PDM_LLM_MODEL`、`PDM_LLM_FALLBACK_BASE_URL/API_KEY/MODEL`、`PDM_LLM_TIMEOUT_SECONDS=10`、`PDM_LLM_MAX_RETRIES=2`、`PDM_MECHANISM_MODE`、`PDM_MODEL_SERVICE_URL`。只从环境读取，`.env.example` 留空，不写仓库/报告/日志。
- `PDM_LLM_BASE_URL` 已是完整端点，客户端不得再拼 `/v1/chat/completions`；模型名可写 `modelVersion`，端点与 Key 永不返回。
- 健康检查与验收统一 `:30030` 的 `/api/v1/health`；P1 不新增外部端口；部署只在 LoopForge Docker 工作区验证，不写实体机 SSH。

### 8.1 前端交互
- 严重告警卡片显示「AI 建议生成中/成功/失败」，失败给重试；诊断页展示 Top3 概率、置信度标签、分析/建议/安全提示/引用。
- 知识库页最小 CRUD；删除二次确认；检索框支持多选库与 Top5 展示；引用点击回原文；消息列表分页（最新优先）+ 复制 + 重生成 + 反馈。
- 403 统一「无权限」提示；401 跳登录；不把 mock 数据当真实后端证据。

## 9. 性能 / 安全 / 可观测

- 性能：故障/隐患/工单列表 p95 <300ms；诊断同步 p95 <3s（不含 LLM），含 LLM ≤12s；问答检索 p95 <300ms；档案/消息分页 `size≤100`；索引覆盖 `org_id/equipment_id/status/occurred_at`；outbox 批量 ≤10。
- 安全：bcrypt/JWT/Redis denylist 沿用；RBAC + SQL 数据范围双校验；QA owner 校验；LLM 仅内网；日志脱敏；审计只追加；知识库 HTML/脚本不渲染（前端按文本展示）；上传内容长度限制（文档 ≤200k 字符）。
- 可观测：指标 `pdm_ai_requests_total{contract,status,provider}`、`pdm_ai_llm_latency_ms`、`pdm_ai_degraded_total{reason}`、`pdm_ai_advice_tasks_total{status}`；日志字段白名单；`X-Request-ID` 透传审计与响应。
- 门禁：`contract.py check`、`scripts/ci.sh`、后端 `go vet/test`、前端 `npm ci/build/test`、AI 测试零 skip。`test-report.md` 头部 `提交` 必须等于最终 `HEAD`（`HEAD=$(git rev-parse HEAD); grep -q "提交：$HEAD" test-report.md`），C 表必须 14 行（`grep -cE '^\| C-(0[1-9]|1[0-4])' test-report.md` = 14），逐条列 HTTP/URL/状态/关键字段/退出码/证据文件；`stack.txt.code_commit=HEAD` 且脚本生成，`run-summary.json.cases` 覆盖 C-01～C-14 并与 `run-summary.txt` 一致；附 `docker compose ps`、MySQL 8.0.x / Redis 7.x / nginx `:30030`、health `phase=P1`、迁移 applied；AI 验收在 compose `ai` 容器内跑（非 venv）。C-14 必须真实调用注入的主/备模型：主成功、主故障切备、10s 超时降级、连续 3 次熔断 60s 四类证据分文件，熔断后第 4 次不得发请求（审计 `llmCalled=false`）；mock 与真实严格分列，JWT 只留摘要不落盘。

## 10. 风险与限制

| # | 风险/限制 | 处置 |
|---|---|---|
| 1 | 真实机理服务未提供，规则桩准确率不可承诺 | adapter + `STUB`/`mock=true` 标注；报告不得写训练模型通过 |
| 2 | LLM 端点不稳定/限流/超时 | 双模型 + 10s 超时 + 2 次快速重试 + 熔断 + 规则降级；同步 12s 预算 |
| 3 | 工业数据出内网合规 | 仅内网端点；日志/审计/响应不落原文；上下文只传必要片段 |
| 4 | 引用幻觉 | 只传 Top5、只允许白名单 chunkId；越界剔除/降级；前端可回原文 |
| 5 | 知识库规模增大导致内存/检索退化 | MySQL ngram + LIMIT 5；不做内存全量索引；P2 可换向量库 |
| 6 | 会话/档案数据增长 | 分页 + 180 天清理；索引；禁止全表读入内存 |
| 7 | 关闭重复加分/并发状态迁移 | `health_changes` 唯一键 + 行锁 + 乐观锁 + 事务 |
| 8 | MAINTAINER 权限边界理解偏差 | 明确无 `workorder:write`；`workorder:handle` 限本人；OPEN-P1-03 |
| 9 | mock 与真实结果混淆 | C-14 分开跑；mock 响应 `mode=STUB/mock=true`；报告分别列结果 |
| 10 | 真实 SSO/组织/联网检索未实现 | 沿用 adapter/mock；`webEnabled=true` 拒绝；不宣称已对接 |
| 11 | 256MB ai 容器 + 大上下文 | 片段 ≤5×400 字；请求体上限 1MB；不做训练/向量库 |
| 12 | 审计跨用户泄露 | 只存元数据；QA 正文 owner-only；日志白名单 |
| 13 | P0-B 历史告警未进档案 | 游标 backfill（≤2 万/批）；失败可重跑幂等；未回填部分标「未验证」 |
| 14 | C-14 真实 LLM 未执行 | 主/备 key 由环境注入，必须在 compose `ai` 容器真跑；未注入则升级 `human`，不得以 `NOT_RUN`/mock 判过 |
| 15 | 跨组织写越权回归（P0） | 六入口统一 `FOR UPDATE` + 事务内 scope/org 校验；403 零写入；N-01～N-05 负向用例门禁 |
| 16 | MAINTAINER 经 `ASSIGN` 自派绕过 `workorder:write` | 服务层 `ASSIGN` 校验 `workorder:write`；MAINTAINER 403；N-06 负向用例 |
| 17 | 隐患幂等查询跨组织读取 | `(source_type,source_id,org_id)` 查询；跨组织 404/409 不返回记录；N-07 |
| 18 | 故障/隐患跳过 HANDLING 关闭，审计 from 失真 | 仅 HANDLING 可关闭；CLOSED 幂等；409 零副作用；审计写实际状态；N-09/N-10 |
| 19 | 健康明细与分数对不上 | 合并 `health_changes`+`health_deductions`；`sourceType/kind/带符号 delta`；`Σdelta+100=score`；N-11 |
| 20 | `/ai/advices` 跨组织 409+审计泄漏 | 先 scope 后机理/审计；跨组织 403 零审计；N-12 |
| 21 | 模型/知识原文入仓库或 test-report 陈旧 | 存量 artifacts 替换为摘要+sha256；报告头=HEAD、C 表 14 行；git 历史重写由平台/人工决定 |
