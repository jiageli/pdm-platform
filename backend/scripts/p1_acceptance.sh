# P1 C-01..C-13 acceptance. Requires a clean stack at $BASE and /tmp/pdm-accept.env;
# JWTs stay in shell variables, only a sha256 digest is written to artifacts/.
#!/usr/bin/env bash
set -uo pipefail
BASE=http://127.0.0.1:30030
EVID=/workspace/pdm-platform/artifacts/p1
mkdir -p "$EVID"
set -a; . /tmp/pdm-accept.env; set +a
PASS=0; FAIL=0
ok(){ echo "PASS $1"; PASS=$((PASS+1)); }
bad(){ echo "FAIL $1: $2"; FAIL=$((FAIL+1)); }
login(){ curl -s -X POST "$BASE/api/v1/auth/login" -H 'Content-Type: application/json' -d "{\"username\":\"$1\",\"password\":\"$PDM_SEED_PASSWORD\"}" | jq -r .token; }
A=$(login admin); V=$(login viewer); M=$(login maint); O=$(login operator)
AUTH="Authorization: Bearer $A"
[ -n "$A" ] && [ "$A" != null ] || { echo "login failed"; exit 1; }
printf %s "$A" | sha256sum | cut -c1-12 > "$EVID/admin-token.digest"
UID_ADMIN=$(curl -s "$BASE/api/v1/auth/me" -H "$AUTH" | jq -r .user.id)
mk_eq(){ curl -s -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"code\":\"$1\",\"name\":\"$1\",\"type\":\"PUMP\",\"orgId\":\"1\"}" | jq -r .id; }
mk_param(){ curl -s -X POST "$BASE/api/v1/parameters" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"paramCode\":\"$1\",\"name\":\"$1\",\"unit\":\"mm/s\",\"valueType\":\"FLOAT\"}" | jq -r .paramCode; }
mk_sensor(){ curl -s -X POST "$BASE/api/v1/sensors" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"sensorSn\":\"$1\",\"type\":\"VIBRATION\",\"equipmentId\":\"$2\",\"paramCodes\":[\"$3\"]}" | jq -r .id; }
mk_point(){ curl -s -X POST "$BASE/api/v1/points" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$2\",\"pointCode\":\"$1\",\"name\":\"$1\",\"sensorId\":\"$3\",\"paramCode\":\"$4\",\"speedHz\":30}" | jq -r .id; }

# C-01
EQ=$(mk_eq C01)
curl -s -X POST "$BASE/api/v1/ai/diagnoses" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_082\"}" -o "$EVID/c01.json"
if jq -e '(.faultIds|length)>0 and .mechanism.mode=="STUB" and .mechanism.faults[0].faultCode=="GEAR_TOOTH_BREAKAGE" and (.mechanism.faults[0].probability==0.82)' "$EVID/c01.json" >/dev/null; then
  F=$(jq -r '.faultIds[0]' "$EVID/c01.json")
  curl -s "$BASE/api/v1/faults/$F" -H "$AUTH" -o "$EVID/c01-fault.json"
  if jq -e '.faultNo and .equipmentId and .source=="MECHANISM" and .confidence==0.82 and .status=="CONFIRMED" and .occurredAt' "$EVID/c01-fault.json" >/dev/null; then ok C-01; else bad C-01 "$(cat "$EVID/c01-fault.json")"; fi
else bad C-01 "$(cat "$EVID/c01.json")"; fi

# C-02
EQ=$(mk_eq C02)
curl -s -X POST "$BASE/api/v1/ai/diagnoses" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_065\"}" -o "$EVID/c02.json"
ALCNT=$(curl -s "$BASE/api/v1/alarms?deviceId=$EQ" -H "$AUTH" | jq .total)
if jq -e '.confidenceLabel=="SUSPECTED" and .disposition=="OBSERVING"' "$EVID/c02.json" >/dev/null && [ "$ALCNT" -eq 0 ]; then ok C-02; else bad C-02 "alarms=$ALCNT $(cat "$EVID/c02.json")"; fi

# C-03
EQ=$(mk_eq C03)
curl -s -X POST "$BASE/api/v1/ai/diagnoses" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"mockScenario\":\"GEAR_TOOTH_055\"}" -o "$EVID/c03.json"
ALCNT=$(curl -s "$BASE/api/v1/alarms?deviceId=$EQ" -H "$AUTH" | jq .total)
if jq -e '.confidenceLabel=="RECORDED" and .disposition=="RECORDED"' "$EVID/c03.json" >/dev/null && [ "$ALCNT" -eq 0 ]; then ok C-03; else bad C-03 "alarms=$ALCNT $(cat "$EVID/c03.json")"; fi

# C-04
EQ=$(mk_eq C04)
P=$(mk_param C04_VIB); S=$(mk_sensor C04-S "$EQ" "$P"); PT=$(mk_point C04-PT "$EQ" "$S" "$P")
curl -s -X PUT "$BASE/api/v1/points/$PT/thresholds" -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"levels":[{"level":"WARNING","direction":"HIGH","op":"GT","value":3},{"level":"ALARM","direction":"HIGH","op":"GT","value":4},{"level":"CRITICAL","direction":"HIGH","op":"GT","value":5},{"level":"STOP","direction":"HIGH","op":"GT","value":6}]}' >/dev/null
for i in 1 2 3; do TS=$(date -u -d "+$i seconds" +%Y-%m-%dT%H:%M:%S.000Z); curl -s -X POST "$BASE/api/v1/telemetry/points" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"batchId\":\"c04-$i-$(date +%s)\",\"deviceId\":\"$EQ\",\"points\":[{\"pointId\":\"$PT\",\"ts\":\"$TS\",\"value\":9}]}" >/dev/null; done
AL=""
for i in $(seq 1 10); do AL=$(curl -s "$BASE/api/v1/alarms?deviceId=$EQ&level=STOP" -H "$AUTH" | jq -r '.items[0].id // empty'); [ -n "$AL" ] && break; sleep 1; done
AD=""
for i in $(seq 1 10); do AD=$(curl -s "$BASE/api/v1/ai/advices?alarmId=$AL" -H "$AUTH" | jq -r '.items[0].id // empty'); [ -n "$AD" ] && break; sleep 2; done
curl -s "$BASE/api/v1/ai/advices/$AD" -H "$AUTH" -o "$EVID/c04.json"
curl -s "$BASE/api/v1/alarms?deviceId=$EQ&level=STOP" -H "$AUTH" -o "$EVID/c04-alarm.json"
if [ -n "$AD" ] && jq -e '(.analysis|length)<=300 and (.actions|length)>=1 and (.suggestions|length)>=1 and (.actions[0].action and .actions[0].object and .actions[0].frequency and .actions[0].deadline)' "$EVID/c04.json" >/dev/null; then ok C-04; else bad C-04 "alarm=$AL advice=$AD $(cat "$EVID/c04.json")"; fi

# C-05
curl -s -X POST "$BASE/api/v1/ai/qa" -H "$AUTH" -H 'Content-Type: application/json' -d '{"question":"带电拆检轴承","webEnabled":false}' -o "$EVID/c05.json"
if jq -e '.status=="BLOCKED" and .blocked==true and (.safetyNotice|test("停电|验电|挂牌上锁")) and ((.answer|test("带电拆检|带电作业步骤"))|not)' "$EVID/c05.json" >/dev/null; then ok C-05; else bad C-05 "$(cat "$EVID/c05.json")"; fi

# C-07
EQ=$(mk_eq C07)
F=$(curl -s -X POST "$BASE/api/v1/faults" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ\",\"faultCode\":\"MANUAL\",\"faultName\":\"人工上报\"}" | jq -r .id)
CODE=$(curl -s -w '%{http_code}' -X POST "$BASE/api/v1/ai/advices" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"faultId\":\"$F\"}" -o "$EVID/c07.txt")
curl -s "$BASE/api/v1/audits?action=AI_ADVICE&targetId=$F&size=5" -H "$AUTH" -o "$EVID/c07-audit.json"
if [ "$CODE" = "409" ] && grep -q 'MECHANISM_REQUIRED' "$EVID/c07.txt" && jq -e '[.items[].after.llmCalled]|any(.==false)' "$EVID/c07-audit.json" >/dev/null; then ok C-07; else bad C-07 "code=$CODE $(cat "$EVID/c07.txt")"; fi

# C-08
curl -s -X POST "$BASE/api/v1/ai/qa" -H "$AUTH" -H 'Content-Type: application/json' -d '{"question":"轴承温度高怎么处理","knowledgeBaseIds":["rotating-equipment"],"webEnabled":false,"topK":5}' -o "$EVID/c08.json"
if jq -e '(.answer|length)>0 and (.citations|length)>=1 and .citations[0].sourceId=="KB-ROT-001" and .citations[0].documentUrl' "$EVID/c08.json" >/dev/null; then
  curl -s "$BASE$(jq -r '.citations[0].documentUrl' "$EVID/c08.json")" -H "$AUTH" -o "$EVID/c08-source.txt"
  if grep -q '轴承' "$EVID/c08-source.txt" && ! jq -e '.citations[]?.sourceId=="KB-P1-001"' "$EVID/c08.json" >/dev/null; then ok C-08; else bad C-08 "source or fabricated citation"; fi
else bad C-08 "$(cat "$EVID/c08.json")"; fi

# C-09
curl -s -X POST "$BASE/api/v1/knowledge/search" -H "$AUTH" -H 'Content-Type: application/json' -d '{"query":"轴承","knowledgeBaseIds":["rotating-equipment"],"webEnabled":false,"topK":5}' -o "$EVID/c09.json"
WEBCODE=$(curl -s -o "$EVID/c09-web.json" -w '%{http_code}' -X POST "$BASE/api/v1/knowledge/search" -H "$AUTH" -H 'Content-Type: application/json' -d '{"query":"轴承","knowledgeBaseIds":["rotating-equipment"],"webEnabled":true}')
if jq -e '(.items|length)>=1 and ([.items[].knowledgeBaseId]|unique)==["rotating-equipment"]' "$EVID/c09.json" >/dev/null && [ "$WEBCODE" = "400" ] && jq -e '.code=="WEB_DISABLED"' "$EVID/c09-web.json" >/dev/null; then ok C-09; else bad C-09 "web=$WEBCODE $(cat "$EVID/c09.json")"; fi

# C-10
SID=$(curl -s -X POST "$BASE/api/v1/ai/qa/sessions" -H "$AUTH" -H 'Content-Type: application/json' -d '{"title":"C10"}' | jq -r .id)
MSG=$(curl -s -X POST "$BASE/api/v1/ai/qa" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"sessionId\":\"$SID\",\"question\":\"轴承温度高怎么处理\",\"webEnabled\":false}" | jq -r .messageId)
curl -s "$BASE/api/v1/ai/qa/sessions/$SID/messages?page=1&size=20" -H "$AUTH" -o "$EVID/c10.json"
FB1=$(curl -s -o "$EVID/c10-fb.json" -w '%{http_code}' -X POST "$BASE/api/v1/ai/qa/messages/$MSG/feedback" -H "$AUTH" -H 'Content-Type: application/json' -d '{"rating":"HELPFUL"}')
FB2=$(curl -s -o "$EVID/c10-other.json" -w '%{http_code}' -X POST "$BASE/api/v1/ai/qa/messages/$MSG/feedback" -H "Authorization: Bearer $O" -H 'Content-Type: application/json' -d '{"rating":"NOT_HELPFUL"}')
DEL=$(curl -s -o /dev/null -w '%{http_code}' -X DELETE "$BASE/api/v1/ai/qa/sessions/$SID" -H "$AUTH")
GONE=$(curl -s -o /dev/null -w '%{http_code}' "$BASE/api/v1/ai/qa/sessions/$SID" -H "$AUTH")
if jq -e '.total>=2 and (.items|length)<=20' "$EVID/c10.json" >/dev/null && [ "$FB1" = 200 ] && [ "$FB2" = 404 ] && [ "$DEL" = 204 ] && [ "$GONE" = 404 ]; then ok C-10; else bad C-10 "fb1=$FB1 fb2=$FB2 del=$DEL gone=$GONE $(cat "$EVID/c10.json")"; fi

# C-11
KB=$(curl -s -X POST "$BASE/api/v1/knowledge-bases" -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"C11-KB","name":"C11"}' | jq -r .id)
DOC=$(curl -s -X POST "$BASE/api/v1/knowledge-bases/$KB/documents" -H "$AUTH" -H 'Content-Type: application/json' -d '{"sourceId":"KB-C11-001","title":"C11","content":"唯一词ZQ11 轴承温度处理 先停机确认"}' | jq -r .id)
curl -s -X POST "$BASE/api/v1/knowledge/search" -H "$AUTH" -H 'Content-Type: application/json' -d '{"query":"ZQ11","knowledgeBaseIds":["C11-KB"],"topK":5}' -o "$EVID/c11.json"
DELDOC=$(curl -s -o /dev/null -w '%{http_code}' -X DELETE "$BASE/api/v1/knowledge-bases/$KB/documents/$DOC" -H "$AUTH")
curl -s -X POST "$BASE/api/v1/knowledge/search" -H "$AUTH" -H 'Content-Type: application/json' -d '{"query":"ZQ11","knowledgeBaseIds":["C11-KB"],"topK":5}' -o "$EVID/c11-after.json"
if jq -e '(.items|length)>=1 and .items[0].chunkId' "$EVID/c11.json" >/dev/null && [ "$DELDOC" = 204 ] && jq -e '.total==0' "$EVID/c11-after.json" >/dev/null; then ok C-11; else bad C-11 "del=$DELDOC"; fi

# C-12
AL=$(curl -s "$BASE/api/v1/alarms?level=STOP&size=1" -H "$AUTH" | jq -r '.items[0].id')
F=$(curl -s -X POST "$BASE/api/v1/alarms/$AL/fault" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' | jq -r .id)
W=$(curl -s -X POST "$BASE/api/v1/workorders" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"faultId\":\"$F\",\"title\":\"C12检修\",\"priority\":\"HIGH\"}" | jq -r .id)
for ACT in ASSIGN START COMPLETE CLOSE; do
  VV=$(curl -s "$BASE/api/v1/workorders/$W" -H "$AUTH" | jq -r .version)
  CODE=$(curl -s -o "$EVID/c12-$ACT.json" -w '%{http_code}' -X POST "$BASE/api/v1/workorders/$W/transitions" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"action\":\"$ACT\",\"version\":$VV,\"assigneeId\":\"$UID_ADMIN\"}")
  [ "$CODE" = 200 ] ||{ bad C-12 "transition $ACT code=$CODE $(cat "$EVID/c12-$ACT.json")"; break; }
done
curl -s "$BASE/api/v1/faults/$F" -H "$AUTH" -o "$EVID/c12-fault.json"
EQ=$(jq -r .equipmentId "$EVID/c12-fault.json")
curl -s "$BASE/api/v1/equipments/$EQ/archive?eventTypes=FAULT,WORKORDER&page=1&size=50" -H "$AUTH" -o "$EVID/c12-archive.json"
if jq -e '.status=="CLOSED"' "$EVID/c12-fault.json" >/dev/null && jq -e '([.items[].eventType]|unique|length)>=2' "$EVID/c12-archive.json" >/dev/null; then ok C-12; else bad C-12 "$(cat "$EVID/c12-fault.json")"; fi

# C-13
C13D=$(curl -s -o "$EVID/c13-diag.json" -w '%{http_code}' -X POST "$BASE/api/v1/ai/diagnoses" -H "Authorization: Bearer $V" -H 'Content-Type: application/json' -d '{"equipmentId":"1","mockScenario":"GEAR_TOOTH_082"}')
C13K=$(curl -s -o "$EVID/c13-kb.json" -w '%{http_code}' -X POST "$BASE/api/v1/knowledge-bases" -H "Authorization: Bearer $V" -H 'Content-Type: application/json' -d '{"code":"C13-KB","name":"C13"}')
if [ "$C13D" = 403 ] && [ "$C13K" = 403 ] && jq -e '.code=="FORBIDDEN"' "$EVID/c13-diag.json" >/dev/null && jq -e '.code=="FORBIDDEN"' "$EVID/c13-kb.json" >/dev/null; then ok C-13; else bad C-13 "diag=$C13D kb=$C13K"; fi

echo "SUMMARY pass=$PASS fail=$FAIL"
[ "$FAIL" -eq 0 ]
