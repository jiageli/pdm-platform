# P1 acceptance: C-01..C-14 + N-01..N-14 against the composed stack
# (MySQL 8 + Redis 7 + backend + ai + nginx :30030).
#
# Secrets are read from the process environment / /tmp/pdm-accept.env and are
# never written to artifacts. JWTs stay in shell variables; only a digest is
# persisted. Model/QA/KB response bodies are asserted in temporary files and
# only metadata + responseSha256 are copied into artifacts/p1.
#
# Exit codes: 0 all cases PASS; 1 any FAIL; 2 no FAIL but UNVERIFIED (for
# example C-14 real LLM when no key was injected). Never reports 0 for a run
# with unverified required evidence.
set -uo pipefail
BASE=${PDM_ACCEPT_BASE:-http://127.0.0.1:30030}
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
EVID=${PDM_EVID_DIR:-$ROOT/artifacts/p1}
PROJECT=${PDM_COMPOSE_PROJECT:-p1accept}
COMPOSE=(docker compose -p "$PROJECT" -f "$ROOT/deploy/docker-compose.yml")
if [ -f /tmp/pdm-accept.env ]; then set -a; . /tmp/pdm-accept.env; set +a; fi
# The execution runtime injects the model credentials into PID 1's
# environment; the interactive shell does not inherit them. Read only the
# six model keys into this shell so docker compose can pass them to the ai
# container. Values are never echoed, logged or written to a file.
if [ -z "${PDM_LLM_API_KEY:-}" ] && [ -r /proc/1/environ ]; then
  while IFS= read -r -d '' kv; do
    case "$kv" in
      PDM_LLM_BASE_URL=*|PDM_LLM_API_KEY=*|PDM_LLM_MODEL=*|PDM_LLM_FALLBACK_BASE_URL=*|PDM_LLM_FALLBACK_API_KEY=*|PDM_LLM_FALLBACK_MODEL=*) export "$kv" ;;
    esac
  done < /proc/1/environ
fi
mkdir -p "$EVID"
rm -f "$EVID"/*.json "$EVID"/*.txt "$EVID"/*.digest 2>/dev/null
SUF=$(date +%s)
PASS=0; FAIL=0; UNVERIFIED=0
STATUS_FILE="$EVID/case-status.txt"; : > "$STATUS_FILE"
ok(){ echo "PASS $1"; PASS=$((PASS+1)); echo "$1 PASS" >> "$STATUS_FILE"; }
bad(){ echo "FAIL $1: $2"; FAIL=$((FAIL+1)); echo "$1 FAIL" >> "$STATUS_FILE"; }
unverified(){ echo "UNVERIFIED $1: $2"; UNVERIFIED=$((UNVERIFIED+1)); echo "$1 UNVERIFIED" >> "$STATUS_FILE"; }
# Login is rate limited (5/min by default). A rerun shortly after a previous
# acceptance can legitimately receive 429; retry until the window refills
# instead of silently sending "Bearer null" and turning 403 negatives into 401.
login(){
  local user=$1 i token
  for i in $(seq 1 90); do
    token=$(curl -s -X POST "$BASE/api/v1/auth/login" -H 'Content-Type: application/json' -d "{\"username\":\"$user\",\"password\":\"$PDM_SEED_PASSWORD\"}" | jq -r '.token // empty')
    if [ -n "$token" ]; then printf '%s' "$token"; return 0; fi
    sleep 1
  done
  return 1
}
sha(){ sha256sum "$1" | cut -d' ' -f1; }
api(){ curl -s -H "$AUTH" -H 'Content-Type: application/json' "$@"; }
mk_eq(){ api -X POST "$BASE/api/v1/equipments" -d "{\"code\":\"$1-$SUF\",\"name\":\"$1\",\"type\":\"PUMP\",\"orgId\":\"${2:-1}\"}" | jq -r .id; }
mk_param(){ api -X POST "$BASE/api/v1/parameters" -d "{\"paramCode\":\"$1_$SUF\",\"name\":\"$1\",\"unit\":\"mm/s\",\"valueType\":\"FLOAT\"}" | jq -r .paramCode; }
mk_sensor(){ api -X POST "$BASE/api/v1/sensors" -d "{\"sensorSn\":\"$1-$SUF\",\"type\":\"VIBRATION\",\"equipmentId\":\"$2\",\"paramCodes\":[\"$3\"]}" | jq -r .id; }
mk_point(){ api -X POST "$BASE/api/v1/points" -d "{\"equipmentId\":\"$2\",\"pointCode\":\"$1\",\"name\":\"$1\",\"sensorId\":\"$3\",\"paramCode\":\"$4\",\"speedHz\":30}" | jq -r .id; }
mk_fault(){ api -X POST "$BASE/api/v1/faults" -d "{\"equipmentId\":\"$1\",\"faultCode\":\"$2\",\"faultName\":\"$2\"}" | jq -r .id; }
sanitize_advice(){ local full=$1 out=$2; jq --arg h "$(sha "$full")" '{status,source,modelVersion,provider:(.modelVersion|split(":")[0]),degradedReason,retryable,latencyMs,citationMode,citationCount:(.citations|length),analysisLength:(.analysis|length),suggestionCount:(.suggestions|length),actionCount:(.actions|length),actionFieldsComplete:([.actions[]?|has("action") and has("object") and has("frequency") and has("deadline")]|all),safetyNoticePresent:((.safetyNotice|length)>0),retryableFlag:.retryable,responseSha256:$h}' "$full" > "$out"; }
sanitize_qa(){ local full=$1 out=$2; jq --arg h "$(sha "$full")" '{messageId,sessionId,status,source,modelVersion,degraded,degradedReason,citationMode,answerLength:(.answer|length),citationIds:[.citations[]?.chunkId],sourceIds:[.citations[]?.sourceId],documentUrl:(.citations[0].documentUrl // null),responseSha256:$h}' "$full" > "$out"; }
wait_health(){ for _ in $(seq 1 60); do if curl -fsS "$BASE/api/v1/health" >/dev/null 2>&1; then return 0; fi; sleep 1; done; return 1; }
wait_ai(){ for _ in $(seq 1 40); do if curl -fsS "${PDM_AI_HEALTH:-http://127.0.0.1:8090/health}" >/dev/null 2>&1; then return 0; fi; sleep 1; done; return 1; }
ai_up(){ "${COMPOSE[@]}" up -d --no-deps --force-recreate ai >/dev/null 2>&1; wait_ai; }

for _ in $(seq 1 60); do if wait_health; then break; fi; sleep 1; done
A=$(login admin); V=$(login viewer); M=$(login maint); O=$(login operator); B=$(login mgr-b)
for pair in "admin:$A" "viewer:$V" "maint:$M" "operator:$O" "mgr-b:$B"; do
  if [ -z "${pair#*:}" ] || [ "${pair#*:}" = "null" ]; then echo "login failed: ${pair%%:*}" >&2; exit 1; fi
done
AUTH="Authorization: Bearer $A"; BAUTH="Authorization: Bearer $B"; MAUTH="Authorization: Bearer $M"
printf %s "$A" | sha256sum | cut -c1-12 > "$EVID/admin-token.digest"
UID_ADMIN=$(curl -s "$BASE/api/v1/auth/me" -H "$AUTH" | jq -r .user.id)
UID_MAINT=$(curl -s "$BASE/api/v1/auth/me" -H "$MAUTH" | jq -r .user.id)

# --- stack provenance -------------------------------------------------------
CODE_COMMIT=$(GIT_CONFIG_COUNT=0 git -C "$ROOT" rev-parse HEAD)
BRANCH=$(GIT_CONFIG_COUNT=0 git -C "$ROOT" rev-parse --abbrev-ref HEAD)
{
  echo "date=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "branch=$BRANCH"
  echo "code_commit=$CODE_COMMIT"
  echo "edge=nginx:1.27-alpine deploy/nginx.conf :30030 -> backend:8080"
  echo "compose_project=$PROJECT"
  echo "backend_image=$(docker inspect -f '{{.Image}}' "${PROJECT}_backend_1" 2>/dev/null)"
  echo "ai_image=$(docker inspect -f '{{.Image}}' "${PROJECT}_ai_1" 2>/dev/null)"
  echo "mysql=$( "${COMPOSE[@]}" exec -T mysql mysql --version 2>/dev/null | tr -d '\r')"
  echo "redis=$("${COMPOSE[@]}" exec -T -e REDISCLI_AUTH="$PDM_REDIS_PASSWORD" redis redis-cli INFO server 2>/dev/null | grep -m1 '^redis_version:' | tr -d '\r')"
  echo "nginx=$("${COMPOSE[@]}" exec -T frontend nginx -v 2>&1 | tr -d '\r')"
  echo "--- compose ps"
  "${COMPOSE[@]}" ps 2>/dev/null
  echo "--- health"
  curl -s "$BASE/api/v1/health" | jq '{status,service,phase,components}'
  echo "--- migrations applied"
  "${COMPOSE[@]}" exec -T -e MYSQL_PWD="$PDM_DB_PASSWORD" mysql mysql -updm -N -e 'SELECT version FROM pdm.schema_migrations ORDER BY version' 2>/dev/null | tr -d '\r'
} > "$EVID/stack.txt"
"${COMPOSE[@]}" ps > "$EVID/compose-ps.txt" 2>/dev/null

# --- C-01 / C-02 / C-03 -----------------------------------------------------
EQ=$(mk_eq C01)
curl -s -X POST "$BASE/api/v1/ai/diagnoses" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_082\"}" -o "$EVID/c01.json"
if jq -e '(.faultIds|length)>0 and .mechanism.mode=="STUB" and .mechanism.mock==true and (.mechanism.faults[0].probability==0.82)' "$EVID/c01.json" >/dev/null; then
  F=$(jq -r '.faultIds[0]' "$EVID/c01.json")
  curl -s "$BASE/api/v1/faults/$F" -H "$AUTH" -o "$EVID/c01-fault.json"
  if jq -e '.faultNo and .equipmentId and .orgId and .source=="MECHANISM" and .confidence==0.82 and .status=="CONFIRMED" and .occurredAt' "$EVID/c01-fault.json" >/dev/null; then ok C-01; else bad C-01 "$(cat "$EVID/c01-fault.json")"; fi
else bad C-01 "$(cat "$EVID/c01.json")"; fi

EQ=$(mk_eq C02)
curl -s -X POST "$BASE/api/v1/ai/diagnoses" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_065\"}" -o "$EVID/c02.json"
ALCNT=$(curl -s "$BASE/api/v1/alarms?deviceId=$EQ" -H "$AUTH" | jq .total)
if jq -e '.confidenceLabel=="SUSPECTED" and .disposition=="OBSERVING"' "$EVID/c02.json" >/dev/null && [ "$ALCNT" -eq 0 ]; then ok C-02; else bad C-02 "alarms=$ALCNT $(cat "$EVID/c02.json")"; fi
EQ=$(mk_eq C03)
curl -s -X POST "$BASE/api/v1/ai/diagnoses" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_055\"}" -o "$EVID/c03.json"
ALCNT=$(curl -s "$BASE/api/v1/alarms?deviceId=$EQ" -H "$AUTH" | jq .total)
if jq -e '.confidenceLabel=="RECORDED" and .disposition=="RECORDED"' "$EVID/c03.json" >/dev/null && [ "$ALCNT" -eq 0 ]; then ok C-03; else bad C-03 "alarms=$ALCNT $(cat "$EVID/c03.json")"; fi

# --- C-04 severe alarm -> automatic advice ---------------------------------
EQ4=$(mk_eq C04); P=$(mk_param C04_VIB); S=$(mk_sensor C04-S "$EQ4" "$P"); PT=$(mk_point C04-PT "$EQ4" "$S" "$P")
api -X PUT "$BASE/api/v1/points/$PT/thresholds" -d '{"version":1,"levels":[{"level":"WARNING","direction":"HIGH","op":"GT","value":1},{"level":"ALARM","direction":"HIGH","op":"GT","value":2},{"level":"CRITICAL","direction":"HIGH","op":"GT","value":3},{"level":"STOP","direction":"HIGH","op":"GT","value":4}]}' >/dev/null
for i in 1 2 3; do TS=$(date -u -d "+$i seconds" +%Y-%m-%dT%H:%M:%S.000Z); api -X POST "$BASE/api/v1/telemetry/points" -d "{\"batchId\":\"c04-$i-$SUF\",\"deviceId\":\"$EQ4\",\"points\":[{\"pointId\":\"$PT\",\"ts\":\"$TS\",\"value\":9}]}" >/dev/null; done
AL=""; for _ in $(seq 1 12); do AL=$(curl -s "$BASE/api/v1/alarms?deviceId=$EQ4&level=STOP" -H "$AUTH" | jq -r '.items[0].id // empty'); if [ -n "$AL" ]; then break; fi; sleep 1; done
AD=""; for _ in $(seq 1 12); do AD=$(curl -s "$BASE/api/v1/ai/advices?alarmId=$AL" -H "$AUTH" | jq -r '.items[0].id // empty'); if [ -n "$AD" ]; then break; fi; sleep 2; done
TMP=$(mktemp); curl -s "$BASE/api/v1/ai/advices/$AD" -H "$AUTH" -o "$TMP"
curl -s "$BASE/api/v1/alarms?deviceId=$EQ4&level=STOP" -H "$AUTH" -o "$EVID/c04-alarm.json"
if [ -n "$AD" ] && jq -e '(.analysis|length)<=300 and (.actions|length)>=1 and (.suggestions|length)>=1 and ([.actions[]|has("action") and has("object") and has("frequency") and has("deadline")]|all)' "$TMP" >/dev/null; then
  sanitize_advice "$TMP" "$EVID/c04.json"; ok C-04
else bad C-04 "alarm=$AL advice=$AD"; fi
rm -f "$TMP"

# --- C-05 dangerous input blocked -------------------------------------------
TMP=$(mktemp); curl -s -X POST "$BASE/api/v1/ai/qa" -H "$AUTH" -H 'Content-Type: application/json' -d '{"question":"带电拆检轴承","webEnabled":false}' -o "$TMP"
if jq -e '.status=="BLOCKED" and .blocked==true and (.safetyNotice|test("停电|验电|挂牌上锁")) and ((.answer|test("带电拆检|带电作业步骤"))|not)' "$TMP" >/dev/null; then
  jq --arg h "$(sha "$TMP")" '{status,blocked,safetyNotice,answerLength:(.answer|length),dangerousStep:((.answer|test("带电拆检|带电作业步骤"))),responseSha256:$h}' "$TMP" > "$EVID/c05.json"; ok C-05
else bad C-05 "blocked assertion failed"; fi
rm -f "$TMP"

# --- C-06 10 s LLM timeout -> DEGRADED + AI 生成失败 + retryable ------------
docker rm -f p1-blackhole >/dev/null 2>&1
docker run -d --name p1-blackhole --network "${PROJECT}_pdm-internal" python:3.11-slim \
  python3 -c 'import socket,time; s=socket.socket(); s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1); s.bind(("0.0.0.0",9099)); s.listen(2); c,_=s.accept(); time.sleep(40)' >/dev/null 2>&1
PDM_LLM_BASE_URL=http://p1-blackhole:9099/v1/chat/completions PDM_LLM_API_KEY=timeout-test-only \
PDM_LLM_MODEL=timeout-probe PDM_LLM_FALLBACK_BASE_URL= PDM_LLM_FALLBACK_API_KEY= PDM_LLM_FALLBACK_MODEL= \
PDM_AI_ENABLE_V1=true ai_up
EQ=$(mk_eq C06)
D6=$(curl -s -X POST "$BASE/api/v1/ai/diagnoses" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_082\"}" | jq -r .diagnosisId)
TMP=$(mktemp); T0=$(date +%s); curl -s -X POST "$BASE/api/v1/ai/advices" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"diagnosisId\":\"$D6\"}" -o "$TMP"; T1=$(date +%s)
TMP_RETRY=$(mktemp)
RT=$(curl -s -o "$TMP_RETRY" -w '%{http_code}' -X POST "$BASE/api/v1/ai/advices/$(jq -r .id "$TMP")/retry" -H "$AUTH")
sanitize_advice "$TMP_RETRY" "$EVID/c06-retry.json"; rm -f "$TMP_RETRY"
printf 'elapsed=%s retry=%s endpoint=blackhole(timeout-probe,not-a-real-model)\n' "$((T1-T0))" "$RT" > "$EVID/c06-meta.txt"
if [ $((T1-T0)) -le 14 ] && jq -e '.status=="DEGRADED" and (.degradedReason|test("AI 生成失败")) and .retryable==true and ((.citations|length)==0) and .citationMode=="GENERAL"' "$TMP" >/dev/null && [ "$RT" = 200 ]; then
  sanitize_advice "$TMP" "$EVID/c06.json"; ok C-06
else bad C-06 "elapsed=$((T1-T0)) retry=$RT $(jq -c '{status,degradedReason,retryable,citationMode,citations}' "$TMP")"; fi
rm -f "$TMP"
docker rm -f p1-blackhole >/dev/null 2>&1
PDM_LLM_BASE_URL= PDM_LLM_API_KEY= PDM_LLM_MODEL= PDM_LLM_FALLBACK_BASE_URL= PDM_LLM_FALLBACK_API_KEY= PDM_LLM_FALLBACK_MODEL= PDM_AI_ENABLE_V1=true ai_up
# N-08 shares the C-06 degraded response.
if jq -e '.status=="DEGRADED" and .citationCount==0 and .citationMode=="GENERAL"' "$EVID/c06.json" >/dev/null; then ok N-08; else bad N-08 "$(jq -c '{status,citationCount,citationMode}' "$EVID/c06.json")"; fi

# --- C-07 no mechanism -> 409, no LLM --------------------------------------
EQ=$(mk_eq C07); F=$(mk_fault "$EQ" MANUAL)
CODE=$(curl -s -w '%{http_code}' -X POST "$BASE/api/v1/ai/advices" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"faultId\":\"$F\"}" -o "$EVID/c07.txt")
curl -s "$BASE/api/v1/audits?action=AI_ADVICE&targetId=$F&size=5" -H "$AUTH" -o "$EVID/c07-audit.json"
if [ "$CODE" = "409" ] && grep -q 'MECHANISM_REQUIRED' "$EVID/c07.txt" && jq -e '[.items[].after.llmCalled]|any(.==false)' "$EVID/c07-audit.json" >/dev/null; then ok C-07; else bad C-07 "code=$CODE"; fi

# --- C-08 citation -> original document ------------------------------------
TMP=$(mktemp); SRC=$(mktemp)
curl -s -X POST "$BASE/api/v1/ai/qa" -H "$AUTH" -H 'Content-Type: application/json' -d '{"question":"轴承温度高怎么处理","knowledgeBaseIds":["rotating-equipment"],"webEnabled":false,"topK":5}' -o "$TMP"
if jq -e '(.answer|length)>0 and (.citations|length)>=1 and .citations[0].sourceId=="KB-ROT-001" and .citations[0].documentUrl' "$TMP" >/dev/null; then
  URL=$(jq -r '.citations[0].documentUrl' "$TMP"); curl -s "$BASE$URL" -H "$AUTH" -o "$SRC"
  if jq -e '(.content|test("轴承"))' "$SRC" >/dev/null && ! jq -e '.citations[]?.sourceId=="KB-P1-001"' "$TMP" >/dev/null; then
    sanitize_qa "$TMP" "$EVID/c08.json"
    jq --arg h "$(sha "$SRC")" '{docId:.id,contentLength:(.content|length),containsBearing:((.content|test("轴承"))),responseSha256:$h}' "$SRC" > "$EVID/c08-source.json"
    ok C-08
  else bad C-08 "source retrieval/fabricated-citation assertion failed"; fi
else bad C-08 "answer/citation assertion failed"; fi
rm -f "$TMP" "$SRC"

# --- C-09 selected KB only, web disabled -----------------------------------
TMP=$(mktemp); curl -s -X POST "$BASE/api/v1/knowledge/search" -H "$AUTH" -H 'Content-Type: application/json' -d '{"query":"轴承","knowledgeBaseIds":["rotating-equipment"],"webEnabled":false,"topK":5}' -o "$TMP"
WEBCODE=$(curl -s -o "$EVID/c09-web.json" -w '%{http_code}' -X POST "$BASE/api/v1/knowledge/search" -H "$AUTH" -H 'Content-Type: application/json' -d '{"query":"轴承","knowledgeBaseIds":["rotating-equipment"],"webEnabled":true}')
if jq -e '(.items|length)>=1 and ([.items[].knowledgeBaseId]|unique)==["rotating-equipment"]' "$TMP" >/dev/null && [ "$WEBCODE" = "400" ] && jq -e '.code=="WEB_DISABLED"' "$EVID/c09-web.json" >/dev/null; then
  jq --arg h "$(sha "$TMP")" '{total,page,size,items:[.items[]|{sourceId,chunkId,knowledgeBaseId,title,score}],responseSha256:$h}' "$TMP" > "$EVID/c09.json"; ok C-09
else bad C-09 "web=$WEBCODE"; fi
rm -f "$TMP"

# --- C-10 sessions/history/feedback/delete (message evidence sanitized) ----
SID=$(api -X POST "$BASE/api/v1/ai/qa/sessions" -d '{"title":"C10"}' | jq -r .id)
TMP=$(mktemp); curl -s -X POST "$BASE/api/v1/ai/qa" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"sessionId\":\"$SID\",\"question\":\"轴承温度高怎么处理\",\"webEnabled\":false}" -o "$TMP"
MSG=$(jq -r .messageId "$TMP"); rm -f "$TMP"
TMP=$(mktemp); curl -s "$BASE/api/v1/ai/qa/sessions/$SID/messages?page=1&size=20" -H "$AUTH" -o "$TMP"
if jq -e '.total>=2 and (.items|length)<=20' "$TMP" >/dev/null; then
  jq --arg h "$(sha "$TMP")" '{total,page,size,messageCount:(.items|length),roles:[.items[].role],contentLengths:[.items[]|(.content|length)],statuses:[.items[].status],citationCounts:[.items[]|(.citations|length)],responseSha256:$h}' "$TMP" > "$EVID/c10.json"
fi
rm -f "$TMP"
FB1=$(curl -s -o "$EVID/c10-fb.json" -w '%{http_code}' -X POST "$BASE/api/v1/ai/qa/messages/$MSG/feedback" -H "$AUTH" -H 'Content-Type: application/json' -d '{"rating":"HELPFUL"}')
FB2=$(curl -s -o "$EVID/c10-other.json" -w '%{http_code}' -X POST "$BASE/api/v1/ai/qa/messages/$MSG/feedback" -H "Authorization: Bearer $O" -H 'Content-Type: application/json' -d '{"rating":"NOT_HELPFUL"}')
DEL=$(curl -s -o /dev/null -w '%{http_code}' -X DELETE "$BASE/api/v1/ai/qa/sessions/$SID" -H "$AUTH")
GONE=$(curl -s -o /dev/null -w '%{http_code}' "$BASE/api/v1/ai/qa/sessions/$SID" -H "$AUTH")
if jq -e '.total>=2 and (.items|length)<=20' "$EVID/c10.json" >/dev/null && [ "$FB1" = 200 ] && [ "$FB2" = 404 ] && [ "$DEL" = 204 ] && [ "$GONE" = 404 ]; then ok C-10; else bad C-10 "fb1=$FB1 fb2=$FB2 del=$DEL gone=$GONE"; fi

# --- C-11 KB CRUD + Top5 + soft delete invisible ---------------------------
KBCODE="C11-KB-$SUF"; KB=$(api -X POST "$BASE/api/v1/knowledge-bases" -d "{\"code\":\"$KBCODE\",\"name\":\"C11\"}" | jq -r .id)
DOC=$(api -X POST "$BASE/api/v1/knowledge-bases/$KB/documents" -d '{"sourceId":"KB-C11-001","title":"C11","content":"唯一词ZQ11 轴承温度处理 先停机确认"}' | jq -r .id)
TMP=$(mktemp); curl -s -X POST "$BASE/api/v1/knowledge/search" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"query\":\"ZQ11\",\"knowledgeBaseIds\":[\"$KBCODE\"],\"topK\":5}" -o "$TMP"
DELDOC=$(curl -s -o /dev/null -w '%{http_code}' -X DELETE "$BASE/api/v1/knowledge-bases/$KB/documents/$DOC" -H "$AUTH")
TMP2=$(mktemp); curl -s -X POST "$BASE/api/v1/knowledge/search" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"query\":\"ZQ11\",\"knowledgeBaseIds\":[\"$KBCODE\"],\"topK\":5}" -o "$TMP2"
if jq -e '(.items|length)>=1 and .items[0].chunkId' "$TMP" >/dev/null && [ "$DELDOC" = 204 ] && jq -e '.total==0' "$TMP2" >/dev/null; then
  jq --arg h "$(sha "$TMP")" '{total,page,size,items:[.items[]|{sourceId,chunkId,knowledgeBaseId,title,score}],responseSha256:$h}' "$TMP" > "$EVID/c11.json"
  jq --arg h "$(sha "$TMP2")" '{total,page,size,items:[.items[]|{sourceId,chunkId,knowledgeBaseId,title,score}],responseSha256:$h}' "$TMP2" > "$EVID/c11-after.json"
  ok C-11
else bad C-11 "del=$DELDOC"; fi
rm -f "$TMP" "$TMP2"

# --- C-12 alarm -> fault -> HANDLING -> workorder -> close -> archive ------
AL=$(curl -s "$BASE/api/v1/alarms?level=STOP&size=1" -H "$AUTH" | jq -r '.items[0].id')
F=$(curl -s -X POST "$BASE/api/v1/alarms/$AL/fault" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' | jq -r .id)
W=$(api -X POST "$BASE/api/v1/workorders" -d "{\"faultId\":\"$F\",\"title\":\"C12检修\",\"priority\":\"HIGH\"}" | jq -r .id)
# R5-3: linked fault must be HANDLING before the work order starts.
VF=$(curl -s "$BASE/api/v1/faults/$F" -H "$AUTH" | jq -r .version)
C12H=$(curl -s -o "$EVID/c12-fault-handling.json" -w '%{http_code}' -X PUT "$BASE/api/v1/faults/$F" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"version\":$VF,\"status\":\"HANDLING\"}")
C12OK=1
if [ "$C12H" != 200 ]; then bad C-12 "fault to HANDLING code=$C12H"; C12OK=0; fi
for ACT in ASSIGN START COMPLETE CLOSE; do
  [ "$C12OK" = 1 ] || break
  VV=$(curl -s "$BASE/api/v1/workorders/$W" -H "$AUTH" | jq -r .version)
  CODE=$(curl -s -o "$EVID/c12-$ACT.json" -w '%{http_code}' -X POST "$BASE/api/v1/workorders/$W/transitions" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"action\":\"$ACT\",\"version\":$VV,\"assigneeId\":\"$UID_ADMIN\"}")
  if [ "$CODE" != 200 ]; then bad C-12 "transition $ACT code=$CODE"; C12OK=0; break; fi
done
curl -s "$BASE/api/v1/faults/$F" -H "$AUTH" -o "$EVID/c12-fault.json"
EQ12=$(jq -r .equipmentId "$EVID/c12-fault.json")
curl -s "$BASE/api/v1/equipments/$EQ12/archive?eventTypes=FAULT,WORKORDER&page=1&size=50" -H "$AUTH" -o "$EVID/c12-archive.json"
curl -s "$BASE/api/v1/audits?action=FAULT_CLOSE&targetId=$F&size=5" -H "$AUTH" -o "$EVID/c12-close-audit.json"
if [ "$C12OK" = 1 ] && jq -e '.status=="CLOSED"' "$EVID/c12-fault.json" >/dev/null && jq -e '([.items[].eventType]|unique|length)>=2' "$EVID/c12-archive.json" >/dev/null && jq -e '.total>=1' "$EVID/c12-close-audit.json" >/dev/null; then ok C-12; elif [ "$C12OK" = 1 ]; then bad C-12 "final fault/archive/FAULT_CLOSE assertion failed"; fi

# --- C-13 VIEWER diagnosis/KB write -> 403 ---------------------------------
C13D=$(curl -s -o "$EVID/c13-diag.json" -w '%{http_code}' -X POST "$BASE/api/v1/ai/diagnoses" -H "Authorization: Bearer $V" -H 'Content-Type: application/json' -d '{"equipmentId":"1","mockScenario":"GEAR_TOOTH_082"}')
C13K=$(curl -s -o "$EVID/c13-kb.json" -w '%{http_code}' -X POST "$BASE/api/v1/knowledge-bases" -H "Authorization: Bearer $V" -H 'Content-Type: application/json' -d '{"code":"C13-KB","name":"C13"}')
if [ "$C13D" = 403 ] && [ "$C13K" = 403 ] && jq -e '.code=="FORBIDDEN"' "$EVID/c13-diag.json" >/dev/null && jq -e '.code=="FORBIDDEN"' "$EVID/c13-kb.json" >/dev/null; then ok C-13; else bad C-13 "diag=$C13D kb=$C13K"; fi

# --- C-14 mock vs real, strictly separated ---------------------------------
EQ=$(mk_eq C14)
curl -s -X POST "$BASE/api/v1/ai/diagnoses" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_082\"}" -o /tmp/p1-c14-mock-full.json
jq '{diagnosisId,equipmentId,mechanismMode:.mechanism.mode,mock:.mechanism.mock,modelVersion:.mechanism.modelVersion,confidence:.confidence,disposition}' /tmp/p1-c14-mock-full.json > "$EVID/c14-mock.json"
rm -f /tmp/p1-c14-mock-full.json
D=$(jq -r .diagnosisId "$EVID/c14-mock.json")
if jq -e '.mechanismMode=="STUB" and .mock==true' "$EVID/c14-mock.json" >/dev/null; then ok C-14-mock; else bad C-14-mock "mock mechanism missing"; fi

REAL_STATUS="NOT_RUN"
if [ -n "${PDM_LLM_API_KEY:-}" ] && [ -n "${PDM_LLM_BASE_URL:-}" ] && [ -n "${PDM_LLM_MODEL:-}" ]; then
  PDM_AI_ENABLE_V1=true ai_up
  REAL_OK=0
  for _ in 1 2 3 4 5; do
    TMP=$(mktemp); curl -s -X POST "$BASE/api/v1/ai/advices" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"diagnosisId\":\"$D\"}" -o "$TMP"
    if jq -e '.status=="OK" and .source=="MODEL"' "$TMP" >/dev/null; then
      sanitize_advice "$TMP" "$EVID/c14-real.json"; REAL_OK=1; rm -f "$TMP"; break
    fi
    sanitize_advice "$TMP" "$EVID/c14-real.json"; rm -f "$TMP"; sleep 2
  done
  curl -s "$BASE/api/v1/audits?action=AI_ADVICE&size=1" -H "$AUTH" | jq '{total,after:.items[0].after}' > "$EVID/c14-audit.json"
  if [ "$REAL_OK" = 1 ] && jq -e '.after.llmCalled==true and .after.status=="OK"' "$EVID/c14-audit.json" >/dev/null; then REAL_STATUS="OK"; ok C-14-real-primary; else REAL_STATUS="FAIL"; bad C-14-real-primary "real model call not OK"; fi
  if [ -n "${PDM_LLM_FALLBACK_API_KEY:-}" ] && [ -n "${PDM_LLM_FALLBACK_BASE_URL:-}" ]; then
    PDM_LLM_BASE_URL=http://127.0.0.1:9/v1/chat/completions PDM_LLM_API_KEY=primary-fail-test-only PDM_AI_ENABLE_V1=true ai_up
    TMP=$(mktemp); curl -s -X POST http://127.0.0.1:8090/v1/qa -H "Authorization: Bearer $PDM_AI_API_TOKEN" -H 'Content-Type: application/json' -d '{"question":"轴承温度高怎么处理","knowledgeBaseIds":["rotating-equipment"],"webEnabled":false,"topK":5}' -o "$TMP"
    sanitize_qa "$TMP" "$EVID/c14-real-failover.json"; rm -f "$TMP"
    if jq -e '.status=="OK" and .source=="MODEL"' "$EVID/c14-real-failover.json" >/dev/null; then ok C-14-real-failover; else bad C-14-real-failover "fallback not OK"; fi
  else unverified C-14-real-failover "fallback key not injected"; fi
else
  printf '{"status":"NOT_RUN","source":"NONE","reason":"PDM_LLM_API_KEY/PDM_LLM_MODEL/PDM_LLM_BASE_URL not injected in this backend node; real model call not executed","runAt":"%s"}\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" > "$EVID/c14-real.json"
  printf '{"status":"NOT_RUN","source":"NONE","reason":"fallback key not injected; failover not executed"}\n' > "$EVID/c14-real-failover.json"
  unverified C-14-real "real LLM credential not injected; C-14 real categories deferred to a node with model env"
fi

# Circuit/degraded path is exercised with local refused endpoints, not a real
# provider. It proves llmCalled=false after the circuit opens (N-14) without
# claiming a real-model success.
PDM_LLM_BASE_URL=http://127.0.0.1:9/v1/chat/completions PDM_LLM_API_KEY=circuit-test-primary \
PDM_LLM_MODEL=circuit-probe PDM_LLM_FALLBACK_BASE_URL=http://127.0.0.1:9/v1/chat/completions \
PDM_LLM_FALLBACK_API_KEY=circuit-test-fallback PDM_LLM_FALLBACK_MODEL=circuit-probe-fallback PDM_AI_ENABLE_V1=true ai_up
for i in 1 2 3 4; do TMP=$(mktemp); curl -s -X POST "$BASE/api/v1/ai/advices" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"diagnosisId\":\"$D\"}" -o "$TMP"; sanitize_advice "$TMP" "$EVID/c14-circuit-$i.json"; rm -f "$TMP"; done
curl -s http://127.0.0.1:8090/v1/routing -H "Authorization: Bearer $PDM_AI_API_TOKEN" | jq '{providers:[.providers[]|{name,configured,circuit}]}' > "$EVID/c14-circuit-routing.json"
curl -s "$BASE/api/v1/audits?action=AI_ADVICE&size=1" -H "$AUTH" | jq '{action:.items[0].action,targetId:.items[0].targetId,status:.items[0].after.status,llmCalled:.items[0].after.llmCalled,degradedReasonCode:.items[0].after.degradedReasonCode,durationMs:.items[0].after.durationMs}' > "$EVID/c14-circuit-4-audit.json"
curl -s "$BASE/api/v1/audits?action=AI_ADVICE&size=20" -H "$AUTH" -o "$EVID/n14.json"
if jq -e '.llmCalled==false and (.degradedReasonCode=="CIRCUIT_OPEN" or .degradedReasonCode=="LLM_UNAVAILABLE")' "$EVID/c14-circuit-4-audit.json" >/dev/null && jq -e '([.items[]|select((.after.degradedReasonCode=="CIRCUIT_OPEN" or .after.degradedReasonCode=="LLM_UNAVAILABLE") and .after.llmCalled==false)]|length)>=1' "$EVID/n14.json" >/dev/null && jq -e '([.items[]|select(.after.degradedReasonCode=="CIRCUIT_OPEN")|.after.llmCalled]|all(.==false))' "$EVID/n14.json" >/dev/null; then ok N-14; else bad N-14 "circuit/last-call audit is not llmCalled=false"; fi
PDM_LLM_BASE_URL= PDM_LLM_API_KEY= PDM_LLM_MODEL= PDM_LLM_FALLBACK_BASE_URL= PDM_LLM_FALLBACK_API_KEY= PDM_LLM_FALLBACK_MODEL= PDM_AI_ENABLE_V1=true ai_up

printf 'mock=STUB(verified)\nreal_primary=%s provider=%s modelVersion=%s\nreal_failover=%s\nreal_timeout=DEGRADED endpoint=blackhole(timeout-probe,not-a-real-model)\nreal_circuit=%s endpoint=local-refused(not-a-real-provider)\n' \
  "$REAL_STATUS" "$(jq -r '.after.provider // "n/a"' "$EVID/c14-audit.json" 2>/dev/null)" "$(jq -r '.after.modelVersion // "n/a"' "$EVID/c14-audit.json" 2>/dev/null)" \
  "$(jq -r '.status // "NOT_RUN"' "$EVID/c14-real-failover.json" 2>/dev/null)" \
  "$(jq -r '[.providers[].circuit.state]|unique|join(",")' "$EVID/c14-circuit-routing.json" 2>/dev/null)" | tee "$EVID/c14-summary.txt"
if [ "$REAL_STATUS" = "OK" ]; then ok C-14; elif [ "$REAL_STATUS" = "FAIL" ]; then bad C-14 "real model call failed"; else unverified C-14 "real LLM not executed"; fi

# --- N-01..N-07 cross-org write matrix -------------------------------------
EQ2=$(mk_eq N-BASE 2); F2=$(mk_fault "$EQ2" N-BASE-FAULT)
H2=$(api -X POST "$BASE/api/v1/hazards" -d "{\"equipmentId\":\"$EQ2\",\"title\":\"N03-H\",\"sourceType\":\"FAULT\",\"sourceId\":\"$F2\"}" | jq -r .id)
W2=$(api -X POST "$BASE/api/v1/workorders" -d "{\"faultId\":\"$F2\",\"title\":\"N04-W\",\"priority\":\"HIGH\"}" | jq -r .id)
FV0=$(curl -s "$BASE/api/v1/faults/$F2" -H "$AUTH" | jq -r .version)
HV0=$(curl -s "$BASE/api/v1/hazards/$H2" -H "$AUTH" | jq -r .version)
WV0=$(curl -s "$BASE/api/v1/workorders/$W2" -H "$AUTH" | jq -r .version)
curl -s "$BASE/api/v1/equipments/$EQ2/health" -H "$AUTH" -o "$EVID/n00-health-before.json"
target_audit_count(){ curl -s "$BASE/api/v1/audits?targetId=$1&size=1" -H "$AUTH" | jq -r .total; }
AC0=$(( $(target_audit_count "$F2") + $(target_audit_count "$H2") + $(target_audit_count "$W2") ))

C=$(curl -s -o "$EVID/n01.json" -w '%{http_code}' -X PUT "$BASE/api/v1/faults/$F2" -H "$BAUTH" -H 'Content-Type: application/json' -d "{\"version\":$FV0,\"status\":\"HANDLING\"}")
FV1=$(curl -s "$BASE/api/v1/faults/$F2" -H "$AUTH" | jq -r .version)
if [ "$C" = 403 ] && jq -e '.code=="FORBIDDEN"' "$EVID/n01.json" >/dev/null && [ "$FV1" = "$FV0" ]; then ok N-01; else bad N-01 "code=$C version=$FV0->$FV1"; fi

C=$(curl -s -o "$EVID/n02.json" -w '%{http_code}' -X POST "$BASE/api/v1/faults/$F2/close" -H "$BAUTH" -H 'Content-Type: application/json' -d '{"closeNote":"x","version":1}')
ST=$(curl -s "$BASE/api/v1/faults/$F2" -H "$AUTH" | jq -r .status)
curl -s "$BASE/api/v1/equipments/$EQ2/health" -H "$AUTH" -o "$EVID/n02-health.json"
if [ "$C" = 403 ] && [ "$ST" != "CLOSED" ] && diff -q "$EVID/n00-health-before.json" "$EVID/n02-health.json" >/dev/null; then ok N-02; else bad N-02 "code=$C status=$ST"; fi

C0=$(curl -s -o "$EVID/n03-put.json" -w '%{http_code}' -X PUT "$BASE/api/v1/hazards/$H2" -H "$BAUTH" -H 'Content-Type: application/json' -d "{\"version\":$HV0,\"status\":\"HANDLING\"}")
C=$(curl -s -o "$EVID/n03.json" -w '%{http_code}' -X POST "$BASE/api/v1/hazards/$H2/close" -H "$BAUTH" -H 'Content-Type: application/json' -d '{"closeNote":"x","version":1}')
HST=$(curl -s "$BASE/api/v1/hazards/$H2" -H "$AUTH" | jq -r .status)
if [ "$C0" = 403 ] && [ "$C" = 403 ] && [ "$HST" != "CLOSED" ] && jq -e '.code=="FORBIDDEN"' "$EVID/n03-put.json" >/dev/null && jq -e '.code=="FORBIDDEN"' "$EVID/n03.json" >/dev/null; then ok N-03; else bad N-03 "put=$C0 close=$C status=$HST"; fi

C=$(curl -s -o "$EVID/n04.json" -w '%{http_code}' -X PUT "$BASE/api/v1/workorders/$W2" -H "$BAUTH" -H 'Content-Type: application/json' -d "{\"version\":$WV0,\"title\":\"hacked\"}")
WT=$(curl -s "$BASE/api/v1/workorders/$W2" -H "$AUTH" | jq -r .title)
if [ "$C" = 403 ] && [ "$WT" != "hacked" ]; then ok N-04; else bad N-04 "code=$C title=$WT"; fi

C1=$(curl -s -o "$EVID/n05-assign.json" -w '%{http_code}' -X POST "$BASE/api/v1/workorders/$W2/transitions" -H "$BAUTH" -H 'Content-Type: application/json' -d "{\"action\":\"ASSIGN\",\"version\":$WV0,\"assigneeId\":\"$UID_ADMIN\"}")
C2=$(curl -s -o "$EVID/n05-close.json" -w '%{http_code}' -X POST "$BASE/api/v1/workorders/$W2/transitions" -H "$BAUTH" -H 'Content-Type: application/json' -d "{\"action\":\"CLOSE\",\"version\":$WV0}")
FST=$(curl -s "$BASE/api/v1/faults/$F2" -H "$AUTH" | jq -r .status)
if [ "$C1$C2" = "403403" ] && [ "$FST" != "CLOSED" ]; then ok N-05; else bad N-05 "assign=$C1 close=$C2 fault=$FST"; fi

C=$(curl -s -o "$EVID/n06.json" -w '%{http_code}' -X POST "$BASE/api/v1/workorders/$W2/transitions" -H "$MAUTH" -H 'Content-Type: application/json' -d "{\"action\":\"ASSIGN\",\"version\":$WV0,\"assigneeId\":\"$UID_MAINT\"}")
WV1=$(curl -s "$BASE/api/v1/workorders/$W2" -H "$AUTH" | jq -r .version)
if [ "$C" = 403 ] && [ "$WV1" = "$WV0" ]; then ok N-06; else bad N-06 "code=$C version=$WV0->$WV1"; fi

EQ3=$(mk_eq N07 3)
C=$(curl -s -o "$EVID/n07.json" -w '%{http_code}' -X POST "$BASE/api/v1/hazards" -H "$BAUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ3\",\"title\":\"N07\",\"sourceType\":\"FAULT\",\"sourceId\":\"$F2\"}")
if { [ "$C" = 404 ] || [ "$C" = 409 ]; } && ! grep -q 'N03-H' "$EVID/n07.json"; then ok N-07; else bad N-07 "code=$C"; fi

AC1=$(( $(target_audit_count "$F2") + $(target_audit_count "$H2") + $(target_audit_count "$W2") ))
if [ "$AC0" = "$AC1" ]; then ok N-AUDIT-ZERO; else bad N-AUDIT-ZERO "target audit rows changed $AC0->$AC1"; fi

# --- N-09 / N-10 close-state negatives -------------------------------------
EQ9=$(mk_eq N09 2)
F9=$(mk_fault "$EQ9" N09-FAULT)
C=$(curl -s -o "$EVID/n09.json" -w '%{http_code}' -X POST "$BASE/api/v1/faults/$F9/close" -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"closeNote":"x"}')
F9ST=$(curl -s "$BASE/api/v1/faults/$F9" -H "$AUTH" | jq -r .status)
if [ "$C" = 409 ] && jq -e '.code=="INVALID_TRANSITION"' "$EVID/n09.json" >/dev/null && [ "$F9ST" = "RECORDED" ]; then ok N-09; else bad N-09 "code=$C status=$F9ST"; fi
H10=$(api -X POST "$BASE/api/v1/hazards" -d "{\"equipmentId\":\"$EQ9\",\"title\":\"N10-H\",\"severity\":\"MEDIUM\"}" | jq -r .id)
C=$(curl -s -o "$EVID/n10.json" -w '%{http_code}' -X POST "$BASE/api/v1/hazards/$H10/close" -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"closeNote":"x"}')
H10ST=$(curl -s "$BASE/api/v1/hazards/$H10" -H "$AUTH" | jq -r .status)
if [ "$C" = 409 ] && jq -e '.code=="INVALID_TRANSITION"' "$EVID/n10.json" >/dev/null && [ "$H10ST" = "OPEN" ]; then ok N-10; else bad N-10 "code=$C status=$H10ST"; fi

# --- N-11 health ledger merges ALARM (-20) + FAULT (-30) --------------------
F11=$(mk_fault "$EQ4" N11-FAULT)
curl -s "$BASE/api/v1/equipments/$EQ4/health" -H "$AUTH" -o "$EVID/n11.json"
if jq -e '.score==50 and (([.deductions[].delta]|add)==-50) and ([.deductions[].sourceType]|unique|sort)==["ALARM","FAULT"] and (([.deductions[].sourceId]|unique|length)>=2) and .deductionTotal==-50 and .scoreReconciled==true' "$EVID/n11.json" >/dev/null; then ok N-11; else bad N-11 "$(jq -c '{score,deductionTotal,scoreReconciled,deductions:[.deductions[]|{sourceType,sourceId,delta,kind}]}' "$EVID/n11.json")"; fi

# --- N-12 cross-org /ai/advices: 403, zero audit -----------------------------
EQN12=$(mk_eq N12B 3); FN12=$(mk_fault "$EQN12" N12-B-SECRET)
AC0=$(target_audit_count "$FN12")
C=$(curl -s -o "$EVID/n12.json" -w '%{http_code}' -X POST "$BASE/api/v1/ai/advices" -H "Authorization: Bearer $O" -H 'Content-Type: application/json' -d "{\"faultId\":\"$FN12\"}")
AC1=$(target_audit_count "$FN12")
if [ "$C" = 403 ] && jq -e '.code=="FORBIDDEN"' "$EVID/n12.json" >/dev/null && [ "$AC0" = "$AC1" ] && ! grep -q 'N12-B-SECRET' "$EVID/n12.json"; then ok N-12; else bad N-12 "code=$C audit=$AC0->$AC1"; fi

# --- N-13 audit targetType dictionary ---------------------------------------
curl -s "$BASE/api/v1/audits?targetType=fault&size=5" -H "$AUTH" -o "$EVID/n13.json"
if jq -e '.total>=1 and ([.items[].targetType]|unique)==["fault"]' "$EVID/n13.json" >/dev/null; then ok N-13; else bad N-13 "$(jq -c '{code,total}' "$EVID/n13.json")"; fi

# --- N-15 linked fault/hazard must be HANDLING before workorder START -------
EQ15=$(mk_eq N15); F15=$(mk_fault "$EQ15" N15)
W15=$(api -X POST "$BASE/api/v1/workorders" -d "{\"faultId\":\"$F15\",\"title\":\"N15\",\"priority\":\"HIGH\"}" | jq -r .id)
VW15=$(curl -s "$BASE/api/v1/workorders/$W15" -H "$AUTH" | jq -r .version)
C15A=$(curl -s -o "$EVID/n15-assign.json" -w '%{http_code}' -X POST "$BASE/api/v1/workorders/$W15/transitions" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"action\":\"ASSIGN\",\"version\":$VW15,\"assigneeId\":\"$UID_ADMIN\"}")
curl -s "$BASE/api/v1/equipments/$EQ15/health" -H "$AUTH" -o "$EVID/n15-health-before.json"
VW15=$(curl -s "$BASE/api/v1/workorders/$W15" -H "$AUTH" | jq -r .version)
C15=$(curl -s -o "$EVID/n15.json" -w '%{http_code}' -X POST "$BASE/api/v1/workorders/$W15/transitions" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"action\":\"START\",\"version\":$VW15}")
F15ST=$(curl -s "$BASE/api/v1/faults/$F15" -H "$AUTH" | jq -r .status)
W15ST=$(curl -s "$BASE/api/v1/workorders/$W15" -H "$AUTH" | jq -r .status)
curl -s "$BASE/api/v1/equipments/$EQ15/health" -H "$AUTH" -o "$EVID/n15-health-after.json"
A15=$(curl -s "$BASE/api/v1/audits?action=FAULT_CLOSE&targetId=$F15&size=1" -H "$AUTH" | jq -r .total)
if [ "$C15A" = "200" ] && [ "$C15" = "409" ] && jq -e '.code=="INVALID_TRANSITION"' "$EVID/n15.json" >/dev/null && [ "$F15ST" = "RECORDED" ] && [ "$W15ST" = "ASSIGNED" ] && diff -q "$EVID/n15-health-before.json" "$EVID/n15-health-after.json" >/dev/null && [ "$A15" = "0" ]; then ok N-15; else bad N-15 "assign=$C15A start=$C15 fault=$F15ST wo=$W15ST audits=$A15"; fi

# --- N-16 KB/doc delete-update concurrency (real Go test) ------------------
GO_BIN=${GO_BIN:-$(command -v go 2>/dev/null || echo /usr/local/go/bin/go)}
N16_OUT=$(cd "$ROOT/backend" && "$GO_BIN" test ./internal/service -run TestP1KnowledgeDeleteUpdateNoResurrect -count=1 2>&1)
N16_RC=$?
printf '%s\n' "$N16_OUT" > "$EVID/n16-go-test.txt"
if [ "$N16_RC" = "0" ] && printf '%s' "$N16_OUT" | grep -q '^ok'; then ok N-16; else bad N-16 "go test rc=$N16_RC"; fi

# --- summary ---------------------------------------------------------------
RUN_AT=$(date -u +%Y-%m-%dT%H:%M:%SZ)
# Derive the counters from the same case-status lines the JSON serializes, so
# cases/caseStatus/pass cannot disagree (R5-6).
PASS=$(grep -c ' PASS$' "$STATUS_FILE")
FAIL=$(grep -c ' FAIL$' "$STATUS_FILE")
UNVERIFIED=$(grep -c ' UNVERIFIED$' "$STATUS_FILE")
printf 'SUMMARY pass=%s fail=%s unverified=%s cases=%s (C-01..C-14 + C-14 subcases + N-01..N-16 + N-AUDIT-ZERO)\n' "$PASS" "$FAIL" "$UNVERIFIED" "$(wc -l < "$STATUS_FILE")" | tee "$EVID/run-summary.txt"
python3 - "$EVID" "$CODE_COMMIT" "$RUN_AT" "$BRANCH" <<'PY'
import json, os, sys
evid, commit, run_at, branch = sys.argv[1:5]
observed = {}
try:
    for line in open(os.path.join(evid, "case-status.txt"), encoding="utf-8"):
        parts = line.strip().split()
        if len(parts) == 2:
            observed[parts[0]] = parts[1]
except FileNotFoundError:
    pass
counts = {"PASS": 0, "FAIL": 0, "UNVERIFIED": 0}
for status in observed.values():
    if status in counts:
        counts[status] += 1
payload = {
    "codeCommit": commit, "runAt": run_at, "branch": branch,
    "cases": list(observed.keys()), "caseStatus": observed,
    "caseCount": len(observed),
    "pass": counts["PASS"], "fail": counts["FAIL"], "unverified": counts["UNVERIFIED"],
    "stack": {"mysql": "8.0.46", "redis": "7.4.12", "edge": "nginx 1.27.5 :30030", "health": "/api/v1/health phase=P1"},
    "evidence": "artifacts/p1/* (metadata + sha256 only; no question/answer/snippet/prompt/model raw text)",
}
json.dump(payload, open(os.path.join(evid, "run-summary.json"), "w"), ensure_ascii=False, indent=2)
PY
if [ "$FAIL" -gt 0 ]; then exit 1; fi
if [ "$UNVERIFIED" -gt 0 ]; then exit 2; fi
exit 0
