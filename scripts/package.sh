#!/usr/bin/env bash
# 打交付包：dist/pdm-platform-<sha>.zip，只含源码与文档，不含 .git / 构建产物。
set -eu

ROOT=$(git rev-parse --show-toplevel 2>/dev/null || pwd)
cd "$ROOT"

mkdir -p dist

SHA=$(git rev-parse --short HEAD 2>/dev/null || echo "nogit")
OUT="dist/pdm-platform-${SHA}.zip"
rm -f "$OUT"

if command -v zip >/dev/null 2>&1; then
  zip -qr "$OUT"     README.md AGENTS.md delivery.yaml .gitignore     docs backend frontend ai scripts deploy     -x '*/node_modules/*' -x '*/.venv/*' -x '*/__pycache__/*' -x 'dist/*'
else
  echo "package: 无 zip 命令，改用 tar.gz" >&2
  OUT="dist/pdm-platform-${SHA}.tar.gz"
  tar -czf "$OUT" README.md AGENTS.md delivery.yaml .gitignore     docs backend frontend ai scripts deploy
fi

[ -s "$OUT" ] || { echo "package: 产物为空" >&2; exit 1; }
echo "package: $OUT ($(du -h "$OUT" | cut -f1))"
