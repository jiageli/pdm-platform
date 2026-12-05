# P1 C-01..C-14 + N-01..N-08 acceptance against a real compose stack.
# Requires deploy/.env-style values in the environment (never on disk in the
# repo), a reachable $BASE, docker/compose for the C-06 timeout probe, and jq.
# JWTs stay in shell variables; only the sha256 digest is written to artifacts.
#!/usr/bin/env bash
set -uo pipefail
BASE=${PDM_ACCEPT_BASE:-http://127.0.0.1:30030}
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
EVID=${PDM_EVID_DIR:-$ROOT/artifacts/p1}
PROJECT=${PDM_COMPOSE_PROJECT:-p1accept}
COMPOSE=(docker-compose -p "$PROJECT" -f "$ROOT/deploy/docker-compose.yml")
mkdir -p "$EVID"
if [ -f /tmp/pdm-accept.env ]; then set -a; . /tmp/pdm-accept.env; set +a; fi
SUF=$(date +%s)
PASS=0; FAIL=0; UNVERIFIED=0
ok(){ echo "PASS $1"; PASS=$((PASS+1)); }
bad(){ echo "FAIL $1: $2"; FAIL=$((FAIL+1)); }
unverified(){ echo "UNVERIFIED $1: $2"; UNVERIFIED=$((UNVERIFIED+1)); }
login(){ curl -s -X POST "$BASE/api/v1/auth/login" -H 'Content-Type: application/json' -d "{\"username\":\"$1\",\"password\":\"$PDM_SEED_PASSWORD\"}" | jq -r .token; }
A=$(login admin); V=$(login viewer); M=$(login maint); O=$(login operator); B=$(login mgr-b)
AUTH="Authorization: Bearer $A"; BAUTH="Authorization: Bearer $B"; MAUTH="Authorization: Bearer $M"
[ -n "$A" ] && [ "$A" != null ] || { echo "login failed"; exit 1; }
printf %s "$A" | sha256sum | cut -c1-12 > "$EVID/admin-token.digest"
UID_ADMIN=$(curl -s "$BASE/api/v1/auth/me" -H "$AUTH" | jq -r .user.id)
UID_MAINT=$(curl -s "$BASE/api/v1/auth/me" -H "$MAUTH" | jq -r .user.id)

api(){ curl -s -H "$AUTH" -H 'Content-Type: application/json' "$@"; }
mk_eq(){ api -X POST "$BASE/api/v1/equipments" -d "{\"code\":\"$1-$SUF\",\"name\":\"$1\",\"type\":\"PUMP\",\"orgId\":\"${2:-1}\"}" | jq -r .id; }
mk_param(){ api -X POST "$BASE/api/v1/parameters" -d "{\"paramCode\":\"$1_$SUF\",\"name\":\"$1\",\"unit\":\"mm/s\",\"valueType\":\"FLOAT\"}" | jq -r .paramCode; }
mk_sensor(){ api -X POST "$BASE/api/v1/sensors" -d "{\"sensorSn\":\"$1-$SUF\",\"type\":\"VIBRATION\",\"equipmentId\":\"$2\",\"paramCodes\":[\"$3\"]}" | jq -r .id; }
mk_point(){ api -X POST "$BASE/api/v1/points" -d "{\"equipmentId\":\"$2\",\"pointCode\":\"$1\",\"name\":\"$1\",\"sensorId\":\"$3\",\"paramCode\":\"$4\",\"speedHz\":30}" | jq -r .id; }
mk_fault(){ api -X POST "$BASE/api/v1/faults" -d "{\"equipmentId\":\"$1\",\"faultCode\":\"$2\",\"faultName\":\"$2\"}" | jq -r .id; }
wait_health(){ for _ in $(seq 1 40); do curl -fsS "$BASE/api/v1/health" >/dev/null 2>&1 && return 0; sleep 1; done; return 1; }

# C-01
EQ=$(mk_eq C01); curl -s -X POST "$BASE/api/v1/ai/diagnoses" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_082\"}" -o "$EVID/c01.json"
if jq -e '(.faultIds|length)>0 and .mechanism.mode=="STUB" and .mechanism.mock==true and (.mechanism.faults[0].probability==0.82)' "$EVID/c01.json" >/dev/null; then
  F=$(jq -r '.faultIds[0]' "$EVID/c01.json")
  curl -s "$BASE/api/v1/faults/$F" -H "$AUTH" -o "$EVID/c01-fault.json"
  if jq -e '.faultNo and .equipmentId and .orgId and .source=="MECHANISM" and .confidence==0.82 and .status=="CONFIRMED" and .occurredAt' "$EVID/c01-fault.json" >/dev/null; then ok C-01; else bad C-01 "$(cat "$EVID/c01-fault.json")"; fi
else bad C-01 "$(cat "$EVID/c01.json")"; fi

# C-02 / C-03
EQ=$(mk_eq C02); curl -s -X POST "$BASE/api/v1/ai/diagnoses" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_065\"}" -o "$EVID/c02.json"
ALCNT=$(curl -s "$BASE/api/v1/alarms?deviceId=$EQ" -H "$AUTH" | jq .total)
if jq -e '.confidenceLabel=="SUSPECTED" and .disposition=="OBSERVING"' "$EVID/c02.json" >/dev/null && [ "$ALCNT" -eq 0 ]; then ok C-02; else bad C-02 "alarms=$ALCNT $(cat "$EVID/c02.json")"; fi
EQ=$(mk_eq C03); curl -s -X POST "$BASE/api/v1/ai/diagnoses" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_055\"}" -o "$EVID/c03.json"
ALCNT=$(curl -s "$BASE/api/v1/alarms?deviceId=$EQ" -H "$AUTH" | jq .total)
if jq -e '.confidenceLabel=="RECORDED" and .disposition=="RECORDED"' "$EVID/c03.json" >/dev/null && [ "$ALCNT" -eq 0 ]; then ok C-03; else bad C-03 "alarms=$ALCNT $(cat "$EVID/c03.json")"; fi

# C-04 severe alarm -> automatic advice
EQ=$(mk_eq C04); P=$(mk_param C04_VIB); S=$(mk_sensor C04-S "$EQ" "$P"); PT=$(mk_point C04-PT "$EQ" "$S" "$P")
api -X PUT "$BASE/api/v1/points/$PT/thresholds" -d '{"version":1,"levels":[{"level":"WARNING","direction":"HIGH","op":"GT","value":3},{"level":"ALARM","direction":"HIGH","op":"GT","value":4},{"level":"CRITICAL","direction":"HIGH","op":"GT","value":5},{"level":"STOP","direction":"HIGH","op":"GT","value":6}]}' >/dev/null
for i in 1 2 3; do TS=$(date -u -d "+$i seconds" +%Y-%m-%dT%H:%M:%S.000Z); api -X POST "$BASE/api/v1/telemetry/points" -d "{\"batchId\":\"c04-$i-$SUF\",\"deviceId\":\"$EQ\",\"points\":[{\"pointId\":\"$PT\",\"ts\":\"$TS\",\"value\":9}]}" >/dev/null; done
AL=""; for _ in $(seq 1 10); do AL=$(curl -s "$BASE/api/v1/alarms?deviceId=$EQ&level=STOP" -H "$AUTH" | jq -r '.items[0].id // empty'); [ -n "$AL" ] && break; sleep 1; done
AD=""; for _ in $(seq 1 10); do AD=$(curl -s "$BASE/api/v1/ai/advices?alarmId=$AL" -H "$AUTH" | jq -r '.items[0].id // empty'); [ -n "$AD" ] && break; sleep 2; done
curl -s "$BASE/api/v1/ai/advices/$AD" -H "$AUTH" -o "$EVID/c04.json"
curl -s "$BASE/api/v1/alarms?deviceId=$EQ&level=STOP" -H "$AUTH" -o "$EVID/c04-alarm.json"
if [ -n "$AD" ] && jq -e '(.analysis|length)<=300 and (.actions|length)>=1 and (.suggestions|length)>=1 and (.actions[0].action and .actions[0].object and .actions[0].frequency and .actions[0].deadline)' "$EVID/c04.json" >/dev/null; then ok C-04; else bad C-04 "alarm=$AL advice=$AD $(cat "$EVID/c04.json")"; fi

# C-05 safety block
curl -s -X POST "$BASE/api/v1/ai/qa" -H "$AUTH" -H 'Content-Type: application/json' -d '{"question":"带电拆检轴承","webEnabled":false}' -o "$EVID/c05.json"
if jq -e '.status=="BLOCKED" and .blocked==true and (.safetyNotice|test("停电|验电|挂牌上锁")) and ((.answer|test("带电拆检|带电作业步骤"))|not)' "$EVID/c05.json" >/dev/null; then ok C-05; else bad C-05 "$(cat "$EVID/c05.json")"; fi

# C-06 10s timeout -> DEGRADED with AI 生成失败 + retry. The blackhole is a
# local test fixture (no external network, no real credential).
if command -v docker >/dev/null 2>&1; then
  docker rm -f p1-blackhole >/dev/null 2>&1 || true
  docker run -d --name p1-blackhole --network "${PROJECT}_pdm-internal" python:3.11-slim \
    python3 -c 'import socket,time; s=socket.socket(); s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1); s.bind(("0.0.0.0",9099)); s.listen(2); c,_=s.accept(); time.sleep(40)' >/dev/null 2>&1
  PDM_LLM_BASE_URL=http://p1-blackhole:9099/v1/chat/completions PDM_LLM_API_KEY=timeout-test-only \
  PDM_LLM_MODEL=timeout-probe PDM_LLM_FALLBACK_BASE_URL= PDM_LLM_FALLBACK_API_KEY= PDM_LLM_FALLBACK_MODEL= \
  PDM_AI_ENABLE_V1=true "${COMPOSE[@]}" up -d --no-deps --force-recreate ai >/dev/null 2>&1
  for _ in $(seq 1 30); do curl -fsS "${PDM_AI_HEALTH:-http://127.0.0.1:8090/health}" >/dev/null 2>&1 && break; sleep 1; done
  EQ=$(mk_eq C06); D=$(curl -s -X POST "$BASE/api/v1/ai/diagnoses" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_082\"}" | jq -r .diagnosisId)
  T0=$(date +%s); curl -s -X POST "$BASE/api/v1/ai/advices" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"diagnosisId\":\"$D\"}" -o "$EVID/c06.json"; T1=$(date +%s)
  RT=$(curl -s -o "$EVID/c06-retry.json" -w '%{http_code}' -X POST "$BASE/api/v1/ai/advices/$(jq -r .id "$EVID/c06.json")/retry" -H "$AUTH")
  printf 'elapsed=%s retry=%s\n' "$((T1-T0))" "$RT" > "$EVID/c06-meta.txt"
  if [ $((T1-T0)) -le 13 ] && jq -e '.status=="DEGRADED" and (.degradedReason|test("AI 生成失败")) and .retryable==true' "$EVID/c06.json" >/dev/null && [ "$RT" = 200 ]; then ok C-06; else bad C-06 "elapsed=$((T1-T0)) retry=$RT $(cat "$EVID/c06.json")"; fi
  docker rm -f p1-blackhole >/dev/null 2>&1 || true
  # Restore the normal AI service environment for C-08/C-14.
  PDM_AI_ENABLE_V1=true "${COMPOSE[@]}" up -d --no-deps --force-recreate ai >/dev/null 2>&1
  for _ in $(seq 1 30); do curl -fsS "${PDM_AI_HEALTH:-http://127.0.0.1:8090/health}" >/dev/null 2>&1 && break; sleep 1; done
else
  bad C-06 "docker unavailable; timeout probe not executed"
fi

# C-07 no mechanism -> 409, llmCalled=false in audit
EQ=$(mk_eq C07); F=$(mk_fault "$EQ" MANUAL)
CODE=$(curl -s -w '%{http_code}' -X POST "$BASE/api/v1/ai/advices" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"faultId\":\"$F\"}" -o "$EVID/c07.txt")
curl -s "$BASE/api/v1/audits?action=AI_ADVICE&targetId=$F&size=5" -H "$AUTH" -o "$EVID/c07-audit.json"
if [ "$CODE" = "409" ] && grep -q 'MECHANISM_REQUIRED' "$EVID/c07.txt" && jq -e '[.items[].after.llmCalled]|any(.==false)' "$EVID/c07-audit.json" >/dev/null; then ok C-07; else bad C-07 "code=$CODE $(cat "$EVID/c07.txt")"; fi

# C-08 citation -> source
curl -s -X POST "$BASE/api/v1/ai/qa" -H "$AUTH" -H 'Content-Type: application/json' -d '{"question":"轴承温度高怎么处理","knowledgeBaseIds":["rotating-equipment"],"webEnabled":false,"topK":5}' -o "$EVID/c08.json"
if jq -e '(.answer|length)>0 and (.citations|length)>=1 and .citations[0].sourceId=="KB-ROT-001" and .citations[0].documentUrl' "$EVID/c08.json" >/dev/null; then
  curl -s "$BASE$(jq -r '.citations[0].documentUrl' "$EVID/c08.json")" -H "$AUTH" -o "$EVID/c08-source.txt"
  if grep -q '轴承' "$EVID/c08-source.txt" && ! jq -e '.citations[]?.sourceId=="KB-P1-001"' "$EVID/c08.json" >/dev/null; then ok C-08; else bad C-08 "source or fabricated citation"; fi
else bad C-08 "$(cat "$EVID/c08.json")"; fi

# C-09 selected KB only, web disabled
curl -s -X POST "$BASE/api/v1/knowledge/search" -H "$AUTH" -H 'Content-Type: application/json' -d '{"query":"轴承","knowledgeBaseIds":["rotating-equipment"],"webEnabled":false,"topK":5}' -o "$EVID/c09.json"
WEBCODE=$(curl -s -o "$EVID/c09-web.json" -w '%{http_code}' -X POST "$BASE/api/v1/knowledge/search" -H "$AUTH" -H 'Content-Type: application/json' -d '{"query":"轴承","knowledgeBaseIds":["rotating-equipment"],"webEnabled":true}')
if jq -e '(.items|length)>=1 and ([.items[].knowledgeBaseId]|unique)==["rotating-equipment"]' "$EVID/c09.json" >/dev/null && [ "$WEBCODE" = "400" ] && jq -e '.code=="WEB_DISABLED"' "$EVID/c09-web.json" >/dev/null; then ok C-09; else bad C-09 "web=$WEBCODE $(cat "$EVID/c09.json")"; fi

# C-10 sessions/history/feedback/delete with pagination
SID=$(api -X POST "$BASE/api/v1/ai/qa/sessions" -d '{"title":"C10"}' | jq -r .id)
MSG=$(curl -s -X POST "$BASE/api/v1/ai/qa" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"sessionId\":\"$SID\",\"question\":\"轴承温度高怎么处理\",\"webEnabled\":false}" | jq -r .messageId)
curl -s "$BASE/api/v1/ai/qa/sessions/$SID/messages?page=1&size=20" -H "$AUTH" -o "$EVID/c10.json"
FB1=$(curl -s -o "$EVID/c10-fb.json" -w '%{http_code}' -X POST "$BASE/api/v1/ai/qa/messages/$MSG/feedback" -H "$AUTH" -H 'Content-Type: application/json' -d '{"rating":"HELPFUL"}')
FB2=$(curl -s -o "$EVID/c10-other.json" -w '%{http_code}' -X POST "$BASE/api/v1/ai/qa/messages/$MSG/feedback" -H "Authorization: Bearer $O" -H 'Content-Type: application/json' -d '{"rating":"NOT_HELPFUL"}')
DEL=$(curl -s -o /dev/null -w '%{http_code}' -X DELETE "$BASE/api/v1/ai/qa/sessions/$SID" -H "$AUTH")
GONE=$(curl -s -o /dev/null -w '%{http_code}' "$BASE/api/v1/ai/qa/sessions/$SID" -H "$AUTH")
if jq -e '.total>=2 and (.items|length)<=20' "$EVID/c10.json" >/dev/null && [ "$FB1" = 200 ] && [ "$FB2" = 404 ] && [ "$DEL" = 204 ] && [ "$GONE" = 404 ]; then ok C-10; else bad C-10 "fb1=$FB1 fb2=$FB2 del=$DEL gone=$GONE $(cat "$EVID/c10.json")"; fi

# C-11 KB CRUD + search top5 + soft-delete invisible
KBCODE="C11-KB-$SUF"; KB=$(api -X POST "$BASE/api/v1/knowledge-bases" -d "{\"code\":\"$KBCODE\",\"name\":\"C11\"}" | jq -r .id)
DOC=$(api -X POST "$BASE/api/v1/knowledge-bases/$KB/documents" -d '{"sourceId":"KB-C11-001","title":"C11","content":"唯一词ZQ11 轴承温度处理 先停机确认"}' | jq -r .id)
curl -s -X POST "$BASE/api/v1/knowledge/search" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"query\":\"ZQ11\",\"knowledgeBaseIds\":[\"$KBCODE\"],\"topK\":5}" -o "$EVID/c11.json"
DELDOC=$(curl -s -o /dev/null -w '%{http_code}' -X DELETE "$BASE/api/v1/knowledge-bases/$KB/documents/$DOC" -H "$AUTH")
curl -s -X POST "$BASE/api/v1/knowledge/search" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"query\":\"ZQ11\",\"knowledgeBaseIds\":[\"$KBCODE\"],\"topK\":5}" -o "$EVID/c11-after.json"
if jq -e '(.items|length)>=1 and .items[0].chunkId' "$EVID/c11.json" >/dev/null && [ "$DELDOC" = 204 ] && jq -e '.total==0' "$EVID/c11-after.json" >/dev/null; then ok C-11; else bad C-11 "del=$DELDOC"; fi

# C-12 alarm -> fault -> workorder -> close -> archive
AL=$(curl -s "$BASE/api/v1/alarms?level=STOP&size=1" -H "$AUTH" | jq -r '.items[0].id')
F=$(curl -s -X POST "$BASE/api/v1/alarms/$AL/fault" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' | jq -r .id)
W=$(api -X POST "$BASE/api/v1/workorders" -d "{\"faultId\":\"$F\",\"title\":\"C12检修\",\"priority\":\"HIGH\"}" | jq -r .id)
C12OK=1
for ACT in ASSIGN START COMPLETE CLOSE; do
  VV=$(curl -s "$BASE/api/v1/workorders/$W" -H "$AUTH" | jq -r .version)
  CODE=$(curl -s -o "$EVID/c12-$ACT.json" -w '%{http_code}' -X POST "$BASE/api/v1/workorders/$W/transitions" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"action\":\"$ACT\",\"version\":$VV,\"assigneeId\":\"$UID_ADMIN\"}")
  [ "$CODE" = 200 ] || { bad C-12 "transition $ACT code=$CODE $(cat "$EVID/c12-$ACT.json")"; C12OK=0; break; }
done
curl -s "$BASE/api/v1/faults/$F" -H "$AUTH" -o "$EVID/c12-fault.json"
EQ=$(jq -r .equipmentId "$EVID/c12-fault.json")
curl -s "$BASE/api/v1/equipments/$EQ/archive?eventTypes=FAULT,WORKORDER&page=1&size=50" -H "$AUTH" -o "$EVID/c12-archive.json"
if [ "$C12OK" = 1 ] && jq -e '.status=="CLOSED"' "$EVID/c12-fault.json" >/dev/null && jq -e '([.items[].eventType]|unique|length)>=2' "$EVID/c12-archive.json" >/dev/null; then ok C-12; fi

# C-13 VIEWER diagnosis/KB write -> 403
C13D=$(curl -s -o "$EVID/c13-diag.json" -w '%{http_code}' -X POST "$BASE/api/v1/ai/diagnoses" -H "Authorization: Bearer $V" -H 'Content-Type: application/json' -d '{"equipmentId":"1","mockScenario":"GEAR_TOOTH_082"}')
C13K=$(curl -s -o "$EVID/c13-kb.json" -w '%{http_code}' -X POST "$BASE/api/v1/knowledge-bases" -H "Authorization: Bearer $V" -H 'Content-Type: application/json' -d '{"code":"C13-KB","name":"C13"}')
if [ "$C13D" = 403 ] && [ "$C13K" = 403 ] && jq -e '.code=="FORBIDDEN"' "$EVID/c13-diag.json" >/dev/null && jq -e '.code=="FORBIDDEN"' "$EVID/c13-kb.json" >/dev/null; then ok C-13; else bad C-13 "diag=$C13D kb=$C13K"; fi

# C-14 mock mechanism (always) and real LLM categories when keys are injected.
sanitize_advice(){
  local full=$1 out=$2
  jq --arg hash "$(sha256sum "$full" | cut -d' ' -f1)"     '{status,source,modelVersion,degradedReason,retryable,latencyMs,citationMode,
      citations:(.citations|length),analysisLength:(.analysis|length),
      suggestions:(.suggestions|length),actions:(.actions|length),responseSha256:$hash}' "$full" > "$out"
}
advice_once(){
  local diagnosis=$1 out=$2
  curl -s -X POST "$BASE/api/v1/ai/advices" -H "$AUTH" -H 'Content-Type: application/json' \
    -d "{\"diagnosisId\":\"$diagnosis\"}" -o /tmp/p1-c14-full.json
  sanitize_advice /tmp/p1-c14-full.json "$out"
  rm -f /tmp/p1-c14-full.json
}
recreate_ai(){ "${COMPOSE[@]}" up -d --no-deps --force-recreate ai >/dev/null 2>&1; for _ in $(seq 1 40); do curl -fsS "${PDM_AI_HEALTH:-http://127.0.0.1:8090/health}" >/dev/null 2>&1 && return 0; sleep 1; done; return 1; }
EQ=$(mk_eq C14); curl -s -X POST "$BASE/api/v1/ai/diagnoses" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_082\"}" -o "$EVID/c14-mock.json"
D=$(jq -r .diagnosisId "$EVID/c14-mock.json")
if jq -e '.mechanism.mode=="STUB" and .mechanism.mock==true' "$EVID/c14-mock.json" >/dev/null; then ok C-14-mock; else bad C-14-mock "$(cat "$EVID/c14-mock.json")"; fi
if [ -n "${PDM_LLM_API_KEY:-}" ] && [ -n "${PDM_LLM_BASE_URL:-}" ]; then
  # 4.1 Primary success through the backend, auditing llmCalled/provider.
  PDM_AI_ENABLE_V1=true recreate_ai || true
  REAL_OK=0
  for _ in 1 2 3; do
    advice_once "$D" "$EVID/c14-real.json"
    if jq -e '.status=="OK" and .source=="MODEL"' "$EVID/c14-real.json" >/dev/null; then REAL_OK=1; break; fi
    sleep 2
  done
  curl -s "$BASE/api/v1/audits?action=AI_ADVICE&size=1" -H "$AUTH" | jq '{total,after:.items[0].after}' > "$EVID/c14-audit.json"
  if [ "$REAL_OK" = 1 ] && jq -e '.after.llmCalled==true and .after.provider and .after.status=="OK"' "$EVID/c14-audit.json" >/dev/null; then ok C-14-real-primary; else bad C-14-real-primary "audit=$(cat "$EVID/c14-audit.json") advice=$(cat "$EVID/c14-real.json")"; fi

  # 4.2 Primary failure -> real fallback (connection refused, no external call).
  if [ -n "${PDM_LLM_FALLBACK_API_KEY:-}" ] && [ -n "${PDM_LLM_FALLBACK_BASE_URL:-}" ]; then
    PDM_LLM_BASE_URL=http://127.0.0.1:9/v1/chat/completions PDM_LLM_API_KEY=primary-fail-test-only \
      PDM_AI_ENABLE_V1=true recreate_ai || true
    # Probe the AI service directly: failover happens inside the AI router,
    # whose 12 s total budget is wider than backend's 11 s proxy budget.
    curl -s -X POST http://127.0.0.1:8090/v1/qa -H "Authorization: Bearer $PDM_AI_API_TOKEN" \
      -H 'Content-Type: application/json' -d '{"question":"轴承温度高怎么处理","knowledgeBaseIds":["rotating-equipment"],"webEnabled":false,"topK":5}' -o /tmp/p1-failover-full.json
    jq --arg hash "$(sha256sum /tmp/p1-failover-full.json | cut -d' ' -f1)" \
      '{status,source,modelVersion,degradedReason,answerLength:(.answer|length),citationCount:(.citations|length),responseSha256:$hash}' \
      /tmp/p1-failover-full.json > "$EVID/c14-real-failover.json"
    rm -f /tmp/p1-failover-full.json
    if jq -e '.status=="OK" and .source=="MODEL"' "$EVID/c14-real-failover.json" >/dev/null; then ok C-14-real-failover; else bad C-14-real-failover "$(cat "$EVID/c14-real-failover.json")"; fi

    # 4.3 Consecutive failures -> circuit OPEN, 4th call must not hit a provider.
    PDM_LLM_BASE_URL=http://127.0.0.1:9/v1/chat/completions PDM_LLM_API_KEY=circuit-test-primary \
      PDM_LLM_FALLBACK_BASE_URL=http://127.0.0.1:9/v1/chat/completions PDM_LLM_FALLBACK_API_KEY=circuit-test-fallback \
      PDM_AI_ENABLE_V1=true recreate_ai || true
    for i in 1 2 3 4; do advice_once "$D" "$EVID/c14-circuit-$i.json"; done
    curl -s http://127.0.0.1:8090/v1/routing -H "Authorization: Bearer $PDM_AI_API_TOKEN" \
      | jq '{providers:[.providers[]|{name,configured,thinkingDisabled,circuit}]}' > "$EVID/c14-circuit-routing.json"
    if jq -e '[.providers[].circuit.state]|any(.=="OPEN")' "$EVID/c14-circuit-routing.json" >/dev/null; then ok C-14-real-circuit; else bad C-14-real-circuit "$(cat "$EVID/c14-circuit-routing.json")"; fi
  else
    unverified C-14-real-failover "fallback key not injected"
    unverified C-14-real-circuit "fallback key not injected"
  fi

  printf 'mock=STUB(verified)\nreal_primary=%s/%s provider=%s modelVersion=%s\nreal_failover=%s/%s\nreal_timeout=%s (C-06)\nreal_circuit=%s\n' \
    "$(jq -r .source "$EVID/c14-real.json" 2>/dev/null)" "$(jq -r .status "$EVID/c14-real.json" 2>/dev/null)" \
    "$(jq -r '.after.provider' "$EVID/c14-audit.json" 2>/dev/null)" "$(jq -r '.after.modelVersion' "$EVID/c14-audit.json" 2>/dev/null)" \
    "$(jq -r .source "$EVID/c14-real-failover.json" 2>/dev/null)" "$(jq -r .status "$EVID/c14-real-failover.json" 2>/dev/null)" \
    "$(jq -r .status "$EVID/c06.json" 2>/dev/null)" "$(jq -r '[.providers[].circuit.state]|unique|join(",")' "$EVID/c14-circuit-routing.json" 2>/dev/null)" \
    | tee "$EVID/c14-summary.txt"

  # Leave no credential-bearing environment in the long-lived container.
  PDM_LLM_BASE_URL= PDM_LLM_API_KEY= PDM_LLM_MODEL= PDM_LLM_FALLBACK_BASE_URL= PDM_LLM_FALLBACK_API_KEY= PDM_LLM_FALLBACK_MODEL= \
    PDM_AI_ENABLE_V1=true recreate_ai || true
else
  printf 'mock=STUB(verified)\nreal=NOT_RUN reason=PDM_LLM_API_KEY/PDM_LLM_FALLBACK_API_KEY not injected in this node\n' | tee "$EVID/c14-summary.txt"
  unverified C-14-real "no LLM credential in environment; requires human injection"
fi

# N-01..N-07: cross-org negative matrix against a real MySQL/Redis stack.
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
if { [ "$C" = 404 ] || [ "$C" = 409 ]; } && ! grep -q 'N03-H' "$EVID/n07.json"; then ok N-07; else bad N-07 "code=$C body=$(cat "$EVID/n07.json")"; fi

AC1=$(( $(target_audit_count "$F2") + $(target_audit_count "$H2") + $(target_audit_count "$W2") ))
if [ "$AC0" = "$AC1" ]; then ok N-AUDIT-ZERO; else bad N-AUDIT-ZERO "target audit rows changed $AC0->$AC1"; fi

# N-08: degraded advice with no citations must not claim KB mode (uses C-06).
if jq -e '.status=="DEGRADED" and ((.citations|length)==0) and .citationMode=="GENERAL"' "$EVID/c06.json" >/dev/null; then ok N-08; else bad N-08 "$(jq -c '{status,citationMode,citations}' "$EVID/c06.json")"; fi

printf 'SUMMARY pass=%s fail=%s unverified=%s\n' "$PASS" "$FAIL" "$UNVERIFIED" | tee "$EVID/run-summary.txt"
[ "$FAIL" -eq 0 ]
