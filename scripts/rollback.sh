#!/usr/bin/env bash
# P2 automatic/manual rollback. Records from/to tag + digest, time and reason.
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"
COMPOSE_FILE="deploy/docker-compose.yml"
TO_TAG=""; FROM_TAG=""; REASON="manual"
while [ $# -gt 0 ]; do
  case "$1" in
    --to-tag) TO_TAG="$2"; shift 2 ;;
    --from-tag) FROM_TAG="$2"; shift 2 ;;
    --reason) REASON="$2"; shift 2 ;;
    *) echo "rollback: unknown arg $1" >&2; exit 2 ;;
  esac
done
[ -n "$TO_TAG" ] || { echo "rollback: --to-tag required" >&2; exit 2; }
COMPOSE=""
if docker compose version >/dev/null 2>&1; then COMPOSE="docker compose"
elif command -v docker-compose >/dev/null 2>&1; then COMPOSE="docker-compose"; fi
[ -n "$COMPOSE" ] || { echo "rollback: docker compose unavailable" >&2; exit 2; }
LOG="artifacts/p2/d11-rollback.log"
mkdir -p artifacts/p2
exec > >(tee -a "$LOG") 2>&1
BACKEND_IMAGE="${PDM_BACKEND_IMAGE:-pdm-backend}"
FROM_DIGEST=$(docker image inspect --format '{{.Id}}' "$BACKEND_IMAGE:${FROM_TAG:-current}" 2>/dev/null || echo unknown)
TO_DIGEST=$(docker image inspect --format '{{.Id}}' "$BACKEND_IMAGE:$TO_TAG" 2>/dev/null || echo unknown)
echo "rollback: start $(date -u +%Y-%m-%dT%H:%M:%SZ) from=${FROM_TAG:-current}($FROM_DIGEST) to=$TO_TAG($TO_DIGEST) reason=$REASON"
docker tag "$BACKEND_IMAGE:$TO_TAG" "$BACKEND_IMAGE:current"
PDM_IMAGE_TAG="$TO_TAG" $COMPOSE -f "$COMPOSE_FILE" up -d --no-build backend frontend
HEALTHY=0
for i in $(seq 1 40); do
  HTTP=$(curl -s -o /dev/null -w '%{http_code}' -m 5 "http://127.0.0.1:${PDM_FRONTEND_PORT:-30030}/api/v1/health" || true)
  if [ "$HTTP" = "200" ]; then HEALTHY=1; break; fi
  sleep 3
done
cat > artifacts/p2/deploy-state.json <<JSON
{"tag":"$TO_TAG","imageDigest":"sha256:$(echo "$TO_DIGEST" | sed 's/^sha256://')","rolledBackAt":"$(date -u +%Y-%m-%dT%H:%M:%SZ)","fromTag":"${FROM_TAG:-current}","fromDigest":"$FROM_DIGEST","reason":"$REASON"}
JSON
echo "rollback: done to=$TO_TAG healthy=$HEALTHY http=${HTTP:-000} reason=$REASON"
[ "$HEALTHY" = 1 ] && echo 0 > artifacts/p2/d11.exit || echo 1 > artifacts/p2/d11.exit
[ "$HEALTHY" = 1 ] || exit 1
