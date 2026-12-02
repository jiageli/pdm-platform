# AGENTS.md — 本仓库的作业规则

## 必须遵守

1. **先读 `delivery.yaml`**，它是契约源；改动前先跑 `python3 scripts/contract.py check`。
2. **只在 `loopforge/*` 工作分支改代码**：不推 `main`、不合并、不改 `main` 保护设置。
3. **每次提交前**：
   - `python3 scripts/contract.py check` 必须输出 `CONTRACT_OK`；
   - `bash scripts/ci.sh` 必须输出 `CI_OK`；
   - 失败就修，不要注释掉校验。
4. **不要伪造产物**：报告里写的文件必须真实存在，测试结论只认退出码。
5. `scripts/` 下的脚本是**门禁**，不要为了让流程变绿而放宽断言。

## 目录约定

- 后端代码在 `backend/`，模块路径 `github.com/jiageli/pdm-platform/backend`；
- 前端在 `frontend/`，构建产物不进仓库；
- AI 服务在 `ai/`，依赖写 `ai/requirements.txt`；
- 部署相关一律进 `deploy/`，敏感值只放 `.env.example` 占位，绝不提交 `.env`。

## 环境

执行沙箱：`pdm-polyglot-docker-v2`（Go 1.23.4 / Node 22.12.0 / Python 3.11 + PyYAML / git / jq / zip）。
