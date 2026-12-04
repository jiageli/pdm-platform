#!/usr/bin/env bash
# 部署脚本。默认 dry-run；PDM_DEPLOY=1 才真正拉起。健康检查统一经 :30030 对外入口。
set -eu
ROOT=$(git rev-parse --show-toplevel 2>/dev/null || pwd)
cd "$ROOT"
COMPOSE=deploy/docker-compose.yml
[ -f "$COMPOSE" ] || { echo "deploy-server: 缺少 $COMPOSE" >&2; exit 1; }
[ -f deploy/.env ] || echo "deploy-server: 提醒 deploy/.env 不存在"
COMPOSE_CMD=""
if command -v docker >/dev/null 2>&1; then
  if docker compose version >/dev/null 2>&1; then COMPOSE_CMD="docker compose"
  elif command -v docker-compose >/dev/null 2>&1; then COMPOSE_CMD="docker-compose"; fi
fi
if [ -n "$COMPOSE_CMD" ]; then
  echo "deploy-server: 使用 $COMPOSE_CMD 校验配置"
  $COMPOSE_CMD -f "$COMPOSE" config >/dev/null && echo "compose config ok"
else
  echo "deploy-server: 当前环境无 compose，跳过配置校验（dry-run）"
fi
if [ "${PDM_DEPLOY:-0}" != "1" ]; then
  echo "deploy-server: dry-run 完成（PDM_DEPLOY=1 才真正 up -d）"
  exit 0
fi
$COMPOSE_CMD -f "$COMPOSE" up -d --build
bash scripts/healthcheck.sh "http://127.0.0.1:30030/api/v1/health"
echo "deploy-server: 部署完成（健康检查经 :30030）"
