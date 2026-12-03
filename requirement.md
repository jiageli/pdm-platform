# P0-A 基座与主数据 — 需求规格
> 阶段：P0-A｜标签：`pdm`、`p0-a`｜工作项：issue-1796189500909013895｜来源：本地（无外部 ID）
> 上游原文：`docs/requirement/phases/P0-A-foundation.md`、`docs/requirement/overview.md`、`delivery.yaml`。
> 本版为评审 REJECT 后的返工基线：§5.9 与 A-18～A-25 固化「无默认凭据、AI 收回 /health、参数库 ADMIN 写、更新校验、可信代理 IP、前端真实后端集成、提交可追溯」。
## 1. 目标与成功标准
交付可启动、可登录、可维护设备主数据、可审计的最小闭环，为 P0-B 时序与告警提供数据基础。

1. 5 个角色可登录；设备列表按组织闭包过滤；越权访问返回 401/403。
2. 设备新增、编辑、软删、恢复可用；编号全局唯一且禁止修改；健康状态只读。
3. 参数库、传感器、测点、四级阈值可维护；被引用对象删除返回 409 `REFERENCED`。
4. zip 模板导入分「校验/提交」两阶段，逐行报告；同一 `batchNo` 重复提交幂等。
5. 所有写操作可在审计页查到 action、前后值、操作人、IP、`requestId`。
6. 干净 checkout 上 `docker compose -f deploy/docker-compose.yml up -d` 后，经 `:30030` 访问 `/api/v1/health` 返回 200 `UP`；启动前必须显式注入全部凭据，仓库内不存在可用默认口令/密钥。
7. 交付代码、迁移、OpenAPI、部署文件与可复现验收报告；PR 到 `main`，通过后打 tag `p0a`。
## 2. 非目标（本阶段明确不做）
时序接入与 1Hz 存储、告警引擎、健康度计算、AI 诊断/问答/RAG（AI-02/AI-03）、真实 SSO 联调、知识库、工单、能源平台大屏推送、多租户计费、自动备份。
P0-A 的 `ai/` 只保留 `GET /health` 与空的 `PDM_LLM_*` 配置占位；不实现任何诊断/问答路由与依赖。
## 3. 编号覆盖（本阶段口径）
| 编号 | 本阶段要求 | 程度 |
|---|---|---|
| DR-01 | 设备四组字段；`code` 全局唯一且禁改；`healthStatus` 只读 | 完整 |
| DR-02 | 测点字段；传感器唯一绑定；采样频率校验（缺省允许，见 OPEN-03） | 完整 |
| DR-03 / DR-03-AC | 预警/报警/严重/停机四级；上下限、方向、持续点数、顺序校验 | 完整 |
| DR-04-01～08 | 唯一性、引用禁删、软删 180 天、审计、乐观锁、批量 200、导入复用校验、批次幂等 | 完整 |
| IMP-01 / IMP-02 | zip（xlsx+images）、两阶段、逐行报告、幂等 | 完整 |
| FR-31 / FR-31-01 | 参数库 CRUD、引用数、关联模型（create/update 可维护） | 完整 |
| FR-32 / FR-32-01 | 传感器 CRUD、参数多选、关联设备数、禁删 | 完整 |
| FR-33 | 已配置传感器数、参数总数、型号数统计 | 完整 |
| UR-03 | 5 角色、组织闭包、数据范围 SQL | 补齐并实现 |
| 5.4 | SSO/组织/菜单仅 adapter + mock 占位，不真联调 | 仅占位 |
| NFR-02 | 鉴权、审计、结构化日志、健康检查、可信代理 IP | 部分 |
| BR-01～BR-06 | 编号唯一禁改、软删 180 天、引用禁删、乐观锁、审计不可改、导入复用校验 | 完整 |
| AI-02/AI-03 | **非目标**；`ai/` 仅 `/health`，`import fastapi` 惰性且不进入测试收集路径 | 不做 |
## 4. 角色与数据范围
| 角色码 | 名称 | 数据范围 | P0-A 权限 |
|---|---|---|---|
| `ADMIN` | 管理员 | 全部组织 | 全部读写、恢复、审计、导入导出、参数库写 |
| `DEVICE_MANAGER` | 设备管理员 | 本组织及下级闭包 | 设备/传感器/测点/阈值 CRUD、导入导出、审计只读；参数库只读 |
| `OPERATOR` | 运行人员 | 本组织及下级闭包 | 主数据只读、统计只读；参数库只读 |
| `MAINTAINER` | 检修人员 | 本组织及下级闭包 | 主数据只读、统计只读；参数库只读 |
| `VIEWER` | 访客 | 仅本组织（不含下级） | 只读；任何写操作 403；参数库只读 |

组织闭包以 `org_closure(ancestor_id,descendant_id,depth)` 维护；所有列表/详情/统计/导出先过数据范围 SQL，再执行业务查询。
详情越权返回 403（不返回 404，避免用状态码探测数据存在性）。
**参数库例外**：参数为全局共享字典，无 `org_id`；读对所有登录角色开放，写（含关联模型）仅 `ADMIN`。参数审计仅 `ADMIN` 可见；非 ADMIN 审计查询强制 `org_id IN closure`，不再包含 `org_id IS NULL`。
## 5. 功能规约
### 5.1 设备（DR-01、DR-04）
- 四组字段：① 基本 `code,name,type,model,manufacturer,commissionDate`；② 归属 `orgId,location,line`；③ 运行 `ratedPowerKw,ratedSpeedRpm,ratedVoltageV,ratedCurrentA`；④ 管理 `status,healthStatus,tags,remark`。
- `code` 必填，`^[A-Z0-9][A-Z0-9-]{2,63}$`，全局唯一（含软删）；创建后任何修改请求携带不同 `code` → 400 `CODE_IMMUTABLE`。
- `healthStatus` 枚举 `HEALTHY/SUB_HEALTHY/FAULT/SEVERE_FAULT`，创建默认 `HEALTHY`；请求体**出现即** 400 `READ_ONLY_FIELD`（含显式 `null`），P1 由健康度服务写入。
- `type`：`PUMP/MOTOR/COMPRESSOR/FAN/OTHER`；`status`：`RUNNING/STOPPED/MAINTENANCE/RETIRED`。
- 数值约束 create/update 共用：`ratedPowerKw/ratedVoltageV/ratedCurrentA ≥ 0`，`ratedSpeedRpm` 为非负整数；`tags` ≤20 个、每个 ≤32 字符；`remark ≤512`；`commissionDate` 为 `YYYY-MM-DD`。PUT 缺 `version` → 400；旧 version → 409 `VERSION_CONFLICT`。
- 软删写 `deleted_at` 并从所有查询隐藏；180 天内可恢复，超期由每日 03:00 清理任务物理删除；恢复仅限未清理记录且组织在范围内；软删不递增 `version`，恢复使用删除前 `version`。
- 更新/恢复必须携带当前 `version`；`UPDATE ... WHERE id=? AND version=?` 影响 0 行且记录存在 → 409 `VERSION_CONFLICT`，成功后 `version+1`。
- 批量新增最多 200 条、单事务全有或全无；超过 200 → 400 `BATCH_TOO_LARGE`；DEVICE_MANAGER 只能提交本组织闭包内条目。
- 导出 CSV：`text/csv; charset=utf-8`，首字节 UTF-8 BOM（`EF BB BF`），列头中文，数据行数等于当前可见范围，最多 50000 行；表头与每行均以 `\n` 结尾。
- 删除被有效测点或传感器引用 → 409 `REFERENCED`，`details.references` 列出引用对象；引用检查与软删在同一事务并对设备行加锁。
### 5.2 参数库（FR-31、FR-31-01）
- 全局字典字段：`paramCode`（全局唯一）、`name`、`unit`、`valueType(FLOAT/INT/BOOL)`、`rangeMin/rangeMax`、`precision(0-6)`、`description`、`relatedModels[]`。
- create/update 接受 `relatedModels[{modelCode,modelName}]`（≤50），与 `parameter_models` 同事务替换并写审计；详情/列表返回 `referenceCount` 与 `relatedModels[]`。
- 写接口（POST/PUT/DELETE）仅 `ADMIN`；其他 4 个角色 → 403 `FORBIDDEN`，前端隐藏写按钮。读/引用明细对所有角色开放。
- 删除前统计引用：`points.param_code`、`sensor_params.param_code`、`parameter_models`；引用数 >0 → 409 `REFERENCED`。
### 5.3 传感器（FR-32、FR-32-01）
- 字段：`sensorSn`（全局唯一）、`type`、`manufacturer`、`model`、`equipmentId`（可空）、`paramCodes[]`（至少 1 个且必须存在）、`installPosition`、`status`。
- 一个传感器最多绑定一个有效测点（`points.sensor_id` 唯一）；一个测点必须且只能有一个传感器；传感器与测点必须属于同一设备。
- **PUT 校验**：`paramCodes` 若出现必须 1～20 个，`[]` → 400 `VALIDATION_FAILED`；`equipmentId` 变更须在范围内且不破坏同设备约束；before 快照必须含参数列表。
- `equipmentCount` 为派生值：已绑定设备为 1，未绑定为 0（见 OPEN-02）。
- 被有效测点引用 → 409 `REFERENCED`；删除前需先解绑/删除测点。
### 5.4 测点（DR-02）
- 字段：`pointCode`（同一设备内唯一）、`name`、`equipmentId`、`sensorId`、`paramCode`、`unit`、`speedHz`（可空）、`status`。
- `pointCode` 非空且匹配 `^[A-Za-z0-9_.-]{1,64}$`；**PUT 传空串或非法格式 → 400**，不得落库。
- `speedHz` 存在时必须在 `0.1～1000`；缺省允许入库，返回 `diagnosisEligible=false`，P1 诊断剔除、仅做趋势展示（遵循 overview 的明确决策）。
- 参数必须存在于参数库；传感器必须未绑定其他有效测点且设备一致。
- 删除测点在同一事务内软删其全部阈值；审计记录包含被删阈值快照。
### 5.5 四级阈值（DR-03、DR-03-AC）
- 级别固定 `WARNING/ALARM/CRITICAL/STOP`（预警/报警/严重/停机），每个测点提交时必须恰好 4 级。
- 字段：`direction(HIGH/LOW/BOTH)`、`op(GT/GE/LT/LE/OUTSIDE/INSIDE)`、`value`、`valueHigh`、`durationPoints(1-60)`、`enabled`。
- 顺序校验：HIGH 方向 `warning < alarm < critical < stop`；LOW 方向 `warning > alarm > critical > stop`；BOTH 两侧同规则且低侧值 < 高侧值。违反 → 400 `VALIDATION_FAILED`，`details.field` 精确到冲突级别。
- 更新携带 `version`，冲突 → 409 `VERSION_CONFLICT`；审计 action=`THRESHOLD_UPDATE`，before/after 为四级完整快照。
- P0-B 直接消费该四级配置，不在 P0-A 计算告警。
### 5.6 导入（IMP-01、IMP-02）
- 模板 zip 内固定 `equipments.xlsx`，可选 `images/`（jpg/png，按设备编号命名）；必填列含「设备编号、设备名称、设备类型、所属组织」。
- 限制：zip ≤50MB、数据行 ≤10000、单图 ≤2MB、图片总量 ≤20MB；校验 magic bytes、zip-slip、重复文件；超限 → 400 `IMPORT_LIMIT_EXCEEDED`。行数上限必须在流式读取到第 10001 行时立即中止，不得先全量 `GetRows`。
- `validate` 只解析和校验，不写业务表；缺「设备编号」列 → 400 `IMPORT_HEADER_MISSING`，`details` 含 `sheet,rowNo,field`。
- 返回逐行报告 `{batchNo,status,totalRows,validRows,invalidRows,rows[{rowNo,sheet,field,value,errorCode,message}]}`；批次与报告落库，Redis 缓存 24h。
- `commit` 仅当 `invalidRows=0`；单事务插入，`status=COMMITTED` 后同 `batchNo` 再提交返回 200 且 `inserted=0,idempotent=true`，不重复入库；有错误 → 400 `IMPORT_HAS_ERRORS`。
- 导入校验复用设备创建规则；已存在编号按行报 `DUPLICATED`（默认只新增不更新，见 OPEN-04）；批次 `org_id` 取操作者组织，ADMIN 跨组织批次写 NULL 且审计仅 ADMIN 可见。
- 验收夹具固定为 `backend/testdata/import/missing-code.zip`（缺「设备编号」列）与 `backend/testdata/import/valid.zip`（1 行合法数据 + 1 张图片）。
### 5.7 登录、组织、菜单、凭据（UR-03、5.4、NFR-02）
- 本地登录 `POST /auth/login` 返回 JWT（`sub,orgId,roles,jti,exp`，有效期 8h），`logout` 将 `jti` 写入 Redis 拒绝名单至过期；Redis 不可用时 `IsRevoked` **fail-closed**：业务接口 503 `DEPENDENCY_UNAVAILABLE`，不得放行已登出 token。
- 密码 bcrypt 存储；种子账号密码只从 `PDM_SEED_PASSWORD` 注入（≥12 字符），不写入仓库。
- **凭据硬约束**：`PDM_JWT_SECRET` 无默认值，所有环境必须显式注入且长度 ≥32；空值/短值/`change-me*`/`demo*`/`replace-me*` 启动即失败（`PDM_ENV=prod` 额外拒绝 SQLite）。`PDM_DB_ROOT_PASSWORD/PDM_DB_PASSWORD/PDM_REDIS_PASSWORD/PDM_SEED_PASSWORD` 同样必须显式注入；`deploy/.env.example` 只留空值占位，compose 使用 `${VAR:?必须显式设置}`，不写任何 `:-默认值`。
- SSO adapter 默认 `PDM_SSO_MODE=mock`：`GET /auth/sso/authorize` 返回 mock 授权地址与 `mode=mock`；P2 替换真实 adapter，不改调用方。
- 组织树、菜单接口按数据范围与角色过滤；菜单项带 `permission` 码。P0-A 菜单不下发 `orgs` 项（无 `/orgs` 前端路由），组织树仅供电设备表单下拉；开发种子账号 `admin/mgr-a/mgr-b/operator/maint/viewer`。
### 5.8 审计与统计（DR-04-04、FR-33、NFR-02）
- 所有写操作（含批量、导入提交、阈值更新、恢复、清理、参数关联模型）在同事务写 `audit_logs`；字段：`actorId,actorName,action,targetType,targetId,before,after,ip,requestId,createdAt,orgId`；审计无更新/删除 API。
- **IP 只信受信代理**：仅当 `RemoteAddr` 命中 `PDM_TRUSTED_PROXIES`（CIDR 列表，默认空=不信任）时才解析 `X-Forwarded-For`；nginx 用 `proxy_set_header X-Forwarded-For $remote_addr` 覆盖而非追加。审计与登录限流共用该 IP。
- 审计查询：ADMIN 全部；DEVICE_MANAGER 本组织闭包且 `org_id IS NOT NULL`；参数事件仅 ADMIN。按 action/targetType/targetId/actor/时间过滤，分页；`targetId` 为普通字符串（导入批次为 32 位 hex）。
- `GET /stats/overview` 返回当前数据范围内 `configuredSensors`（已绑定测点的传感器数）、`modelTotal`（去重型号数）与全局 `parameterTotal`。
- 结构化 JSON 日志、`X-Request-ID` 透传、`/api/v1/health` 检查 DB 与 Redis；组件异常返回 503 `DOWN`。
### 5.9 部署、AI 与质量门禁（返工硬约束）
- `ai/` 仅保留 `GET /health`，删除 AI-02/AI-03 路由、service/llm/rag/mechanism/safety/schemas 与对应测试；`import fastapi` 只允许在 app 工厂函数内惰性执行，模块导入与 `python3 -m unittest discover -s tests` 不得依赖 fastapi/httpx/pytest。
- AI 健康响应只含 `status/service/phase/model_configured`，不得宣称 diagnosis/qa/rag 能力；`PDM_LLM_*` 全空仍可启动。
- 前端集成测试必须连真实后端（`PDM_E2E_BASE_URL`），不得启动 `frontend/scripts/mock-api.mjs` 并把 mock 当集成证据；mock/组件级 fetch stub 仅用于 UI 单测，不得内置与 `backend/internal/store/seed.go` 不同的组织闭包或种子数据。
- `scripts/ci.sh` 缺 go/node 时必须非 0 退出（不得打印 SKIP 后仍 `CI_OK`）；`npm ci` 锁文件必须提交。
- 每个实现节点在 `p0a-foundation-master-data-1` 上 `git add` 并提交自己的改动；`test-report.md` 纳入版本跟踪，报告引用的 SHA 必须是真实包含交付文件的 `HEAD`；禁止用 gitignored `.venv`、未跟踪报告或 `sys.path` hack 作为 PASS 证据。
- compose 健康命令与文档统一走 `:30030`；不把未实际执行的部署写成已完成。
## 6. 数据与 API 增量
新增表（迁移编号见 `design.md`）：`org_nodes`、`org_closure`、`users`、`roles`、`user_roles`、`equipments`、`parameters`、`parameter_models`、`sensors`、`sensor_params`、`points`、`thresholds`、`equipment_import_batches`、`audit_logs`；本阶段不建时序/告警表。`parameters` 无 `org_id`；`equipment_import_batches` 与 `audit_logs` 含 `org_id`。

统一约定：ID 为十进制字符串；时间为 RFC3339 UTC；分页 `{items,total,page,size}`，默认 `page=1,size=20`，`size≤200`；错误体 `{code,message,requestId,details?}`；鉴权 `Authorization: Bearer <JWT>`。

| 组 | 方法与路径（`openapi.yaml` 为唯一契约） |
|---|---|
| 健康 | `GET /api/v1/health` |
| 登录 | `POST /api/v1/auth/login`；`POST /api/v1/auth/logout`；`GET /api/v1/auth/me`；`GET /api/v1/auth/sso/authorize` |
| 组织菜单 | `GET /api/v1/orgs/tree`；`GET /api/v1/menus`（不含 orgs 项） |
| 设备 | `GET/POST /api/v1/equipments`；`POST /api/v1/equipments/batch`；`GET/PUT/DELETE /api/v1/equipments/{id}`；`POST /api/v1/equipments/{id}/restore` |
| 导入导出 | `GET /api/v1/equipments/export`；`GET /api/v1/equipments/import/template`；`POST /api/v1/equipments/import/validate`；`POST /api/v1/equipments/import/commit`；`GET /api/v1/equipments/import/{batchNo}` |
| 参数 | `GET/POST /api/v1/parameters`；`GET/PUT/DELETE /api/v1/parameters/{id}`；`GET /api/v1/parameters/{id}/references` |
| 传感器 | `GET/POST /api/v1/sensors`；`GET/PUT/DELETE /api/v1/sensors/{id}` |
| 测点 | `GET/POST /api/v1/points`；`GET/PUT/DELETE /api/v1/points/{id}` |
| 阈值 | `GET/PUT /api/v1/points/{pointId}/thresholds` |
| 审计 | `GET /api/v1/audits`；`GET /api/v1/audits/{id}` |
| 统计 | `GET /api/v1/stats/overview` |

错误码：`UNAUTHORIZED(401)`、`INVALID_CREDENTIALS(401)`、`FORBIDDEN(403)`、`NOT_FOUND(404)`、`VALIDATION_FAILED(400)`、`READ_ONLY_FIELD(400)`、`CODE_IMMUTABLE(400)`、`BATCH_TOO_LARGE(400)`、`IMPORT_HEADER_MISSING(400)`、`IMPORT_HAS_ERRORS(400)`、`IMPORT_LIMIT_EXCEEDED(400)`、`EXPORT_LIMIT_EXCEEDED(400)`、`DUPLICATED(409)`、`VERSION_CONFLICT(409)`、`REFERENCED(409)`、`TOO_MANY_REQUESTS(429)`、`DEPENDENCY_UNAVAILABLE(503)`、`INTERNAL(500)`。
## 7. 未决策项（OPEN，已给默认值，禁止实现节点自行猜测）
| 编号 | 开放问题 | 默认值（本阶段按此实现） |
|---|---|---|
| OPEN-01 | 组织模型与能源平台差异 | mock 组织树至少两级（含 orgId=1/2）+ `org_closure`；真实同步 P2，接口走 adapter |
| OPEN-02 | 传感器「关联设备数」语义 | 传感器最多绑定 1 台设备，`equipmentCount∈{0,1}`；P0-B 如需多设备再迁移 |
| OPEN-03 | 测点 `speedHz` 是否必填 | 选填；存在时 0.1～1000；缺失允许入库但 `diagnosisEligible=false` |
| OPEN-04 | 导入是否按编号更新 | 默认只新增；已存在编号按行报 `DUPLICATED`；更新模式 P1 再议 |
| OPEN-05 | 批量/导入失败粒度 | 批次级全有或全无；逐行报告仅用于定位，不部分提交 |
| OPEN-06 | 软删清理时间与审计 | 每日 03:00 清理 >180 天且无引用记录，系统 actor 写 `EQUIPMENT_PURGE` |
| OPEN-07 | 导出上限与审计 | 单次 ≤50000 行；导出读操作不写审计（仅写结构化访问日志） |
| OPEN-08 | 健康检查对 Redis 的依赖 | DB 或 Redis 任一 DOWN → 503 `DOWN`；业务鉴权在 Redis 故障时 fail-closed |
| OPEN-09 | 参数库归属与写权限 | 已决：全局字典、仅 ADMIN 写；不新增 `parameters.org_id` |
| OPEN-10 | 备份/恢复与 TLS | P0-A 不交付自动备份，runbook 仅给 `mysqldump` 手工命令；TLS 由 P2 平台网关终止 |
## 8. 风险与依赖
| # | 风险 | 缓解 |
|---|---|---|
| 1 | 组织闭包与平台组织模型不一致 | adapter + mock；闭包表独立，P2 只换同步源 |
| 2 | 原型图/大文件进入镜像 | `.dockerignore` 排除；导入目录挂卷，不进镜像 |
| 3 | xlsx 解析与 zip 安全 | Go `excelize`；流式行计数；50MB/1 万行/图片上限；zip-slip 与 magic bytes 校验 |
| 4 | 设备字段与原型冲突 | 以本文 DR-01 四组字段为准；UI 评审只调整展示顺序 |
| 5 | 软删 180 天与唯一键冲突 | 设备编号全局唯一含软删；恢复前校验，禁止编号复用 |
| 6 | 并发提交/导入重复 | 唯一索引兜底 + 行锁 + 批次状态机 + 事务 |
| 7 | 默认凭据导致横向接管 | compose 必填变量 + 启动强校验 + `.env` 不入仓库 + A-18 负向验收 |
| 8 | AI P1 实现反向拖垮 P0-A 门禁 | AI 收回 `/health`；测试零第三方依赖；A-19 干净环境验收 |
| 9 | 前端 mock 与后端闭包漂移 | 集成测试连真实后端；mock 仅组件单测；A-23 |
| 10 | 审计 IP 伪造 / Redis 故障放行 | 受信代理 CIDR + nginx 覆盖 XFF；denylist fail-closed；A-22/A-25 |
## 9. 本阶段验收矩阵
前置：在仓库根、全新数据卷上执行；`BASE=http://127.0.0.1:30030`；`jq`、`go`、`npm`、`docker` 可用；证据落 `artifacts/p0a/`，报告必须记录命令、退出码与真实 `HEAD`。先显式注入凭据（不得写入仓库）：

```bash
export PDM_DB_ROOT_PASSWORD=$(openssl rand -hex 16) PDM_DB_PASSWORD=$(openssl rand -hex 16)
export PDM_REDIS_PASSWORD=$(openssl rand -hex 16) PDM_JWT_SECRET=$(openssl rand -hex 32) PDM_SEED_PASSWORD=$(openssl rand -hex 16)
BASE=http://127.0.0.1:30030
jget(){ python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))[sys.argv[2]])' "$1" "$2"; }
login(){ curl -s -X POST "$BASE/api/v1/auth/login" -H 'Content-Type: application/json' -d "{\"username\":\"$1\",\"password\":\"$PDM_SEED_PASSWORD\"}" -o /tmp/login.json; jget /tmp/login.json token; }
ADMIN_TOKEN=$(login admin); VIEWER_TOKEN=$(login viewer); MGR_A_TOKEN=$(login mgr-a); OP_TOKEN=$(login operator)
AUTH="Authorization: Bearer $ADMIN_TOKEN"
mk_equip(){ curl -s -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"code\":\"$1\",\"name\":\"$1\",\"type\":\"PUMP\",\"orgId\":\"${2:-1}\"}" -o /tmp/eq.json; jget /tmp/eq.json id; }
mk_param(){ curl -s -X POST "$BASE/api/v1/parameters" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"paramCode\":\"$1\",\"name\":\"$1\",\"unit\":\"mm/s\",\"valueType\":\"FLOAT\"}" -o /tmp/param.json; jget /tmp/param.json paramCode; }
mk_sensor(){ curl -s -X POST "$BASE/api/v1/sensors" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"sensorSn\":\"$1\",\"type\":\"VIBRATION\",\"equipmentId\":\"$2\",\"paramCodes\":[\"$3\"]}" -o /tmp/sensor.json; jget /tmp/sensor.json id; }
mk_point(){ curl -s -X POST "$BASE/api/v1/points" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$2\",\"pointCode\":\"$1\",\"name\":\"$1\",\"sensorId\":\"$3\",\"paramCode\":\"$4\"}" -o /tmp/point.json; jget /tmp/point.json id; }
```

| ID | 命令或请求 | 预期 | 证据 |
|---|---|---|---|
| A-01 | `cd backend && go vet ./... && go test ./... -count=1` | exit 0 | `a01.log` 退出码 |
| A-02 | `cd frontend && npm ci && npm run build && npm test -- --run` | exit 0 | `a02.log` 退出码 |
| A-03 | `docker compose -f deploy/docker-compose.yml up -d && curl -fsS $BASE/api/v1/health` | HTTP 200，`status=UP`，DB/Redis 均 UP；未注入凭据时 compose 必须失败 | `a03.json` + `docker compose ps` |
| A-04 | `curl -s -o /dev/null -w '%{http_code}' $BASE/api/v1/equipments` | `401` | `a04.http` |
| A-05 | `curl -s -o /dev/null -w '%{http_code}' -X POST $BASE/api/v1/equipments -H "Authorization: Bearer $VIEWER_TOKEN" -H 'Content-Type: application/json' -d '{"code":"V-1","name":"v","type":"PUMP","orgId":"2"}'` | `403`（VIEWER 本组织也不可写） | `a05.http` |
| A-06 | `EQ_B=$(mk_equip B-EQ 3); curl -s -o /dev/null -w '%{http_code}' $BASE/api/v1/equipments/$EQ_B -H "Authorization: Bearer $MGR_A_TOKEN"` | `403`（mgr-a 属 org2，org3 不在闭包） | `a06.http` |
| A-07 | `curl -s -w '\n%{http_code}' -X POST $BASE/api/v1/equipments -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"PUMP-2026-0001","name":"泵1","type":"PUMP","orgId":"1"}'; curl -s -w '\n%{http_code}' -X POST $BASE/api/v1/equipments -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"PUMP-2026-0001","name":"泵1","type":"PUMP","orgId":"1"}'` | 第一次 `201`；第二次 `409` 且 `.code="DUPLICATED"` | `a07.txt` |
| A-08 | `EQ=$(mk_equip A08-EQ); curl -s -w '\n%{http_code}' -X PUT $BASE/api/v1/equipments/$EQ -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"CHANGED","name":"A08-EQ","type":"PUMP","version":1}'` | `400`（或 409）且 `.code="CODE_IMMUTABLE"` | `a08.txt` |
| A-09 | `EQ=$(mk_equip A09-EQ); curl -s -X PUT $BASE/api/v1/equipments/$EQ -H "$AUTH" -H 'Content-Type: application/json' -d '{"name":"A09-v2","type":"PUMP","version":1}'; curl -s -w '\n%{http_code}' -X PUT $BASE/api/v1/equipments/$EQ -H "$AUTH" -H 'Content-Type: application/json' -d '{"name":"A09-v2","type":"PUMP","version":1}'` | 第一次 `200`；第二次 `409` 且 `.code="VERSION_CONFLICT"` | `a09.txt` |
| A-10 | `EQ=$(mk_equip A10-EQ); P=$(mk_param A10_P); S=$(mk_sensor A10-S $EQ $P); PT=$(mk_point A10-PT $EQ $S $P); curl -s -w '\n%{http_code}' -X DELETE $BASE/api/v1/equipments/$EQ -H "$AUTH"` | `409` 且 `.code="REFERENCED"`、`details.references` 含测点 | `a10.txt` |
| A-11 | `EQ=$(mk_equip A11-EQ); curl -s -o /dev/null -w '%{http_code}' -X DELETE $BASE/api/v1/equipments/$EQ -H "$AUTH"; curl -s -o /dev/null -w '%{http_code}' $BASE/api/v1/equipments/$EQ -H "$AUTH"; curl -s -w '\n%{http_code}' -X POST $BASE/api/v1/equipments/$EQ/restore -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1}'` | DELETE `204`；GET `404`；restore `200` 且详情恢复 | `a11.txt` |
| A-12 | `EQ=$(mk_equip A12-EQ); P=$(mk_param A12_P); S=$(mk_sensor A12-S $EQ $P); PT=$(mk_point A12-PT $EQ $S $P); curl -s -w '\n%{http_code}' -X PUT $BASE/api/v1/points/$PT/thresholds -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"levels":[{"level":"WARNING","direction":"HIGH","op":"GT","value":80,"durationPoints":1},{"level":"ALARM","direction":"HIGH","op":"GT","value":70,"durationPoints":1},{"level":"CRITICAL","direction":"HIGH","op":"GT","value":90,"durationPoints":1},{"level":"STOP","direction":"HIGH","op":"GT","value":95,"durationPoints":1}]}'` | `400` 且 `.code="VALIDATION_FAILED"`、`details.field` 指向冲突级别 | `a12.txt` |
| A-13 | `curl -s -w '\n%{http_code}' -X POST $BASE/api/v1/equipments/import/validate -H "$AUTH" -F file=@backend/testdata/import/missing-code.zip` | `400` 且 `.code="IMPORT_HEADER_MISSING"`、`details` 含 `rowNo/field="设备编号"` | `a13.txt` |
| A-14 | `BATCH=$(curl -s -X POST $BASE/api/v1/equipments/import/validate -H "$AUTH" -F file=@backend/testdata/import/valid.zip -o /tmp/imp.json; jget /tmp/imp.json batchNo); curl -s -w '\n%{http_code}' -X POST $BASE/api/v1/equipments/import/commit -H "$AUTH" -H 'Content-Type: application/json' -d "{\"batchNo\":\"$BATCH\"}"; curl -s -w '\n%{http_code}' -X POST $BASE/api/v1/equipments/import/commit -H "$AUTH" -H 'Content-Type: application/json' -d "{\"batchNo\":\"$BATCH\"}"` | 第一次 `200 inserted=N`；第二次 `200 inserted=0,idempotent=true`；`SELECT COUNT(*)` 不变 | `a14.txt` + SQL 输出 |
| A-15 | `curl -s -D a15.headers -o a15.csv "$BASE/api/v1/equipments/export?format=csv" -H "Authorization: Bearer $MGR_A_TOKEN"; od -An -tx1 -N3 a15.csv; wc -l a15.csv` | 状态 `200`；BOM `ef bb bf`；`wc -l = 可见设备数+1` | `a15.csv`、`a15.headers` |
| A-16 | `curl -s -X PUT $BASE/api/v1/points/$PT/thresholds -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"levels":[{"level":"WARNING","direction":"HIGH","op":"GT","value":70,"durationPoints":1},{"level":"ALARM","direction":"HIGH","op":"GT","value":80,"durationPoints":1},{"level":"CRITICAL","direction":"HIGH","op":"GT","value":90,"durationPoints":1},{"level":"STOP","direction":"HIGH","op":"GT","value":95,"durationPoints":1}]}' -o /tmp/th.json; for A in EQUIPMENT_DELETE THRESHOLD_UPDATE EQUIPMENT_IMPORT_COMMIT; do curl -s "$BASE/api/v1/audits?action=$A" -H "$AUTH" -o /tmp/a16.json; python3 -c "import json;d=json.load(open('/tmp/a16.json'))['items'][0];assert d['requestId'] and d['ip'] and 'before' in d and 'after' in d"; done` | 在 A-11 删除、本行合法阈值更新、A-14 导入后，三个 action 均存在；`before/after/ip/requestId` 非空 | `a16.jsonl` |
| A-17 | `cd frontend && npm test -- --run`；并手工验证未登录访问受保护路由、VIEWER 点击新增/删除、403 提示 | 401 跳 `/login?redirect=...`；403 出「无权限」提示；无权按钮不渲染 | `a17.log` + 截图 |
| A-18 | `! grep -RInE 'change-me\|changeme\|demo' deploy/; grep -E '^PDM_(DB_ROOT_PASSWORD\|DB_PASSWORD\|REDIS_PASSWORD\|JWT_SECRET\|SEED_PASSWORD)=' deploy/.env.example \| grep -v '=$'; env -u PDM_JWT_SECRET -u PDM_SEED_PASSWORD -u PDM_DB_PASSWORD -u PDM_DB_ROOT_PASSWORD -u PDM_REDIS_PASSWORD docker compose -f deploy/docker-compose.yml config; cd backend && go build -o /tmp/pdm-server ./cmd/server && ! PDM_ENV=prod PDM_DB_DRIVER=sqlite PDM_SQLITE_PATH=/tmp/a18.db PDM_JWT_SECRET=short PDM_SEED_PASSWORD=longenough /tmp/pdm-server 2>/tmp/a18.err; grep -q PDM_JWT_SECRET /tmp/a18.err` | 无明文默认；示例密钥为空；compose 无变量时非 0 且提示必填；短密钥启动非 0 | `a18.log` |
| A-19 | `cd ai && PYTHONNOUSERSITE=1 python3 -m unittest discover -s tests -v && PYTHONNOUSERSITE=1 python3 -c "from app.main import health_payload; assert health_payload()['status']=='UP'"; ! grep -RInE 'diagnose\|/qa\|/rag\|AI-02\|AI-03' ai/app ai/tests; test ! -e ai/tests/__init__.py || test ! -s ai/tests/__init__.py` | 干净系统 Python 下测试 exit 0；无第三方 import；无诊断/问答路由；测试包初始化无 sys.path hack | `a19.log` |
| A-20 | `PID=$(curl -s -X POST $BASE/api/v1/parameters -H "$AUTH" -H 'Content-Type: application/json' -d '{"paramCode":"A20_P","name":"p","unit":"mm/s","valueType":"FLOAT"}' -o /tmp/p20.json; jget /tmp/p20.json id); curl -s -o /dev/null -w '%{http_code}' -X PUT $BASE/api/v1/parameters/$PID -H "Authorization: Bearer $MGR_A_TOKEN" -H 'Content-Type: application/json' -d '{"version":1,"name":"mgr"}'; curl -s -o /dev/null -w '%{http_code}' -X POST $BASE/api/v1/parameters -H "Authorization: Bearer $OP_TOKEN" -H 'Content-Type: application/json' -d '{"paramCode":"A20_OP","name":"p","unit":"u","valueType":"FLOAT"}'` | 两个写请求均 `403`；ADMIN 同请求 `200/201` | `a20.http` |
| A-21 | `EQ=$(mk_equip A21-EQ); P=$(mk_param A21_P); S=$(mk_sensor A21-S $EQ $P); PT=$(mk_point A21-PT $EQ $S $P); curl -s -w ' %{http_code}\n' -X PUT $BASE/api/v1/sensors/$S -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"paramCodes":[]}'; curl -s -w ' %{http_code}\n' -X PUT $BASE/api/v1/points/$PT -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"pointCode":""}'; curl -s -w ' %{http_code}\n' -X PUT $BASE/api/v1/equipments/$EQ -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"ratedVoltageV":-5}'; curl -s -w ' %{http_code}\n' -X POST $BASE/api/v1/equipments -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"A21-H","name":"h","type":"PUMP","orgId":"1","healthStatus":null}'` | 4 个请求全部 `400`，分别带 `paramCodes/pointCode/ratedVoltageV/healthStatus` 字段；无脏数据落库 | `a21.txt` |
| A-22 | `curl -s -X POST $BASE/api/v1/equipments -H "$AUTH" -H 'Content-Type: application/json' -H 'X-Forwarded-For: 203.0.113.9' -d '{"code":"A22-EQ","name":"x","type":"PUMP","orgId":"1"}' -o /dev/null; curl -s "$BASE/api/v1/audits?action=EQUIPMENT_CREATE&size=1" -H "$AUTH" \| python3 -c "import json,sys; ip=json.load(sys.stdin)['items'][0]['ip']; assert ip!='203.0.113.9', ip"; curl -s -X POST http://127.0.0.1:8080/api/v1/equipments -H "$AUTH" -H 'Content-Type: application/json' -H 'X-Forwarded-For: 203.0.113.10' -d '{"code":"A22-DIRECT","name":"x","type":"PUMP","orgId":"1"}' -o /dev/null; curl -s "http://127.0.0.1:8080/api/v1/audits?action=EQUIPMENT_CREATE&size=1" -H "$AUTH" \| python3 -c "import json,sys; ip=json.load(sys.stdin)['items'][0]['ip']; assert ip!='203.0.113.10', ip"` | 经 nginx 伪造 XFF 无效，审计 `ip=127.0.0.1`；直连 backend 伪造 XFF 亦不生效（记录 RemoteAddr） | `a22.json` |
| A-23 | `cd frontend && PDM_E2E_BASE_URL=$BASE PDM_SEED_PASSWORD=$PDM_SEED_PASSWORD npm test -- --run` | 真实后端 E2E 执行且通过（登录→列表→跨组织 403）；未设置 `PDM_E2E_BASE_URL` 时该用例 skip；`grep -R mock-api frontend/src/test` 无输出 | `a23.log` |
| A-24 | `git ls-files --error-unmatch test-report.md >/dev/null; test -z "$(git status --porcelain)"; SHA=$(git rev-parse HEAD); for f in requirement.md design.md delivery.yaml openapi.yaml test-report.md; do git cat-file -e "$SHA:$f" || exit 1; done; grep -q "$SHA" test-report.md` | 报告已跟踪；工作区干净；报告 SHA=HEAD 且该 commit 树包含四份文档与报告 | `a24.log` |
| A-25 | `docker compose -f deploy/docker-compose.yml stop redis; curl -s -w '\n%{http_code}' $BASE/api/v1/equipments -H "$AUTH"; docker compose -f deploy/docker-compose.yml start redis` | Redis 故障期间业务接口 `503` 且 `.code="DEPENDENCY_UNAVAILABLE"`（fail-closed），恢复后 200 | `a25.txt` |
