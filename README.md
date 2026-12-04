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

## 本地起服务（规划）

```bash
cp deploy/.env.example deploy/.env
docker compose -f deploy/docker-compose.yml up -d
curl -sf http://127.0.0.1:30030/api/v1/health   # 经 nginx 对外入口，期望 {"status":"UP"}
```
