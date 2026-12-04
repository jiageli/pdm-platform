#!/usr/bin/env bash
# 健康检查：scripts/healthcheck.sh [url]
set -eu

URL="${1:-http://127.0.0.1:30030/api/v1/health}"
TRIES="${PDM_HEALTH_TRIES:-10}"
SLEEP="${PDM_HEALTH_SLEEP:-2}"

for i in $(seq 1 "$TRIES"); do
  if command -v curl >/dev/null 2>&1; then
    if curl -sf -m 5 "$URL" >/dev/null 2>&1; then
      echo "healthcheck: UP ($URL)"
      exit 0
    fi
  else
    if python3 - "$URL" <<'PY'
import sys, urllib.request
try:
    urllib.request.urlopen(sys.argv[1], timeout=5).read(1)
except Exception:
    raise SystemExit(1)
PY
    then
      echo "healthcheck: UP ($URL)"
      exit 0
    fi
  fi
  echo "healthcheck: 第 $i/$TRIES 次未通过，${SLEEP}s 后重试"
  sleep "$SLEEP"
done

echo "healthcheck: FAILED ($URL)" >&2
exit 1
