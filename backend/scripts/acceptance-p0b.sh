#!/usr/bin/env bash
# P0-B HTTP acceptance matrix (B-01..B-03, B-05..B-10, B-13, B-14, D-01..D-03, D-05)
# against the public :30030 edge. Go-only cases (B-04/B-11/B-12/D-04/D-07/D-08)
# are run separately and recorded in backend-report.md.
#
# Requirements: curl, jq, python3, a running PDM backend and PDM_SEED_PASSWORD.
# PDM_ACCEPT_SQLITE points at the local SQLite file used by the running dev
# instance; compose/MySQL runs use the SQL in the task book instead.
set -euo pipefail
BASE="${BASE:-http://127.0.0.1:30030}"
EVID="${EVID:-$(cd "$(dirname "$0")/.." && pwd)/artifacts/p0b}"
: "${PDM_SEED_PASSWORD:?PDM_SEED_PASSWORD must be set}"
: "${PDM_ACCEPT_SQLITE:?PDM_ACCEPT_SQLITE must point at the dev SQLite file}"
mkdir -p "$EVID"
rm -f "$EVID"/b*.json "$EVID"/d*.json "$EVID"/*.http "$EVID"/*.sql

pass() { echo "PASS: $*"; }
fail() { echo "FAIL: $*" >&2; exit 1; }
jget() { jq -r "$1" "$2"; }
login() {
  curl -sf -X POST "$BASE/api/v1/auth/login" -H 'Content-Type: application/json' \
    -d "{\"username\":\"$1\",\"password\":\"$PDM_SEED_PASSWORD\"}" -o "$EVID/login-$1.json"
  jq -er '.token' "$EVID/login-$1.json"
}
rawcount() {
  python3 - "$PDM_ACCEPT_SQLITE" "$1" <<'PY'
import sqlite3, sys
con = sqlite3.connect(sys.argv[1])
print(con.execute("SELECT COUNT(*) FROM telemetry_raw WHERE batch_id = ?", (sys.argv[2],)).fetchone()[0])
con.close()
PY
}
tsnow() { date -u +%Y-%m-%dT%H:%M:%S.%3NZ; }

for _ in $(seq 1 30); do curl -sf "$BASE/api/v1/health" -o "$EVID/health.json" && break; sleep 1; done
jq -e '.status=="UP" and .components.db=="UP" and .components.redis=="UP" and .components.timeseries=="UP"' "$EVID/health.json" >/dev/null
pass "C-05 health via :30030 db/redis/timeseries UP"

ADMIN=$(login admin)
MAINT=$(login maint)
AUTH="Authorization: Bearer $ADMIN"
MAUTH="Authorization: Bearer $MAINT"

EQ=$(curl -sf -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"B-EQ","name":"B-EQ","type":"PUMP","orgId":"2"}' | jq -r .id)
EQ2=$(curl -sf -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"B-EQ2","name":"B-EQ2","type":"PUMP","orgId":"2"}' | jq -r .id)
TOK=$(curl -sf -X POST "$BASE/api/v1/equipments/$EQ/tokens" -H "$AUTH" -H 'Content-Type: application/json' -d '{"name":"b-accept","ttlDays":1}' | jq -r .token)
DEV="X-Device-Token: $TOK"
PARAM=$(curl -sf -X POST "$BASE/api/v1/parameters" -H "$AUTH" -H 'Content-Type: application/json' -d '{"paramCode":"B_VIB","name":"振动","unit":"mm/s","valueType":"FLOAT","rangeMin":0,"rangeMax":200}' | jq -r .paramCode)
SENSOR=$(curl -sf -X POST "$BASE/api/v1/sensors" -H "$AUTH" -H 'Content-Type: application/json' -d '{"sensorSn":"B-SN","type":"VIBRATION","equipmentId":"'$EQ'","paramCodes":["'$PARAM'"]}' | jq -r .id)
PT=$(curl -sf -X POST "$BASE/api/v1/points" -H "$AUTH" -H 'Content-Type: application/json' -d '{"equipmentId":"'$EQ'","pointCode":"B-PT","name":"B-PT","sensorId":"'$SENSOR'","paramCode":"'$PARAM'"}' | jq -r .id)
curl -sf -X PUT "$BASE/api/v1/points/$PT/thresholds" -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"levels":[{"level":"WARNING","direction":"HIGH","op":"GT","value":70,"durationPoints":3},{"level":"ALARM","direction":"HIGH","op":"GT","value":80,"durationPoints":3},{"level":"CRITICAL","direction":"HIGH","op":"GT","value":90,"durationPoints":3},{"level":"STOP","direction":"HIGH","op":"GT","value":95,"durationPoints":3}]}' >/dev/null
push() {
  curl -s -X POST "$BASE/api/v1/telemetry/points" -H "$DEV" -H 'Content-Type: application/json' \
    -d "{\"batchId\":\"$1\",\"mode\":\"REALTIME\",\"deviceId\":\"$EQ\",\"points\":[{\"pointId\":\"$PT\",\"ts\":\"$2\",\"value\":$3,\"quality\":\"GOOD\"}]}" -o "$4"
}
alarms() { curl -sf "$BASE/api/v1/alarms?deviceId=$EQ$1" -H "$AUTH"; }

# B-01
TS=$(tsnow)
curl -s -X POST "$BASE/api/v1/telemetry/points" -H "$DEV" -H 'Content-Type: application/json' \
  -d "{\"batchId\":\"b01-batch-0001\",\"mode\":\"REALTIME\",\"deviceId\":\"$EQ\",\"points\":[{\"pointId\":\"$PT\",\"ts\":\"$TS\",\"value\":1,\"quality\":\"GOOD\"},{\"pointId\":\"$PT\",\"ts\":\"$TS\",\"value\":1,\"quality\":\"GOOD\"},{\"pointId\":\"$PT\",\"ts\":\"$TS\",\"value\":1,\"quality\":\"GOOD\"}]}" -o "$EVID/b01.json"
jq -e '.accepted==1 and .rejected==2 and .duplicates==2' "$EVID/b01.json" >/dev/null
[ "$(rawcount b01-batch-0001)" = 1 ] || fail "B-01 raw rows != 1"
pass "B-01 duplicate points -> accepted=1 rejected=2 duplicates=2 raw=1"

# B-02
T=$(tsnow)
push b02-new-0001 "$T" 7 "$EVID/b02-new.json"
OLD=$(date -u -d '-10 seconds' +%Y-%m-%dT%H:%M:%S.%3NZ)
push b02-old-0001 "$OLD" 3 "$EVID/b02-old.json"
jq -e '.accepted==1 and .outOfOrder==1' "$EVID/b02-old.json" >/dev/null
curl -sf "$BASE/api/v1/telemetry/latest?deviceId=$EQ&pointId=$PT" -H "$AUTH" -o "$EVID/b02-latest.json"
jq -e '.items[0].value==7' "$EVID/b02-latest.json" >/dev/null
curl -sf "$BASE/api/v1/telemetry/quality?type=OUT_OF_ORDER" -H "$AUTH" -o "$EVID/b02-q.json"
jq -e '.total>=1' "$EVID/b02-q.json" >/dev/null
pass "B-02 out-of-order stored, latest stays 7, OUT_OF_ORDER quality event"

# B-10
TS=$(tsnow)
BODY="{\"batchId\":\"b10-batch-0001\",\"mode\":\"REALTIME\",\"deviceId\":\"$EQ\",\"points\":[{\"pointId\":\"$PT\",\"ts\":\"$TS\",\"value\":1,\"quality\":\"GOOD\"}]}"
curl -s -X POST "$BASE/api/v1/telemetry/points" -H "$DEV" -H 'Content-Type: application/json' -d "$BODY" -o "$EVID/b10a.json"
C1=$(rawcount b10-batch-0001)
curl -s -X POST "$BASE/api/v1/telemetry/points" -H "$DEV" -H 'Content-Type: application/json' -d "$BODY" -o "$EVID/b10b.json"
C2=$(rawcount b10-batch-0001)
[ "$C1" = "$C2" ] || fail "B-10 raw row count changed $C1 -> $C2"
jq -e '.idempotent==true' "$EVID/b10b.json" >/dev/null
pass "B-10 same batch replay idempotent, raw rows unchanged"

# B-14
S1=$(curl -s -o "$EVID/b14-a.json" -w '%{http_code}' "$BASE/api/v1/alarms" -H "Authorization: Bearer $TOK")
S2=$(curl -s -o "$EVID/b14-b.json" -w '%{http_code}' "$BASE/api/v1/alarms" -H "$DEV")
S3=$(curl -s -o "$EVID/b14-c.json" -w '%{http_code}' -X POST "$BASE/api/v1/telemetry/points" -H "$DEV" -H 'Content-Type: application/json' -d "{\"batchId\":\"b14-other-0001\",\"mode\":\"REALTIME\",\"deviceId\":\"$EQ2\",\"points\":[{\"pointId\":\"$PT\",\"ts\":\"$(tsnow)\",\"value\":1}]}")
[ "$S1" = 401 ] && [ "$S2" = 401 ] || fail "B-14 read status $S1/$S2 want 401/401"
[ "$S3" = 403 ] && jq -e '.code=="DEVICE_SCOPE"' "$EVID/b14-c.json" >/dev/null || fail "B-14 cross-device scope"
pass "B-14 device token read 401, cross-device 403 DEVICE_SCOPE"

# D-01
DTS=$(tsnow); DTS2=$(date -u -d '+1 second' +%Y-%m-%dT%H:%M:%S.%3NZ)
curl -s -X POST "$BASE/api/v1/telemetry/points" -H "$DEV" -H 'Content-Type: application/json' \
  -d "{\"batchId\":\"dq-bad-0001\",\"mode\":\"REALTIME\",\"deviceId\":\"$EQ\",\"points\":[{\"pointId\":\"$PT\",\"ts\":\"$DTS\",\"value\":1,\"quality\":\"BAD\"},{\"pointId\":\"$PT\",\"ts\":\"$DTS2\",\"value\":300,\"quality\":\"GOOD\"}]}" -o "$EVID/d01.json"
jq -e '.accepted==0 and .rejected==2' "$EVID/d01.json" >/dev/null
grep -q BAD_QUALITY "$EVID/d01.json" && grep -q OUT_OF_RANGE "$EVID/d01.json" || fail "D-01 reasons missing"
pass "D-01 bad quality + out-of-range rejected with reasons"

# D-05 (before offline so offline=false)
curl -sf -X POST "$BASE/api/v1/telemetry/heartbeat" -H "$DEV" -H 'Content-Type: application/json' \
  -d "{\"deviceId\":\"$EQ\",\"agentVersion\":\"accept\",\"buffered\":0,\"sentAt\":\"$(tsnow)\"}" -o "$EVID/d05.json"
jq -e '.accepted==true and .offline==false and .traceId!=null' "$EVID/d05.json" >/dev/null
pass "D-05 heartbeat accepted, traceId present, does not reset offline"

# B-05
push b05-p1-0001 "$(tsnow)" 85 "$EVID/b05-p1.json"
push b05-p2-0001 "$(tsnow)" 85 "$EVID/b05-p2.json"
alarms "&type=THRESHOLD" > "$EVID/b05.json"
jq -e '.total==0' "$EVID/b05.json" >/dev/null
push b05-reset-0001 "$(tsnow)" 1 "$EVID/b05-reset.json"
pass "B-05 two consecutive points do not create an alarm"

# B-06
push b06-p1-0001 "$(tsnow)" 85 "$EVID/b06-p1.json"
push b06-p2-0001 "$(tsnow)" 85 "$EVID/b06-p2.json"
push b06-p3-0001 "$(tsnow)" 85 "$EVID/b06-p3.json"
sleep 1
alarms "&type=THRESHOLD" > "$EVID/b06.json"
jq -e '.total==1 and .items[0].level=="ALARM"' "$EVID/b06.json" >/dev/null
pass "B-06 three consecutive points -> one ALARM within 10 s"

# B-07
for i in $(seq 1 50); do push "b07-$i-000001" "$(tsnow)" 85 "$EVID/b07-push.json"; done
sleep 1
alarms "&type=THRESHOLD" > "$EVID/b07.json"
jq -e '.total==1 and .items[0].occurrenceCount>=50' "$EVID/b07.json" >/dev/null
curl -sf "$BASE/api/v1/monitor/devices/$EQ" -H "$AUTH" -o "$EVID/b07m.json"
jq -e '.healthScore==90' "$EVID/b07m.json" >/dev/null
pass "B-07 50 same-key occurrences -> one row, one -10 deduction"

# B-08
for i in 1 2 3; do push "b08-$i-000001" "$(tsnow)" 92 "$EVID/b08-push.json"; done
sleep 1
alarms "&type=THRESHOLD&level=CRITICAL" > "$EVID/b08.json"
jq -e '.total==1' "$EVID/b08.json" >/dev/null
curl -sf "$BASE/api/v1/alarms/changes?since=0" -H "$AUTH" -o "$EVID/b08c.json"
jq -e 'any(.items[]; .level=="CRITICAL")' "$EVID/b08c.json" >/dev/null
curl -sf "$BASE/api/v1/monitor/devices/$EQ" -H "$AUTH" -o "$EVID/b08m.json"
jq -e '.healthScore==75' "$EVID/b08m.json" >/dev/null
pass "B-08 escalation creates a new CRITICAL row and deducts 15 more"

# B-09
ID=$(jq -r '.items[0].id' "$EVID/b08.json")
curl -sf -X POST "$BASE/api/v1/alarms/$ID/handle" -H "$MAUTH" -H 'Content-Type: application/json' -d '{"note":"已处理"}' -o "$EVID/b09a.json"
jq -e '.status=="HANDLED" and .scoreRestored==15' "$EVID/b09a.json" >/dev/null
curl -sf -X POST "$BASE/api/v1/alarms/$ID/handle" -H "$MAUTH" -H 'Content-Type: application/json' -d '{"note":"重复"}' -o "$EVID/b09b.json"
jq -e '.idempotent==true' "$EVID/b09b.json" >/dev/null
curl -sf "$BASE/api/v1/monitor/devices/$EQ" -H "$AUTH" -o "$EVID/b09m.json"
jq -e '.healthScore==90' "$EVID/b09m.json" >/dev/null
pass "B-09 handling restores 15 once; repeat is idempotent"

# D-02
curl -sf "$BASE/api/v1/telemetry/quality?type=WINDOW_SKIPPED_MISSING" -H "$AUTH" -o "$EVID/d02a.json"
Q1=$(jq -r .total "$EVID/d02a.json")
Q2=$Q1
for _ in $(seq 1 20); do
  sleep 1
  curl -sf "$BASE/api/v1/telemetry/quality?type=WINDOW_SKIPPED_MISSING" -H "$AUTH" -o "$EVID/d02b.json"
  Q2=$(jq -r .total "$EVID/d02b.json")
  [ "$Q2" -gt "$Q1" ] && break
done
[ "$Q2" -gt "$Q1" ] || fail "D-02 missing-window count $Q2 not > $Q1"
pass "D-02 10 s missing window records WINDOW_SKIPPED_MISSING ($Q1 -> $Q2)"

# D-03
alarms "&type=THRESHOLD" > "$EVID/d03a.json"
TC1=$(jq -r .total "$EVID/d03a.json")
for i in $(seq 1 20); do push "dq-flat-$i-01" "$(tsnow)" 50 "$EVID/d03-push.json"; done
for _ in $(seq 1 20); do
  sleep 1
  curl -sf "$BASE/api/v1/telemetry/quality?type=FLAT_VALUES" -H "$AUTH" -o "$EVID/d03q.json"
  [ "$(jq -r .total "$EVID/d03q.json")" -ge 1 ] && break
done
jq -e '.total>=1' "$EVID/d03q.json" >/dev/null
alarms "&type=THRESHOLD" > "$EVID/d03b.json"
TC2=$(jq -r .total "$EVID/d03b.json")
[ "$TC1" = "$TC2" ] || fail "D-03 threshold alarms changed $TC1 -> $TC2"
pass "D-03 20 flat points -> FLAT_VALUES without threshold alarm"

# B-03
sleep 62
for _ in $(seq 1 15); do
  alarms "&type=OFFLINE" > "$EVID/b03-a.json"
  [ "$(jq -r .total "$EVID/b03-a.json")" = 1 ] && break
  sleep 1
done
jq -e '.total==1' "$EVID/b03-a.json" >/dev/null
curl -sf "$BASE/api/v1/monitor/devices/$EQ" -H "$AUTH" -o "$EVID/b03-d.json"
jq -e '.online==false and all(.points[]; .online==false) and .lastSeenAt!=null' "$EVID/b03-d.json" >/dev/null
pass "B-03 61 s without valid data -> one OFFLINE alarm, points greyed, lastSeenAt kept"

# B-13
push b13-0001 "$(tsnow)" 1 "$EVID/b13-push.json"
sleep 1
curl -s -w '%{time_total}' "$BASE/api/v1/monitor/devices?page=1&size=200" -H "$AUTH" -o "$EVID/b13.json" > "$EVID/b13.time"
awk '{exit !($1<=2)}' "$EVID/b13.time" || fail "B-13 monitor latency > 2 s"
jq -e --arg eq "$EQ" 'any(.items[]; .id==$eq and .updatedAt!=null and .alarmFlag==true)' "$EVID/b13.json" >/dev/null
pass "B-13 monitor page <=2 s, alarmFlag and updatedAt correct"

echo "P0B_HTTP_ACCEPTANCE_OK"
