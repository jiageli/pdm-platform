# P2 平台集成与上线 — 需求规格（产品化完善 / 汇报版）
> 阶段：P2｜本轮主题：产品化与标准化收口｜平台工作项：issue-1796639980214704688｜来源：本地（无外部 ID）
> 阶段匹配依据：任务标题「产品化完善：PRD 驱动的标准化系统（汇报版）」不含 `P0-A/P0-B/P1/P2` 前缀，按最长命中回退：分支 `p2-productization-standardization-*` 与任务内容（四阶段已合 main、面向汇报收口）唯一命中 `phases.P2`（title=平台集成与上线，doc=`docs/requirement/phases/P2-integration-release.md`）；无更长前缀冲突。
> 依据：阶段文档、`docs/requirement/overview.md`、`docs/architecture.md`、`docs/runbook.md`、现有实现/契约、第 4～5 轮独立评审（3×P0 + 8×P1）及本轮产品化差距清单。
> 本版在本阶段既有 P2 集成范围上追加产品化 MUST（U-01～U-14）：不改业务模型/权限/表结构，只补界面产品化、健康趋势只读聚合、UI 规范、演示数据与对照证据；未执行项只写 UNVERIFIED，不写成通过。
## 1. 目标与成功标准
1. 能源平台导航进入 PDM 无需二次登录：mock OIDC 授权码 → 登录成功，`externalId` 映射到本地用户/组织/角色；错误 state/nonce/code 一律 401 且不建会话。
2. 组织/用户/角色单向同步：1000 用户/50 组织闭包正确，禁用即时生效，同批次重放幂等。
3. 菜单树按平台结构/权限/排序挂载；VIEWER 不泄漏审计/导入/治理菜单。
4. 告警出站持久化、幂等、可重试；SSE 心跳 15s、上限 50 连接；本地告警永不阻塞于平台。
5. FR-22 模型服务适配器/心跳/熔断/补偿可用；熔断时自动建议暂停且全员可见提示，不伪造模型输出。
6. 2000 设备 ×1 Hz ×30 min 压测 0 丢失、p95 达标，给出容量结论与 TDengine 迁移建议。
7. 备份/恢复/部署/回滚/交接演练有真实命令、退出码、镜像 digest 对齐的证据。
8. 安全基线：0 高危、0 明文密钥/token、审计完整；`PDM_ENV=prod` 缺关键配置启动失败。
9. 产品界面 0 处阶段编号/交付说明；状态/等级/类型/来源全中文；`mock/stub/规则桩` 仅「系统管理」页可见，默认不暴露。
10. 首页三图有信息量（健康趋势来自 `health_changes` 只读聚合、告警按小时堆叠、Top 异常设备条形），设备趋势聚焦异常，空数据不画假线。
11. 流水线证据齐备：`docs/ui-spec.md`、`ui-report.md` 页面×条款对照、`scripts/seed-demo.sh` 幂等、5 个关键页改前/改后截图。
## 2. 非目标（本阶段明确不做）
模型训练/微调/标注；K8s/Helm；多租户与计费；信创全套适配；修改能源平台既有权限模型（只映射）；TDengine 实际部署（只给迁移方案）；24h 长稳（本阶段只做 30 min 压测 + 拨测建议，结论标注范围）；真实能源平台/OIDC 端点联调（无端点，一律 mock + 显式标注）；实体机 SSH 部署。**产品化不做**：换前端框架、重做视觉方向、改业务模型/权限/表结构、新增时序或告警写入接口、移动端/4K 专项适配；健康趋势只加只读聚合查询，响应式仅覆盖 ≥1280px 桌面演示。
## 3. 编号覆盖（本阶段口径）
| 编号 | 本阶段要求 | 程度 |
|---|---|---|
| 5.4 / IF-04 | SSO 登录、组织/用户/角色同步、菜单挂载、告警出站；adapter + mock + real 开关 | 完整 |
| FR-22 | 模型服务 adapter（stub/remote）、30s 心跳、连续 3 次失败熔断 60s、稳定 requestId 补偿 | 完整 |
| NFR-02 | 性能：2000×1Hz×30min；安全：0 高危/0 明文；可用性：health 与回滚；容量结论 | 完整 |
| BR-01～BR-09 / DR-01～DR-08 | 不新增业务实体；沿用 P0-A/P0-B/P1 的字段、四级告警、状态机与组织闭包 | 沿用 |
| AI-00～AI-14 | 不新增算法；只增加模型服务适配、熔断与补偿；mock 必须标注，禁止冒充真实模型 | 部分 |
| IMP-01～IMP-03 | 迁移 000022～000025、compose 部署、备份/恢复、回滚、runbook | 完整 |
| UR-01～UR-03 | 运维交接；D-13 必须由非实现者执行；证据可复核 | 完整 |
| NFR-06 | 审计/日志脱敏；审计写失败计数与 fail-closed；不得记录 token/密钥 | 完整 |
| U-01～U-14（本轮验收编号） | 产品化：去阶段痕迹、全中文、图表、UI 规范、演示数据、对照证据；不新增 FR/BR/DR/AI 编号，业务口径沿用 P0-A/P0-B/P1 | 完整 |
> OPEN-P2-08：上游未提供 P2 独立 BR/DR/AI 编号，本表按阶段文档与既有实现口径映射；上游字典不同时以本表为准。
## 4. 角色、数据范围与权限
- **平台服务账号**：`X-Platform-Token` + HMAC-SHA256(`timestamp.body`) + 一次性 nonce + ±300s 时间窗；只能访问 `/api/v1/integration/*`，不能替代人类 JWT，不满足任何人类权限码。
- **ADMIN**：全部能力；`POST /integration/model/probe` 与 break-glass 仅 ADMIN。
- **DEVICE_MANAGER/OPERATOR/MAINTAINER/VIEWER**：沿用 P0-A/P1 权限与组织闭包；模型熔断提示对所有已登录角色可见（只暴露 circuit/failures/cooldown/mock 等非敏感字段），详情页仍受 `integration:read` 限制。
- **数据范围**：人类读接口先过 `org_closure` SQL；同步服务按平台整棵树写入并逐批审计；outbox 读需 `integration:read`，重试需 `integration:write`；SSE 用独立 `PDM_PLATFORM_STREAM_TOKEN`。
- **break-glass**：默认关闭；仅 ADMIN、必须填原因；密码 12～128、原因 ≥8 字符（前后端一致）；审计 fail-closed，写失败 503 `AUDIT_UNAVAILABLE` 且计数。
- **审计范围**：SSO 授权/回调/兑换、同步、菜单同步、outbox 读/重试、SSE 连接、模型探活、补偿、break-glass、本地登录成功/失败；只记元数据、requestId、IP、状态、耗时，不记 token/密码/正文。
- **产品化数据范围**：`GET /health/trend` 需 `monitor:read`，按 `org_closure` 过滤；演示数据脚本仅 ADMIN 在验收栈执行，不新增权限码；「系统管理」页（`/integration`）仅 `integration:read` 可见，服务名/mock 标识/镜像 digest 只在此页展示。
## 5. 功能规约
### F1 SSO（5.4 / IF-04）
- `GET /auth/sso/authorize?redirect=` → `{mode,authorizeUrl,state(32hex),nonce,expiresAt,mock,mockVersion?}`；state/nonce 存 Redis TTL 300s，一次性。
- `GET /auth/sso/callback?code&state`：校验 state 一次性、code 一次性、nonce 一致；成功 302 到前端并携带一次性 ticket（TTL 60s）；失败 401 `SSO_STATE_INVALID`/`SSO_CODE_INVALID`，不建会话、不 set-cookie、不增加 `pdm_sso_login_total{result="success"}`。
- `POST /auth/sso/exchange {ticket}`：ticket 用 GETDEL 一次性消费；成功 200 `Session`（token/expiresAt/user/permissions/menus）；未知/过期/重放 401 `SSO_TICKET_INVALID`。
- 映射：OIDC `sub` ↔ `users.external_id`（唯一）；`org_external_id` ↔ `org_nodes.external_id`；角色仅接受 ADMIN/DEVICE_MANAGER/OPERATOR/MAINTAINER/VIEWER，未知角色回退 VIEWER 并写 `SSO_ROLE_FALLBACK` 审计；DISABLED 用户 401 `SSO_USER_UNMAPPED`。
- `PDM_SSO_MODE=mock` 必须返回 `mock=true` + `mockVersion`；`oidc` 在 prod 缺 client/authorize/token/userinfo/JWKS 即启动失败；**无真实 IdP 时报告只能写「mock，未对接真实系统」**。
### F2 组织/用户/角色同步
- `POST /integration/sync/org-users`：平台 HMAC；body ≤2MB、org+user ≤20000 行；`batchId` 全局唯一；mode `FULL|DELTA`；整批一个事务：组织 upsert → 闭包重建 → 用户/角色 upsert → FULL 缺失用户即时禁用（同事务）→ 审计。
- 幂等：同 batchId + 同 payload sha256 → 200 `duplicate=true`，0 写入；同 batchId 不同 payload → 409 `BATCH_CONFLICT`。50 组织/1000 用户夹具闭包行数 146。
- 禁用即时：被禁用户下一次 SSO 回调即 401；不得等缓存过期。
- 错误：父引用缺失/成环 422 `ORG_PARENT_MISSING`/`ORG_CYCLE`、未知角色 422 `UNKNOWN_ROLE`、externalId 冲突 409 `DUPLICATED`；均整批回滚、零写入。
- `GET /integration/sync/org-users/{batchId}` 返回批次状态/计数/appliedAt；`mode=DELTA` 只应用显式变更，不删除未出现用户。
### F3 菜单挂载
- `POST /integration/menus/sync` 经 adapter 拉取平台树（mock 时 `source=mock`、`mock=true`），按 `platformCode` 幂等 upsert `integration_menu_mappings`（parentCode/sort/permission/visible）；重复同步 `created=0`。
- `GET /menus` 返回 `pdm` 根树，按权限过滤、同级 sort 升序；VIEWER 不得出现 audits/import/group-governance；菜单同步写审计。
### F4 告警出站
- `POST /integration/alarms/push {batchKey,alarmIds}`：唯一键 `(batch_key,alarm_id)` + `eventId` 全局唯一；重复批次 200 `duplicate=true`、`accepted=0`、平台只收 1 次；本地告警落库不依赖平台可达。
- worker 按 id 游标分批（每批 ≤200）发送，`Idempotency-Key=eventId`，指数退避；`GET /integration/alarms/outbox/{batchKey}` 返回逐条状态；`POST .../retry` 仅 `integration:write`、仅 FAILED 项，复用 eventId。
- `GET /integration/alarms/stream`：`text/event-stream`，事件 `id=<alarmId>:<version>`，`Last-Event-ID` 续传，15s 心跳，最多 50 并发（超出 429），慢消费者断开。
- **P1-2**：SSE 连接/断开、outbox 读取与重试均写访问审计（元数据）；审计失败计数但不得中断业务读。
- `_mock/platform/alarms`、`_mock/platform/alarms/reset` 仅在 `PDM_MOCK_ALLOW=true` 可用，响应带 `mock=true`。
### F5 模型服务（FR-22）
- adapter：`PDM_MODEL_MODE=stub|remote`；stub 响应 `mock=true`+版本；remote HTTP 超时 10s，失败不得冒充成功；本阶段不做训练。
- `GET /integration/model/status`：所有已登录角色可读（字段裁剪：mode/circuit/consecutiveFailures/lastProbeAt/lastSuccessAt/modelVersion/mock/mockVersion/cooldownUntil）；`POST /integration/model/probe` 仅 ADMIN，失败 503 `MODEL_UNAVAILABLE` 且计数。
- 心跳每 30s；连续 3 次失败 → `OPEN` 60s → `HALF_OPEN` 单探 → 成功 `CLOSED`；`OPEN` 期间 `ai_advice_tasks` 保持 PENDING、不调用 LLM、不生成自动建议；前端在问答/监测页对**所有角色**显示熔断 banner（含 mock 标识与「已暂停」文案）。
- `POST /ai/advices/{id}/compensate`：`requestId=cmp:<adviceId>` 落库唯一，重试永不换键；模型侧按 requestId 幂等；返回 adviceId/requestId/status/attempts/mock。
### F6 运维、部署与生产校验
- `scripts/backup.sh`：`dump.sql.gz + SHA256SUMS + manifest.json`（version/digest/表行数），`gzip -t` + `sha256sum -c` 后输出唯一成功标记 `backup: checksum=OK`；D-08 只认该标记，禁止用 mysqldump 警告里的 password 字面判过。
- `scripts/restore.sh`：建临时库 → 导入 → 逐表比对（含 telemetry_raw）→ 源站 health UP → 删临时库；任一步失败非 0，不切换生产库。
- `scripts/deploy.sh`：`docker compose build` **全部服务**（backend/frontend/ai/migrate），不得只 build backend 后 `up --no-build`；等待 healthy、抓 `docker compose ps`、外网 `:30022` `/api/v1/health`=200；失败自动回滚上一 tag。
- digest：优先 `docker image inspect .RepoDigests`；本地构建无 RepoDigest 时单独记 `imageId` 与 `digestKind=local-config`，**不得**把 `.Id` 伪装成 RepoDigest；拒绝全 0/unknown；证据 digest 必须与运行容器一致。
- 回滚：`rollback.sh` 记录 from/to tag+digest、时间、原因；`d11-rollback.log` 与 `deploy-state.json` 对齐；回滚后 health 200。
- `docs/runbook.md` 起停/备份/恢复/部署/回滚/拨测步骤可被新人执行；D-13 由**非实现者**执行并记录 executor/起止时间/每步退出码/digest，否则 UNVERIFIED。
- 端口：容器内入口始终 nginx `:80`（项目对外口径 `:30030`），宿主冲突时只设 `PDM_FRONTEND_PORT=30022`；健康检查统一 `/api/v1/health`；不改 compose/nginx 默认端口。
- compose 必须透传 `PDM_MOCK_ALLOW_ACK` 到 backend（prod+mock 验收栈）；生产上线栈 `PDM_MOCK_ALLOW=false`，两者不得混用。
- 生产强校验：`PDM_ENV=prod` 下 `PDM_DB_*`、`PDM_REDIS_ADDR`、`PDM_REDIS_PASSWORD`、`PDM_JWT_SECRET`、`PDM_SEED_PASSWORD`、平台三 token/secret、OIDC 四端点（oidc 模式）缺失/占位 → 启动失败；禁止内存缓存降级。
### F7 安全、限流与凭据
- D-12 fail-closed：`govulncheck` 加载/执行失败 → `scanFailed=true`、退出码 3，**不得**算 0 漏洞；报告贴 govulncheck 实际 exit + summary；扫描范围含 Go（govulncheck）、npm audit、pip-audit、镜像扫描（trivy/grype），0 high 才 PASS；`GOVULNCHECK_BIN=/bin/false` 负向必须非 0。
- 设备 token：库中只存 `sha256(64hex)` + ≤12 字符前缀，明文只在签发响应出现一次；DB 等值查询与 dump 均检索不到明文（D-15）；吊销/过期即时生效。
- break-glass 前端校验对齐后端：密码 12～128、原因 ≥8；后端失败审计也计数，不得静默丢弃。
- 限流：nginx 全局 `/api/` 60r/m 保留；`/api/v1/telemetry/` 单独 location **不加** `limit_req`（2000 设备 1Hz 不被 1rps 卡死）；后端 `PDM_TELEMETRY_RATE_LIMIT` 保留按设备/用户每秒限流，压测设 1000。
- 证据目录不得含明文 token/密钥/密码；日志、错误响应、报告中脱敏；`grep` 扫描 0 命中。
### F8 性能与容量
- D-07：2000 设备 ×1 Hz ×30 min = 3,600,000 点；`accepted == dbRowCount == expected`、lost=0；p95 ingest ≤200ms、p95 端到端 ≤5s；独立 `d07-rowcount.txt`（SQL + DB 计数）。
- 资源余量：`d07-environment.txt` 记录机器规格/MySQL 参数/CPU/IO 采样；`d07-loadtest.json` 必须含 `peakCpuPct/peakIoUtilPct/cpuHeadroomPct/ioHeadroomPct`，两个 headroom ≥30；不足则压测结论标注环境受限，不得外推。
- 容量结论：给出可持续设备数、RPS、日增存储、保留 90 天测算；TDengine 迁移建议（adapter 接口、双写/影子读、按时间分区、历史回填、切换与回滚），**未执行，标注建议**。
- 30 min 上限；24h 无 5xx 不在本阶段执行，标 UNVERIFIED。
### F9 产品化与标准化（本轮 U-01～U-14）
- **F9.1 去阶段痕迹**：删除侧栏副标题 `P2 · Integration & Release`、页面眉标（`P0-A/P0-B`）、首页「阶段边界」卡及说明里的 `P0-A 基线`/`P0-B 趋势`/`P0-B 最新值`/`P0-B 已按告警 scoreDelta`；生产源码（排除 `*.test.ts`/`test/` 与纯注释行）0 命中，注释白名单不构成用户可见文案。
- **F9.2 全中文**：状态/等级/类型/来源由 `labels.ts` 单一映射（如 OPEN→待处理、CONFIRMED→已确认、HANDLING→处理中、CLOSED→已关闭、CRITICAL→严重、SUSPECTED→疑似、RECORDED→已记录、UP→正常）；禁止英文枚举直出；服务名、`mock/stub/规则桩`、`pdm-backend/TimeSeriesStore` 仅允许出现在「系统管理」页（`/integration`，展示名「系统管理」）且默认不进入演示动线。
- **F9.3 图表**：首页健康趋势（`GET /health/trend`）、告警按小时堆叠柱、Top 异常设备条形；告警页等级环形+近 24h 趋势；设备详情默认「仅看异常」、阈值参考线、均值带；指标卡 sparkline；无数据统一「暂无历史数据」，禁止客户端累加补点或画假线。
- **F9.4 设计规范**：新增 `docs/ui-spec.md`，页面级覆盖布局栅格、组件清单、文案、图表、空/错/加载态、配色与字号；实现以 token 引用，不散落字号/圆角/间距魔法值。
- **F9.5 演示数据**：`scripts/seed-demo.sh` 可重复执行且幂等，24h 健康数据含「下降-处理-回升」拐点，覆盖告警/故障/工单/AI 建议/问答各 ≥1 条。
- **F9.6 对照证据**：`ui-report.md` 给出「页面 × ui-spec 条款」表并链接截图；`artifacts/ui/{before,after}` 至少含 dashboard/monitor/alarms/faults/qa 五页 PNG。
- **F9.7 统一门禁**：`scripts/ui-check.sh u01..u14` 逐项写 `artifacts/ui/uNN.*` 与 `uNN.exit`，任一非 0 阻断汇报；脚本只做检查，不改数据、不伪造截图。
## 6. 数据与 API 增量
- 迁移（append-only，禁改历史）：`000022_integration.sql`（org/user external_id + 唯一键、同步批次、菜单映射）、`000023_alarm_outbox.sql`、`000024_model_compensation.sql`、`000025_device_token_hardening.sql`（token 仅 sha256+前缀，CHECK 约束）。
- 不新增业务表；沿用 `org_nodes/users/org_closure/alarms/telemetry_raw/audit_logs/ai_advice_tasks/device_credentials`。
- **本轮无迁移、无写入**：`GET /api/v1/health/trend?range=24h` 只读 `health_changes`，按组织闭包聚合；`range=6h|24h|7d`（默认 24h），桶固定 30m/1h/6h，最大 168 点；空桶前向填充，首个样本前不补造；seed-demo 覆盖窗口起点时 24h 必须 24 点，全空返回 `points=[]`/`hasData=false`。
- 响应 `{range,bucket,generatedAt,hasData,points:[{ts,score,samples,delta}],summary:{avgScore,minScore,maxScore,change,sampleCount,equipmentCount}}`；`score` 为桶内 `AVG(score_after)`（1 位小数），`summary.sampleCount/minScore/maxScore` 必须与 `health_changes` 原始行一致；错误用统一 `{code,message,requestId}`（400/401/403/503）。
- 约定：ID 十进制字符串；时间 RFC3339 UTC；分页 `{items,total,page,size}`（默认 page=1,size=20，列表 size≤200）；错误体 `{code,message,requestId,details?}`；Bearer JWT 或平台 HMAC；写 200/201/204，参数 400/422，未登录 401，越权 403，不存在 404，冲突 409，依赖故障 503。
- 错误码：`SSO_STATE_INVALID/SSO_CODE_INVALID/SSO_TICKET_INVALID/SSO_USER_UNMAPPED/SSO_UNAVAILABLE/BREAK_GLASS_DISABLED/PLATFORM_AUTH_FAILED/ORG_CYCLE/ORG_PARENT_MISSING/UNKNOWN_ROLE/BATCH_CONFLICT/MOCK_DISABLED/MODEL_UNAVAILABLE/MODEL_CIRCUIT_OPEN/AUDIT_UNAVAILABLE/TOO_MANY_REQUESTS/VALIDATION_FAILED/FORBIDDEN/UNAUTHORIZED/NOT_FOUND/DEPENDENCY_UNAVAILABLE`。
<!-- api-list-start -->
| 组 | 方法与路径（`openapi.yaml` 为唯一契约） |
|---|---|
| 基础 | `GET /api/v1/health`；`GET /api/v1/health/trend`；`GET /api/v1/version`；`GET /api/v1/menus` |
| SSO | `GET /api/v1/auth/sso/authorize`；`GET /api/v1/auth/sso/callback`；`POST /api/v1/auth/sso/exchange`；`POST /api/v1/auth/break-glass` |
| 集成 | `GET /api/v1/integration/status`；`POST /api/v1/integration/sync/org-users`；`GET /api/v1/integration/sync/org-users/{batchId}`；`POST /api/v1/integration/menus/sync`；`POST /api/v1/integration/alarms/push`；`GET /api/v1/integration/alarms/stream`；`GET /api/v1/integration/alarms/outbox/{batchKey}`；`POST /api/v1/integration/alarms/outbox/{batchKey}/retry`；`GET /api/v1/integration/model/status`；`POST /api/v1/integration/model/probe` |
| 模型补偿 | `POST /api/v1/ai/advices/{id}/compensate` |
| Mock（仅 PDM_MOCK_ALLOW=true） | `GET /api/v1/_mock/sso/authorize`；`GET /api/v1/_mock/platform/alarms`；`POST /api/v1/_mock/platform/alarms/reset`；`POST /api/v1/_mock/model/failures`；`POST /api/v1/_mock/model/recover` |
<!-- api-list-end -->
> `openapi.yaml` 共 79 paths：本表列 P2/本轮新增 24 条，其余 55 条为 P0-A/P0-B/P1 基线契约，本轮不改；覆盖自检只要求本表逐条可检出。
> D-07 复用 P0-B 已实现的 `POST /api/v1/telemetry/points`、`POST /api/v1/telemetry/heartbeat`；该两条不在 P2 新增契约内。本轮 openapi 由 78 增至 79 paths，仅新增 `GET /api/v1/health/trend`；`/monitor/overview`、`/alarms`、`/devices/{id}/series` 仍为已实现只读路由，不扩写契约（OPEN-P2-09/11）。
## 7. 第 4～5 轮 REJECT 返工闭环（全部 MUST，逐条验收）
| # | 评审项 | 本需求落点 | 验收 |
|---|---|---|---|
| R5-A (P0) | 证据提交夹带业务文件；agent 未先提交业务改动 | 证据提交只含 `test-report.md`/`test-evidence.json`/`artifacts/**`；业务改动必须先独立提交 | D-14 + `git status` 干净 |
| R5-B (P0) | `test-report.sh` 硬编码 D-14 PASS、无条件写 `d14.exit`；证据索引过期且 FAIL 标 PASS | §F6/§9；D-14 行只由门禁按 artifacts 生成，脚本先清旧 exit，缺证据即 UNVERIFIED；`EVIDENCE-INDEX.md` 按当前 digest 重生成，历史 FAIL 移 `superseded/` 首行 VOID | D-14 |
| R5-C (P0) | `deploy.sh` 只 build backend 后 `up --no-build`；frontend/ai 无 image | §F6：`docker compose build` 全部服务；补 `d10-compose-ps.txt`、`d11-rollback.log`、`d13-runbook-drill.md` | D-10/D-11/D-13 |
| R5-D (P0) | openapi 与平台输入不一致 | §6 冻结 79 paths（本轮 +health/trend）；本文件接口清单全部可在 `openapi.yaml` 检出 | 自检命令 |
| R5-1 | nginx `/api/` 60r/m 与 2000×1Hz 冲突 | §F7：telemetry 单独 location 去全局限流；后端限流保留 | D-07 |
| R5-2 | SSE/outbox 读无访问审计 | §F4：连接/读取/重试写元数据审计，失败计数 | 审计查询 + D-05 |
| R5-3 | D-08 用 mysqldump 警告 password 字面判 PASS | §F6：唯一标记 `backup: checksum=OK` | D-08 |
| R5-4 | 证据脚本失败重跑不清旧 exit | §F6：生成前删除目标 `.exit`，仅成功后写 0 | D-14 |
| R5-5 | D-07 缺 CPU/IO 余量 | §F8：采样峰值余量 ≥30% | D-07 |
| R5-6 | 部署 digest 用 `.Id` 且可能全 0 | §F6：RepoDigests 优先；local-config 分离字段；拒绝全 0 | D-10/D-11 |
| R5-7 | D-12 未覆盖 npm/pip/镜像；govulncheck 失败被吞 | §F7：四类扫描 + 退出码 + 负向 | D-12 |
| R5-8 | break-glass 前端 8 位与服务端 12～128 不一致 | §F6/§4：前后端 12～128、原因 ≥8 | 前端测试 + 后端 400 |
| R5-9 | 模型熔断 banner 对非 ADMIN 不可见 | §F5：status 对所有已登录角色可读（字段裁剪） | 前端测试 + viewer 200 |
## 8. 风险与开放问题（默认值已定，实现不得自行猜测）
| 编号 | 风险/未决 | 默认值 |
|---|---|---|
| OPEN-P2-01 | 能源平台接口未提供 | `PDM_PLATFORM_MODE=mock` + 契约测试；`real` 在 prod 需完整 baseUrl/token/secret；报告写「mock，未对接真实系统」 |
| OPEN-P2-02 | 真实 OIDC 未提供 | `PDM_SSO_MODE=mock`；`oidc` 需四端点，prod 缺即启动失败；不声称已联调 |
| OPEN-P2-03 | TDengine 镜像不可用 | 先用 MySQL 分区 + `timeseries` 接口；只交迁移建议，不写已迁移 |
| OPEN-P2-04 | 宿主 30030 被占用 | 容器内入口仍 `:30030`；宿主只用 `PDM_FRONTEND_PORT=30022`；不改项目端口 |
| OPEN-P2-05 | 压测环境资源不足 | 限 30 min、记录规格、CPU/IO 余量 ≥30%；不足则结论标注，不外推 |
| OPEN-P2-06 | 本地构建无 registry RepoDigest | 优先 RepoDigests；无则 `digestKind=local-config` + 独立 `imageId`，禁止全 0；需要 registry digest 时先 push 再取 |
| OPEN-P2-07 | 24h 无 5xx 未执行 | 本阶段只做 30min 压测 + 拨测建议；24h 标 UNVERIFIED |
| OPEN-P2-08 | P2 独立编号字典缺失 | 采用 §3 映射；上游字典不同以 §3 为准 |
| OPEN-P2-09 | openapi 未含 P0-B telemetry | 冻结基线 78 + 本轮 1 = 79 paths；D-07/U-09 用已实现路由；若平台要求全量契约另开变更 |
| OPEN-P2-10 | 离线环境扫描工具/库不可用 | 工具缺失或加载失败即 `scan_failed` 退出 3，D-12 阻断，不得降级为「0 漏洞通过」 |
| OPEN-P2-11 | 首页 Top 异常设备无专用接口 | 复用 `GET /monitor/devices?page=1&size=200`，前端按 `openAlarmCount desc, healthScore asc` 取 Top5；不新增接口 |
| OPEN-P2-12 | 健康趋势稀疏窗口 | 1h 桶+前向填充；全空 `items=[]`/`hasData=false`，前端显示「暂无历史数据」；U-04/U-05 只在 seed-demo 数据上判定 |
| OPEN-P2-13 | 截图工具离线不可用 | 优先 Playwright（不写入 package.json），其次系统 Chromium headless；均不可用则该页标 UNVERIFIED 并阻断 U-14，不得用占位图 |
| OPEN-P2-14 | 健康趋势只聚合 `health_changes` | 按任务口径不合并 `health_deductions`；P0-B 告警扣分可能不体现在趋势，seed-demo 用 `health_changes` 造拐点；U-05 只对账 `health_changes` |
| OPEN-P2-15 | `health_changes` 缺 `(org_id,created_at)` 索引 | 本轮不加索引/迁移；trend 限 7d、≤168 桶，按 `created_at` 窗口查询；大数据量慢查询留待 000026 迁移评估，不阻塞 U-05 |
## 9. 本阶段验收矩阵
前置（真实 MySQL 8 + Redis 7 compose，禁 SQLite/内存 mock；证据 `artifacts/p2/`；命令在仓库根执行）：
```bash
cd /workspace/pdm-platform && touch deploy/.env && mkdir -p artifacts/p2
export PDM_ENV=prod PDM_DB_ROOT_PASSWORD=$(openssl rand -hex 16) PDM_DB_PASSWORD=$(openssl rand -hex 16) PDM_REDIS_PASSWORD=$(openssl rand -hex 16) PDM_JWT_SECRET=$(openssl rand -hex 32) PDM_SEED_PASSWORD=$(openssl rand -hex 16)
export PDM_PLATFORM_TOKEN=$(openssl rand -hex 16) PDM_PLATFORM_SIGNING_SECRET=$(openssl rand -hex 32) PDM_PLATFORM_STREAM_TOKEN=$(openssl rand -hex 16) PDM_MOCK_ALLOW=true PDM_MOCK_ALLOW_ACK=true PDM_TELEMETRY_RATE_LIMIT=1000
export PDM_FRONTEND_PORT=30022 PDM_BASE_URL=http://127.0.0.1:30022 PDM_EVIDENCE_DIR=artifacts/p2 PDM_MYSQL_CONTAINER=pdm-mysql
docker compose -f deploy/docker-compose.yml up -d --build && docker compose -f deploy/docker-compose.yml ps | tee artifacts/p2/compose-ps.txt
bash scripts/healthcheck.sh "$PDM_BASE_URL/api/v1/health"
```
> `PDM_MOCK_ALLOW=true` 仅限一次性验收栈；生产上线栈必须 `false`（prod 缺 ACK 启动失败）。每条结论只认退出码 + 证据文件；缺证据记 UNVERIFIED 并阻断。
| ID | 命令或请求 | 预期 | 证据 |
|---|---|---|---|
| D-01 | `bash backend/scripts/p2_acceptance.sh d01` | exit 0；`d01.json.result=PASS`：mock 授权码登录成功，user=admin/org=1/roles=ADMIN/menusRoot=pdm | `d01.json`、`d01.exit` |
| D-02 | `PDM_BASE_URL=http://127.0.0.1:8080 bash backend/scripts/p2_acceptance.sh d02`（直连 backend 读 `/metrics`，nginx 不代理） | exit 0；坏 state/nonce/code 均 401、无 Set-Cookie、`pdm_sso_login_total{result="success"}` 前后不变 | `d02.json`、`d02.exit` |
| D-03 | `bash backend/scripts/p2_acceptance.sh d03` | exit 0；1000 用户/50 组织、closure=146、重放 duplicate=true、禁用用户 401、未知角色 422 零写入 | `d03.json`、`d03.exit` |
| D-04 | `bash backend/scripts/p2_acceptance.sh d04` | exit 0；菜单树 parent/sort/permission 正确、二次同步 created=0、VIEWER 过滤 | `d04.json`、`d04.exit` |
| D-05 | `bash backend/scripts/p2_acceptance.sh d05` | exit 0；同批次重复推送 duplicate=true、outbox 1 行、mock 平台仅收 1 个 eventId | `d05.json`、`d05.exit` |
| D-06 | `bash backend/scripts/p2_acceptance.sh d06` | exit 0；3 次失败→OPEN、advice task 保持 PENDING、recover→CLOSED；`mock=true` | `d06.json`、`d06.exit` |
| D-07 | `PDM_TELEMETRY_RATE_LIMIT=1000 bash backend/scripts/p2_loadtest.sh --devices 2000 --hz 1 --minutes 30` | exit 0；`d07-loadtest.json` 全 checks=true（accepted=db=3600000、lost=0、p95 ingest≤200ms、p95 E2E≤5s、CPU/IO 余量≥30%）；`d07-rowcount.txt` 独立计数一致 | `d07-loadtest.json`、`d07-rowcount.txt`、`d07-environment.txt`、`d07.exit` |
| D-08 | `PDM_DB_ROOT_PASSWORD=$PDM_DB_ROOT_PASSWORD PDM_BASE_URL=$PDM_BASE_URL bash scripts/backup.sh --out artifacts/p2/backup && gzip -t artifacts/p2/backup/pdm-*.sql.gz && (cd artifacts/p2/backup && sha256sum -c SHA256SUMS)` | exit 0；`d08-backup.txt` 含唯一标记 `backup: checksum=OK`；manifest 含 version/digest/tableRows | `d08-backup.txt`、`backup/manifest.json`、`backup/SHA256SUMS`、`d08.exit` |
| D-09 | `F=(artifacts/p2/backup/pdm-*.sql.gz); bash scripts/restore.sh --dump "${F[-1]}" --target "pdm_restore_$(date +%s)"` | exit 0；11 表行数一致、`health=UP`、临时库删除、日志 `rowcounts_match=yes` | `d09-restore.txt`、`d09.exit` |
| D-10 | `PDM_FRONTEND_PORT=30022 bash scripts/deploy.sh --tag "p2-$(date -u +%Y%m%d%H%M%S)" && docker compose -f deploy/docker-compose.yml ps > artifacts/p2/d10-compose-ps.txt && test "$(curl -s -o /dev/null -w '%{http_code}' "$PDM_BASE_URL/api/v1/health")" = 200 && python3 -c "import json,re;d=json.load(open('artifacts/p2/deploy-state.json'));assert re.fullmatch('sha256:[0-9a-f]{64}',d['imageDigest']) and d['imageDigest']!='sha256:'+'0'*64" && ! (PDM_JWT_SECRET= docker compose -f deploy/docker-compose.yml config >/dev/null 2>&1)` | exit 0；全服务 healthy；外网 200；digest 非全 0 且与容器一致；缺 JWT 的 compose config 非 0 | `d10-deploy.txt`、`d10-compose-ps.txt`、`deploy-state.json`、`image-digest.txt`、`d10.exit` |
| D-11 | `bash scripts/deploy.sh --inject-health-fail` | 部署失败但 `d11.exit=0`（回滚成功）；`d11-rollback.log` 含 from/to tag+digest、时间、原因；回滚后 health 200；state 回到上一 tag | `d11-rollback.log`、`deploy-state.json`、`d11.exit` |
| D-12 | `bash scripts/security-scan.sh; echo scan=$?; PDM_SCAN_NEGATIVE=1 bash scripts/security-scan.sh` | 两次 exit 0；首轮 `d12.exit=0`、`scanFailed=false`、`scanComplete=true`、`highFindings=0`，tools 含 govulncheck/npm/pip/image 各自 exit+summary；负向证明 `GOVULNCHECK_BIN=/bin/false` 非 0 | `d12-security-scan.json`、`d12-negative.txt`、`d12.exit` |
| D-13 | 非实现者按 `docs/runbook.md` §8 执行后 `bash backend/scripts/p2_acceptance.sh d13` | exit 0；`d13-runbook-drill.md` 含 `executor:`（非 backend-implementer）、起止时间、每步 exit、digest=deploy-state、PASS | `d13-runbook-drill.md`、`d13.exit` |
| D-14 | `bash scripts/test-report.sh` | exit 0；`test-report.md` 含 D-01～D-15 逐项矩阵（项号/命令/退出码/证据/结论），提交=HEAD、digest=deploy-state；无硬编码 D-14 PASS、无旧 FAIL 并存、`git status` 干净 | `test-report.md`、`d14-test-report.txt`、`d14.exit` |
| D-15 | `bash backend/scripts/p2_acceptance.sh d15` | exit 0；token 仅签发响应一次；DB 存 64hex sha256+≤12 前缀；明文等值 0 行、dump 0 命中 | `d15.json`、`d15.exit` |
补充负向（同样阻断交付，不进 D-14 矩阵）：
| ID | 命令 | 预期 | 证据 |
|---|---|---|---|
| S-1 | `docker run --rm -e PDM_ENV=prod -e PDM_DB_DRIVER=sqlite -e PDM_DB_DSN=/tmp/pdm.db -e PDM_JWT_SECRET=$(openssl rand -hex 32) pdm-backend:current -migrate; test $? -ne 0` | prod+sqlite/缺 Redis 启动非 0；禁止内存缓存降级 | `s01-prod-reject.txt` |
证据要求：`test-report.md` 头部「提交」= `git rev-parse HEAD`（可执行：`HEAD=$(env -u GIT_CONFIG_COUNT -u GIT_CONFIG_VALUE_0 -u GIT_CONFIG_VALUE_1 git rev-parse HEAD); grep -q "$HEAD" test-report.md`）；`docker compose ps` 全 healthy；MySQL 8.x/Redis 7.x 版本、迁移 applied 列表、nginx `:30030` 入口、`phase=P2` 一并留证；报告、artifacts、镜像 digest 同源；JWT/token/密码/模型原文不得入仓库或报告；未执行项写 UNVERIFIED。
### 9.3 产品化验收矩阵（U-01～U-14，仓库根执行；证据 `artifacts/ui/`）
数据前置：真实 compose 栈（端口 `30022`）已启动，`bash scripts/seed-demo.sh` 已执行；每条 `bash scripts/ui-check.sh uNN` 必须 exit 0 并写 `uNN.exit=0`，缺证据或非 0 即阻断。
> 依赖：`scripts/ui-check.sh`、`scripts/seed-demo.sh`、`frontend/src/test/ui-*.test.ts`、`ui-report.md`、截图脚本由实现节点落盘；缺失项记 UNVERIFIED 并阻断，不得用文档声明代替证据。
| ID | 命令或请求 | 预期 | 证据 |
|---|---|---|---|
| U-01 | `bash scripts/ui-check.sh u01` | 生产源码（排除测试与纯注释行）对 `P0-A/P0-B/P1/P2/阶段边界/Integration & Release` 0 命中，exit 0 | `u01-stage-grep.txt`、`u01.exit` |
| U-02 | `bash scripts/ui-check.sh u02` | views/components 内 mock、stub、规则桩 0 命中（`IntegrationStatus.svelte` 系统管理页白名单） | `u02-mock-grep.txt`、`u02.exit` |
| U-03 | `bash scripts/ui-check.sh u03` | `npm test -- --run src/test/ui-chinese.test.ts` exit 0；DOM 无 `CONFIRMED/HANDLING/OPEN/CLOSED/CRITICAL/SUSPECTED/RECORDED/UP` 直出 | `u03-chinese.txt`、`u03.exit` |
| U-04 | `bash scripts/ui-check.sh u04` | 健康趋势标准差 >0.5；告警柱非全零；Top 条形宽度有差异（`ui-charts.test.ts`） | `u04-charts.txt`、`u04.exit` |
| U-05 | `bash scripts/ui-check.sh u05` | `GET /health/trend?range=24h` 200 且 ≥24 点；`summary.sampleCount/minScore/maxScore` 与 MySQL `health_changes` 查询一致 | `u05-trend.json`、`u05-db.txt`、`u05.exit` |
| U-06 | `bash scripts/ui-check.sh u06` | 设备详情打开 3s 内出现越阈值点或「仅看异常」默认开；阈值线/均值带存在 | `u06-detail.txt`、`u06.exit` |
| U-07 | `bash scripts/ui-check.sh u07` | 侧栏图标定宽、`.nav-link` `scrollWidth<=clientWidth`；截图无重叠 | `u07-sidebar.png`、`u07-layout.txt`、`u07.exit` |
| U-08 | `bash scripts/ui-check.sh u08` | 每个列表页断网/空数据均有明确错误/空态文案，加载态有占位（`ui-states.test.ts`） | `u08-states.txt`、`u08.exit` |
| U-09 | `bash scripts/ui-check.sh u09` | 登录→总览→监测→告警→故障→工单→AI建议→问答 8 步全部 200 且有数据 | `u09-flow.json`、`u09.exit` |
| U-10 | `bash scripts/ui-check.sh u10` | 字号 token 恰 4 档、组件无裸 `font-size: Npx`；卡片/表格/按钮/徽标共用 token | `u10-tokens.txt`、`u10.exit` |
| U-11 | `bash scripts/ui-check.sh u11` | `docs/ui-spec.md` 存在且含布局/组件/文案/图表/状态五章 | `u11-uispec.txt`、`u11.exit` |
| U-12 | `bash scripts/ui-check.sh u12` | `ui-report.md` 含「页面 × ui-spec 条款」表，≥10 行且引用 U-01～U-14 | `u12-report.txt`、`u12.exit` |
| U-13 | `bash scripts/ui-check.sh u13` | `scripts/seed-demo.sh` 连跑两次，第二次前后计数一致且 24h 数据有拐点 | `u13-first.txt`、`u13-second.txt`、`u13.exit` |
| U-14 | `bash scripts/ui-check.sh u14` | dashboard/monitor/alarms/faults/qa 五页 before+after PNG 均存在且 `ui-report.md` 链接可解析 | `u14-shots.txt`、`u14.exit` |
