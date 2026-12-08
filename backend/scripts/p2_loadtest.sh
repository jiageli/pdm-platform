#!/usr/bin/env bash
# P2 D-07 load test: 2000 devices x 1 Hz x N minutes through the real HTTP
# telemetry endpoint against MySQL 8. Each device sends a small batch every
# 5 s (<=500 points) so the API sees ~400 rps while preserving 1 Hz samples.
#
# Requires: PDM_BASE_URL, PDM_SEED_PASSWORD, PDM_DB_ROOT_PASSWORD and a MySQL
# container (PDM_MYSQL_CONTAINER, default pdm-mysql). Run against a disposable
# stack; the LOAD-* fixtures are recreated on each run.
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
cd "$ROOT"
BASE="${PDM_BASE_URL:-http://127.0.0.1:30030}"
DB_CONTAINER="${PDM_MYSQL_CONTAINER:-pdm-mysql}"
DB_ROOT="${PDM_DB_ROOT_PASSWORD:?PDM_DB_ROOT_PASSWORD is required}"
DB_NAME="${PDM_DB_NAME:-pdm}"
DEVICES=2000
HZ=1
MINUTES=30
BATCH_SECONDS=5
EVIDENCE="${PDM_EVIDENCE_DIR:-artifacts/p2}"
mkdir -p "$EVIDENCE" backend/artifacts
rm -f "$EVIDENCE/d07.exit"
# Evidence must point at the image that is actually serving. Prefer the
# deploy-state digest over a possibly stale PDM_IMAGE_DIGEST in the shell.
if [ -s artifacts/p2/deploy-state.json ]; then
  STATE_DIGEST=$(jq -r '.imageDigest // empty' artifacts/p2/deploy-state.json 2>/dev/null || true)
  [ -n "$STATE_DIGEST" ] && export PDM_IMAGE_DIGEST="$STATE_DIGEST"
fi

while [ $# -gt 0 ]; do
  case "$1" in
    --devices) DEVICES="$2"; shift 2 ;;
    --hz) HZ="$2"; shift 2 ;;
    --minutes) MINUTES="$2"; shift 2 ;;
    --batch-seconds) BATCH_SECONDS="$2"; shift 2 ;;
    *) echo "p2_loadtest: unknown arg $1" >&2; exit 2 ;;
  esac
done

mysql_q() {
  docker exec -i "$DB_CONTAINER" mysql -uroot -p"$DB_ROOT" -N -B "$DB_NAME" -e "$1" 2>/dev/null
}

echo "p2_loadtest: devices=$DEVICES hz=$HZ minutes=$MINUTES batch=${BATCH_SECONDS}s base=$BASE"
echo "p2_loadtest: provisioning LOAD-* fixtures"
mysql_q "DELETE FROM points WHERE equipment_id IN (SELECT id FROM equipments WHERE code LIKE 'LOAD-%');
DELETE FROM sensors WHERE equipment_id IN (SELECT id FROM equipments WHERE code LIKE 'LOAD-%');
DELETE FROM equipments WHERE code LIKE 'LOAD-%';
INSERT INTO parameters (param_code,name,unit,value_type,version,created_at,updated_at)
  VALUES ('LOAD_TEMP','load test temperature','C','FLOAT',1,NOW(3),NOW(3))
  ON DUPLICATE KEY UPDATE name=VALUES(name);"
python3 - "$DEVICES" <<'PY' > /tmp/pdm_load_equipments.sql
import sys
n=int(sys.argv[1])
print("INSERT INTO equipments (org_id,code,name,type,status,health_status,tags,version,created_at,updated_at) VALUES")
rows=[]
for i in range(1,n+1):
    rows.append("(1,'LOAD-%04d','load-device-%04d','PUMP','RUNNING','HEALTHY','[]',1,NOW(3),NOW(3))" % (i,i))
print(",\n".join(rows)+";")
PY
docker exec -i "$DB_CONTAINER" mysql -uroot -p"$DB_ROOT" "$DB_NAME" < /tmp/pdm_load_equipments.sql 2>/dev/null
mysql_q "INSERT INTO sensors (sensor_sn,type,equipment_id,org_id,status,version,created_at,updated_at)
  SELECT CONCAT('LOAD-SN-',RIGHT(code,4)),'TEMP',id,org_id,'ENABLED',1,NOW(3),NOW(3) FROM equipments WHERE code LIKE 'LOAD-%';
INSERT INTO points (equipment_id,point_code,name,sensor_id,param_code,unit,status,version,created_at,updated_at)
  SELECT e.id,'LOAD-PT','load point',s.id,'LOAD_TEMP','C','ENABLED',1,NOW(3),NOW(3)
  FROM equipments e JOIN sensors s ON s.equipment_id=e.id WHERE e.code LIKE 'LOAD-%';"
mysql_q "SELECT e.id,p.id FROM equipments e JOIN points p ON p.equipment_id=e.id WHERE e.code LIKE 'LOAD-%' ORDER BY e.id" \
  | python3 -c 'import sys,json; print(json.dumps([{"equipmentId":l.split("\t")[0],"pointId":l.split("\t")[1]} for l in sys.stdin if l.strip()]))' > /tmp/pdm_load_devices.json
COUNT=$(python3 -c 'import json;print(len(json.load(open("/tmp/pdm_load_devices.json"))))')
[ "$COUNT" = "$DEVICES" ] || { echo "p2_loadtest: provisioned $COUNT devices, want $DEVICES" >&2; exit 1; }

TOKEN=$(curl -sf -X POST "$BASE/api/v1/auth/login" -H 'Content-Type: application/json' \
  -d "{\"username\":\"admin\",\"password\":\"$PDM_SEED_PASSWORD\"}" | jq -r .token)
[ -n "$TOKEN" ] && [ "$TOKEN" != null ] || { echo "p2_loadtest: admin login failed" >&2; exit 1; }

export PATH="$PATH:/usr/local/go/bin"
(cd backend && GOFLAGS=-buildvcs=false go build -o /tmp/pdm-loadgen ./cmd/loadgen)

{
  echo "generated_at=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "image_digest=${PDM_IMAGE_DIGEST:-unknown}"
  echo "--- cpu ---"; lscpu 2>/dev/null | grep -E 'Model name|^CPU\(s\)|Thread|Core|Socket' || true
  echo "--- memory ---"; free -h 2>/dev/null || true
  echo "--- disk ---"; df -h . /tmp 2>/dev/null || true
  echo "--- docker ---"; docker info 2>/dev/null | grep -E 'Server Version|Storage Driver|Cgroup|CPUs|Total Memory' || true
  echo "--- mysql ---"; mysql_q "SHOW VARIABLES WHERE Variable_name IN ('innodb_flush_log_at_trx_commit','sync_binlog','max_connections')" || true
} > "$EVIDENCE/d07-environment.txt"

WINDOW_START=$(python3 -c 'from datetime import datetime,timezone;print(datetime.now(timezone.utc).strftime("%Y-%m-%d %H:%M:%S"))')
START_EPOCH=$(date +%s)
# Sample host CPU and disk utilisation while the load runs. The result feeds
# d07-loadtest.json peakCpuPct/peakIoUtilPct and the >=30% headroom gate.
STOP_FILE=$(mktemp); rm -f "$STOP_FILE"; RES_FILE=$(mktemp)
python3 - "$STOP_FILE" "$RES_FILE" <<'PY' &
import json,os,re,sys,time
stop,out=sys.argv[1],sys.argv[2]
def cpu():
    with open('/proc/stat') as f: parts=f.readline().split()
    vals=[int(x) for x in parts[1:]]
    idle=vals[3]+(vals[4] if len(vals)>4 else 0)
    return idle,sum(vals)
def io_ticks():
    total=0
    with open('/proc/diskstats') as f:
        for line in f:
            p=line.split()
            name=p[2] if len(p)>2 else ""
            # Count whole disks only; summing partitions double-counts IO and
            # produced a false 100% utilisation.
            if len(p)<14 or name.startswith(('loop','ram','dm-','sr')):
                continue
            if re.match(r'^(sd[a-z]+|vd[a-z]+|xvd[a-z]+)\d+$', name) or re.match(r'^nvme\d+n\d+p\d+$', name):
                continue
            total+=int(p[12])
    return total
last_t=time.monotonic(); last_idle,last_total=cpu(); last_io=io_ticks()
peak_cpu=0.0; peak_io=0.0
while not os.path.exists(stop):
    time.sleep(2)
    now=time.monotonic(); i,t=cpu(); d=io_ticks()
    dt=now-last_t
    if dt>0:
        dtot=t-last_total; didle=i-last_idle
        if dtot>0:
            peak_cpu=max(peak_cpu,100.0*(dtot-didle)/dtot)
        peak_io=max(peak_io,min(100.0,(d-last_io)/(dt*1000.0)*100.0))
    last_t,last_idle,last_total,last_io=now,i,t,d
json.dump({"peakCpuPct":round(peak_cpu,2),"peakIoUtilPct":round(peak_io,2),
           "cpuHeadroomPct":round(max(0.0,100.0-peak_cpu),2),
           "ioHeadroomPct":round(max(0.0,100.0-peak_io),2)},open(out,'w'))
PY
SAMPLER=$!
set +e
/tmp/pdm-loadgen --base-url "$BASE" --token "$TOKEN" --devices-file /tmp/pdm_load_devices.json \
  --devices "$DEVICES" --hz "$HZ" --minutes "$MINUTES" --batch-seconds "$BATCH_SECONDS" \
  --out "$EVIDENCE/d07-loadtest.json" | tee "$EVIDENCE/d07-loadgen-stdout.txt"
GEN_EXIT=${PIPESTATUS[0]}
touch "$STOP_FILE"
wait "$SAMPLER" 2>/dev/null || true
set -e
END_EPOCH=$(date +%s)
WINDOW_END=$(python3 -c "from datetime import datetime,timezone,timedelta;print((datetime.utcnow().replace(tzinfo=timezone.utc)+timedelta(seconds=5)).strftime('%Y-%m-%d %H:%M:%S'))")
EXPECTED=$((DEVICES*HZ*MINUTES*60))

# Independent DB count: SQL + output are stored verbatim, not only the
# loadgen's self-reported accepted counter.
ROWCOUNT_SQL="SELECT COUNT(*) FROM telemetry_raw WHERE equipment_id IN (SELECT id FROM equipments WHERE code LIKE 'LOAD-%') AND ts >= '$WINDOW_START' AND ts <= '$WINDOW_END'"
DB_COUNT=$(mysql_q "$ROWCOUNT_SQL")
{
  echo "D-07 independent rowcount artifact"
  echo "generated_at=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "window_start=$WINDOW_START"
  echo "window_end=$WINDOW_END"
  echo "expected=$EXPECTED"
  echo "sql=$ROWCOUNT_SQL"
  echo "telemetry_raw_count=$DB_COUNT"
} > "$EVIDENCE/d07-rowcount.txt"

python3 - "$EVIDENCE/d07-loadtest.json" "$EXPECTED" "$DB_COUNT" "$GEN_EXIT" "$START_EPOCH" "$END_EPOCH" "$EVIDENCE" "${PDM_IMAGE_DIGEST:-}" "$RES_FILE" <<'PY'
import json,sys,os
path,expected,db_count,gen_exit,start,end,evidence,digest,res_path=sys.argv[1:]
d=json.load(open(path))
d["dbRowCount"]=int(db_count)
d["expectedPoints"]=int(expected)
d["lost"]=int(expected)-int(d.get("accepted",0))
d["generatorExit"]=int(gen_exit)
d["durationSeconds"]=int(end)-int(start)
d["rowcountArtifact"]="artifacts/p2/d07-rowcount.txt"
if digest:
    d["imageDigest"]=digest
try:
    res=json.load(open(res_path))
except Exception:
    res={"peakCpuPct":None,"peakIoUtilPct":None,"cpuHeadroomPct":None,"ioHeadroomPct":None}
for k in ("peakCpuPct","peakIoUtilPct","cpuHeadroomPct","ioHeadroomPct"):
    d[k]=res.get(k)
checks={
 "acceptedEqualsExpected": int(d.get("accepted",0))==int(expected),
 "dbCountEqualsExpected": int(db_count)==int(expected),
 "lostZero": d["lost"]==0,
 "p95IngestWithin200ms": float(d.get("p95IngestMs",999999))<=200,
 "p95EndToEndWithin5s": float(d.get("p95EndToEndMs",999999))<=5000,
 "generatorExitZero": int(gen_exit)==0,
 "cpuHeadroomAtLeast30": d.get("cpuHeadroomPct") is not None and float(d["cpuHeadroomPct"])>=30,
 "ioHeadroomAtLeast30": d.get("ioHeadroomPct") is not None and float(d["ioHeadroomPct"])>=30,
}
d["checks"]=checks
d["result"]="PASS" if all(checks.values()) else "FAIL"
json.dump(d,open(path,"w"),ensure_ascii=False,indent=1)
open(os.path.join(evidence,"d07.exit"),"w").write("0\n" if d["result"]=="PASS" else "1\n")
print("d07: %s accepted=%s db=%s expected=%s p95Ingest=%sms p95E2E=%sms" % (
  d["result"],d["accepted"],db_count,expected,d.get("p95IngestMs"),d.get("p95EndToEndMs")))
PY
[ -f "$EVIDENCE/d07.exit" ] && [ "$(cat "$EVIDENCE/d07.exit")" = "0" ]
