#!/usr/bin/env bash
# P2 D-08 backup: mysqldump (single transaction) -> gzip -> SHA256SUMS +
# manifest with version/digest/table row counts. Works with a compose MySQL
# container (PDM_MYSQL_CONTAINER) or a host mysqldump when PDM_MYSQL_CMD=host.
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"
OUT="artifacts/p2/backup"
while [ $# -gt 0 ]; do
  case "$1" in
    --out) OUT="$2"; shift 2 ;;
    *) echo "backup: unknown arg $1" >&2; exit 2 ;;
  esac
done
DB_ROOT="${PDM_DB_ROOT_PASSWORD:?PDM_DB_ROOT_PASSWORD is required}"
DB_NAME="${PDM_DB_NAME:-pdm}"
CONTAINER="${PDM_MYSQL_CONTAINER:-pdm-mysql}"
mkdir -p "$OUT"
TS=$(date -u +%Y%m%dT%H%M%SZ)
DUMP="$OUT/pdm-$TS.sql.gz"
LOG="$OUT/backup-$TS.log"
exec > >(tee "$LOG") 2>&1

echo "backup: start $(date -u +%Y-%m-%dT%H:%M:%SZ)"
if [ "${PDM_MYSQL_CMD:-docker}" = "host" ]; then
  command -v mysqldump >/dev/null || { echo "backup: mysqldump missing" >&2; exit 2; }
  mysqldump --single-transaction --routines --triggers --no-tablespaces \
    -h "${PDM_DB_HOST:-127.0.0.1}" -P "${PDM_DB_PORT:-3306}" -uroot -p"$DB_ROOT" "$DB_NAME" | gzip -9 > "$DUMP"
else
  docker exec -i "$CONTAINER" mysqldump --single-transaction --routines --triggers --no-tablespaces \
    -uroot -p"$DB_ROOT" "$DB_NAME" | gzip -9 > "$DUMP"
fi
gzip -t "$DUMP"
HASH=$(sha256sum "$DUMP" | awk '{print $1}')
echo "$HASH  $(basename "$DUMP")" > "$OUT/SHA256SUMS"
( cd "$OUT" && sha256sum -c SHA256SUMS )

mysql_q() {
  if [ "${PDM_MYSQL_CMD:-docker}" = "host" ]; then
    mysql -h "${PDM_DB_HOST:-127.0.0.1}" -P "${PDM_DB_PORT:-3306}" -uroot -p"$DB_ROOT" -N -B "$DB_NAME" -e "$1"
  else
    docker exec -i "$CONTAINER" mysql -uroot -p"$DB_ROOT" -N -B "$DB_NAME" -e "$1" 2>/dev/null
  fi
}
VERSION_JSON=$(curl -sf -m 5 "${PDM_BASE_URL:-http://127.0.0.1:30030}/api/v1/version" || echo "{\"version\":\"${PDM_BUILD_VERSION:-0.3.0-p2}\",\"imageDigest\":\"${PDM_IMAGE_DIGEST:-unknown}\"}")
TABLES="org_nodes users equipments points telemetry_raw alarms audit_logs integration_sync_batches alarm_outbox advice_compensations device_credentials"
python3 - "$OUT" "$DUMP" "$HASH" "$TS" "$VERSION_JSON" "$TABLES" <<'PY' > /tmp/pdm_backup_manifest.json
import json,sys,subprocess,os
out,dump,h,ts,version_json,tables=sys.argv[1:]
tables=tables.split()
def count(t):
    cmd=["docker","exec","-i",os.environ.get("PDM_MYSQL_CONTAINER","pdm-mysql"),"mysql","-uroot","-p"+os.environ.get("PDM_DB_ROOT_PASSWORD",""),"-N","-B",os.environ.get("PDM_DB_NAME","pdm"),"-e","SELECT COUNT(*) FROM "+t]
    if os.environ.get("PDM_MYSQL_CMD","docker")=="host":
        cmd=["mysql","-h",os.environ.get("PDM_DB_HOST","127.0.0.1"),"-P",os.environ.get("PDM_DB_PORT","3306"),"-uroot","-p"+os.environ.get("PDM_DB_ROOT_PASSWORD",""),"-N","-B",os.environ.get("PDM_DB_NAME","pdm"),"-e","SELECT COUNT(*) FROM "+t]
    p=subprocess.run(cmd,capture_output=True,text=True)
    return int(p.stdout.strip()) if p.returncode==0 and p.stdout.strip() else -1
version={}
try: version=json.loads(version_json)
except Exception: pass
doc={"file":os.path.basename(dump),"sha256":h,"createdAt":ts,"database":os.environ.get("PDM_DB_NAME","pdm"),
     "version":version.get("version","unknown"),"imageDigest":version.get("imageDigest","unknown"),
     "format":"mysqldump+gzip","tableRows":{t:count(t) for t in tables}}
print(json.dumps(doc,ensure_ascii=False,indent=1))
PY
mv /tmp/pdm_backup_manifest.json "$OUT/manifest.json"
echo "backup: dump=$DUMP sha256=$HASH"
echo "backup: manifest=$OUT/manifest.json"
echo "backup: done $(date -u +%Y-%m-%dT%H:%M:%SZ)"
if [ -n "${PDM_EVIDENCE_DIR:-}" ]; then
  mkdir -p "$PDM_EVIDENCE_DIR"
  cp "$LOG" "$PDM_EVIDENCE_DIR/d08-backup.txt"
  echo 0 > "$PDM_EVIDENCE_DIR/d08.exit"
fi
