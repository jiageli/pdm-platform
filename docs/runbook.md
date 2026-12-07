# PDM 运维手册（P2）

> 唯一入口：容器内 nginx `:80`，项目管理端口 `:30030`；本环境宿主 `30030`
> 被占用时只用 `PDM_FRONTEND_PORT=30022` 覆盖宿主端口，项目内端口定义不变。
> 健康检查统一 `/api/v1/health`，证据目录 `artifacts/p2/`。

## 1. 启停

```bash
cp deploy/.env.example deploy/.env        # 填 DB/Redis/platform/JWT/seed
set -a; . deploy/.env; set +a
docker compose -f deploy/docker-compose.yml build
docker compose -f deploy/docker-compose.yml up -d
docker compose -f deploy/docker-compose.yml ps
bash scripts/healthcheck.sh "http://127.0.0.1:${PDM_FRONTEND_PORT:-30030}/api/v1/health"
```

停止：`docker compose -f deploy/docker-compose.yml stop`；销毁（保留卷）：
`docker compose -f deploy/docker-compose.yml down`。不要删除 `mysql-data`/`redis-data`
卷，除非已完成备份。

## 2. 健康与拨测

```bash
curl -fsS "http://127.0.0.1:${PDM_FRONTEND_PORT:-30030}/api/v1/health" | jq .
curl -fsS "http://127.0.0.1:${PDM_FRONTEND_PORT:-30030}/api/v1/version" | jq .
```

`status=UP` 只由 db/redis/timeseries 决定；`sso/platform/model` 为信息项，
mock/stub 不会拖垮主站。拨测建议 cron 每分钟一次，连续 3 次非 200 告警。
Prometheus `/metrics` 仅内网；新指标见 design §9（`pdm_audit_write_failures_total`、
`pdm_alarm_outbox_pending`、`pdm_model_circuit_state` 等）。

## 3. 备份（D-08）

```bash
PDM_DB_ROOT_PASSWORD=... PDM_MYSQL_CONTAINER=pdm-mysql \
PDM_BASE_URL=http://127.0.0.1:30022 PDM_EVIDENCE_DIR=artifacts/p2 \
bash scripts/backup.sh --out artifacts/p2/backup
gzip -t artifacts/p2/backup/pdm-*.sql.gz
(cd artifacts/p2/backup && sha256sum -c SHA256SUMS)
jq . artifacts/p2/backup/manifest.json
```

产物固定为 `dump.sql.gz` + `SHA256SUMS` + `manifest.json`（版本、镜像 digest、表行数）。

## 4. 恢复演练（D-09）

```bash
PDM_DB_ROOT_PASSWORD=... PDM_MYSQL_CONTAINER=pdm-mysql \
PDM_BASE_URL=http://127.0.0.1:30022 PDM_EVIDENCE_DIR=artifacts/p2 \
bash scripts/restore.sh \
  --dump "$(ls artifacts/p2/backup/pdm-*.sql.gz | tail -1)" \
  --target "pdm_restore_$(date +%s)"
```

脚本先建临时库、导入、逐表比对 `telemetry_raw/equipments/users/audit_logs` 等
行数，校验源 API 健康后删除临时库。任一步失败非 0，禁止切换生产库。

## 5. 部署（D-10）与回滚（D-11）

```bash
PDM_FRONTEND_PORT=30022 bash scripts/deploy.sh --tag "p2-$(date -u +%Y%m%d%H%M%S)"
cat artifacts/p2/d10-deploy.txt
jq . artifacts/p2/deploy-state.json
```

`deploy.sh` 记录 tag→image digest、等待容器 healthy、抓 `docker compose ps`、
外网 `/api/v1/health` 200，并把 digest 写入 `artifacts/p2/image-digest.txt`。
健康门禁失败会自动调用 `rollback.sh`，`d11-rollback.log` 记录 from/to tag+digest、
时间与原因。手工回滚：

```bash
bash scripts/rollback.sh --to-tag <previous-tag> --reason "manual"
```

验收健康失败注入：`bash scripts/deploy.sh --inject-health-fail`（仅测试环境）。
宿主 `30030` 被占用时只用 `PDM_FRONTEND_PORT=30022`，不要改 compose/nginx 默认。

## 6. 集成运维

```bash
# 平台签名请求（示例，不要回显 secret）
ts=$(date +%s); nonce=$(openssl rand -hex 16); body=''
sig=$(printf '%s.%s' "$ts" "$body" | openssl dgst -sha256 -hmac "$PDM_PLATFORM_SIGNING_SECRET" -r | awk '{print $1}')
curl -fsS -X POST http://127.0.0.1:30030/api/v1/integration/menus/sync \
  -H "X-Platform-Token: $PDM_PLATFORM_TOKEN" -H "X-Platform-Timestamp: $ts" \
  -H "X-Platform-Nonce: $nonce" -H "X-Platform-Signature: $sig"

curl -fsS http://127.0.0.1:30030/api/v1/integration/status -H "Authorization: Bearer $ADMIN_JWT"
curl -fsS http://127.0.0.1:30030/api/v1/integration/alarms/outbox/<batchKey> -H "Authorization: Bearer $ADMIN_JWT"
```

- 重复批次 `duplicate:true`，不要新建 batchKey 重推。
- outbox FAILED 才可 `POST .../retry`；复用 eventId。
- SSE：`GET /api/v1/integration/alarms/stream`，心跳 15s，上限 50 连接。
- 模型熔断：`GET /api/v1/integration/model/status`；`OPEN` 时自动建议暂停，
  冷却后单探恢复；`POST .../probe` 仅 ADMIN。
- `PDM_MOCK_ALLOW` 生产默认 false；mock 端点 404 是预期行为。

## 7. 常见故障

| 现象 | 排查 | 处置 |
|---|---|---|
| 启动失败 `prod ... required` | 缺 PDM_DB_*/REDIS/JWT/SEED/PLATFORM/OIDC 变量 | 补齐 env，禁止用占位值 |
| `/health` DOWN | `components.db/redis/timeseries` | 查容器 healthy、迁移、密码、磁盘 |
| 30030 不通 | `docker compose ps`、nginx 日志 | 检查 `PDM_FRONTEND_PORT`、nginx upstream |
| 同步 422 `ORG_CYCLE` | 平台 payload parent/环 | 修正平台数据，整批未写入 |
| 同步 409 | batchId/externalId 冲突 | 用新 batchId 或核对主数据 |
| 告警积压 | `outboxPending` 指标、outbox 状态 | 平台恢复后 worker 自动退避重试 |
| 模型熔断 | status OPEN、cooldownUntil | 查模型 /health，冷却后探活 |
| 审计 503 `AUDIT_UNAVAILABLE` | DB 写入/磁盘 | 修复 DB；安全动作 fail-closed，禁止绕过 |
| 429 | nginx/后端限流 | 降低频率，禁止关闭限流 |

## 8. D-13 交接演练（非实现者执行）

由 test 节点或其他非实现者按以下顺序执行，并把真实命令/输出/耗时写入
`artifacts/p2/d13-runbook-drill.md`（必须含 `executor:`、时间、每步退出码、PASS）：

1. `docker compose -f deploy/docker-compose.yml ps` 全 healthy；
2. `curl .../api/v1/health` = 200 UP；
3. `bash scripts/backup.sh --out artifacts/p2/backup`，`sha256sum -c` OK；
4. `bash scripts/restore.sh ...`，行数一致、health UP；
5. `bash scripts/deploy.sh --tag p2-drill-<ts>`，外网 200；
6. `docker compose ... stop frontend && ... start frontend`，health 恢复 UP；
7. 记录执行人（非 backend 实现者）、起止时间、镜像 digest。

未执行或执行人即实现者时，D-13 记 UNVERIFIED，不得写成通过。

## 9. Git 传输与镜像

clone/fetch/push 只走内网 `git://172.17.0.1:9418/pdm-platform.git`；GitHub 同步与
PR 由平台外部任务完成。不要直连 GitHub，也不要在节点内向 GitHub push。

## 10. 本机真实栈运行参数（实机验证）

| 项 | 值 |
| --- | --- |
| compose 项目名 | `pdmp2`（避免复用宿主其它 `deploy` 项目的数据卷） |
| 子网 | `172.40.240.0/24`（默认 172.31.240 与宿主 bookrag 网络冲突） |
| 对外入口 | `30022`（nginx） |
| 后端 | `127.0.0.1:18081`（绕过 nginx 60 r/m 限流用于灌数/压测） |
| AI 服务 | `127.0.0.1:18090` |
| 模型 | 主 `DeepSeek-V4.1-Flash-1017`，备 `Qwen/Qwen3.8-27B`，端点 `/v1/chat/completions` |
| 工作区内存 | 沙箱 `memoryMiB=8192`（4 GiB 时 D-07 压测会 OOM） |

### 常见故障

| 现象 | 原因 | 处置 |
| --- | --- | --- |
| `invalid pool request: Pool overlaps` | 子网冲突 | 换空闲网段后重建网络 |
| `Access denied for user 'pdm'` | 复用了别人的 `deploy_mysql-data` 卷 | 用独立项目名 `-p pdmp2` 重建 |
| 镜像拉取 `403 免费节点当前繁忙` | 加速站限流 | 从 `docker.m.daocloud.io` 拉取后本地打标签 |
| `PDM_MODEL_MODE must be stub or remote` | 环境变量取值错误 | 改为 `stub` 或 `remote` |
| 问答返回 `CITATION_OUT_OF_SCOPE` 降级 | AI 侧只回 sourceId，后端按 chunkId 校验 | 已在 `p1_qa.go` 增加 sourceId 兜底映射 |
