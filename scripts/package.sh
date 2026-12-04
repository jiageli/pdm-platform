#!/usr/bin/env bash
# 打交付包：dist/pdm-platform-<sha>.zip，只含源码与文档。
# 硬性要求：绝不把任何 .env / 凭据 / 运行态产物打进包。
set -eu

ROOT=$(git rev-parse --show-toplevel 2>/dev/null || pwd)
cd "$ROOT"

mkdir -p dist

SHA=$(git rev-parse --short HEAD 2>/dev/null || echo "nogit")
OUT="dist/pdm-platform-${SHA}.zip"
rm -f "$OUT"

EXCLUDES=(
  '*/node_modules/*' '*/.venv/*' '*/__pycache__/*' '*.pyc'
  'dist/*' 'logs/*' '.run/*' 'bin/*' 'data/*'
  'deploy/.env' 'deploy/*.env' '*/.env' '*.env.local'
  '*.pid' '*.log'
)

if command -v zip >/dev/null 2>&1; then
  zip -qr "$OUT" \
    README.md AGENTS.md delivery.yaml .gitignore \
    docs backend frontend ai scripts deploy \
    -x "${EXCLUDES[@]}"
else
  echo "package: 无 zip 命令，改用 tar.gz" >&2
  OUT="dist/pdm-platform-${SHA}.tar.gz"
  tar -czf "$OUT" \
    --exclude=node_modules --exclude=.venv --exclude=__pycache__ --exclude='*.pyc' \
    --exclude=dist --exclude=logs --exclude=.run --exclude=bin --exclude=data \
    --exclude=deploy/.env --exclude='*.env' --exclude='*.pid' --exclude='*.log' \
    README.md AGENTS.md delivery.yaml .gitignore docs backend frontend ai scripts deploy
fi

# 兜底检查：包里不允许出现 .env 或凭据文件
if command -v zip >/dev/null 2>&1 && [ "${OUT##*.}" = "zip" ]; then
  if unzip -l "$OUT" 2>/dev/null | grep -qE '(\.env$|\.env\.local$)'; then
    echo "package: FAIL —— 包内含 .env，已中止" >&2
    rm -f "$OUT"
    exit 1
  fi
fi

[ -s "$OUT" ] || { echo "package: 产物为空" >&2; exit 1; }
echo "package: $OUT ($(du -h "$OUT" | cut -f1))"
