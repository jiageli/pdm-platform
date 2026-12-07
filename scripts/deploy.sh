#!/usr/bin/env bash
# P2 D-10/D-11 deploy. Builds EVERY compose service, tags backend/frontend/ai
# with the release tag, records RepoDigest (or local-config imageId when no
# registry digest exists), waits for healthy containers, probes the public
# edge and rolls back to the previous tag if the health gate fails.
#
# Usage:
#   PDM_FRONTEND_PORT=30022 bash scripts/deploy.sh --tag p2-<UTCts>
#   bash scripts/deploy.sh --inject-health-fail
set -euo pipefail
export DOCKER_HOST="${DOCKER_HOST:-unix:///var/run/docker.sock}"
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
if [ "$INJECT" = 1 ]; then LOG="artifacts/p2/d11-deploy.txt"; fi
mkdir -p artifacts/p2
if [ "$INJECT" = 0 ]; then rm -f artifacts/p2/d10.exit; fi
exec > >(tee "$LOG") 2>&1

BACKEND_IMAGE="${PDM_BACKEND_IMAGE:-pdm-backend}"
FRONTEND_IMAGE="${PDM_FRONTEND_IMAGE:-pdm-frontend}"
AI_IMAGE="${PDM_AI_IMAGE:-pdm-ai}"
if [ -z "$TAG" ]; then TAG="p2-$(date -u +%Y%m%d%H%M%S)"; fi
PREV_TAG=""; PREV_DIGEST=""; PREV_KIND=""
if [ -f "$STATE" ]; then
  PREV_TAG=$(jq -r '.tag // empty' "$STATE")
  PREV_DIGEST=$(jq -r '.imageDigest // empty' "$STATE")
  PREV_KIND=$(jq -r '.digestKind // empty' "$STATE")
fi
echo "deploy: start $(date -u +%Y-%m-%dT%H:%M:%SZ) tag=$TAG previous=${PREV_TAG:-none}"
# D-10 negative gate: an empty JWT secret must make compose interpolation fail
# before any container is rebuilt. Record the marker in the deploy evidence.
if PDM_JWT_SECRET= $COMPOSE -f "$COMPOSE_FILE" config >/dev/null 2>&1; then
  echo "deploy: missing PDM_JWT_SECRET was accepted by compose config" >&2
  exit 1
fi
echo "deploy: config-prod-guard=OK (empty PDM_JWT_SECRET rejected)"

# $1 image ref -> prints "<digest> <kind> <imageId>" or fails on all-zero.
digest_of() {
  local img="$1" repo id kind digest
  repo=$(docker image inspect --format '{{json .RepoDigests}}' "$img" 2>/dev/null | jq -r '.[0] // empty' 2>/dev/null || true)
  id=$(docker image inspect --format '{{.Id}}' "$img" 2>/dev/null || true)
  if [ -n "$repo" ]; then
    digest="${repo##*@}"; kind="repo-digest"
  else
    digest="$id"; kind="local-config"
  fi
  if ! echo "$digest" | grep -Eq '^sha256:[0-9a-f]{64}$'; then
    echo "deploy: invalid digest for $img: ${digest:-empty}" >&2; return 1
  fi
  case "$digest" in
    "sha256:$(printf '0%.0s' {1..64})") echo "deploy: all-zero digest for $img is forbidden" >&2; return 1 ;;
  esac
  echo "$digest $kind $id"
}

echo "deploy: build all compose services (backend/frontend/ai/migrate)"
PDM_IMAGE_TAG="$TAG" $COMPOSE -f "$COMPOSE_FILE" build

BACKEND_META=$(digest_of "$BACKEND_IMAGE:$TAG") || exit 1
FRONTEND_META=$(digest_of "$FRONTEND_IMAGE:$TAG") || exit 1
AI_META=$(digest_of "$AI_IMAGE:$TAG") || exit 1
DIGEST=$(echo "$BACKEND_META" | awk '{print $1}')
DIGEST_KIND=$(echo "$BACKEND_META" | awk '{print $2}')
IMAGE_ID=$(echo "$BACKEND_META" | awk '{print $3}')
FRONTEND_DIGEST=$(echo "$FRONTEND_META" | awk '{print $1}')
AI_DIGEST=$(echo "$AI_META" | awk '{print $1}')
export PDM_IMAGE_DIGEST="$DIGEST"

docker tag "$BACKEND_IMAGE:$TAG" "$BACKEND_IMAGE:current"
docker tag "$FRONTEND_IMAGE:$TAG" "$FRONTEND_IMAGE:current"
docker tag "$AI_IMAGE:$TAG" "$AI_IMAGE:current"
echo "deploy: backend digest=$DIGEST kind=$DIGEST_KIND imageId=$IMAGE_ID"
echo "deploy: frontend digest=$FRONTEND_DIGEST ai digest=$AI_DIGEST"

PDM_IMAGE_TAG="$TAG" PDM_IMAGE_DIGEST="$DIGEST" $COMPOSE -f "$COMPOSE_FILE" up -d --no-build

wait_healthy() {
  local deadline=$(( $(date +%s) + 240 )) ids id state out
  while [ "$(date +%s)" -lt "$deadline" ]; do
    out=""
    ids=$($COMPOSE -f "$COMPOSE_FILE" ps -q 2>/dev/null || true)
    for id in $ids; do
      name=$(docker inspect --format '{{.Name}}' "$id" 2>/dev/null || echo unknown)
      case "$name" in *pdm-migrate*) continue ;; esac
      state=$(docker inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' "$id" 2>/dev/null || echo unknown)
      out="$out$name=$state;"
    done
    echo "deploy: wait $(echo "$out" | tr ';' ' ')"
    # mysql/redis/backend/ai/frontend must be healthy; migrate may have exited 0.
    if echo "$out" | grep -q 'mysql.*=healthy' && echo "$out" | grep -q 'redis.*=healthy' \
       && echo "$out" | grep -q 'backend.*=healthy' && echo "$out" | grep -q 'ai.*=healthy' \
       && echo "$out" | grep -q 'frontend.*=healthy' \
       && ! echo "$out" | grep -qE '=unhealthy|=starting|=restarting'; then
      return 0
    fi
    sleep 4
  done
  return 1
}

HEALTHY=0
if wait_healthy; then HEALTHY=1; fi
$COMPOSE -f "$COMPOSE_FILE" ps > artifacts/p2/d10-compose-ps.txt 2>&1 || true
URL="http://127.0.0.1:${PDM_FRONTEND_PORT:-30030}/api/v1/health"
HTTP=$(curl -s -o /tmp/pdm_deploy_health.json -w '%{http_code}' -m 10 "$URL" || true)
VERSION=$(curl -sf -m 5 "http://127.0.0.1:${PDM_FRONTEND_PORT:-30030}/api/v1/version" || true)
RUNTIME_DIGEST=$(echo "$VERSION" | jq -r '.imageDigest // empty' 2>/dev/null || true)
echo "deploy: public=$URL http=$HTTP"
echo "deploy: version=$VERSION"
if [ -n "$RUNTIME_DIGEST" ] && [ "$RUNTIME_DIGEST" != "$DIGEST" ]; then
  echo "deploy: runtime digest $RUNTIME_DIGEST != deployed digest $DIGEST" >&2
  HEALTHY=0
fi

if [ "$INJECT" = 1 ]; then
  echo "deploy: injecting health failure (D-11) after the new tag was up"
  rm -f artifacts/p2/d11.exit artifacts/p2/d11-rollback.log
  $COMPOSE -f "$COMPOSE_FILE" stop backend >/dev/null 2>&1 || true
  HEALTHY=0
  HTTP="000"
fi

if [ "$HEALTHY" != 1 ] || [ "$HTTP" != "200" ]; then
  echo "deploy: health gate FAILED (healthy=$HEALTHY http=$HTTP); rolling back to ${PREV_TAG:-none}"
  if [ -n "$PREV_TAG" ]; then
    if bash scripts/rollback.sh --to-tag "$PREV_TAG" --from-tag "$TAG" --reason "health gate failed"; then
      echo "deploy: rollback to $PREV_TAG succeeded"
    else
      echo "deploy: rollback FAILED" >&2
    fi
  else
    echo "deploy: no previous tag, cannot roll back" >&2
  fi
  exit 1
fi

cat > "$STATE" <<JSON
{"tag":"$TAG","imageDigest":"$DIGEST","digestKind":"$DIGEST_KIND","imageId":"$IMAGE_ID",
 "images":{"backend":{"tag":"$TAG","digest":"$DIGEST","kind":"$DIGEST_KIND","imageId":"$IMAGE_ID"},
           "frontend":{"tag":"$TAG","digest":"$FRONTEND_DIGEST"},
           "ai":{"tag":"$TAG","digest":"$AI_DIGEST"}},
 "deployedAt":"$(date -u +%Y-%m-%dT%H:%M:%SZ)","previousTag":"$PREV_TAG","composePs":"artifacts/p2/d10-compose-ps.txt"}
JSON
echo "$DIGEST" > artifacts/p2/image-digest.txt
echo "deploy: done tag=$TAG digest=$DIGEST kind=$DIGEST_KIND healthy=yes http=200"
echo 0 > artifacts/p2/d10.exit
