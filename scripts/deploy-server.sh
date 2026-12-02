#!/usr/bin/env bash
# 部署到服务器。默认只做配置校验（dry-run），PDM_DEPLOY=1 才真正拉起。
set -eu

ROOT=$(git rev-parse --show-toplevel 2>/dev/null || pwd)
cd "$ROOT"

COMPOSE=deploy/docker-compose.yml
[ -f "$COMPOSE" ] || { echo "deploy-server: 缺少 $COMPOSE" >&2; exit 1; }
[ -f deploy/.env ] || echo "deploy-server: 提醒 deploy/.env 不存在，将使用 .env.example 的默认值"

if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
  echo "deploy-server: docker compose 可用，校验配置"
  docker compose -f "$COMPOSE" config >/dev/null && echo "compose config ok"
else
  echo "deploy-server: 当前环境无 docker，跳过 compose 校验（dry-run）"
fi

if [ "${PDM_DEPLOY:-0}" != "1" ]; then
  echo "deploy-server: dry-run 完成（设置 PDM_DEPLOY=1 才会真正 up -d）"
  exit 0
fi

docker compose -f "$COMPOSE" up -d --build
bash scripts/healthcheck.sh "http://127.0.0.1:8080/api/v1/health"
echo "deploy-server: 部署完成"
