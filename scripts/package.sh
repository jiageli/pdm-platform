#!/usr/bin/env bash
# 打交付包：只含源码与文档。绝不把凭据/数据库/运行态产物/大二进制打进包，且必须含规格与验收文档。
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
  'backend/artifacts/*' 'backend/artifacts' '*/artifacts/*'
  '*.db' '*.sqlite' '*.sqlite3' '*.db-journal'
  '*token*.txt' '*.pem' '*.key' '*.crt'
  'deploy/.env' 'deploy/*.env' '*/.env' '*.env.local'
  '*.pid' '*.log' '*.zip'
)
TARGETS=(README.md AGENTS.md delivery.yaml .gitignore docs backend frontend ai scripts deploy)
for f in requirement.md design.md openapi.yaml test-report.md review.md delivery.md; do
  [ -e "$f" ] && TARGETS+=("$f")
done
if command -v zip >/dev/null 2>&1; then
  zip -qr "$OUT" "${TARGETS[@]}" -x "${EXCLUDES[@]}"
else
  echo "package: 无 zip 命令，改用 tar.gz" >&2
  OUT="dist/pdm-platform-${SHA}.tar.gz"
  tar -czf "$OUT" --exclude=node_modules --exclude=.venv --exclude=__pycache__ --exclude='*.pyc' \
    --exclude=dist --exclude=logs --exclude=.run --exclude=bin --exclude=data --exclude=artifacts \
    --exclude='*.db' --exclude='*.sqlite' --exclude='*token*.txt' --exclude='*.pem' --exclude='*.key' \
    --exclude=deploy/.env --exclude='*.env' --exclude='*.pid' --exclude='*.log' "${TARGETS[@]}"
fi
if [ "${OUT##*.}" = "zip" ]; then
  LIST=$(unzip -l "$OUT" 2>/dev/null || true)
  if printf '%s\n' "$LIST" | grep -qE '(\.env$|\.env\.local$|\.db$|\.sqlite3?$|token.*\.txt$|\.pem$|\.key$|/artifacts/|__pycache__|node_modules)'; then
    echo "package: FAIL —— 包内含凭据/数据库/运行态产物，已中止" >&2
    printf '%s\n' "$LIST" | grep -E '(\.env$|\.db$|token.*\.txt$|/artifacts/)' | head -5 >&2
    rm -f "$OUT"; exit 1
  fi
  for need in openapi.yaml requirement.md design.md; do
    printf '%s\n' "$LIST" | grep -qE " ${need}$" || { echo "package: FAIL —— 包内缺少 $need" >&2; rm -f "$OUT"; exit 1; }
  done
fi
[ -s "$OUT" ] || { echo "package: 产物为空" >&2; exit 1; }
echo "package: $OUT ($(du -h "$OUT" | cut -f1))"
