#!/usr/bin/env bash
# P2 D-09 restore: import the dump into a throwaway database, compare key table
# row counts against the source, verify the source API health, then drop the
# temporary database. Any mismatch exits non-zero.
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"
DUMP=""
TARGET=""
while [ $# -gt 0 ]; do
  case "$1" in
    --dump) DUMP="$2"; shift 2 ;;
    --target) TARGET="$2"; shift 2 ;;
    *) echo "restore: unknown arg $1" >&2; exit 2 ;;
  esac
done
[ -n "$DUMP" ] && [ -f "$DUMP" ] || { echo "restore: --dump file not found" >&2; exit 2; }
TARGET="${TARGET:-pdm_restore_$(date +%s)}"
DB_ROOT="${PDM_DB_ROOT_PASSWORD:?PDM_DB_ROOT_PASSWORD is required}"
SRC="${PDM_DB_NAME:-pdm}"
CONTAINER="${PDM_MYSQL_CONTAINER:-pdm-mysql}"
LOG="artifacts/p2/restore-$(date -u +%Y%m%dT%H%M%SZ).log"
mkdir -p artifacts/p2
exec > >(tee "$LOG") 2>&1
echo "restore: start $(date -u +%Y-%m-%dT%H:%M:%SZ) target=$TARGET dump=$DUMP"
gzip -t "$DUMP"
( cd "$(dirname "$DUMP")" && sha256sum -c SHA256SUMS )

mysql_root() { docker exec -i "$CONTAINER" mysql -uroot -p"$DB_ROOT" -N -B -e "$1" 2>/dev/null; }
mysql_db() { docker exec -i "$CONTAINER" mysql -uroot -p"$DB_ROOT" -N -B "$1" -e "$2" 2>/dev/null; }

mysql_root "DROP DATABASE IF EXISTS \`$TARGET\`; CREATE DATABASE \`$TARGET\` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
gzip -dc "$DUMP" | docker exec -i "$CONTAINER" mysql -uroot -p"$DB_ROOT" "$TARGET" 2>/dev/null
TABLES="org_nodes users equipments points telemetry_raw alarms audit_logs integration_sync_batches alarm_outbox advice_compensations device_credentials"
MISMATCH=0
for t in $TABLES; do
  a=$(mysql_db "$SRC" "SELECT COUNT(*) FROM $t" || echo "ERR")
  b=$(mysql_db "$TARGET" "SELECT COUNT(*) FROM $t" || echo "ERR")
  echo "restore: table=$t source=$a target=$b"
  [ "$a" = "$b" ] || MISMATCH=1
done
[ "$MISMATCH" = 0 ] || { echo "restore: ROWCOUNT MISMATCH" >&2; exit 1; }
HEALTH=$(curl -sf -m 5 "${PDM_BASE_URL:-http://127.0.0.1:30030}/api/v1/health" || true)
echo "restore: source health=$HEALTH"
echo "$HEALTH" | grep -q '"status":"UP"' || { echo "restore: health not UP" >&2; exit 1; }
mysql_root "DROP DATABASE \`$TARGET\`;"
echo "restore: done $(date -u +%Y-%m-%dT%H:%M:%SZ) rowcounts_match=yes health=UP target_dropped=yes"
if [ -n "${PDM_EVIDENCE_DIR:-}" ]; then
  mkdir -p "$PDM_EVIDENCE_DIR"
  cp "$LOG" "$PDM_EVIDENCE_DIR/d09-restore.txt"
  echo 0 > "$PDM_EVIDENCE_DIR/d09.exit"
fi
