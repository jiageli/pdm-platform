#!/usr/bin/env bash
# PDM CI 门禁：契约 + 各语言最小可编译/可校验。全部离线可跑。
set -eu

ROOT=$(git rev-parse --show-toplevel 2>/dev/null || pwd)
cd "$ROOT"

echo "== 1/4 契约校验 =="
python3 scripts/contract.py check

echo "== 2/4 Go 构建 =="
if command -v go >/dev/null 2>&1; then
  (cd backend && go build ./... && go vet ./... )
  echo "go ok: $(go version)"
else
  echo "SKIP: 无 go"
fi

echo "== 3/4 前端语法 =="
if command -v node >/dev/null 2>&1; then
  for f in frontend/src/*.js; do node --check "$f"; done
  echo "node ok: $(node -v)"
else
  echo "SKIP: 无 node"
fi

echo "== 4/4 Python 语法 + 脚本 shellcheck =="
python3 -m py_compile ai/app/main.py scripts/contract.py
for s in scripts/*.sh; do bash -n "$s"; done
echo "CI_OK"
