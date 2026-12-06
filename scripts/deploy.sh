#!/usr/bin/env bash
# P2 D-10/D-11 deploy. Ports come from delivery.yaml / deploy/.env only.
# Usage:
#   PDM_FRONTEND_PORT=30022 bash scripts/deploy.sh --tag p2-<UTCts>
#   bash scripts/deploy.sh --inject-health-fail
# The script records tag -> image digest with docker inspect, waits for all
# containers healthy, probes the public /api/v1/health edge, and on a failed
# health gate automatically calls rollback.sh to the previous tag.
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"
COMPOSE_FILE="deploy/docker-compose.yml"
TAG=""
INJECT=0
while [ $# -gt 0 ]; do
  case "$1" in
    --tag) TAG="$2"; shift 2 ;;
    --inject-health-fail) INJECT=1; shift ;;
    *) echo "deploy: unknown arg $1" >&2; exit 2 ;;
  esac
done
[ -f "$COMPOSE_FILE" ] || { echo "deploy: missing $COMPOSE_FILE" >&2; exit 2; }
[ -f deploy/.env ] || { echo "deploy: deploy/.env is required (copy deploy/.env.example and fill it)" >&2; exit 2; }
COMPOSE=""
if docker compose version >/dev/null 2>&1; then COMPOSE="docker compose"
elif command -v docker-compose >/dev/null 2>&1; then COMPOSE="docker-compose"; fi
[ -n "$COMPOSE" ] || { echo "deploy: docker compose is unavailable" >&2; exit 2; }
$COMPOSE -f "$COMPOSE_FILE" config >/dev/null

STATE="artifacts/p2/deploy-state.json"
LOG="artifacts/p2/d10-deploy.txt"
mkdir -p artifacts/p2
exec > >(tee "$LOG") 2>&1

BACKEND_IMAGE="${PDM_BACKEND_IMAGE:-pdm-backend}"
if [ -z "$TAG" ]; then TAG="p2-$(date -u +%Y%m%d%H%M%S)"; fi
PREV_TAG=""
PREV_ID=""
if [ -f "$STATE" ]; then
  PREV_TAG=$(jq -r '.tag // empty' "$STATE")
  PREV_ID=$(jq -r '.imageId // empty' "$STATE")
fi
echo "deploy: start $(date -u +%Y-%m-%dT%H:%M:%SZ) tag=$TAG previous=${PREV_TAG:-none}"
echo "deploy: build $BACKEND_IMAGE:$TAG"
PDM_IMAGE_TAG="$TAG" $COMPOSE -f "$COMPOSE_FILE" build backend
IMAGE_ID=$(docker image inspect --format '{{.Id}}' "$BACKEND_IMAGE:$TAG")
DIGEST="sha256:$(docker image inspect --format '{{.Id}}' "$BACKEND_IMAGE:$TAG" | sed 's/^sha256://')"
export PDM_IMAGE_DIGEST="$DIGEST"
docker tag "$BACKEND_IMAGE:$TAG" "$BACKEND_IMAGE:current"
PDM_IMAGE_TAG="$TAG" $COMPOSE -f "$COMPOSE_FILE" up -d --no-build
echo "deploy: waiting for healthy containers (max 180s)"
HEALTHY=0
for i in $(seq 1 60); do
  PS=$($COMPOSE -f "$COMPOSE_FILE" ps --format '{{.Name}} {{.Status}}' 2>/dev/null || $COMPOSE -f "$COMPOSE_FILE" ps)
  echo "deploy: ps[$i] $(echo "$PS" | tr '\n' ';')"
  if echo "$PS" | grep -q healthy && ! echo "$PS" | grep -qE 'unhealthy|starting|Exit [1-9]'; then HEALTHY=1; break; fi
  sleep 3
done
echo "$PS" > artifacts/p2/d10-compose-ps.txt
URL="http://127.0.0.1:${PDM_FRONTEND_PORT:-30030}/api/v1/health"
HTTP=$(curl -s -o /tmp/pdm_deploy_health.json -w '%{http_code}' -m 10 "$URL" || true)
VERSION=$(curl -sf -m 5 "http://127.0.0.1:${PDM_FRONTEND_PORT:-30030}/api/v1/version" || true)
echo "deploy: public=$URL http=$HTTP"
echo "deploy: version=$VERSION"

if [ "$INJECT" = 1 ]; then
  echo "deploy: injecting health failure (D-11) after successful first deploy"
  $COMPOSE -f "$COMPOSE_FILE" stop backend >/dev/null 2>&1 || true
  HEALTHY=0
fi

if [ "$HEALTHY" != 1 ] || [ "$HTTP" != "200" ]; then
  echo "deploy: health gate FAILED (healthy=$HEALTHY http=$HTTP); rolling back"
  if [ -n "$PREV_TAG" ]; then
    bash scripts/rollback.sh --to-tag "$PREV_TAG" --from-tag "$TAG" --reason "health gate failed"
  else
    echo "deploy: no previous tag, cannot roll back" >&2
  fi
  exit 1
fi
cat > "$STATE" <<JSON
{"tag":"$TAG","imageId":"$IMAGE_ID","imageDigest":"$DIGEST","deployedAt":"$(date -u +%Y-%m-%dT%H:%M:%SZ)","previousTag":"$PREV_TAG"}
JSON
echo "$DIGEST" > artifacts/p2/image-digest.txt
echo "deploy: done tag=$TAG digest=$DIGEST healthy=yes http=200"
echo 0 > artifacts/p2/d10.exit
