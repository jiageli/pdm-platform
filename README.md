# pdm-platform

设备预测性维护平台（PDM）——面向电泵/旋转设备的 1Hz 时序接入、在线监测、阈值告警、健康度评估、AI 诊断与问答，最终作为子应用集成进能源平台。

## 仓库角色

本仓库是 LoopForge 的**交付仓库**：由 `pdm-standard-delivery` SOP 驱动，Agent 只在 `loopforge/*` 工作分支作业，**不直接推 main、不合并**。

## 目录

| 目录 | 内容 |
|---|---|
| `docs/` | 需求（含 4 个阶段文档）、架构、运维手册 |
| `backend/` | Go 1.23 后端（Kratos 规划中，当前为可编译骨架） |
| `frontend/` | Svelte 前端（当前为可校验骨架） |
| `ai/` | Python FastAPI AI 服务（诊断/问答） |
| `scripts/` | 契约校验、CI、发布、部署、打包 |
| `deploy/` | docker compose、nginx、环境变量样例 |

## 契约

`delivery.yaml` 是本仓库的**唯一契约源**。任何改动后必须：

```bash
python3 scripts/contract.py check   # 期望输出 CONTRACT_OK
bash scripts/ci.sh                  # 期望输出 CI_OK
```

## 阶段

| 阶段 | 主题 | 文档 |
|---|---|---|
| P0-A | 基座与主数据 | `docs/requirement/phases/P0-A-foundation.md` |
| P0-B | 时序接入与告警 | `docs/requirement/phases/P0-B-telemetry-alarm.md` |
| P1 | 业务闭环与 AI | `docs/requirement/phases/P1-closed-loop-ai.md` |
| P2 | 平台集成与上线 | `docs/requirement/phases/P2-integration-release.md` |

## 部署（本机实机验证 2026-12-07）

> 以下步骤在 `36.137.99.178` 实机跑通，对外统一入口 **http://36.137.99.178:30022**。

### 1. 前置条件

- Docker 28.x；宿主内存 ≥ 8 GiB（D-07 2000×1Hz×30min 压测峰值约 3.3 GiB）
- 基座镜像（构建用）：

| 用途 | 镜像 |
| --- | --- |
| 后端构建 | `golang:1.26.11-alpine` |
| AI 运行时 | `python:3.11-slim` |
| 前端构建 | `node:22-bookworm-slim` |
| 前端运行时 | `nginx:1.27-alpine` |
| 数据 | `mysql:8.4` / `redis:7` |

镜像站限流（如 `docker.xuanyuan.me` 返回 403「免费节点当前繁忙」）时，换源后打本地标签：

```bash
docker pull docker.m.daocloud.io/library/python:3.11-slim
docker tag docker.m.daocloud.io/library/python:3.11-slim python:3.11-slim
# golang / node / nginx 同理
```

### 2. 准备环境变量

```bash
cp deploy/.env.example deploy/.env && chmod 600 deploy/.env
```

compose 用 `${VAR:?}` 强制的 **8 个必填项**：

```
PDM_DB_ROOT_PASSWORD
PDM_DB_PASSWORD
PDM_REDIS_PASSWORD
PDM_JWT_SECRET
PDM_SEED_PASSWORD
PDM_PLATFORM_TOKEN
PDM_PLATFORM_STREAM_TOKEN
PDM_PLATFORM_SIGNING_SECRET
```

其它要点：

- `PDM_MODEL_MODE` 只能是 **`stub`** 或 **`remote`**（写成 `mock` 会让 migrate 直接失败）
- `PDM_ENV=dev` 时允许 mock SSO/平台；`prod` 下缺失 Redis/DB/JWT 会拒绝启动
- AI 真实模型（完整 `chat/completions` 端点，不要拼接路径）：

```
PDM_LLM_BASE_URL=http://<host>:30005/v1/chat/completions
PDM_LLM_API_KEY=<key>
PDM_LLM_MODEL=DeepSeek-V4.1-Flash-1017
PDM_LLM_FALLBACK_BASE_URL=...
PDM_LLM_FALLBACK_API_KEY=...
PDM_LLM_FALLBACK_MODEL=Qwen/Qwen3.8-27B
PDM_LLM_TIMEOUT_SECONDS=15
PDM_LLM_MAX_RETRIES=1
```

- 对外端口：`PDM_FRONTEND_PORT=30022`；后端只绑本机 `127.0.0.1:${PDM_BACKEND_PORT}`

### 3. 网络子网（重要）

compose 默认子网 `172.31.240.0/24`。宿主已有其它网络时可能冲突（报 `invalid pool request: Pool overlaps`），改成空闲网段即可，本机用 `172.40.240.0/24`：

```bash
sed -i 's/172\.31\.240\./172.40.240./g' deploy/docker-compose.yml
```

### 4. 构建与启动（使用独立项目名）

宿主若存在其它 `deploy` 项目，`deploy_mysql-data` 等卷会被复用导致认证失败。务必用独立项目名：

```bash
docker compose -p pdmp2 -f deploy/docker-compose.yml --env-file deploy/.env build
docker compose -p pdmp2 -f deploy/docker-compose.yml --env-file deploy/.env up -d
```

启动顺序：`mysql/redis` 健康 → `migrate`（自动建表 + 种子，含 6 篇知识文档）→ `backend` → `ai` → `frontend`。

### 5. 验证

```bash
curl -s http://127.0.0.1:30022/api/v1/health          # {"status":"UP","phase":"P2"}
curl -s http://127.0.0.1:30022/api/v1/version         # {"version":"0.3.0-p2"}
# 登录（种子密码见 .env 的 PDM_SEED_PASSWORD）
curl -s -X POST http://127.0.0.1:30022/api/v1/auth/login \
  -H 'Content-Type: application/json' -d '{"username":"admin","password":"<PDM_SEED_PASSWORD>"}'
```

### 6. 灌数与限流注意

nginx 对 `/api/` 有 **60 r/m** 限流，批量导入/压测请**直连后端** `http://127.0.0.1:${PDM_BACKEND_PORT}`（本机 18081），或走设备 Token 的遥测通道。

### 7. 本机实际端口

| 服务 | 容器 | 端口 |
| --- | --- | --- |
| 前端/nginx（对外） | `pdm-frontend` | `30022:80` |
| 后端 API | `pdm-backend` | `127.0.0.1:18081:8080` |
| AI 服务 | `pdm-ai` | `127.0.0.1:18090:8090` |
| MySQL / Redis | `pdm-mysql` / `pdm-redis` | 仅内网 |

