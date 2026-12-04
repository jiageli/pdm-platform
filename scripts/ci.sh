#!/usr/bin/env bash
# PDM CI 门禁。缺 go / node 必须非 0 退出（requirement §5.9、design §8.3）。
set -eu
ROOT=$(git rev-parse --show-toplevel 2>/dev/null || pwd)
cd "$ROOT"
echo "== 1/4 契约校验 =="
python3 scripts/contract.py check
echo "== 2/4 Go 构建 =="
if ! command -v go >/dev/null 2>&1; then echo "FAIL: 环境缺少 go，CI 不得判定通过" >&2; exit 1; fi
(cd backend && go build ./... && go vet ./...)
echo "go ok: $(go version)"
echo "== 3/4 前端语法 =="
if ! command -v node >/dev/null 2>&1; then echo "FAIL: 环境缺少 node，CI 不得判定通过" >&2; exit 1; fi
for f in frontend/src/*.js frontend/scripts/*.mjs; do [ -e "$f" ] && node --check "$f"; done
echo "node ok: $(node -v)"
echo "== 4/4 Python 语法 + 脚本语法 =="
python3 -m py_compile ai/app/main.py scripts/contract.py
for s in scripts/*.sh; do bash -n "$s"; done
echo "CI_OK"
