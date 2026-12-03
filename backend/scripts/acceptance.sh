#!/usr/bin/env bash
# P0-A backend acceptance matrix A-03..A-16 against a running backend.
# Requires: curl, jq, python3, PDM_SEED_PASSWORD, fresh database.
set -euo pipefail

BASE="${BASE:-http://127.0.0.1:30030}"
EVID="${EVID:-$(cd "$(dirname "$0")/.." && pwd)/artifacts/p0a}"
: "${PDM_SEED_PASSWORD:?PDM_SEED_PASSWORD must be set}"
mkdir -p "$EVID"
rm -f "$EVID"/a*.txt "$EVID"/a*.json "$EVID"/a*.headers "$EVID"/a*.csv

fail() { echo "FAIL: $*" >&2; exit 1; }
pass() { echo "PASS: $*"; }

jget() { jq -r "$1" "$2"; }
login() {
  curl -sf -X POST "$BASE/api/v1/auth/login" -H 'Content-Type: application/json' \
    -d "{\"username\":\"$1\",\"password\":\"$PDM_SEED_PASSWORD\"}" -o "$EVID/login-$1.json"
  jq -er '.token' "$EVID/login-$1.json"
}
code() { curl -s -o "$1" -w '%{http_code}' "${@:2}"; }
expect_code() {
  local got="$1" want="$2" label="$3"
  [ "$got" = "$want" ] || fail "$label expected $want got $got: $(cat "$EVID/$label.json" 2>/dev/null || true)"
  pass "$label ($want)"
}
expect_field() {
  local file="$1" expr="$2" want="$3" label="$4"
  local got; got=$(jq -r "$expr" "$file")
  [ "$got" = "$want" ] || fail "$label expected $expr=$want got $got ($(cat "$file"))"
  pass "$label ($expr=$want)"
}

ADMIN_TOKEN=$(login admin)
VIEWER_TOKEN=$(login viewer)
MGR_A_TOKEN=$(login mgr-a)
MGR_B_TOKEN=$(login mgr-b)
OP_TOKEN=$(login operator)
AUTH="Authorization: Bearer $ADMIN_TOKEN"

# A-03 health (running instance; compose is validated separately)
S=$(code "$EVID/a03.json" "$BASE/api/v1/health")
expect_code "$S" 200 a03
expect_field "$EVID/a03.json" '.status' UP a03-status
expect_field "$EVID/a03.json" '.components.db' UP a03-db
expect_field "$EVID/a03.json" '.components.redis' UP a03-redis

# A-04 anonymous list
S=$(code "$EVID/a04.json" "$BASE/api/v1/equipments")
expect_code "$S" 401 a04
expect_field "$EVID/a04.json" '.code' UNAUTHORIZED a04-code

# A-05 VIEWER write
S=$(code "$EVID/a05.json" -X POST "$BASE/api/v1/equipments" -H "Authorization: Bearer $VIEWER_TOKEN" -H 'Content-Type: application/json' -d '{"code":"V-1","name":"v","type":"PUMP","orgId":"1"}')
expect_code "$S" 403 a05
expect_field "$EVID/a05.json" '.code' FORBIDDEN a05-code

# A-06 manager cross-company detail
S=$(code "$EVID/a06-create.json" -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"B-EQ","name":"B","type":"PUMP","orgId":"3"}')
expect_code "$S" 201 a06-create
EQ_B=$(jget '.id' "$EVID/a06-create.json")
S=$(code "$EVID/a06.json" "$BASE/api/v1/equipments/$EQ_B" -H "Authorization: Bearer $MGR_A_TOKEN")
expect_code "$S" 403 a06
expect_field "$EVID/a06.json" '.code' FORBIDDEN a06-code

# A-07 duplicate code
S=$(code "$EVID/a07-first.json" -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"PUMP-2026-0001","name":"泵1","type":"PUMP","orgId":"1"}')
expect_code "$S" 201 a07-first
S=$(code "$EVID/a07-second.json" -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"PUMP-2026-0001","name":"泵1","type":"PUMP","orgId":"1"}')
expect_code "$S" 409 a07-second
expect_field "$EVID/a07-second.json" '.code' DUPLICATED a07-code

# A-08 code immutable
S=$(code "$EVID/a08-create.json" -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"A08-EQ","name":"A08-EQ","type":"PUMP","orgId":"1"}')
expect_code "$S" 201 a08-create
EQ=$(jget '.id' "$EVID/a08-create.json")
S=$(code "$EVID/a08.json" -X PUT "$BASE/api/v1/equipments/$EQ" -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"CHANGED","name":"A08-EQ","type":"PUMP","version":1}')
expect_code "$S" 400 a08
expect_field "$EVID/a08.json" '.code' CODE_IMMUTABLE a08-code
expect_field "$EVID/a08.json" '.details.field' code a08-field

# A-09 optimistic lock
S=$(code "$EVID/a09-create.json" -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"A09-EQ","name":"A09-EQ","type":"PUMP","orgId":"1"}')
expect_code "$S" 201 a09-create
EQ9=$(jget '.id' "$EVID/a09-create.json")
S=$(code "$EVID/a09-first.json" -X PUT "$BASE/api/v1/equipments/$EQ9" -H "$AUTH" -H 'Content-Type: application/json' -d '{"name":"A09-v2","type":"PUMP","version":1}')
expect_code "$S" 200 a09-first
S=$(code "$EVID/a09.json" -X PUT "$BASE/api/v1/equipments/$EQ9" -H "$AUTH" -H 'Content-Type: application/json' -d '{"name":"A09-v3","type":"PUMP","version":1}')
expect_code "$S" 409 a09
expect_field "$EVID/a09.json" '.code' VERSION_CONFLICT a09-code

# A-10 referenced equipment delete
S=$(code "$EVID/a10-create.json" -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"A10-EQ","name":"A10-EQ","type":"PUMP","orgId":"1"}')
expect_code "$S" 201 a10-create
EQ10=$(jget '.id' "$EVID/a10-create.json")
S=$(code "$EVID/a10-param.json" -X POST "$BASE/api/v1/parameters" -H "$AUTH" -H 'Content-Type: application/json' -d '{"paramCode":"A10_P","name":"A10_P","unit":"mm/s","valueType":"FLOAT"}')
expect_code "$S" 201 a10-param
S=$(code "$EVID/a10-sensor.json" -X POST "$BASE/api/v1/sensors" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"sensorSn\":\"A10-S\",\"type\":\"VIBRATION\",\"equipmentId\":\"$EQ10\",\"paramCodes\":[\"A10_P\"]}")
expect_code "$S" 201 a10-sensor
SENSOR10=$(jget '.id' "$EVID/a10-sensor.json")
S=$(code "$EVID/a10-point.json" -X POST "$BASE/api/v1/points" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ10\",\"pointCode\":\"A10-PT\",\"name\":\"A10-PT\",\"sensorId\":\"$SENSOR10\",\"paramCode\":\"A10_P\"}")
expect_code "$S" 201 a10-point
S=$(code "$EVID/a10.json" -X DELETE "$BASE/api/v1/equipments/$EQ10" -H "$AUTH")
expect_code "$S" 409 a10
expect_field "$EVID/a10.json" '.code' REFERENCED a10-code
[ "$(jq '.details.references | length' "$EVID/a10.json")" -ge 1 ] || fail "a10 references empty"
pass "a10-references"

# A-11 soft delete + restore
S=$(code "$EVID/a11-create.json" -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"A11-EQ","name":"A11-EQ","type":"PUMP","orgId":"1"}')
expect_code "$S" 201 a11-create
EQ11=$(jget '.id' "$EVID/a11-create.json")
S=$(code "$EVID/a11-delete.json" -X DELETE "$BASE/api/v1/equipments/$EQ11" -H "$AUTH")
expect_code "$S" 204 a11-delete
S=$(code "$EVID/a11-get.json" "$BASE/api/v1/equipments/$EQ11" -H "$AUTH")
expect_code "$S" 404 a11-get
S=$(code "$EVID/a11-restore.json" -X POST "$BASE/api/v1/equipments/$EQ11/restore" -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1}')
expect_code "$S" 200 a11-restore
expect_field "$EVID/a11-restore.json" '.deletedAt' null a11-restored

# A-12 threshold order
S=$(code "$EVID/a12-create.json" -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"A12-EQ","name":"A12-EQ","type":"PUMP","orgId":"1"}')
expect_code "$S" 201 a12-create
EQ12=$(jget '.id' "$EVID/a12-create.json")
S=$(code "$EVID/a12-param.json" -X POST "$BASE/api/v1/parameters" -H "$AUTH" -H 'Content-Type: application/json' -d '{"paramCode":"A12_P","name":"A12_P","unit":"mm/s","valueType":"FLOAT"}')
expect_code "$S" 201 a12-param
S=$(code "$EVID/a12-sensor.json" -X POST "$BASE/api/v1/sensors" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"sensorSn\":\"A12-S\",\"type\":\"VIBRATION\",\"equipmentId\":\"$EQ12\",\"paramCodes\":[\"A12_P\"]}")
expect_code "$S" 201 a12-sensor
SENSOR12=$(jget '.id' "$EVID/a12-sensor.json")
S=$(code "$EVID/a12-point.json" -X POST "$BASE/api/v1/points" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ12\",\"pointCode\":\"A12-PT\",\"name\":\"A12-PT\",\"sensorId\":\"$SENSOR12\",\"paramCode\":\"A12_P\"}")
expect_code "$S" 201 a12-point
POINT12=$(jget '.id' "$EVID/a12-point.json")
S=$(code "$EVID/a12.json" -X PUT "$BASE/api/v1/points/$POINT12/thresholds" -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"levels":[{"level":"WARNING","direction":"HIGH","op":"GT","value":80,"durationPoints":1},{"level":"ALARM","direction":"HIGH","op":"GT","value":70,"durationPoints":1},{"level":"CRITICAL","direction":"HIGH","op":"GT","value":90,"durationPoints":1},{"level":"STOP","direction":"HIGH","op":"GT","value":95,"durationPoints":1}]}')
expect_code "$S" 400 a12
expect_field "$EVID/a12.json" '.code' VALIDATION_FAILED a12-code
expect_field "$EVID/a12.json" '.details.field' 'levels[1].value' a12-field

# A-13 missing code column
S=$(code "$EVID/a13.json" -X POST "$BASE/api/v1/equipments/import/validate" -H "$AUTH" -F "file=@$(dirname "$0")/../testdata/import/missing-code.zip")
expect_code "$S" 400 a13
expect_field "$EVID/a13.json" '.code' IMPORT_HEADER_MISSING a13-code
expect_field "$EVID/a13.json" '.details.field' '设备编号' a13-field
expect_field "$EVID/a13.json" '.details.rowNo' 1 a13-row

# A-14 two-phase import + idempotent commit
S=$(code "$EVID/a14-validate.json" -X POST "$BASE/api/v1/equipments/import/validate" -H "$AUTH" -F "file=@$(dirname "$0")/../testdata/import/valid.zip")
expect_code "$S" 200 a14-validate
BATCH=$(jget '.batchNo' "$EVID/a14-validate.json")
S=$(code "$EVID/a14-commit1.json" -X POST "$BASE/api/v1/equipments/import/commit" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"batchNo\":\"$BATCH\"}")
expect_code "$S" 200 a14-commit1
expect_field "$EVID/a14-commit1.json" '.inserted' 1 a14-inserted
S=$(code "$EVID/a14-commit2.json" -X POST "$BASE/api/v1/equipments/import/commit" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"batchNo\":\"$BATCH\"}")
expect_code "$S" 200 a14-commit2
expect_field "$EVID/a14-commit2.json" '.inserted' 0 a14-idempotent-inserted
expect_field "$EVID/a14-commit2.json" '.idempotent' true a14-idempotent
if [ -n "${PDM_SQLITE_PATH:-}" ]; then
  COUNT=$(python3 - "$PDM_SQLITE_PATH" <<'PY'
import sqlite3,sys
print(sqlite3.connect(sys.argv[1]).execute("select count(*) from equipments where code='IMP-2026-0001'").fetchone()[0])
PY
)
  [ "$COUNT" = "1" ] || fail "a14 count expected 1 got $COUNT"
  echo "$COUNT" > "$EVID/a14-count.txt"; pass "a14-count"
fi

# A-15 CSV BOM and visible scope
S=$(code "$EVID/a15-create.json" -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"A15-EQ","name":"A15-EQ","type":"PUMP","orgId":"2"}')
expect_code "$S" 201 a15-create
VISIBLE=$(curl -s "$BASE/api/v1/equipments?size=200" -H "Authorization: Bearer $MGR_A_TOKEN" | jq '.total')
S=$(curl -s -D "$EVID/a15.headers" -o "$EVID/a15.csv" -w '%{http_code}' "$BASE/api/v1/equipments/export?format=csv" -H "Authorization: Bearer $MGR_A_TOKEN")
expect_code "$S" 200 a15
[ "$(od -An -tx1 -N3 "$EVID/a15.csv" | tr -d ' \n')" = "efbbbf" ] || fail "a15 missing BOM"
LINES=$(wc -l < "$EVID/a15.csv")
[ "$LINES" = "$((VISIBLE + 1))" ] || fail "a15 expected $((VISIBLE + 1)) lines got $LINES"
pass "a15-bom-and-scope"

# A-16 audit trail: delete, threshold update, import commit
S=$(code "$EVID/a16-threshold.json" -X PUT "$BASE/api/v1/points/$POINT12/thresholds" -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"levels":[{"level":"WARNING","direction":"HIGH","op":"GT","value":70,"durationPoints":1},{"level":"ALARM","direction":"HIGH","op":"GT","value":80,"durationPoints":1},{"level":"CRITICAL","direction":"HIGH","op":"GT","value":90,"durationPoints":1},{"level":"STOP","direction":"HIGH","op":"GT","value":95,"durationPoints":1}]}')
expect_code "$S" 200 a16-threshold
: > "$EVID/a16.jsonl"
for ACTION in EQUIPMENT_DELETE THRESHOLD_UPDATE EQUIPMENT_IMPORT_COMMIT; do
  curl -s "$BASE/api/v1/audits?action=$ACTION" -H "$AUTH" -o "$EVID/a16-$ACTION.json"
  jq -e '.total >= 1' "$EVID/a16-$ACTION.json" >/dev/null || fail "a16 missing $ACTION"
  jq -c '.items[0] | select(.requestId != "" and .ip != "" and .actorId != "")' "$EVID/a16-$ACTION.json" >/dev/null || fail "a16 payload incomplete $ACTION"
  jq -c '.items[0]' "$EVID/a16-$ACTION.json" >> "$EVID/a16.jsonl"
  pass "a16-$ACTION"
done

# A-20 parameter library is ADMIN-write only
S=$(code "$EVID/a20-param.json" -X POST "$BASE/api/v1/parameters" -H "$AUTH" -H 'Content-Type: application/json' -d '{"paramCode":"A20_P","name":"A20_P","unit":"mm/s","valueType":"FLOAT"}')
expect_code "$S" 201 a20-param
PID20=$(jget '.id' "$EVID/a20-param.json")
S=$(code "$EVID/a20-mgr.json" -X PUT "$BASE/api/v1/parameters/$PID20" -H "Authorization: Bearer $MGR_A_TOKEN" -H 'Content-Type: application/json' -d '{"version":1,"name":"by-mgr"}')
expect_code "$S" 403 a20-mgr
S=$(code "$EVID/a20-op.json" -X POST "$BASE/api/v1/parameters" -H "Authorization: Bearer $OP_TOKEN" -H 'Content-Type: application/json' -d '{"paramCode":"A20_OP","name":"p","unit":"u","valueType":"FLOAT"}')
expect_code "$S" 403 a20-op
S=$(code "$EVID/a20-admin.json" -X PUT "$BASE/api/v1/parameters/$PID20" -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"name":"by-admin"}')
expect_code "$S" 200 a20-admin

# A-21 update validation gaps
S=$(code "$EVID/a21-create.json" -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"A21-EQ","name":"A21-EQ","type":"PUMP","orgId":"1"}')
expect_code "$S" 201 a21-create
EQ21=$(jget '.id' "$EVID/a21-create.json")
S=$(code "$EVID/a21-param.json" -X POST "$BASE/api/v1/parameters" -H "$AUTH" -H 'Content-Type: application/json' -d '{"paramCode":"A21_P","name":"A21_P","unit":"mm/s","valueType":"FLOAT"}')
expect_code "$S" 201 a21-param
S=$(code "$EVID/a21-sensor.json" -X POST "$BASE/api/v1/sensors" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"sensorSn\":\"A21-S\",\"type\":\"VIBRATION\",\"equipmentId\":\"$EQ21\",\"paramCodes\":[\"A21_P\"]}")
expect_code "$S" 201 a21-sensor
SENSOR21=$(jget '.id' "$EVID/a21-sensor.json")
S=$(code "$EVID/a21-point.json" -X POST "$BASE/api/v1/points" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$EQ21\",\"pointCode\":\"A21-PT\",\"name\":\"A21-PT\",\"sensorId\":\"$SENSOR21\",\"paramCode\":\"A21_P\"}")
expect_code "$S" 201 a21-point
POINT21=$(jget '.id' "$EVID/a21-point.json")
S=$(code "$EVID/a21-sensor-empty.json" -X PUT "$BASE/api/v1/sensors/$SENSOR21" -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"paramCodes":[]}')
expect_code "$S" 400 a21-sensor-empty
expect_field "$EVID/a21-sensor-empty.json" '.details.field' paramCodes a21-sensor-field
S=$(code "$EVID/a21-point-empty.json" -X PUT "$BASE/api/v1/points/$POINT21" -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"pointCode":""}')
expect_code "$S" 400 a21-point-empty
expect_field "$EVID/a21-point-empty.json" '.details.field' pointCode a21-point-field
S=$(code "$EVID/a21-voltage.json" -X PUT "$BASE/api/v1/equipments/$EQ21" -H "$AUTH" -H 'Content-Type: application/json' -d '{"version":1,"ratedVoltageV":-5}')
expect_code "$S" 400 a21-voltage
expect_field "$EVID/a21-voltage.json" '.details.field' ratedVoltageV a21-voltage-field
S=$(code "$EVID/a21-health.json" -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -d '{"code":"A21-H","name":"h","type":"PUMP","orgId":"1","healthStatus":null}')
expect_code "$S" 400 a21-health
expect_field "$EVID/a21-health.json" '.details.field' healthStatus a21-health-field

# A-22 forged X-Forwarded-For must not reach the audit log
S=$(code "$EVID/a22-create.json" -X POST "$BASE/api/v1/equipments" -H "$AUTH" -H 'Content-Type: application/json' -H 'X-Forwarded-For: 203.0.113.9' -d '{"code":"A22-EQ","name":"x","type":"PUMP","orgId":"1"}')
expect_code "$S" 201 a22-create
curl -s "$BASE/api/v1/audits?action=EQUIPMENT_CREATE&size=1" -H "$AUTH" -o "$EVID/a22.json"
A22_IP=$(jget '.items[0].ip' "$EVID/a22.json")
[ "$A22_IP" != "203.0.113.9" ] || fail "a22 forged XFF trusted"
pass "a22-ip ($A22_IP)"

# A-26 unbound sensor ownership: no cross-organization read/write bypass
S=$(code "$EVID/a26-param.json" -X POST "$BASE/api/v1/parameters" -H "$AUTH" -H 'Content-Type: application/json' -d '{"paramCode":"A26_P","name":"A26_P","unit":"mm/s","valueType":"FLOAT"}')
expect_code "$S" 201 a26-param
S=$(code "$EVID/a26-global.json" -X POST "$BASE/api/v1/sensors" -H "$AUTH" -H 'Content-Type: application/json' -d '{"sensorSn":"A26-GLOBAL","type":"VIBRATION","paramCodes":["A26_P"]}')
expect_code "$S" 201 a26-global-create
GLOBAL_SENSOR=$(jget '.id' "$EVID/a26-global.json")
S=$(code "$EVID/a26-global-get.json" "$BASE/api/v1/sensors/$GLOBAL_SENSOR" -H "Authorization: Bearer $MGR_B_TOKEN")
expect_code "$S" 403 a26-global-get
expect_field "$EVID/a26-global-get.json" '.code' FORBIDDEN a26-global-get-code
S=$(code "$EVID/a26-global-put.json" -X PUT "$BASE/api/v1/sensors/$GLOBAL_SENSOR" -H "Authorization: Bearer $MGR_B_TOKEN" -H 'Content-Type: application/json' -d '{"version":1,"type":"TEMP"}')
expect_code "$S" 403 a26-global-put
S=$(code "$EVID/a26-global-delete.json" -X DELETE "$BASE/api/v1/sensors/$GLOBAL_SENSOR" -H "Authorization: Bearer $MGR_B_TOKEN")
expect_code "$S" 403 a26-global-delete

S=$(code "$EVID/a26-org2.json" -X POST "$BASE/api/v1/sensors" -H "Authorization: Bearer $MGR_A_TOKEN" -H 'Content-Type: application/json' -d '{"sensorSn":"A26-ORG2","type":"VIBRATION","paramCodes":["A26_P"]}')
expect_code "$S" 201 a26-org2-create
ORG2_SENSOR=$(jget '.id' "$EVID/a26-org2.json")
S=$(code "$EVID/a26-org2-get.json" "$BASE/api/v1/sensors/$ORG2_SENSOR" -H "Authorization: Bearer $MGR_A_TOKEN")
expect_code "$S" 200 a26-org2-get
S=$(code "$EVID/a26-org2-cross.json" "$BASE/api/v1/sensors/$ORG2_SENSOR" -H "Authorization: Bearer $MGR_B_TOKEN")
expect_code "$S" 403 a26-org2-cross
S=$(code "$EVID/a26-org2-list.json" "$BASE/api/v1/sensors?size=200" -H "Authorization: Bearer $MGR_B_TOKEN")
expect_code "$S" 200 a26-org2-list
expect_field "$EVID/a26-org2-list.json" '.total' 0 a26-org2-list-total
S=$(code "$EVID/a26-org2-delete.json" -X DELETE "$BASE/api/v1/sensors/$ORG2_SENSOR" -H "Authorization: Bearer $MGR_A_TOKEN")
expect_code "$S" 204 a26-org2-delete

echo "ACCEPTANCE_OK"
