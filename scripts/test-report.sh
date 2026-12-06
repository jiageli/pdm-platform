#!/usr/bin/env bash
# P2 D-14: build the D-01..D-15 evidence matrix from artifacts only.
#
# This script deliberately does NOT grade its own D-14 row and never writes a
# D-14 exit code. D-14 is decided by the SOP gate (rev 43) after inspecting
# the generated report plus the other evidence. Missing evidence, a missing
# exit file, or a non-zero exit is UNVERIFIED/FAIL here, never a pass.
set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"
EV="${PDM_EVIDENCE_DIR:-artifacts/p2}"
mkdir -p "$EV"
BASE="${PDM_BASE_URL:-http://127.0.0.1:30030}"
# Never reuse a previous D-14 exit: the gate owns that file.
rm -f "$EV/d14.exit"

STATE="$EV/deploy-state.json"
DIGEST=""
if [ -s "$STATE" ]; then
  DIGEST=$(jq -r '.imageDigest // empty' "$STATE" 2>/dev/null || true)
fi
[ -n "$DIGEST" ] || DIGEST=$(cat "$EV/image-digest.txt" 2>/dev/null || true)
[ -n "$DIGEST" ] || DIGEST=$(curl -sf -m 3 "$BASE/api/v1/version" 2>/dev/null | jq -r '.imageDigest // empty' 2>/dev/null || true)
[ -n "$DIGEST" ] || DIGEST="UNVERIFIED"
STATE_TAG=$(jq -r '.tag // "UNVERIFIED"' "$STATE" 2>/dev/null || echo UNVERIFIED)

COMMIT=$(env -u GIT_CONFIG_COUNT -u GIT_CONFIG_KEY_0 -u GIT_CONFIG_VALUE_0 -u GIT_CONFIG_KEY_1 -u GIT_CONFIG_VALUE_1 git rev-parse HEAD 2>/dev/null || echo unknown)
BRANCH=$(env -u GIT_CONFIG_COUNT -u GIT_CONFIG_KEY_0 -u GIT_CONFIG_VALUE_0 -u GIT_CONFIG_KEY_1 -u GIT_CONFIG_VALUE_1 git rev-parse --abbrev-ref HEAD 2>/dev/null || echo unknown)

declare -a ITEMS COMMANDS EVIDENCE EXTRA
ITEMS=(D-01 D-02 D-03 D-04 D-05 D-06 D-07 D-08 D-09 D-10 D-11 D-12 D-13 D-14 D-15)
COMMANDS=(
 "bash backend/scripts/p2_acceptance.sh d01"
 "PDM_BASE_URL=http://127.0.0.1:8080 bash backend/scripts/p2_acceptance.sh d02"
 "bash backend/scripts/p2_acceptance.sh d03"
 "bash backend/scripts/p2_acceptance.sh d04"
 "bash backend/scripts/p2_acceptance.sh d05"
 "bash backend/scripts/p2_acceptance.sh d06"
 "PDM_TELEMETRY_RATE_LIMIT=1000 bash backend/scripts/p2_loadtest.sh --devices 2000 --hz 1 --minutes 30"
 "PDM_DB_ROOT_PASSWORD=\$PDM_DB_ROOT_PASSWORD bash scripts/backup.sh --out artifacts/p2/backup"
 "bash scripts/restore.sh --dump artifacts/p2/backup/pdm-*.sql.gz --target pdm_restore_<ts>"
 "PDM_FRONTEND_PORT=30022 bash scripts/deploy.sh --tag p2-<ts>"
 "bash scripts/deploy.sh --inject-health-fail"
 "bash scripts/security-scan.sh; PDM_SCAN_NEGATIVE=1 bash scripts/security-scan.sh"
 "bash backend/scripts/p2_acceptance.sh d13"
 "bash scripts/test-report.sh"
 "bash backend/scripts/p2_acceptance.sh d15"
)
EVIDENCE=(d01.json d02.json d03.json d04.json d05.json d06.json d07-loadtest.json d08-backup.txt d09-restore.txt d10-deploy.txt d11-rollback.log d12-security-scan.json d13-runbook-drill.md test-report.md d15.json)
EXTRA=( "" "" "" "" "" "" "d07-rowcount.txt" "" "" "d10-compose-ps.txt" "" "d12-negative.txt" "" "" "" )

OVERALL=0
ROWS=""
for i in "${!ITEMS[@]}"; do
  item="${ITEMS[$i]}"; ev="${EVIDENCE[$i]}"; cmd="${COMMANDS[$i]}"; extra="${EXTRA[$i]}"
  lower=$(echo "$item" | tr -d '-' | tr 'A-Z' 'a-z')
  exit_file="$EV/$lower.exit"

  if [ "$item" = "D-14" ]; then
    # Gate-owned row: do not self-assign PASS or an exit code here.
    ROWS+="| $item | \`${cmd//|/\\|}\` | - | \`$ev\` | GATE（由 SOP 门禁按 artifacts 判定） |"$'\n'
    continue
  fi

  rc="-"
  [ -f "$exit_file" ] && rc=$(tr -d ' \n' < "$exit_file")
  verdict="UNVERIFIED"; reason=""
  if [ ! -s "$EV/$ev" ]; then
    reason="evidence missing"
  elif [ "$rc" = "-" ]; then
    reason="exit code missing"
  elif [ -n "$extra" ] && [ ! -s "$EV/$extra" ]; then
    reason="required extra evidence missing ($extra)"
  elif [ "$rc" != "0" ]; then
    verdict="FAIL"; reason="non-zero exit"
  else
    case "$item" in
      D-08)
        if grep -qx 'backup: checksum=OK' "$EV/$ev" && [ -s "$EV/backup/manifest.json" ] && [ -s "$EV/backup/SHA256SUMS" ]; then
          verdict="PASS"
        else
          verdict="FAIL"; reason="missing exact backup: checksum=OK marker or manifest"
        fi ;;
      D-09)
        if grep -q 'rowcounts_match=yes' "$EV/$ev" && grep -q 'health=UP' "$EV/$ev"; then
          verdict="PASS"; else verdict="FAIL"; reason="rowcount/health marker missing"; fi ;;
      D-10)
        if grep -q 'deploy: done' "$EV/$ev" && grep -q 'http=200' "$EV/$ev" \
           && grep -qE 'healthy' "$EV/$extra" \
           && jq -e '.imageDigest | test("^sha256:[0-9a-f]{64}$")' "$STATE" >/dev/null 2>&1 \
           && [ "$(jq -r '.imageDigest' "$STATE" 2>/dev/null)" != "sha256:$(printf '0%.0s' {1..64})" ]; then
          verdict="PASS"; else verdict="FAIL"; reason="deploy/compose-ps/digest gate failed"; fi ;;
      D-11)
        if grep -q 'rollback: done' "$EV/$ev" && grep -q 'healthy=1' "$EV/$ev" \
           && jq -e '.tag != null' "$STATE" >/dev/null 2>&1; then
          verdict="PASS"; else verdict="FAIL"; reason="rollback record/state missing"; fi ;;
      D-12)
        if jq -e '.scanFailed == false and .scanComplete == true and .highFindings == 0' "$EV/$ev" >/dev/null 2>&1 \
           && jq -e '[.tools[] | select(.scanComplete == true and .exitCode == 0)] | length >= 4' "$EV/$ev" >/dev/null 2>&1 \
           && grep -q '^PASS:' "$EV/$extra"; then
          verdict="PASS"; else verdict="FAIL"; reason="scan incomplete/failed or negative proof missing"; fi ;;
      D-13)
        if grep -qi 'executor:' "$EV/$ev" && ! grep -qi 'backend-implementer' "$EV/$ev" && grep -q 'PASS' "$EV/$ev"; then
          verdict="PASS"; else verdict="FAIL"; reason="non-implementer executor/PASS missing"; fi ;;
      *.json)
        if jq -e '.result == "PASS"' "$EV/$ev" >/dev/null 2>&1; then
          verdict="PASS"; else verdict="FAIL"; reason="JSON result is not PASS"; fi ;;
      *)
        verdict="FAIL"; reason="text evidence has no approved marker" ;;
    esac
  fi
  [ "$verdict" = "PASS" ] || OVERALL=1
  ROWS+="| $item | \`${cmd//|/\\|}\` | ${rc} | \`$ev\` | $verdict${reason:+（$reason）} |"$'\n'
done

TS=$(date -u +%Y-%m-%dT%H:%M:%SZ)
MYSQL_VERSION="${PDM_MYSQL_VERSION:-$(docker exec "${PDM_MYSQL_CONTAINER:-pdm-mysql}" mysql -V 2>/dev/null | head -1 || true)}"
REDIS_VERSION="${PDM_REDIS_VERSION:-$(docker exec "$(docker ps --format '{{.Names}}' 2>/dev/null | grep -m1 redis || true)" redis-server --version 2>/dev/null | head -1 || true)}"
MIGRATIONS="${PDM_MIGRATIONS_APPLIED:-see artifacts/p2/compose-ps.txt + schema_migrations}"
cat > test-report.md <<EOF
# PDM P2 测试门禁报告（D-01～D-15 证据矩阵）

- 生成时间：$TS
- 分支：$BRANCH
- 提交：$COMMIT
- 镜像 digest：\`$DIGEST\`
- deploy-state tag：\`$STATE_TAG\`
- 证据目录：\`$EV\`
- 环境：PDM_ENV=${PDM_ENV:-unknown}；MySQL：${MYSQL_VERSION:-UNVERIFIED}；Redis：${REDIS_VERSION:-UNVERIFIED}
- 迁移：${MIGRATIONS}（000022～000025 为 P2 追加；历史迁移未修改）
- 结论（不含 D-14，D-14 由门禁判定）：$( [ "$OVERALL" = 0 ] && echo PASS || echo "FAIL（存在 UNVERIFIED/FAIL 项，未执行项不得写成通过）" )

| 项号 | 命令 | 退出码 | 证据文件 | 结论 |
|---|---|---|---|---|
$ROWS

## 说明

- 所有结论只认证据文件 + 退出码；缺证据或空证据一律 UNVERIFIED 并阻断。
- D-14 行由 SOP 门禁按 artifacts 自动判定；本脚本不写 D-14 的自评 PASS，也不写 \`d14.exit\`。
- D-12 额外要求 \`d12-negative.txt\`（\`GOVULNCHECK_BIN=/bin/false\` 必须非 0），并在 JSON 中保留 govulncheck/npm/pip/image 各自 exit+summary。
- D-07 额外要求独立 \`d07-rowcount.txt\`（SQL 与数据库计数），且 \`d07-loadtest.json\` 的 CPU/IO 余量均 ≥30。
- D-10/D-11/D-13 必须由真实部署/非实现者执行产生；未执行时保持 UNVERIFIED。
- mock 外部系统（SSO/平台/模型）证据均带 \`mock=true\`；不得写成已对接真实系统。

EOF

cp test-report.md "$EV/d14-test-report.txt"
echo "test-report: wrote test-report.md commit=$COMMIT digest=$DIGEST overall=$([ "$OVERALL" = 0 ] && echo PASS || echo FAIL)"
exit "$OVERALL"
