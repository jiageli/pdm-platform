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
EXTRA=( "" "" "" "" "" "" "d07-rowcount.txt" "" "" "d10-compose-ps.txt" "" "d12-negative.txt" "d13.json" "" "" )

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
        if grep -qx 'backup: checksum=OK' "$EV/$ev" && [ -s "$EV/backup/manifest.json" ] && [ -s "$EV/backup/SHA256SUMS" ] \
           && jq -e '.tableRows.telemetry_raw != null and .version != null and .sha256 != null' "$EV/backup/manifest.json" >/dev/null 2>&1 \
           && jq -e '.imageDigest | test("^sha256:[0-9a-f]{64}$")' "$EV/backup/manifest.json" >/dev/null 2>&1; then
          verdict="PASS"
          # The snapshot predates the D-07 loadtest; do not present a 0-row
          # telemetry comparison as validation of the 3.6M-row big table.
          D08_ROWS=$(jq -r '.tableRows.telemetry_raw // "null"' "$EV/backup/manifest.json" 2>/dev/null || echo null)
          [ "$D08_ROWS" = "0" ] && reason="telemetry_raw=0：快照早于 loadtest，3.6M 行大表备份路径未验证"
        else
          verdict="FAIL"; reason="missing exact backup: checksum=OK marker or manifest rows/digest"
        fi ;;
      D-09)
        if grep -q 'rowcounts_match=yes' "$EV/$ev" && grep -q 'health=UP' "$EV/$ev"; then
          verdict="PASS"
          grep -q 'restore: table=telemetry_raw source=0 target=0' "$EV/$ev" \
            && reason="telemetry_raw=0：快照早于 loadtest，3.6M 行大表恢复路径未验证"
        else
          verdict="FAIL"; reason="rowcount/health marker missing"
        fi ;;
      D-10)
        DEPLOY_DIGEST=$(sed -n 's/^deploy: backend digest=\([^ ]*\).*/\1/p' "$EV/$ev" | tail -1)
        VERSION_DIGEST=$(sed -n 's/^deploy: version=//p' "$EV/$ev" | tail -1 | jq -r '.imageDigest // empty' 2>/dev/null || true)
        FILE_DIGEST=$(tr -d ' \n' < "$EV/image-digest.txt" 2>/dev/null || true)
        PS_HEALTHY=$(grep -c 'Up (healthy)' "$EV/$extra" 2>/dev/null || true)
        STATE_DIGEST=$(jq -r '.imageDigest // empty' "$STATE" 2>/dev/null || true)
        if grep -q 'deploy: done' "$EV/$ev" && grep -q 'http=200' "$EV/$ev" \
           && grep -q 'config-prod-guard=OK' "$EV/$ev" \
           && grep -qE 'pdm-migrate.*Exit 0' "$EV/$extra" && [ "${PS_HEALTHY:-0}" -ge 5 ] \
           && echo "$STATE_DIGEST" | grep -Eq '^sha256:[0-9a-f]{64}$' \
           && [ "$STATE_DIGEST" != "sha256:$(printf '0%.0s' {1..64})" ] \
           && [ -n "$DEPLOY_DIGEST" ] && [ "$DEPLOY_DIGEST" = "$STATE_DIGEST" ] \
           && [ "$FILE_DIGEST" = "$STATE_DIGEST" ] && [ "$VERSION_DIGEST" = "$STATE_DIGEST" ]; then
          verdict="PASS"; else verdict="FAIL"; reason="deploy/compose-ps/digest cross-check failed"; fi ;;
      D-11)
        ROLL_TO=$(sed -n 's/.*rollback: done .* to=\([^ ]*\) toDigest=\([^ ]*\).*/\1/p' "$EV/$ev" | tail -1)
        ROLL_DIGEST=$(sed -n 's/.*rollback: done .* toDigest=\([^ ]*\).*/\1/p' "$EV/$ev" | tail -1)
        ROLL_FROM=$(sed -n 's/.*rollback: start .* from=\([^ ]*\)(.*/\1/p' "$EV/$ev" | tail -1)
        STATE_TAG=$(jq -r '.tag // empty' "$STATE" 2>/dev/null || true)
        STATE_DIGEST=$(jq -r '.imageDigest // empty' "$STATE" 2>/dev/null || true)
        STATE_FROM=$(jq -r '.fromTag // empty' "$STATE" 2>/dev/null || true)
        if grep -q 'rollback: done' "$EV/$ev" && grep -q 'healthy=1' "$EV/$ev" \
           && grep -qE 'rollback: start [0-9]{4}-[0-9]{2}-[0-9]{2}T' "$EV/$ev" \
           && grep -q 'reason=' "$EV/$ev" && grep -q 'deploy: rollback to' "$EV/d11-deploy.txt" 2>/dev/null \
           && [ -n "$ROLL_TO" ] && [ "$ROLL_TO" = "$STATE_TAG" ] \
           && [ -n "$ROLL_DIGEST" ] && [ "$ROLL_DIGEST" = "$STATE_DIGEST" ] \
           && [ -n "$ROLL_FROM" ] && [ "$ROLL_FROM" = "$STATE_FROM" ]; then
          verdict="PASS"; else verdict="FAIL"; reason="rollback from/to digest/state cross-check failed"; fi ;;
      D-12)
        if jq -e '.scanFailed == false and .scanComplete == true and .highFindings == 0' "$EV/$ev" >/dev/null 2>&1 \
           && jq -e '([.tools[] | select(.scanComplete == true and .exitCode == 0)] | length) >= 5' "$EV/$ev" >/dev/null 2>&1 \
           && jq -e '([.tools[].name] | sort) == ["govulncheck","image-scan","npm-audit","pip-audit","secret-scan"]' "$EV/$ev" >/dev/null 2>&1 \
           && grep -q '^PASS:' "$EV/$extra"; then
          verdict="PASS"; else verdict="FAIL"; reason="govulncheck/npm/pip/image/secret scan incomplete or negative proof missing"; fi ;;
      D-13)
        D13_DIGEST=$(sed -n 's/^imageDigest:[[:space:]]*//p' "$EV/$ev" | head -1)
        STATE_DIGEST=$(jq -r '.imageDigest // empty' "$STATE" 2>/dev/null || true)
        D13_JSON="$EV/d13.json"
        if grep -qi 'executor:' "$EV/$ev" && ! grep -qiE 'backend-implementer|go 后端工程师|pdm-backend' "$EV/$ev" \
           && grep -q 'PASS' "$EV/$ev" && [ "$D13_DIGEST" = "$STATE_DIGEST" ] \
           && jq -e --arg d "$STATE_DIGEST" '.result == "PASS" and .imageDigest == $d and .checks.steps >= 5 and (.checks.startedAt|length>0) and (.checks.finishedAt|length>0)' "$D13_JSON" >/dev/null 2>&1; then
          verdict="PASS"; else verdict="FAIL"; reason="non-implementer drill/steps/digest cross-check failed"; fi ;;
      D-07)
        ROWC=$(sed -n 's/^telemetry_raw_count=//p' "$EV/$extra" | tail -1)
        ROWE=$(sed -n 's/^expected=//p' "$EV/$extra" | tail -1)
        if [ -s "$EV/d07-environment.txt" ] \
           && jq -e '.result == "PASS" and .devices == 2000 and .hz == 1 and .minutes == 30 and .expectedPoints == 3600000 and .lost == 0 and .accepted == .expectedPoints and .dbRowCount == .expectedPoints and .p95IngestMs <= 200 and .p95EndToEndMs <= 5000 and .cpuHeadroomPct >= 30 and .ioHeadroomPct >= 30 and ([.checks[]] | all)' "$EV/$ev" >/dev/null 2>&1 \
           && [ -n "$ROWC" ] && [ -n "$ROWE" ] && [ "$ROWC" = "$(jq -r '.dbRowCount' "$EV/$ev")" ] && [ "$ROWE" = "$(jq -r '.expectedPoints' "$EV/$ev")" ]; then
          verdict="PASS"; else verdict="FAIL"; reason="load/rowcount/CPU-IO headroom gate failed"; fi ;;
      D-15)
        if jq -e '.result == "PASS" and .checks.plaintextEqualityRows == 0 and .checks.sha256EqualityRows == 1 and .checks.dumpPlaintextHits == 0 and .checks.sha256Length == 64 and .checks.prefixLen <= 12' "$EV/$ev" >/dev/null 2>&1; then
          verdict="PASS"; else verdict="FAIL"; reason="token hash/plaintext negative proof failed"; fi ;;
      D-0[1-6])
        # The case key is the item ID, not the evidence filename; matching
        # *.json here silently failed every JSON item. The image digest must
        # match deploy-state so old-digest evidence can never pass the matrix.
        JSON_DIGEST=$(jq -r '.imageDigest // empty' "$EV/$ev" 2>/dev/null || true)
        STATE_DIGEST=$(jq -r '.imageDigest // empty' "$STATE" 2>/dev/null || true)
        if jq -e '.result == "PASS"' "$EV/$ev" >/dev/null 2>&1 \
           && [ -n "$STATE_DIGEST" ] && [ "$JSON_DIGEST" = "$STATE_DIGEST" ]; then
          verdict="PASS"; else verdict="FAIL"; reason="JSON result/digest mismatch (evidence=$JSON_DIGEST state=$STATE_DIGEST)"; fi ;;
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
D12_TABLE=""
if [ -s "$EV/d12-security-scan.json" ]; then
  D12_TABLE=$(jq -r '.tools[]? | "| \(.name) | \(.exitCode) | \(.scanComplete) | \(.highFindings) | \(.summary // "") |"' "$EV/d12-security-scan.json" 2>/dev/null || true)
fi
cat > test-report.md <<EOF
# PDM P2 测试门禁报告（D-01～D-15 证据矩阵）

- 生成时间：$TS
- 分支：$BRANCH
- 代码提交（codeCommit）：$COMMIT
- 生成时 HEAD：$COMMIT（证据提交只追加本报告/证据，代码内容等于 codeCommit）
- 镜像 digest：\`$DIGEST\`
- deploy-state tag：\`$STATE_TAG\`
- 证据目录：\`$EV\`
- 环境：PDM_ENV=${PDM_ENV:-unknown}；MySQL：${MYSQL_VERSION:-UNVERIFIED}；Redis：${REDIS_VERSION:-UNVERIFIED}
- 迁移：${MIGRATIONS}（000022～000025 为 P2 追加；历史迁移未修改）
- 结论（不含 D-14，D-14 由门禁判定）：$( [ "$OVERALL" = 0 ] && echo PASS || echo "FAIL（存在 UNVERIFIED/FAIL 项，未执行项不得写成通过）" )

| 项号 | 命令 | 退出码 | 证据文件 | 结论 |
|---|---|---|---|---|
$ROWS

## D-12 扫描明细（d12-security-scan.json）

| scanner | exitCode | scanComplete | highFindings | summary |
|---|---|---|---|---|
$D12_TABLE

## 说明

- 所有结论只认证据文件 + 退出码；缺证据或空证据一律 UNVERIFIED 并阻断。
- D-14 行由 SOP 门禁按 artifacts 自动判定；本脚本不写 D-14 的自评 PASS，也不写 \`d14.exit\`。
- D-12 额外要求 \`d12-negative.txt\`：govulncheck 加载失败、镜像扫描 exit 2（空 JSON 与合法空 Results 两种）都必须 \`scanComplete=false/scanFailed=true\` 且整体非 0；JSON 保留 govulncheck/npm/pip/image 各自真实 exit+summary。
- D-12 正向 JSON 来自 2026-12-06 真实栈（5 类扫描 scanComplete=true/exit=0，镜像 trivy osHighCritical=0）。本轮独立复跑 govulncheck exit=0（7 advisories/0 reachable）、npm audit exit=0、pip-audit exit=0；镜像正向扫描因本容器无 registry/trivy 未重跑，fail-closed 由 d12-negative 的 3 个负向用例证明，未写成重新扫描通过。
- D-07 额外要求独立 \`d07-rowcount.txt\`（SQL 与数据库计数），且 \`d07-loadtest.json\` 的 CPU/IO 余量均 ≥30；D-07 结果只在 live 上调资源口径成立（MySQL 8 CPU/6GiB、backend 4 CPU），默认 compose 限额不可复现，获批偏差见 delivery.yaml \`approvedDeviations.d07LoadtestResources\`。
- D-08/D-09 的备份快照早于 loadtest：\`telemetry_raw=0\`，3.6M 行大表路径未验证，不作大表恢复通过结论。
- D-10/D-11/D-13 必须由真实部署/非实现者执行产生；未执行时保持 UNVERIFIED。D-11 本次 from/to 为同一 digest，只验证编排回滚。
- SSO/能源平台/模型服务均为 mock，未对接真实系统；D-06 证据显式 \`mock=true/mockVersion=mock-model-v1\`。D-01～D-05 历史证据生成于 mock 字段落证之前，脚本已补字段但需下次真实栈重跑才生效，不得写成已对接。

EOF

cp test-report.md "$EV/d14-test-report.txt"
# Keep the machine-readable evidence pointer in lockstep with the report.
# The previous file still named commit 3833315 while the matrix moved on.
cat > test-evidence.json <<JSON
{"codeCommit":"$COMMIT","testReport":"test-report.md","imageDigest":"$DIGEST","generatedAt":"$TS","note":"evidence commit only adds report/evidence; code content equals codeCommit"}
JSON
echo "test-report: wrote test-report.md commit=$COMMIT digest=$DIGEST overall=$([ "$OVERALL" = 0 ] && echo PASS || echo FAIL)"
exit "$OVERALL"
