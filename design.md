# P2 平台集成与上线 — 技术设计（含产品化 / 标准化设计）
> 阶段：P2｜匹配依据：任务标题无阶段前缀，按分支 `p2-productization-standardization-*` 与任务内容最长命中 `delivery.yaml.phases.P2`（`docs/requirement/phases/P2-integration-release.md`）；无更长前缀冲突。
> 依赖：`requirement.md`（唯一验收口径）、`docs/requirement/overview.md`、`docs/architecture.md`、`docs/runbook.md`、`docs/ui-spec.md`、现有 P0-A/P0-B/P1 实现。
> 设计原则：不新增业务实体；外部系统无真实端点时 adapter + mock，响应与报告显式 `mock`；本轮只补产品化与只读聚合，不改迁移/权限/业务模型。
## 1. 架构与关键决策
```text
能源平台(外部, mock/real) ──OIDC/菜单/主数据/告警回执──▶ PDM 集成适配层
                                                        │
浏览器 ──HTTPS──▶ nginx(frontend:80, 项目口径 :30030, 宿主 30022) ──/api/──▶ backend(:8080)
                                                        ├── MySQL 8（业务 + 分区时序 + outbox）
                                                        ├── Redis 7（会话/state/nonce/限流/熔断状态）
                                                        └── AI FastAPI(:8090, 仅内网) ──模型服务(stub/remote)
```
| 决策 | 取值 | 理由/边界 |
|---|---|---|
| 时序存储 | MySQL 8 按月分区 + `timeseries` 接口；TDengine 仅迁移建议 | overview 决策；TDengine 镜像不可用，不阻塞 P2 |
| SSO | adapter（mock/oidc）+ 一次性 state/nonce/ticket | 无真实 IdP；mock 必标 `mock=true` |
| 平台集成 | adapter（mock/real）+ HMAC 服务账号 | 无平台契约；mock 契约测试先行 |
| 机理/模型 | 只做 adapter（stub/remote），不训练 | AI-00；stub 显式 mock |
| 告警 | 四级（预警/报警/严重/停机）+ outbox 出站 | 沿用 P0-B，不改级别 |
| 对外入口 | 容器内 nginx `:80`，项目口径 `:30030`；宿主冲突用 `:30022` | 不修改 compose/nginx 默认端口 |
| 生产依赖 | MySQL/Redis 强依赖；禁止内存缓存降级 | `PDM_ENV=prod` 缺配置启动失败 |
| 范围外 | 模型训练、K8s、多租户、信创全套、真实平台联调 | 见 requirement §2 |
> 可追溯链（汇报口径）：`requirement §5 场景/§9 矩阵` → `design §10.7 页面设计` → `openapi path` → `frontend view` → `scripts/ui-check.sh uNN` → `artifacts/ui/uNN.*` → `ui-report.md`；任一环缺证据即 UNVERIFIED，不以文档声明替代。

## 2. 模块划分
### 2.1 后端（Go 1.26 / Kratos / GORM）
- `internal/integration/sso.go`：OIDC/mock adapter，授权 URL、code 兑换、userinfo 映射。
- `internal/integration/platform.go`：菜单树/组织用户拉取、告警回执；`mock` 与 `real` 同接口。
- `internal/integration/model.go`：模型服务 probe/compensate，`stub|remote`，10s 超时。
- `internal/integration/security.go`：HMAC-SHA256、±300s、nonce、常量时间比较。
- `internal/service/integration_sso.go`：state/nonce/ticket、用户/组织/角色映射、break-glass、审计。
- `internal/service/integration_sync.go`：整批事务、闭包重建、FULL 禁用、幂等/冲突。
- `internal/service/integration_menu.go`：菜单 upsert、树/权限/排序。
- `internal/service/integration_outbox.go`：入队、worker 游标、重试、SSE 事件。
- `internal/service/integration_model.go`：心跳/熔断/补偿稳定 requestId。
- `internal/service/integration_common.go`：`auditSecure`（fail-closed）/`auditBestEffort`（失败计数）。
- `internal/api/p2.go`、`p2_middleware.go`：路由、`platformAuth`、限流、SSE。
- `internal/model/integration.go`、`errors.go`：DTO/错误码；`internal/observability`：P2 指标。
- `internal/config`：prod 强校验、模式开关；`cmd/loadgen`：D-07 压测器。
### 2.2 前端（Svelte 5 + TS + Vite + ECharts）
- `api/integration.ts`：SSO/状态/outbox/模型接口；`views/Login.svelte`：break-glass 12～128/原因≥8。
- `views/QaChat.svelte` + `components/ModelCircuitBanner.svelte`：所有角色可见的熔断提示（mock 徽标、暂停文案）。
- `views/IntegrationStatus.svelte`、`views/SsoCallback.svelte`：集成状态与一次性 ticket 兑换。
### 2.3 AI 服务（FastAPI，不新增算法）
- `ai/app/main.py /health`：容器健康；`ai/app/mechanism.py` 仍为规则/远程适配；P2 不加训练/向量库。
- 后端持有模型服务地址与超时，AI 服务不直连能源平台。
### 2.4 脚本
`backup.sh`、`restore.sh`、`deploy.sh`、`rollback.sh`、`security-scan.sh`、`test-report.sh`、`evidence-index.sh`、`healthcheck.sh`。
## 3. 数据模型（迁移 000022～000025，append-only）
| 迁移 | 表/字段 | 索引/约束 | 说明 |
|---|---|---|---|
| 000022 | `org_nodes.external_id VARCHAR(64)`；`users.external_id VARCHAR(64)` | 各自 UNIQUE | 平台身份映射；NULL 允许本地账号 |
| 000022 | `integration_sync_batches(batch_id PK, mode, payload_sha256, org_count, user_count, status, result_json, created_at, applied_at)` | `idx_sync_status_created(status,created_at)` | 批次幂等/审计 |
| 000022 | `integration_menu_mappings(menu_code PK, platform_code, parent_code, sort, permission, visible, updated_at)` | `uk_menu_platform(platform_code)`、`idx_menu_parent_sort(parent_code,sort)` | 菜单挂载 |
| 000023 | `alarm_outbox(id PK, batch_key, alarm_id, event_id, payload_json, status, attempts, next_retry_at, last_error, receipt_json, created_at, sent_at)` | `uk(batch_key,alarm_id)`、`uk(event_id)`、`idx(status,next_retry_at,id)` | 持久化出站、重试 |
| 000024 | `advice_compensations(id PK, advice_id, request_id, status, attempts, last_error, created_at, updated_at)` | `uk(advice_id)`、`uk(request_id)` | 补偿稳定幂等键 |
| 000025 | `device_credentials.token_sha256 CHAR(64)`、`token_prefix VARCHAR(12)` | `chk_token_sha ^[0-9a-f]{64}$`、`chk_prefix <=12` | 明文不落库；历史明文迁移即失败 |
- 沿用：`org_closure`、`alarms`、`telemetry_raw`（月分区）、`telemetry_rollup_1m`、`audit_logs`、`ai_advice_tasks`。
- 本轮无表结构变更、不追加迁移：`GET /health/trend` 只读 `health_changes`，复用 `idx_health_change_eq` 的设备/时间前缀，窗口 ≤7d、≤168 桶；`(org_id,created_at)` 覆盖索引留待 000026 评估（OPEN-P2-15）。
- 规则：不改历史迁移；新需求只能追加 `000026+`；单批处理 ≤20000 行、每批事务；禁止无界 `Find`/`SELECT *`；趋势/列表截断保留**时间最新** N 条。
- 数据保留：`telemetry_raw` 90 天 + 1m rollup 400 天；quality 30 天；审计按合规保留，P2 不删。
## 4. API 契约摘要（`openapi.yaml` 3.0.3，79 paths）
| 组 | 路径 | 鉴权 | 备注 |
|---|---|---|---|
| 基础 | `GET /health`、`GET /health/trend`、`GET /version`、`GET /menus` | 公开/Bearer/公开/Bearer | trend 仅 `health_changes` 只读聚合；`monitor:read` + 组织闭包；`range=2h/6h/24h/7d` |
| SSO | `GET /auth/sso/authorize`、`GET /auth/sso/callback`、`POST /auth/sso/exchange`、`POST /auth/break-glass` | 公开（break-glass 需开关） | state/nonce/ticket 一次性；失败 401 不建会话 |
| 同步 | `POST /integration/sync/org-users`、`GET .../{batchId}` | 平台 HMAC | ≤2MB/≤20000 行；整批事务 |
| 菜单 | `POST /integration/menus/sync` | 平台 HMAC | 按 platformCode 幂等 |
| 告警 | `POST /integration/alarms/push`、`GET .../stream`、`GET .../outbox/{batchKey}`、`POST .../outbox/{batchKey}/retry` | 平台 HMAC（stream 用独立 token）/Bearer | 入队幂等、SSE 50、重试仅 FAILED |
| 模型 | `GET /integration/model/status`、`POST /integration/model/probe` | Bearer（status 全员裁剪字段）/ADMIN | 心跳/熔断/探活 |
| 补偿 | `POST /ai/advices/{id}/compensate` | Bearer `ai:diagnose` | `requestId=cmp:<id>` |
| Mock | `_mock/sso/authorize`、`_mock/platform/alarms[/reset]`、`_mock/model/failures`、`_mock/model/recover` | 公开但 `PDM_MOCK_ALLOW=true` | 响应 `mock=true`；prod 默认 404 |
- 统一错误体 `{code,message,requestId,details?}`；分页 `{items,total,page,size}`（默认 1/20，列表 ≤200）；时间 RFC3339 UTC；ID 十进制字符串。
- 状态码：200/201/204、400、401、403、404、409、413、422、429、503；错误码见 requirement §6。
- 契约变更：任何新路径先改 `openapi.yaml` 再实现；本轮 78→79 仅新增 `GET /api/v1/health/trend`，其余冻结路由不增删（OPEN-P2-09/11）。
- 页面使用的 P0-B 只读路由（`/alarms`、`/alarms/changes`、`/monitor/*`、`/devices/{id}/series`、`/telemetry/*`）为基线已实现，不在本轮 79-path 变更内；A-09 动线与图表复用这些路由，若平台要求全量契约另开变更。
## 5. 权限落点（中间件 + SQL 数据范围）
- 链路：`recover → requestID → accessLog → auth → permission → handler`；审计在所有写/安全动作后置，失败按 §6 处理。
- 人类：`Authorization: Bearer <JWT>`；`authed(perm)` 校验权限码；组织范围 SQL：`org_closure` 连接 `org_id`，ADMIN 全量，其余按闭包，VIEWER 仅本组织。
- 平台：`platformAuth` 先读原始 body（≤2MB）→ 常量时间比 token → ±300s → nonce Redis `SETNX`（TTL 600s）→ HMAC；只放行 `/integration/*`；SSE 用 `PDM_PLATFORM_STREAM_TOKEN`。
- 模型状态：`GET /integration/model/status` 仅要求已登录，服务层裁剪字段（circuit/failures/cooldown/mock/modelVersion），保证 VIEWER 也能看到熔断 banner；`probe` 仍 `integration:write`/ADMIN。
- outbox：读 `integration:read`，重试 `integration:write`；SSE 连接、outbox 读/重试写元数据审计（action=`INTEGRATION_STREAM`/`INTEGRATION_OUTBOX_READ`/`INTEGRATION_OUTBOX_RETRY`）。
- break-glass：`PDM_BREAK_GLASS_ENABLED` + ADMIN + 密码 12～128 + 原因 ≥8；审计 fail-closed（503），失败计数。
- 同步：平台服务账号可跨组织写整棵树；每批一个事务 + 审计；人类不得调用同步接口。
- 写路径：`BEGIN → SELECT ... FOR UPDATE → scope.Contains(org_id) → 写入/副作用 → 审计 → COMMIT`；越权 403 零写入，id 不存在 404。
## 6. 时序/告警/健康/AI 方案
### 6.1 SSO 时序
`GET authorize` 生成 state(32hex)+nonce → Redis TTL300 → 302 IdP → `GET callback` 校验 state/code/nonce → 一次性 ticket(TTL60) → 前端 `POST exchange` GETDEL → Session（JWT+user+permissions+menus）。失败路径不写会话、不增 success 指标；成功/失败均审计，`SSO_ROLE_FALLBACK` 仅审计。
### 6.2 同步与菜单
`batchId` + payload sha256 先查批次：同批同摘要 → duplicate；同批异摘要 → 409。事务内：父引用/环校验 → org upsert → `org_closure` 重建 → user/role upsert → FULL 缺失用户 `DISABLED` → 批次 APPLIED → 审计；任一步失败回滚。菜单按 `platformCode` upsert，重复同步 `created=0`，`GET /menus` 按 sort/权限过滤。
### 6.3 告警出站
告警创建同事务写 `alarm_outbox(PENDING)`；worker 每 2s 按 `id` 游标取 ≤200 行（`status=PENDING AND next_retry_at<=now`），发送带 `Idempotency-Key=eventId`；成功 `SENT+receipt`，失败 `attempts++` 指数退避，超限 `FAILED`；手动重试只重置 FAILED 项并复用 eventId。SSE 从 `alarm_changes` 续传，15s 心跳，50 连接上限，慢消费者 10s 写超时断开。
### 6.4 健康度与 AI
- 等级/扣分表沿用 P0-B：`WARNING=-3 / ALARM=-10 / CRITICAL=-15 / STOP=-20 / FAULT=-30 / HIDDEN=-15`；四级告警必须真实可产生，图例与词表一致，seed-demo 四级各 ≥1 条。
- 扣分归并键（S2b 修复，无迁移）：`sha256(equipmentId|sourceType|pointCode或paramCode|UTC日期)`；告警升级只按等级差补扣一次，故障/诊断/告警指向同一事件链时复用归并键，禁止 `FAULT:<id>` 与 `DIAG:<no>:FAULT` 各自再扣；同事件链累计扣分下限 20，独立新事件不受限。
- `health_changes.dedup_key` 唯一约束即幂等边界；扣分先写账本再更新快照，重复请求 0 写入、0 扣分；演示故事固定 100→82→64→71（下降→处理→回升）。
- `ai_advice_tasks` 仍由 P1 worker 处理；模型熔断 OPEN 时跳过自动建议（任务保持 PENDING），HALF_OPEN 单探成功才继续；补偿 `cmp:<adviceId>` 落 `advice_compensations` 唯一，重试复用。
### 6.5 模型熔断状态机
`CLOSED --3 次 probe 失败--> OPEN(60s) --冷却--> HALF_OPEN --成功--> CLOSED`；`HALF_OPEN --失败--> OPEN`；每次 probe 计数并写 `pdm_model_probe_failures`/`pdm_model_circuit_state`；`stub` 为显式 mock，`remote` 失败不得伪造成功。
### 6.6 业务状态机（状态×动作×权限×副作用）
| 对象 | 状态迁移 | 动作 / 权限 | 副作用（同事务） |
|---|---|---|---|
| 告警 | `OPEN→CONFIRMED→HANDLING→CLOSED`；升级保留原行并写 `alarm_changes` | 确认/处理 `alarm:handle`；转故障 `fault:write`；只读 `alarm:read` | 写 `alarms.status/version`、`alarm_changes`、`health_changes`+`health_deductions`（同键同日一次）、`audit_logs`；越权 403 零写入 |
| 故障 | `OPEN→CONFIRMED→HANDLING→CLOSED`；关闭才回补 | 创建/更新/关闭 `fault:write`；查看 `fault:read` | 写 `faults`、`health_changes(FAULT_* 30/-30)`、设备事件、审计；重复关闭 409 或幂等 200，不重复回补 |
| 工单 | `PENDING→ASSIGNED→HANDLING→COMPLETED→CLOSED` | 派工/开始/完成/关闭 `workorder:handle`；创建 `workorder:write` | 写 `workorders.status`、`workorder_events`、关联故障/隐患回补、审计；非法迁移 409，派工对象为空 422 |
### 6.7 健康趋势口径
`GET /health/trend` 只读 `health_changes`，不合并 `health_deductions`；`2h` 用 1m 桶（120 点）、`6h` 30m、`24h` 1h（24 点）、`7d` 6h（28 点）；`score=AVG(score_after)`，空桶前向填充且 `samples=0`，首个样本前不补造；`summary` 直接由原始行聚合，与 SQL 对账；首页告警区间/告警点由 `/alarms` 同窗口数据叠加，不改趋势契约。
## 7. 部署拓扑与配置
```text
host :30022 ─▶ frontend(nginx:80, 容器内 :30030 口径) ──/api/──▶ backend:8080
                                                   ├─▶ mysql:3306（仅内网）
                                                   ├─▶ redis:6379（仅内网，requirepass）
                                                   └─▶ ai:8090（仅内网）
migrate（一次性，service_completed_successfully）→ backend 启动
network pdm-internal 172.31.240.0/24；nginx 固定 .10，backend 信任 .10/32
```
- compose 服务：`mysql:8.0`、`redis:7-alpine`、`migrate`、`backend`、`ai`、`frontend`；全部有 build 或 image；`deploy.sh` 首次必须 `docker compose build` 全部服务。
- 资源：backend `mem_limit=512m`/`pids_limit=200`；ai `256m`/100；frontend `128m`/100；mysql 1g/300；redis 256m/100；不得无理由上调。
- 端口：容器内 nginx 80（项目对外 30030）；宿主默认 `PDM_FRONTEND_PORT=30030`，本环境冲突用 30022；backend/ai 仅 127.0.0.1 绑定；健康 `/api/v1/health`，AI `/health`。
- 配置：`deploy/.env` 不入库；prod 必须注入 DB/Redis/JWT/seed/平台三 token+secret；`PDM_MOCK_ALLOW=false`（验收栈如开启 mock 必须同时透传 `PDM_MOCK_ALLOW_ACK=true`，生产不得开启）；`PDM_SSO_MODE=oidc` 需四端点；缺失/占位启动失败（禁止内存缓存）。
- 发布：build 全服务 → tag `p2-<UTC>` → 解析 RepoDigests（无则 `digestKind=local-config` + `imageId`）→ 注入 `PDM_IMAGE_DIGEST` → `up -d` → healthy + 外网 200 → `docker compose ps` 落证 → 失败自动 `rollback.sh` 上一 tag。
- 备份：`mysqldump --single-transaction` → gzip → SHA256SUMS + manifest（version/digest/表行数）；恢复：临时库导入、11 表行数比对、health UP、删库；不切生产。
## 8. 性能与容量
- UI/NFR 指标：首屏 ≤2.5s、列表接口 p95 ≤300ms、趋势接口 p95 ≤500ms、50 并发演示会话、可用性 99.9%（30 天滚动）、审计成功率 100%；超阈值先降级图表为空态，不阻塞页面。
- D-07：2000 设备 ×1 Hz ×30 min = 3,600,000 点；loadgen 每设备每 5s 一批（≤500 点），约 400 rps；目标 p95 ingest ≤200ms、p95 E2E ≤5s、0 丢失。
- 写入：`telemetry_raw` 月分区 + 批量 insert；`innodb_flush_log_at_trx_commit=2`、`skip-log-bin`、buffer pool 512M；索引只保留设备/时间查询所需；禁止逐点事务。
- 读取：series 先降采样到 `maxPoints`，截断保留**时间最新** N 条并返回 `truncated`；列表分页 ≤200，禁止全表。
- 容量测算（本设计假设，非实测）：2000×1Hz≈2000 行/s、1.73 亿行/天；90 天原始约 155 亿行，MySQL 单机不可承受 → **原始保留 7～30 天 + 1m/10m rollup 90～400 天**，或迁移 TDengine。P2 结论必须写明环境规格、30min 实测与「不外推」边界。
- 余量：压测采样 CPU/IO，峰值余量 ≥30%；不足则结论标「环境受限」，不得宣称容量达标。
- TDengine 迁移建议（未执行）：保持 `timeseries` 接口 → 新增 TDengine adapter → 双写/影子读 → 历史分区回填 → 按设备/时间切读 → 校验行数/聚合一致 → 回滚开关回 MySQL。触发条件：原始点 >30 天或设备 >5000。
- 资源上限：compose 限额不因压测上调；如需上调，单独评审并说明理由（本阶段不申请）。
## 9. 安全、可观测与运维
- 扫描（D-12）：`security-scan.sh` fail-closed；govulncheck + npm audit + pip-audit + 镜像扫描（trivy/grype）逐个记录 exit/summary；工具缺失/加载失败 → `scanFailed=true` exit 3；`GOVULNCHECK_BIN=/bin/false` 负向必须非 0；0 high 才 PASS。
- 凭据：设备 token 仅 sha256+≤12 前缀，明文只返回一次；DB CHECK；D-15 负向（明文等值 0、dump 0 命中）；日志/响应/证据不出现 token/密码/密钥。
- 限流：nginx 全局 `/api/` 60r/m、SSO 30r/m、token 30r/m；`/api/v1/telemetry/` 单独 location 不加 `limit_req`；后端按设备/用户每秒限流（压测 1000/s）。
- 审计：写操作/安全动作/SSE/outbox 读；`audit_logs` 只存元数据；`auditSecure` 失败 503 + `pdm_audit_write_failures_total`；`auditBestEffort` 失败也计数并告警。
- 指标：`pdm_http_requests_total`、`pdm_http_request_duration_seconds`、`pdm_telemetry_points_total`、`pdm_alarm_created_total`、`pdm_sso_login_total{result}`、`pdm_integration_sync_total{result}`、`pdm_alarm_outbox_pending`、`pdm_alarm_outbox_sent_total{result}`、`pdm_model_probe_failures`、`pdm_model_circuit_state`、`pdm_audit_write_failures_total`；`/metrics` 仅内网。
- 拨测：`/api/v1/health` 每分钟一次，连续 3 次非 200 告警；`/version` 对齐 digest；日志 JSON 含 requestId/actor/route/status/duration，脱敏。
- 运维：runbook 覆盖起停/健康/备份/恢复/部署/回滚/集成/故障；D-13 由非实现者执行并留 executor/时间/退出码/digest。
## 10. 产品化与标准化设计（本轮）
### 10.1 导航与信息架构
- 侧栏：品牌副标题改为「设备预测性维护平台」；图标位 `width:20px;flex:0 0 20px`，label `min-width:0;overflow:hidden;text-overflow:ellipsis`；阶段/交付说明全部移出导航。
- 页面眉标只保留业务分组（总览/告警/主数据/治理）或删除；生产源码禁止 `P0-A/P0-B/P1/P2`。
- 「系统管理」页：复用 `/integration` 路由与 `IntegrationStatus.svelte`，展示名改「系统管理」；服务名、mock/stub、镜像 digest、SSE/outbox 只在此页，默认折叠在「技术详情」。
### 10.2 设计 token 与组件
- `docs/ui-spec.md` 定义 `--font-size-xs/sm/md/lg` 四档（12/14/16/20）、`--space-1..6`（4px 栅格）、`--radius-card/control/badge`、语义色（primary/success/warning/danger/neutral）；组件只用 `var()`。
- 统一 Card/DataTable/Badge/Button/ChartFrame/StatePanel 六类；表格行高 40px；徽标 `border-radius:999px` + 中文 label；后端菜单 `icon` 英文标识只作内部 code，不直接渲染文本。
### 10.3 图表数据与渲染
- 健康趋势两档：`2h` 分钟级实时（1m 桶、120 点、30s 刷新）与 `24h` 聚合（1h 桶、24 点）；`GET /health/trend?range=2h|24h` 均由后端聚合，SQL 形如 `SELECT FLOOR(UNIX_TIMESTAMP(created_at)/?) b, AVG(score_after) score, COUNT(*) samples, SUM(delta) delta FROM health_changes WHERE created_at>=? AND org_id IN (...) GROUP BY b`；空桶前向填充、首个样本前不补造；不缓存。
- 首页健康趋势叠加：由 `/alarms?from=&to=` 同窗口数据画告警区间 `markArea`（未关闭告警）+ 告警点 `markPoint`，阈值参考线 90/70/60；图例中文，tooltip 显示样本数与扣分。
- 首页告警趋势：按小时、四级堆叠柱，峰值 `markPoint`，点击柱下钻 `/alarms?level=<中文等级>&from=<小时>`；全零显示空态，不画零柱。
- Top 异常设备：`/monitor/devices?size=200` 按 `openAlarmCount desc, healthScore asc` 取 Top5，条形同时显示健康分与未处理告警数；同分按设备名稳定排序。
- 告警页：四级环形图（中心总数，附「较昨日」增减）+ 近 24h 堆叠柱（峰值标注）；设备详情：`/devices/{id}/series` 默认聚焦异常点 ±10 分钟，阈值 `markLine`、均值 `markArea`，「仅看异常」默认开；指标卡 sparkline 复用 trend 数据。
- 空数据统一 `EmptyState`「暂无历史数据」；禁止用 0 或当前值补点，禁止画水平假线；接口失败不保留上一条曲线。
### 10.4 演示数据与截图
- `scripts/seed-demo.sh`：`set -euo pipefail`；固定 `DEMO-` 前缀与 dedup_key；先按前缀清理再插入，重复执行行数不变；24h 健康账本按「08:00 正常→12:00 下降→16:00 处理→20:00 回升」构造 100→82→64→71；覆盖 12 设备/四级告警各 ≥1/故障/工单/AI 建议/QA 会话。
- `frontend/scripts/ui-screenshots.mjs`：Playwright 优先、系统 headless Chromium 兜底；登录后截 dashboard/monitor/alarms/faults/qa；`index.json` 必含 `codeCommit=git rev-parse HEAD`、URL、capturedAt；旧提交截图不得标 PASS，缺当前提交证据记 UNVERIFIED。
- `scripts/ui-check.sh u01..u14`：编排 grep/vitest/curl/mysql/截图检查，逐项写 `artifacts/ui/uNN.*` 与 `uNN.exit`；`u05` 必写 `u05-db.txt`（SQL 对账 samples/min/max）、`u08` 覆盖空/错/加载/403 四态、`u12` 校验 `ui-report.md` 对照表；任何跳过项写 UNVERIFIED 且非 0。
### 10.5 状态与错误处理
- 每个列表页四态：loading 骨架（≥3 行）、empty（标题+说明+可选主操作）、error（`ErrorState`+重试+requestId）、403（无权限页，不白屏）；断网不得显示旧数据冒充成功。
- 表单：提交中禁用按钮；失败保留输入并在字段下显示中文原因；成功 toast 后刷新列表。
- API 层统一错误提示；403「无权访问该数据」；404「数据不存在或已删除」；503「服务暂不可用，请稍后重试」；演示态隐藏调试字段。
### 10.6 验证与回退
- 前端按页独立提交；图表接口异常降级为空态而非假线；`health/trend` 不可用时首页仍显示「暂无历史数据」。
- 不改 schema/迁移；回退仅回退前端与 handler，不影响 `health_changes` 写入与既有健康扣分。
### 10.7 页面级设计（布局分区 / 组件 / 交互 / 四态 / 权限）
| 页面（路由） | 布局分区（12 列） | 组件与图表 | 交互 | 空/错/加载/403 | 权限 |
|---|---|---|---|---|---|
| 运行总览 `/dashboard` | 页头 + 4 指标卡（各 3 列）+ 健康趋势 8 列/等级分布 4 列 + 告警趋势 6 列/Top 6 列 | StatCard+sparkline、ChartFrame、TrendChart、环形图、条形图 | 2h/24h 切换、告警区间/点、峰值下钻、30s 刷新 | 趋势「暂无历史数据」；概览失败 banner+重试；骨架 | `stats:read` |
| 在线监测 `/monitor` | 页头 + 状态汇总 + 设备表（12 列） | 筛选栏、DataTable、Badge、分页 | 组织/状态/关键字筛选、排序、跳设备详情 | 空「暂无设备」；错误重试；骨架 | `monitor:read` |
| 监测设备 `/monitor/devices/:id` | 左 8 列趋势 + 右 4 列摘要/告警 | 趋势图、阈值线、均值带、Sparkline | 「仅看异常」默认开、区间缩放、查看告警 | 无采样「暂无历史数据」；错误重试 | `monitor:read` |
| 告警中心 `/alarms` | 页头 + 指标 + 环形 4 列/趋势 8 列 + 筛选 + 表格 | 环形图、堆叠柱、DataTable、处理抽屉 | 等级/状态/时间筛选、处理确认、转故障、SSE 增量 | 空「当前条件下没有告警」；403 隐藏处理 | `alarm:read` / `alarm:handle` |
| 故障清单 `/faults` | 页头 + 筛选 + 表格 + 详情抽屉 | DataTable、状态 Badge、AI 建议入口 | 关闭故障、生成诊断/建议 | 空「暂无故障」；错误重试；403 | `fault:read` / `fault:write` |
| 隐患清单 `/hazards` | 页头 + 筛选 + 表格 + 详情 | DataTable、来源徽标、工单入口 | 关闭、转工单、批量筛选 | 空「暂无隐患」；错误重试 | `hazard:read` / `hazard:write` |
| 工单中心 `/workorders` | 页头 + 筛选 + 表格 + 详情 | DataTable、流转按钮、确认弹窗 | 派工/开始/完成/关闭；非法迁移提示 | 空「暂无工单」；派工对象为空提示；403 | `workorder:read` / `workorder:handle` |
| 设备台账 `/equipments` | 页头 + 筛选 + 表格 + 分页 | DataTable、类型/状态中文徽标、导入/导出 | 新增/编辑/删除/恢复、批量导出 | 空「暂无设备」；错误重试；无权限隐藏写操作 | `equipment:read` / `equipment:write` |
| 设备表单 `/equipments/new`、`/equipments/:id/edit` | 页头 + 两列表单（各 6 列）+ 底部操作 | 表单、下拉词表、校验提示 | 保存/取消、字段级校验、未保存离开确认 | 加载骨架；保存失败字段提示；403 | `equipment:write` |
| 设备详情 `/equipments/:id` | 左 8 列档案+趋势，右 4 列摘要/操作 | 描述列表、TrendChart、健康入口 | 编辑、健康/档案跳转、令牌管理 | 不存在 404；无历史空态；错误重试 | `equipment:read` |
| 设备健康 `/equipments/:id/health` | 页头 + 分数卡 + 扣分明细表 | 分数环、扣分表、趋势 | 时间窗筛选、来源中文化 | 空「暂无扣分记录」；错误重试 | `health:read` |
| 设备导入 `/import` | 页头 + 上传区 + 校验结果表 | 上传、进度、错误行表、校验码中文 | 模板下载、校验、提交、失败行展开 | 空「尚未选择文件」；校验失败明细；403 | `equipment:import` |
| 知识库 `/knowledge` | 左 3 列库列表 + 右 9 列文档/检索 | 列表、文档表、搜索框、引用浮层 | 建库/上传/删除、检索、查看原文 | 空「暂无知识库」；错误重试 | `knowledge:read` |
| 智能问答 `/ai/qa` | 左 3 列会话 + 右 9 列消息流 | 会话列表、消息流、引用、熔断 banner | 新建会话、提问、重生成、反馈 | 空「开始你的第一个问题」；熔断/失败提示 | `ai:ask` |
| 审计日志 `/audits` | 页头 + 筛选 + 表格 + 详情抽屉 | DataTable、diff 中文化、分页 | 对象/动作/时间筛选、查看差异 | 空「暂无审计记录」；403 页 | `audit:read` |
| 系统管理 `/integration` | 页头 + 模式/服务状态 + 技术详情折叠 | 状态卡、outbox 表、模型探活 | 探活、重试 outbox、折叠技术详情 | 空「暂无集成记录」；错误重试；403 | `integration:read` |
| 登录/403/404 | 居中单列（≤480px） | 品牌、表单、错误页 | 登录、break-glass、返回首页 | 401 中文提示；不露技术细节 | 公开/已登录 |
## 11. 风险与限制
| 风险/限制 | 影响 | 缓解/默认 |
|---|---|---|
| 无真实能源平台/OIDC/模型服务 | 不能宣称已对接 | adapter + mock；响应 `mock=true`；报告写「mock，未对接真实系统」 |
| TDengine 未部署 | 长周期容量受限 | MySQL 分区 + rollup；只交迁移建议，不写已迁移 |
| 2000×1Hz 30min 环境资源 | 结论不可外推 | 记录规格、CPU/IO 余量 ≥30%、限 30min、标注边界 |
| 24h 无 5xx 未执行 | 长稳未知 | 标 UNVERIFIED；只给拨测建议 |
| 本地无 registry | RepoDigest 缺失 | RepoDigests 优先；否则 `digestKind=local-config`+`imageId`，拒绝全 0；需要时先 push |
| 宿主 30030 占用 | 外网不可达 | 仅 `PDM_FRONTEND_PORT=30022`；容器内口径不变 |
| 扫描工具离线/缺失 | D-12 无法通过 | `scan_failed` 退出 3，阻断；不降级为 0 漏洞 |
| D-13 执行人 | 交接未证明 | 非实现者执行；否则 UNVERIFIED |
| openapi 79 paths | telemetry/monitor/alarms 仍不在契约 | D-07/A-09 用已实现路由；全量契约另开变更（OPEN-P2-09/11） |
| 单机 MySQL 写放大 | p95 抖动 | 批量/分区/限流/缓冲池；超阈值转 TSDB |
| `health_changes` 窗口稀疏 | 趋势点少或平直 | 1h 桶+前向填充；全空显示空态；A-04/A-05 只认 seed-demo 数据 |
| 趋势只聚合 `health_changes` | P0-B 告警扣分在 `health_deductions`，可能不体现 | 按任务口径不合并两账本；seed-demo 用 `health_changes` 构造拐点；A-05 仅对账该表 |
| `health_changes` 无 org 时间索引 | 7d 大表查询可能变慢 | 本轮不加迁移；限 7d/168 桶、按时间窗过滤，慢查询留待 000026 评估（OPEN-P2-15） |
| 截图浏览器离线缺失 | A-14 无证据 | Playwright→系统 Chromium→标 UNVERIFIED 阻断，禁止占位图（OPEN-P2-13） |
| 2h 分钟级窗口 | 当前 handler 只实现 6h/24h/7d | 本轮必须新增 `range=2h`（1m/120 点）并补测试；不可用前首页只显示 24h，不得画假线 |
| `ui-report.md` 缺失 | A-12 无法判定 | frontend 节点按 §10.7 生成对照表；spec 不代填结论，缺报告即 UNVERIFIED |
| 旧提交截图 | 汇报证据失真 | `index.json.codeCommit` 必须等于当前 HEAD；不一致时该页 UNVERIFIED 并重截 |
| 健康扣分归并键调整 | 可能改变历史分数 | 只对新事件生效；历史 `health_changes` 不回填；回归测试覆盖告警升级/故障/诊断同链只扣一次 |
| 阶段字样 grep 误伤测试 | U-01 误报 | 仅 `*.test.ts`/`test/` 白名单；生产源码仍 0 命中 |
| 范围外：K8s/多租户/信创/训练 | 不交付 | 明确非目标，避免范围蔓延 |
