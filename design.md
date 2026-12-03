# P0-A 基座与主数据 — 技术设计

> 对应需求：`requirement.md`｜契约：`openapi.yaml`、`delivery.yaml`｜阶段：P0-A
> 技术栈：Go 1.23 + Kratos v2 + GORM + MySQL 8 + Redis 7；Svelte 5 + TS + Vite + ECharts；Python 3.11 FastAPI。

## 1. 架构与关键决策

```text
浏览器 ──:30030──> nginx ──/api/──> backend(Kratos :8080) ──> MySQL 8(pdm)
                      │                    │                 └─ Redis 7(session/cache/denylist)
                      └── SPA 静态资源      ├─ audit writer（同事务）
                                           ├─ importer(excelize + zip)
                                           └─ adapter: SSO(mock) / Org(mock) / TSDB(接口)
                                                       │
                                            ai(FastAPI :8090，P0-A 仅 /health)
```

| 决策 | 取值 | 依据 |
|---|---|---|
| 业务库 | MySQL 8.0，InnoDB，utf8mb4 | overview、`deploy/.env.example` |
| 时序存储 | MySQL 按月 RANGE 分区 + `TSDB` 接口；P2 可换 ClickHouse | overview「MySQL 分区时序 + TSDB 接口」 |
| 认证 | 本地 JWT + SSO adapter（`PDM_SSO_MODE=mock`） | 5.4 仅 adapter+mock |
| 告警等级 | 固定 4 级 `WARNING/ALARM/CRITICAL/STOP` | DR-03、overview |
| 机理模型 | 只做 adapter，不内置算法；P1 才调用 | overview、P1 约束 |
| 对外端口 | 仅 nginx 30030；backend/ai 仅回环供验收 | delivery.yaml、overview |
| 迁移 | golang-migrate，SQL 文件在 `backend/migrations/` | 可回滚、可审计 |
| 凭据 | 全部环境变量必填；无 `:-默认值`、无临时密钥；`.env` 不入仓库 | 评审 P0-1、需求 §5.7 |
| AI 边界 | P0-A 仅 `GET /health`；fastapi 惰性导入；测试零第三方依赖 | 评审 P0-2/P1-1、需求 §5.9 |
| 参数库 | 全局字典，无 `org_id`；写仅 ADMIN | 评审 P1-2、需求 OPEN-09 |
| 审计 IP | 仅受信代理 CIDR 才解析 XFF；nginx 覆盖而非追加 | 评审 P1-4、需求 §5.8 |

### 1.1 评审返工落点

| 返工项 | 设计落点 | 验收 |
|---|---|---|
| P0 默认凭据 | §7.2 compose `${VAR:?}`、§5.1 启动校验、§8 安全 | A-18 |
| P0 测试不可复现 | §2.3 AI 仅 health、§8.3 门禁、§2.2 真实后端 E2E | A-19、A-23、A-24 |
| P1 参数越权 | §5.2 仅 ADMIN 写、§5.3 审计范围 | A-20 |
| P1 更新校验 | §3.2 共享校验、§4 DTO 存在性、§5.1 | A-21 |
| P1 审计 IP | §5.4 受信代理、§7.3 nginx | A-22 |
| P1 mock 漂移 | §2.2 真实后端集成 | A-23 |
| P1 提交可追溯 | §8.3 节点提交与 test-report | A-24 |

## 2. 模块划分

### 2.1 后端（`backend/`）
- `cmd/server`：启动、配置加载、优雅退出；`-migrate` 子命令供 compose 一次性迁移。
- `internal/server/http`：Kratos HTTP server、路由、请求解码；统一 `{code,message,requestId,details?}`。
- `internal/middleware`：requestID、recover、access log、JWT auth、RBAC、数据范围注入、限流。
- `internal/service`：`auth`、`equipment`、`parameter`、`sensor`、`point`、`threshold`、`importer`、`audit`、`stats`、`org`。
- `internal/biz`：领域校验（编号禁改、四级顺序、引用计数、软删 180 天、幂等、字段存在性）。
- `internal/data`：GORM repository、事务、`OrgScope`、乐观锁；Redis 缓存/拒绝名单/批次缓存。
- `internal/audit`：写操作 before/after 快照，事务内落 `audit_logs`（含 `org_id`）。
- `internal/importer`：zip/xlsx 流式解析、逐行校验、模板生成、图片落盘。
- `internal/adapter/{sso,org,tsdb,mechanism}`：接口 + mock 实现；P2/P1 替换实现不改上层。
- `internal/obs`：slog JSON、健康检查、指标预留。

### 2.2 前端（`frontend/`）
- Svelte 5 + TypeScript + Vite；路由：`/login`、`/equipments`、`/equipments/:id`、`/parameters`、`/sensors`、`/points`、`/import`、`/audits`、`/dashboard`。不设 `/orgs` 页面，菜单不下发 `orgs` 项；组织树仅用于设备表单下拉。
- `src/lib/api.ts`：fetch 封装，自动带 Bearer；401 清 token 并跳 `/login?redirect=`；403 统一提示「无权限」。
- `src/lib/auth.ts`：`can(permission)` 指令/守卫，按 `/auth/me` 的 `permissions` 隐藏按钮；参数库写按钮仅 ADMIN 可见。
- `src/lib/components`：DataTable（服务端分页）、ConfirmDialog、ImportReport、ThresholdEditor、AuditDiff。
- **集成/E2E 测试对真实后端**：`PDM_E2E_BASE_URL` 存在时执行登录→设备列表→跨组织 403；未设置时 skip，保证 A-02 不依赖后端。禁止用 `scripts/mock-api.mjs` 冒充集成；组件单测可 stub fetch，但不得内置与 `backend/internal/store/seed.go` 不一致的组织闭包/种子。ECharts 仅设备详情/趋势占位。

### 2.3 AI（`ai/`）
- FastAPI `:8090`，P0-A 仅 `GET /health`；不加载模型、不读业务库、不暴露诊断/问答/RAG 路由。
- `ai/app/main.py` 模块顶层不得 `import fastapi`；app 工厂内部惰性导入，缺依赖时模块仍可导入、`health_payload()` 可调用；容器内由 uvicorn 用已安装依赖构建 app。
- `PDM_LLM_BASE_URL/API_KEY/MODEL` 全空仍可启动；响应仅 `status/service/phase/model_configured`，不宣称 AI-02/AI-03 能力。
- 测试只用标准库 `unittest`、`py_compile`，不 import fastapi/httpx/pytest；`ai/tests/__init__.py` 为空文件或删除，禁止 `.venv` `sys.path` 挂载。

## 3. 数据模型（表 / 关键字段 / 索引 / 迁移）

| 迁移 | 表 | 关键字段与约束 |
|---|---|---|
| `000001_auth_org` | `org_nodes` | `id,parent_id,name,code,path,level,sort`；`uk_code`，`idx_parent` |
| | `org_closure` | `ancestor_id,descendant_id,depth`；PK 三元组，`idx_descendant` |
| | `users` | `id,username uk,display_name,password_hash,status,org_id,version`；`idx_org` |
| | `roles` / `user_roles` | `roles.code uk`；`user_roles` PK(user_id,role_id) |
| `000002_equipment` | `equipments` | 四组字段；`code varchar(64) uk`（含软删）；`org_id`、`type,model`、`status,health_status`；`version int`、`deleted_at datetime(3)`；`idx_org_deleted(org_id,deleted_at)`、`idx_type_model`、`idx_health`；CHECK 额定值非负 |
| `000003_param_sensor` | `parameters` | `param_code uk,name,unit,value_type,range_min,range_max,precision,description,version,deleted_at`；**无 `org_id`**（全局字典） |
| | `parameter_models` | `parameter_id,model_code,model_name`；`uk(parameter_id,model_code)`，`idx_model_code`；由参数 create/update 维护 |
| | `sensors` | `sensor_sn uk,type,manufacturer,model,equipment_id nullable,install_position,status,version,deleted_at`；`idx_equipment` |
| | `sensor_params` | `sensor_id,param_code`；`uk(sensor_id,param_code)`，`idx_param_code` |
| `000004_point_threshold` | `points` | `equipment_id,point_code,name,sensor_id,param_code,unit,speed_hz decimal(8,3) null,status,version,deleted_at`；生成列 `active_point_code`、`active_sensor_id` + 唯一索引；CHECK `speed_hz` 空或 0.1～1000 |
| | `thresholds` | `point_id,level,direction,op,value decimal(18,6),value_high,duration_points,enabled,version`；`uk(point_id,level)`；CHECK `duration_points between 1 and 60` |
| `000005_import_batch` | `equipment_import_batches` | `batch_no char(32) uk,file_name,file_sha256,status,total_rows,valid_rows,invalid_rows,report_json,result_json,created_by,org_id nullable,committed_at,version` |
| `000006_audit_log` | `audit_logs` | `actor_id,actor_name,action,target_type,target_id,before_json,after_json,ip,request_id,user_agent,org_id nullable,created_at`；`idx_target(target_type,target_id,created_at)`、`idx_actor`、`idx_action_time`、`idx_org_time`；只 INSERT |
| `000007_seed_rbac` | `roles` 种子 | 5 角色与权限码；不写密码、不写组织数据 |

### 3.1 一致性规则
- 软删统一 `deleted_at`，默认查询排除；设备编号全局唯一含软删，避免恢复冲突。清理任务每日 03:00 删除 `deleted_at < now-180d` 且无引用的设备，系统 actor 写 `EQUIPMENT_PURGE`。
- 乐观锁：`UPDATE ... SET version=version+1 WHERE id=? AND version=?`；0 行且存在 → `VERSION_CONFLICT`。
- 引用禁删：设备被有效 `points`/`sensors` 引用、参数被 `points`/`sensor_params`/`parameter_models` 引用、传感器被有效 `points` 引用时返回 409；引用检查、行锁与软删在同一事务（设备行 `SELECT ... FOR UPDATE`）。
- 事务边界：设备/点/阈值/传感器/参数写 + 审计同一事务；导入提交整批一个事务；参数关联模型与参数同事务。
- 时区：DB/接口统一 UTC（RFC3339），前端按本地时区展示。

### 3.2 Create/Update 共享校验（修复 P1-3）
- 抽 `validateEquipmentInput`/`validateSensorInput`/`validatePointInput`，create 与 update 走同一函数；update 仅跳过未提交字段。
- `healthStatus` 用显式存在性类型（`Optional[string]` + `Present` 标志或 `json.RawMessage`）解析，字段出现（含 `null`）即 400 `READ_ONLY_FIELD`；不能依赖 `*string == nil`。
- `paramCodes` 出现即 1～20 且全部存在；`pointCode` 非空且匹配统一规则；`ratedVoltageV/ratedCurrentA/ratedPowerKw ≥0`、`ratedSpeedRpm` 非负整数、`tags≤20×32`、`remark≤512`；失败返回 `details.field`。
- `before` 快照对传感器必须含 `paramCodes`，对设备/测点含全部可变字段。

## 4. API 契约摘要

- 唯一契约：`openapi.yaml`（OpenAPI 3.0.3，27 path / 40 operation）。本设计不另立字段。
- 鉴权：全局 `bearerAuth`；`/health`、`/auth/login`、`/auth/sso/authorize` 匿名。
- 分页：`page` 默认 1、`size` 默认 20、最大 200；响应 `{items,total,page,size}`。
- 错误：`{code,message,requestId,details?}`；`details` 用于 `field/rowNo/sheet/references`；新增 503 `DEPENDENCY_UNAVAILABLE`。
- 版本：设备/参数/传感器/测点/阈值的 `PUT` 必须带 `version`；`DELETE` 成功后 204；`POST` 创建 201，恢复/幂等 commit 200。
- 参数：`ParameterCreate/Update` 增加可选 `relatedModels[{modelCode,modelName}]`（≤50），响应 `referenceCount/relatedModels` 保持。
- 导入：`validate` → `batchNo`；`commit` 同批次幂等；报告与结果落库，Redis 缓存 24h。
- 导出：`text/csv; charset=utf-8`，首字节 BOM，同步流式输出，≤50000 行。
- 审计：`targetId` 为普通字符串（导入批次是 32 位 hex），不再限定纯数字。
- 请求 ID：入口生成/透传 `X-Request-ID`，写入响应体、审计与日志。

## 5. 权限落点（中间件 + SQL 数据范围）

### 5.1 启动与认证
请求链：`requestID → recover → accessLog → auth(JWT) → RBAC → orgScope → handler`。
- `config.Load()` 在打开 DB 前完成强校验：`PDM_JWT_SECRET` 必填且 ≥32、非占位值；`PDM_SEED_PASSWORD` 必填且 ≥12；`PDM_ENV=prod` 拒绝 `sqlite`、拒绝 `change-me*/demo*/replace-me*`；缺 DB/Redis 凭据直接退出非 0。**不再生成临时 JWT 密钥**。
- JWT：HS256，claims `sub,orgId,roles,jti,exp`；有效期 8h；`logout` 将 `jti` 写入 Redis 拒绝名单至 `exp`。
- `IsRevoked` 失败即 fail-closed：受保护接口返回 503 `DEPENDENCY_UNAVAILABLE`，不返回 200/401 放行；健康检查同时报 Redis DOWN。
- RBAC 权限码：`equipment:read/write/import/export/restore`、`parameter:read/write`、`sensor:read/write`、`point:read/write`、`threshold:read/write`、`audit:read`、`stats:read`、`org:read`。

| 权限 | ADMIN | DEVICE_MANAGER | OPERATOR | MAINTAINER | VIEWER |
|---|---|---|---|---|---|
| 主数据读 | 全部 | 本组织闭包 | 本组织闭包 | 本组织闭包 | 仅本组织 |
| 主数据写/恢复 | ✓ | ✓ | — | — | — |
| 导入/导出 | ✓ | ✓ | — | — | — |
| 参数库读 | ✓ | ✓ | ✓ | ✓ | ✓ |
| 参数库写 | ✓ | — | — | — | — |
| 审计读 | ✓ | 本组织闭包（非 NULL） | — | — | — |
| 统计读 | ✓ | ✓ | ✓ | ✓ | ✓ |

### 5.2 参数库写权限
`POST/PUT/DELETE /parameters` 与 `relatedModels` 维护统一挂 `parameter:write`，仅 ADMIN 角色拥有；service 层再做一次 `hasRole(ADMIN)` 兜底，禁止仅靠前端隐藏。列表/详情/引用明细挂 `parameter:read`，对所有登录角色开放。

### 5.3 SQL 数据范围
```sql
-- ADMIN 不加条件；VIEWER 用 e.org_id = :orgId
WHERE e.org_id IN (SELECT descendant_id FROM org_closure WHERE ancestor_id = :orgId)
-- 审计：ADMIN 全部；非 ADMIN 强制 e.org_id IN (...) 且 e.org_id IS NOT NULL
-- 批量/导入审计：org_id = 操作者组织；ADMIN 跨组织批次写 NULL，仅 ADMIN 可见
```
- GORM `Scopes(OrgScope(ctx))` 注入；详情先按范围查，命中 200；未命中但记录存在 → 403；不存在 → 404。
- 组织闭包缓存 Redis 5 分钟，组织变更后失效；缓存不可用回源 MySQL。
- 参数库为全局字典，不套 `OrgScope`（需求 §4 明确的例外）。

### 5.4 请求 IP
- `PDM_TRUSTED_PROXIES` 为 CIDR 列表，**默认空**；仅当 `RemoteAddr` 命中列表才读取 `X-Real-IP`/`X-Forwarded-For` 单值；否则一律用 `RemoteAddr`。
- nginx `proxy_set_header X-Forwarded-For $remote_addr;`（覆盖，不追加），`X-Real-IP $remote_addr`；审计与登录限流共用结果。
- 登录限流：Redis 计数 5 次/分钟/IP，超限 429 `TOO_MANY_REQUESTS`。

## 6. 时序 / 告警 / 健康度 / AI 方案（P0-A 只留契约）

- **TSDB 接口**：Go `TSDB` 定义 `Write(ctx, []Sample) error`、`Query(ctx, Query) (Series, error)`；P0-A 仅接口与 mock，P0-B 接 MySQL 分区实现，P2 可接 ClickHouse。
- **时序表（P0-B）**：`telemetry_raw` 按 `RANGE COLUMNS(ts)` 月分区，PK `(equipment_id,point_id,ts)`，保留 90 天；批量 ≤1000 点/次；坏质量位、超量程、乱序 >5s 剔除。
- **告警（P0-B）**：消费 `thresholds` 四级配置；判定周期 30s；去重键「设备+测点+参数+类型+等级+日期」；连续 20 点恒值 → `FLAT_VALUES`；超时无数据 → 离线。
- **健康度（P1）**：初始 100，按告警扣分（故障 -30、隐患 -15、特别严重 -20、严重 -15、一般 -10、轻微 -3）；等级 健康≥90、亚健康≥70、故障≥60、严重故障<60；同键同日只扣一次。P0-A `healthStatus` 只读占位。
- **AI（P1）**：机理 adapter 先给结论，无结论禁止调 LLM；LLM 失败降级规则建议并标 `degraded=true`；安全校验命中绝对化/带电描述即降级。P0-A 仅 `/health`。
- **SSO/组织（P2）**：`SSOProvider`/`OrgProvider` 接口，P0-A mock；真实联调只替换 adapter，token 校验与数据范围逻辑不变。

## 7. 部署拓扑

### 7.1 拓扑
```text
宿主机 :30030 ──> frontend(nginx:1.27) ──/api/──> backend(:8080)
                                                ├─ mysql:8.0（内网，无宿主端口）
                                                ├─ redis:7（内网，无宿主端口）
                                                └─ ai(:8090，P0-A 仅 health)
migrate（一次性）──> mysql
```
- `deploy/docker-compose.yml` 服务：`mysql`、`redis`、`migrate`、`backend`、`ai`、`frontend`；卷 `mysql-data`、`redis-data`、`import-data`。
- 对外仅 `30030`；`8080`、`8090` 绑定 `127.0.0.1` 供验收/运维，mysql/redis 不映射宿主端口。
- 启动顺序：mysql/redis healthy → migrate 成功 → backend healthy → frontend；`restart: unless-stopped`；各服务设 `mem_limit/cpus/pids_limit`。
- nginx：`/api/` 反代 backend，`/` SPA fallback；`client_max_body_size 60m`；导入/导出 `proxy_read_timeout 120s`；XFF 覆盖。
- 发布：PR 到 `main`，通过后打 tag `p0a`；部署走 LoopForge Docker 工作区，不使用实体机 SSH 明文；文档不得把未执行的部署写成已完成。

### 7.2 凭据与配置
- compose 对 `PDM_DB_ROOT_PASSWORD/PDM_DB_PASSWORD/PDM_REDIS_PASSWORD/PDM_JWT_SECRET/PDM_SEED_PASSWORD` 一律 `${VAR:?必须显式设置}`，禁止 `:-` 回落；`.env.example` 中这些键为空值，只给 `openssl rand -hex 32` 生成说明；`.env` 被 gitignore。
- 验收/CI 通过 shell `export` 注入；缺任一变量 `docker compose config` 即失败。`PDM_ENV=prod` 时后端拒绝 SQLite 与占位/短密钥。
- `PDM_SSO_MODE=mock`、`PDM_IMPORT_DIR=/app/data/imports`、`PDM_TRUSTED_PROXIES=172.16.0.0/12`（仅 compose 内网 nginx 网段；默认空）由 compose 显式设置。

## 8. 性能 / 安全 / 可观测

### 8.1 性能
设备列表 1 万行 p95 <300ms；导入 1 万行 <60s；导出 5 万行 <30s；分页 `size≤200`；常用过滤列均有索引；组织闭包/菜单 Redis 缓存；导入按行流式计数，超 10001 行立即中止。

### 8.2 安全
bcrypt(cost 12)；JWT + Redis 拒绝名单 fail-closed；RBAC + SQL 数据范围双重校验；参数写仅 ADMIN；GORM 参数化；请求体大小与字段白名单；上传 zip-slip/magic bytes/大小限制；引用检查事务加锁；审计只追加；日志脱敏（不记密码/token/Authorization）；审计 IP 只信受信代理；启动拒绝默认凭据。

### 8.3 可观测与质量门禁
slog JSON 字段 `ts,level,msg,requestId,actorId,method,path,status,latencyMs,ip`；`/api/v1/health` 检查 DB/Redis 并返回组件状态；审计页提供业务追溯；P0-A 不承诺 Prometheus 指标（P2 补）。
`scripts/ci.sh` 缺 go/node 必须非 0；A-01/A-02 是权威门禁；AI 门禁为干净系统 Python 的 `unittest`；每个节点 `git add` 提交自己的改动，`test-report.md` 跟踪且报告 SHA 为真实 `HEAD`。

## 9. 风险与限制

| # | 风险/限制 | 处置 |
|---|---|---|
| 1 | 组织闭包与能源平台模型不一致（P2 才真联调） | adapter + mock；闭包表独立；P2 只换同步源 |
| 2 | 22MB 原型图/大文件进入构建上下文 | `.dockerignore` 排除 `docs/` 大图与 `data/`；镜像只拷源码 |
| 3 | xlsx 解析内存与恶意 zip | excelize 流式读取；第 10001 行中止；50MB/图片上限；zip-slip、magic bytes、重复文件校验 |
| 4 | 设备字段与原型冲突 | 以 requirement DR-01 四组字段为准；UI 仅调展示顺序 |
| 5 | 软删与唯一键冲突 | 设备编号全局唯一含软删；点/传感器用生成列唯一索引；恢复前校验 |
| 6 | 导入幂等并发 | `batch_no` 唯一 + 行锁 + 状态机 + 单事务；重复 commit 返回已存结果 |
| 7 | 默认凭据导致接管 | 全部凭据必填 + 启动强校验 + `.env` 不入库 + A-18；轮换在 P0-B runbook |
| 8 | AI 越界拖垮门禁 | P0-A 仅 `/health`、惰性 import、stdlib 测试；P1 再合入并加鉴权 |
| 9 | 前端 mock 与后端漂移 | 集成测试连真实后端；mock 仅组件单测；A-23 |
| 10 | 审计 IP 伪造 / Redis 故障放行 | CIDR 白名单 + nginx 覆盖 XFF + fail-closed；A-22/A-25 |
| 11 | 真实 SSO/组织/时序/AI 均未实现 | 接口占位 + mock；P2/P1 替换 adapter；文档不宣称已完成 |
| 12 | 单后端实例，导出/导入同步执行 | P0-A 接受；P0-B 引入队列/对象存储；导出限 5 万行 |
| 13 | 无用户管理/密码重置/多因素 | P0-A 仅种子账号；P2 接平台身份源 |
| 14 | 审计未做 WORM/外部归档 | 应用层只追加；P2 接平台日志审计；保留策略待定 |
| 15 | 仅本机 HTTP，TLS 在 P2 | 生产入口由平台网关终止 TLS；P0-A 不暴露公网 |
| 16 | 无自动备份 | P0-A 不承诺；runbook 仅手工 `mysqldump`，备份脚本顺延 P0-B（OPEN-10） |
