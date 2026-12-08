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
| 基础 | `GET /health`、`GET /health/trend`、`GET /version`、`GET /menus` | 公开/Bearer/公开/Bearer | trend 仅 `health_changes` 只读聚合；`monitor:read` + 组织闭包 |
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
P2 不改健康扣分/等级（P0-B/P1 口径）；`ai_advice_tasks` 仍由 P1 worker 处理。模型熔断 OPEN 时 worker 跳过自动建议（任务保持 PENDING），恢复 HALF_OPEN 单探成功才继续；补偿 `cmp:<adviceId>` 落 `advice_compensations` 唯一，重试复用。
### 6.5 模型熔断状态机
`CLOSED --3 次 probe 失败--> OPEN(60s) --冷却--> HALF_OPEN --成功--> CLOSED`；`HALF_OPEN --失败--> OPEN`；每次 probe 计数并写 `pdm_model_probe_failures`/`pdm_model_circuit_state`；`stub` 为显式 mock，`remote` 失败不得伪造成功。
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
- 健康趋势：`GET /health/trend?range=24h` 由后端按 `health_changes` 1h 桶聚合，SQL 形如 `SELECT FLOOR(UNIX_TIMESTAMP(created_at)/3600) b, AVG(score_after) score, COUNT(*) samples, SUM(delta) delta FROM health_changes WHERE created_at>=? AND org_id IN (...) GROUP BY b ORDER BY b`；Go 侧从首个样本桶补到窗口末（空桶前向填充，首个样本前不补造）；seed-demo 覆盖起点时 24 点，全空 `hasData=false`；不缓存，保证与账本一致。
- 首页三图：健康趋势折线+面积；告警按小时堆叠柱（复用 `/alarms` 时间窗客户端分桶，超 200 条提示缩小范围）；Top5 异常设备条形（`/monitor/devices?size=200` 按 `openAlarmCount desc, healthScore asc`）。
- 告警页：四级中文环形图 + 近 24h 堆叠柱；设备详情：`/devices/{id}/series` 默认聚焦异常点 ±10 分钟，阈值 `markLine`、均值 `markArea`，「仅看异常」默认开；指标卡 sparkline 复用 trend 数据。
- 空数据统一 `EmptyState`「暂无历史数据」；禁止用 0 或当前值补点，禁止画水平假线。
### 10.4 演示数据与截图
- `scripts/seed-demo.sh`：`set -euo pipefail`；固定 `DEMO-` 前缀与 dedup_key；先按前缀清理再插入，重复执行行数不变；24h 健康账本按「08:00 正常→12:00 下降→16:00 处理→20:00 回升」构造拐点；覆盖 12 设备/四级告警/故障/工单/AI 建议/QA 会话各 ≥1。
- `frontend/scripts/ui-screenshots.mjs`：Playwright 优先、系统 headless Chromium 兜底；登录后截 dashboard/monitor/alarms/faults/qa；输出 `artifacts/ui/{before,after}/*.png` 与 `index.json`（commit、URL、时间）。
- `scripts/ui-check.sh u01..u14`：编排 grep/vitest/curl/mysql/截图检查，逐项写 `artifacts/ui/uNN.*` 与 `uNN.exit`；任何跳过项写 UNVERIFIED 且非 0。
### 10.5 状态与错误处理
- 每个列表页三态：loading 骨架（≥3 行）、empty（标题+说明+可选主操作）、error（`ErrorState`+重试+requestId）；断网不得显示旧数据冒充成功。
- API 层统一错误提示；403「无权访问该数据」；503「服务暂不可用，请稍后重试」；演示态隐藏调试字段。
### 10.6 验证与回退
- 前端按页独立提交；图表接口异常降级为空态而非假线；`health/trend` 不可用时首页仍显示「暂无历史数据」。
- 不改 schema/迁移；回退仅回退前端与 handler，不影响 `health_changes` 写入与既有健康扣分。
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
| openapi 79 paths | telemetry/monitor/alarms 仍不在契约 | D-07/U-09 用已实现路由；全量契约另开变更（OPEN-P2-09/11） |
| 单机 MySQL 写放大 | p95 抖动 | 批量/分区/限流/缓冲池；超阈值转 TSDB |
| `health_changes` 窗口稀疏 | 趋势点少或平直 | 1h 桶+前向填充；全空显示空态；U-04/U-05 只认 seed-demo 数据 |
| 趋势只聚合 `health_changes` | P0-B 告警扣分在 `health_deductions`，可能不体现 | 按任务口径不合并两账本；seed-demo 用 `health_changes` 构造拐点；U-05 仅对账该表 |
| `health_changes` 无 org 时间索引 | 7d 大表查询可能变慢 | 本轮不加迁移；限 7d/168 桶、按时间窗过滤，慢查询留待 000026 评估（OPEN-P2-15） |
| 截图浏览器离线缺失 | U-14 无证据 | Playwright→系统 Chromium→标 UNVERIFIED 阻断，禁止占位图（OPEN-P2-13） |
| 阶段字样 grep 误伤测试 | U-01 误报 | 仅 `*.test.ts`/`test/` 白名单；生产源码仍 0 命中 |
| 范围外：K8s/多租户/信创/训练 | 不交付 | 明确非目标，避免范围蔓延 |
