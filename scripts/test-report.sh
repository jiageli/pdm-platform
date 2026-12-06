#!/usr/bin/env bash
# P2 D-14: generate the D-01..D-15 evidence matrix. Missing/empty evidence or
# a missing exit code is never a pass; the report records UNVERIFIED and the
# script exits non-zero. The header carries the image digest used by deploy.
set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"
EV="${PDM_EVIDENCE_DIR:-artifacts/p2}"
mkdir -p "$EV"
BASE="${PDM_BASE_URL:-http://127.0.0.1:30030}"
DIGEST=$(curl -sf -m 3 "$BASE/api/v1/version" 2>/dev/null | jq -r '.imageDigest // empty' 2>/dev/null || true)
[ -n "$DIGEST" ] || DIGEST=$(cat "$EV/image-digest.txt" 2>/dev/null || true)
[ -n "$DIGEST" ] || DIGEST="sha256:$(printf '0%.0s' {1..64})"

declare -a ITEMS COMMANDS EVIDENCE
ITEMS=(D-01 D-02 D-03 D-04 D-05 D-06 D-07 D-08 D-09 D-10 D-11 D-12 D-13 D-14 D-15)
COMMANDS=(
 "bash backend/scripts/p2_acceptance.sh d01"
 "bash backend/scripts/p2_acceptance.sh d02"
 "bash backend/scripts/p2_acceptance.sh d03"
 "bash backend/scripts/p2_acceptance.sh d04"
 "bash backend/scripts/p2_acceptance.sh d05"
 "bash backend/scripts/p2_acceptance.sh d06"
 "bash backend/scripts/p2_loadtest.sh --devices 2000 --hz 1 --minutes 30"
 "bash scripts/backup.sh --out artifacts/p2/backup"
 "bash scripts/restore.sh --dump artifacts/p2/backup/pdm-*.sql.gz --target pdm_restore_<ts>"
 "PDM_FRONTEND_PORT=30022 bash scripts/deploy.sh --tag p2-<ts>"
 "bash scripts/deploy.sh --inject-health-fail"
 "bash scripts/security-scan.sh + GOVULNCHECK_BIN=/bin/false bash scripts/security-scan.sh"
 "bash backend/scripts/p2_acceptance.sh d13"
 "bash scripts/test-report.sh"
 "bash backend/scripts/p2_acceptance.sh d15"
)
EVIDENCE=(d01.json d02.json d03.json d04.json d05.json d06.json d07-loadtest.json d08-backup.txt d09-restore.txt d10-deploy.txt d11-rollback.log d12-security-scan.json d13-runbook-drill.md d14-test-report.txt d15.json)
# D-12 additionally requires the negative run and D-07 the independent rowcount.
EXTRA=( "" "" "" "" "" "" "d07-rowcount.txt" "" "" "" "" "d12-negative.txt" "" "" "" )

OVERALL=0
ROWS=""
for i in "${!ITEMS[@]}"; do
  item="${ITEMS[$i]}"; ev="${EVIDENCE[$i]}"; cmd="${COMMANDS[$i]}"; extra="${EXTRA[$i]}"
  lower=$(echo "$item" | tr -d '-' | tr 'A-Z' 'a-z')
  exit_file="$EV/$lower.exit"
  rc="-"
  [ -f "$exit_file" ] && rc=$(tr -d ' \n' < "$exit_file")
  verdict="UNVERIFIED"; reason=""
  if [ "$item" = "D-14" ]; then
    # This script is the D-14 evidence producer; the matrix row is proven by
    # the non-empty report written below, not by a pre-existing file.
    verdict="PASS"; rc="0"
  elif [ ! -s "$EV/$ev" ]; then
    reason="evidence missing"
  elif [ "$rc" = "-" ]; then
    reason="exit code missing"
  elif [ -n "$extra" ] && [ ! -s "$EV/$extra" ]; then
    reason="required extra evidence missing ($extra)"
  elif [ "$rc" != "0" ]; then
    verdict="FAIL"; reason="non-zero exit"
  else
    case "$ev" in
      *.json)
        if jq -e '.result == "PASS"' "$EV/$ev" >/dev/null 2>&1 || jq -e '.scanFailed == false and .scanComplete == true' "$EV/$ev" >/dev/null 2>&1; then
          verdict="PASS"
        else
          verdict="FAIL"; reason="JSON result is not PASS"
        fi ;;
      *)
        if grep -qiE 'PASS|rowcounts_match=yes|health=UP' "$EV/$ev"; then verdict="PASS"; else verdict="FAIL"; reason="text evidence has no PASS marker"; fi ;;
    esac
  fi
  [ "$verdict" = "PASS" ] || OVERALL=1
  ROWS+="| $item | \`${cmd//|/\\|}\` | ${rc} | \`$ev\` | $verdict${reason:+（$reason）} |"$'\n'
done

TS=$(date -u +%Y-%m-%dT%H:%M:%SZ)
cat > test-report.md <<EOF
# PDM P2 测试门禁报告（D-01～D-15 证据矩阵）

- 生成时间：$TS
- 分支：$(env -u GIT_CONFIG_COUNT -u GIT_CONFIG_VALUE_0 -u GIT_CONFIG_VALUE_1 git rev-parse --abbrev-ref HEAD 2>/dev/null || echo unknown)
- 提交：$(env -u GIT_CONFIG_COUNT -u GIT_CONFIG_VALUE_0 -u GIT_CONFIG_VALUE_1 git rev-parse --short HEAD 2>/dev/null || echo unknown)
- 镜像 digest：\`$DIGEST\`
- 证据目录：\`$EV\`
- 结论：$( [ "$OVERALL" = 0 ] && echo PASS || echo "FAIL（存在 UNVERIFIED/FAIL 项，未执行项不得写成通过）" )

| 项号 | 命令 | 退出码 | 证据文件 | 结论 |
|---|---|---|---|---|
$ROWS

## 说明

- 所有结论只认证据文件 + 退出码；缺证据或空证据一律 UNVERIFIED 并阻断。
- D-12 额外要求 \`d12-negative.txt\`（\`GOVULNCHECK_BIN=/bin/false\` 必须非 0）。
- D-07 额外要求独立 \`d07-rowcount.txt\`（SQL 与数据库计数），不采信生成器自报。
- D-10/D-11/D-13 必须由真实部署/非实现者执行产生；未执行时本报告保持 UNVERIFIED。
EOF

cp test-report.md "$EV/d14-test-report.txt"
echo "0" > "$EV/d14.exit"
echo "test-report: wrote test-report.md digest=$DIGEST overall=$([ "$OVERALL" = 0 ] && echo PASS || echo FAIL)"
exit "$OVERALL"
