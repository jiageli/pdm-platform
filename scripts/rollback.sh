#!/usr/bin/env bash
# P2 rollback: restore backend/frontend/ai images from a previous tagged
# release, wait for health, and record from/to tag+digest, time and reason.
set -euo pipefail
export DOCKER_HOST="${DOCKER_HOST:-unix:///var/run/docker.sock}"
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"
COMPOSE_FILE="deploy/docker-compose.yml"
STATE="artifacts/p2/deploy-state.json"
LOG="artifacts/p2/d11-rollback.log"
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
mkdir -p artifacts/p2
rm -f artifacts/p2/d11.exit
exec > >(tee -a "$LOG") 2>&1

BACKEND_IMAGE="${PDM_BACKEND_IMAGE:-pdm-backend}"
FRONTEND_IMAGE="${PDM_FRONTEND_IMAGE:-pdm-frontend}"
AI_IMAGE="${PDM_AI_IMAGE:-pdm-ai}"
digest_of() {
  local img="$1" repo id digest
  repo=$(docker image inspect --format '{{json .RepoDigests}}' "$img" 2>/dev/null | jq -r '.[0] // empty' 2>/dev/null || true)
  id=$(docker image inspect --format '{{.Id}}' "$img" 2>/dev/null || true)
  if [ -n "$repo" ]; then digest="${repo##*@}"; else digest="$id"; fi
  echo "$digest"
}
FROM_DIGEST=$(digest_of "$BACKEND_IMAGE:${FROM_TAG:-current}")
TO_DIGEST=$(digest_of "$BACKEND_IMAGE:$TO_TAG")
FRONTEND_TO=$(digest_of "$FRONTEND_IMAGE:$TO_TAG")
AI_TO=$(digest_of "$AI_IMAGE:$TO_TAG")
if ! echo "$TO_DIGEST" | grep -Eq '^sha256:[0-9a-f]{64}$'; then
  echo "rollback: target digest is not a 64-hex sha256: ${TO_DIGEST:-empty}" >&2
  echo 1 > artifacts/p2/d11.exit; exit 1
fi
case "$TO_DIGEST" in
  "sha256:$(printf '0%.0s' {1..64})") echo "rollback: all-zero digest forbidden" >&2; echo 1 > artifacts/p2/d11.exit; exit 1 ;;
esac
echo "rollback: start $(date -u +%Y-%m-%dT%H:%M:%SZ) from=${FROM_TAG:-current}($FROM_DIGEST) to=$TO_TAG($TO_DIGEST) reason=$REASON"
echo "rollback: images frontend=$FRONTEND_TO ai=$AI_TO"

docker tag "$BACKEND_IMAGE:$TO_TAG" "$BACKEND_IMAGE:current"
docker tag "$FRONTEND_IMAGE:$TO_TAG" "$FRONTEND_IMAGE:current"
docker tag "$AI_IMAGE:$TO_TAG" "$AI_IMAGE:current"
PDM_IMAGE_TAG="$TO_TAG" PDM_IMAGE_DIGEST="$TO_DIGEST" $COMPOSE -f "$COMPOSE_FILE" up -d --no-build

healthy() {
  local ids id state out
  ids=$($COMPOSE -f "$COMPOSE_FILE" ps -q 2>/dev/null || true)
  out=""
  for id in $ids; do
    name=$(docker inspect --format '{{.Name}}' "$id" 2>/dev/null || echo unknown)
    case "$name" in *pdm-migrate*) continue ;; esac
    state=$(docker inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' "$id" 2>/dev/null || echo unknown)
    out="$out$name=$state;"
  done
  echo "$out" | grep -q 'backend.*=healthy' && echo "$out" | grep -q 'frontend.*=healthy' \
    && echo "$out" | grep -q 'mysql.*=healthy' && echo "$out" | grep -q 'redis.*=healthy' \
    && ! echo "$out" | grep -qE '=unhealthy|=starting|=restarting'
}
HEALTHY=0; HTTP="000"
for _ in $(seq 1 60); do
  HTTP=$(curl -s -o /tmp/pdm_rollback_health.json -w '%{http_code}' -m 5 "http://127.0.0.1:${PDM_FRONTEND_PORT:-30030}/api/v1/health" || true)
  if [ "$HTTP" = "200" ] && healthy; then HEALTHY=1; break; fi
  sleep 4
done
cat > "$STATE" <<JSON
{"tag":"$TO_TAG","imageDigest":"$TO_DIGEST","digestKind":"local-config","imageId":"$TO_DIGEST",
 "images":{"backend":{"tag":"$TO_TAG","digest":"$TO_DIGEST"},"frontend":{"tag":"$TO_TAG","digest":"$FRONTEND_TO"},"ai":{"tag":"$TO_TAG","digest":"$AI_TO"}},
 "rolledBackAt":"$(date -u +%Y-%m-%dT%H:%M:%SZ)","fromTag":"${FROM_TAG:-current}","fromDigest":"$FROM_DIGEST","reason":"$REASON"}
JSON
echo "rollback: done $(date -u +%Y-%m-%dT%H:%M:%SZ) to=$TO_TAG healthy=$HEALTHY http=${HTTP:-000} reason=$REASON"
if [ "$HEALTHY" = 1 ]; then echo 0 > artifacts/p2/d11.exit; else echo 1 > artifacts/p2/d11.exit; exit 1; fi
