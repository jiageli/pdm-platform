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
# Create the log synchronously before tee starts: the file must exist even if
# an early command fails, and D-11 must never point at a missing artifact.
: > "$LOG"
trap 'rc=$?; if [ "$rc" -ne 0 ]; then echo 1 > artifacts/p2/d11.exit; fi' EXIT
exec > >(tee -a "$LOG") 2>&1

BACKEND_IMAGE="${PDM_BACKEND_IMAGE:-pdm-backend}"
FRONTEND_IMAGE="${PDM_FRONTEND_IMAGE:-pdm-frontend}"
AI_IMAGE="${PDM_AI_IMAGE:-pdm-ai}"
# $1 image ref -> "<digest> <kind> <imageId>". Prefer a registry RepoDigest;
# a locally-built image has none, so record its .Id separately as
# digestKind=local-config instead of disguising .Id as a RepoDigest.
digest_of() {
  local img="$1" repo id kind digest
  repo=$(docker image inspect --format '{{json .RepoDigests}}' "$img" 2>/dev/null | jq -r '.[0] // empty' 2>/dev/null || true)
  id=$(docker image inspect --format '{{.Id}}' "$img" 2>/dev/null || true)
  if [ -n "$repo" ]; then digest="${repo##*@}"; kind="repo-digest"; else digest="$id"; kind="local-config"; fi
  if ! echo "$digest" | grep -Eq '^sha256:[0-9a-f]{64}$'; then
    echo "rollback: invalid digest for $img: ${digest:-empty}" >&2; return 1
  fi
  case "$digest" in
    "sha256:$(printf '0%.0s' {1..64})") echo "rollback: all-zero digest for $img is forbidden" >&2; return 1 ;;
  esac
  echo "$digest $kind $id"
}
FROM_META=$(digest_of "$BACKEND_IMAGE:${FROM_TAG:-current}") || exit 1
TO_META=$(digest_of "$BACKEND_IMAGE:$TO_TAG") || exit 1
FRONTEND_TO=$(digest_of "$FRONTEND_IMAGE:$TO_TAG" | awk '{print $1}') || exit 1
AI_TO=$(digest_of "$AI_IMAGE:$TO_TAG" | awk '{print $1}') || exit 1
FROM_DIGEST=$(echo "$FROM_META" | awk '{print $1}')
TO_DIGEST=$(echo "$TO_META" | awk '{print $1}')
TO_KIND=$(echo "$TO_META" | awk '{print $2}')
TO_ID=$(echo "$TO_META" | awk '{print $3}')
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
HEALTHY=0; HTTP="000"; RUNTIME_DIGEST=""; VERSION=""
for _ in $(seq 1 60); do
  HTTP=$(curl -s -o /tmp/pdm_rollback_health.json -w '%{http_code}' -m 5 "http://127.0.0.1:${PDM_FRONTEND_PORT:-30030}/api/v1/health" || true)
  if [ "$HTTP" = "200" ] && healthy; then
    VERSION=$(curl -sf -m 5 "http://127.0.0.1:${PDM_FRONTEND_PORT:-30030}/api/v1/version" || true)
    RUNTIME_DIGEST=$(echo "$VERSION" | jq -r '.imageDigest // empty' 2>/dev/null || true)
    if [ -n "$RUNTIME_DIGEST" ] && [ "$RUNTIME_DIGEST" = "$TO_DIGEST" ]; then HEALTHY=1; break; fi
    echo "rollback: runtime digest ${RUNTIME_DIGEST:-empty} != target $TO_DIGEST" >&2
  fi
  sleep 4
done
if [ "$HEALTHY" = 1 ]; then
  # Only publish state after the previous tag is genuinely serving. Writing
  # state before the health/digest gate would claim a rollback that failed.
  cat > "$STATE" <<JSON
{"tag":"$TO_TAG","imageDigest":"$TO_DIGEST","digestKind":"$TO_KIND","imageId":"$TO_ID",
 "images":{"backend":{"tag":"$TO_TAG","digest":"$TO_DIGEST","kind":"$TO_KIND","imageId":"$TO_ID"},"frontend":{"tag":"$TO_TAG","digest":"$FRONTEND_TO"},"ai":{"tag":"$TO_TAG","digest":"$AI_TO"}},
 "rolledBackAt":"$(date -u +%Y-%m-%dT%H:%M:%SZ)","fromTag":"${FROM_TAG:-current}","fromDigest":"$FROM_DIGEST","toTag":"$TO_TAG","toDigest":"$TO_DIGEST","reason":"$REASON"}
JSON
fi
echo "rollback: done $(date -u +%Y-%m-%dT%H:%M:%SZ) to=$TO_TAG toDigest=$TO_DIGEST healthy=$HEALTHY http=${HTTP:-000} runtimeDigest=${RUNTIME_DIGEST:-empty} reason=$REASON"
if [ "$HEALTHY" = 1 ]; then echo 0 > artifacts/p2/d11.exit; else echo 1 > artifacts/p2/d11.exit; exit 1; fi
