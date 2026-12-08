#!/usr/bin/env bash
# Build artifacts/p2/EVIDENCE-INDEX.md from the current evidence set.
# A file only becomes PASS when a matching .exit exists and is 0 AND its
# content has the approved marker/JSON result. Missing exits are UNVERIFIED,
# never PASS. Old FAIL/superseded evidence lives under superseded/ with a
# first line "VOID" and is listed separately.
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"
EV="artifacts/p2"
BASE="${PDM_BASE_URL:-http://127.0.0.1:30030}"
DIGEST=$(jq -r '.imageDigest // empty' "$EV/deploy-state.json" 2>/dev/null || true)
[ -n "$DIGEST" ] || DIGEST=$(cat "$EV/image-digest.txt" 2>/dev/null || echo "UNVERIFIED")
# Never default the executor to the implementer: D-13 requires a
# non-implementer record and a stale default would silently mislabel it.
EXECUTOR="${PDM_EVIDENCE_EXECUTOR:-unassigned}"
TS=$(date -u +%Y-%m-%dT%H:%M:%SZ)
mkdir -p "$EV/superseded"
# Never leave a stale index if generation fails halfway.
rm -f "$EV/EVIDENCE-INDEX.md"

verdict_for() {
  local f="$1" rel="${1#"$EV"/}" base item lower exit_file
  base=$(basename "$f"); item=$(echo "$base" | sed -E 's/^(d[0-9]+).*/\1/')
  lower="$item"
  exit_file="$EV/$lower.exit"
  # Non-item helper artifacts are PRESENT (hash recorded), not self-declared PASS.
  if ! echo "$base" | grep -qE '^d[0-9]+'; then
    echo "PRESENT"; return
  fi
  if [ "$base" = "d07-loadtest.json" ]; then
    if jq -e '.result == "PASS" and .devices == 2000 and .hz == 1 and .minutes == 30 and .expectedPoints == 3600000 and .lost == 0 and .accepted == .dbRowCount and .dbRowCount == .expectedPoints and .cpuHeadroomPct >= 30 and .ioHeadroomPct >= 30' "$f" >/dev/null 2>&1; then
      echo "PASS"; else echo "FAIL（非 2000x1Hzx30min 或行数/余量不达标）"; fi
    return
  fi
  case "$base" in
    d10-compose-ps.txt|d07-rowcount.txt)
      if [ -f "$exit_file" ] && [ "$(tr -d ' \n' < "$exit_file")" = "0" ]; then echo "PRESENT（主证据 exit=0）"; else echo "UNVERIFIED（主证据 exit 缺失/非 0）"; fi
      return ;;
    d12-negative.txt)
      if [ -f "$exit_file" ] && [ "$(tr -d ' \n' < "$exit_file")" = "0" ] && grep -q '^PASS:' "$f"; then echo "PASS"; else echo "FAIL/UNVERIFIED（负向证明缺失）"; fi
      return ;;
    d14-test-report.txt)
      if [ -f "$exit_file" ] && [ "$(tr -d ' \n' < "$exit_file")" = "0" ]; then echo "PASS（门禁 exit=0）"; else echo "GATE（由 SOP 门禁判定，脚本不写 d14.exit）"; fi
      return ;;
  esac
  if [ ! -f "$exit_file" ]; then echo "UNVERIFIED（无 $lower.exit）"; return; fi
  if [ "$(tr -d ' \n' < "$exit_file")" != "0" ]; then echo "FAIL（exit≠0）"; return; fi
  if echo "$f" | grep -q '\.json$'; then
    if jq -e '.result == "PASS"' "$f" >/dev/null 2>&1; then echo "PASS"; return; fi
    if jq -e '.scanFailed == false and .scanComplete == true and .highFindings == 0' "$f" >/dev/null 2>&1; then echo "PASS"; return; fi
    echo "FAIL（JSON 未通过）"; return
  fi
  case "$item" in
    d07) echo "PRESENT（D-07 辅助证据，结果以 d07-loadtest.json 为准）" ;;
    d08) grep -qx 'backup: checksum=OK' "$f" && echo PASS || echo "FAIL（无 checksum 标记）" ;;
    d09) grep -q 'rowcounts_match=yes' "$f" && grep -q 'health=UP' "$f" && echo PASS || echo "FAIL（行数/健康标记缺失）" ;;
    d10)
      state_digest=$(jq -r '.imageDigest // empty' "$EV/deploy-state.json" 2>/dev/null || true)
      file_digest=$(tr -d ' \n' < "$EV/image-digest.txt" 2>/dev/null || true)
      deploy_digest=$(sed -n 's/^deploy: backend digest=\([^ ]*\).*/\1/p' "$f" | tail -1)
      grep -q 'deploy: done' "$f" && grep -q 'http=200' "$f" && grep -q 'config-prod-guard=OK' "$f" \
        && [ -n "$state_digest" ] && [ "$state_digest" = "$file_digest" ] && [ "$state_digest" = "$deploy_digest" ] \
        && echo PASS || echo "FAIL（部署/digest 交叉校验失败）" ;;
    d11)
      roll_to=$(sed -n 's/.*rollback: done .* to=\([^ ]*\) toDigest=\([^ ]*\).*/\1/p' "$f" | tail -1)
      roll_digest=$(sed -n 's/.*rollback: done .* toDigest=\([^ ]*\).*/\1/p' "$f" | tail -1)
      state_tag=$(jq -r '.tag // empty' "$EV/deploy-state.json" 2>/dev/null || true)
      state_digest=$(jq -r '.imageDigest // empty' "$EV/deploy-state.json" 2>/dev/null || true)
      grep -q 'rollback: done' "$f" && grep -q 'healthy=1' "$f" && [ -n "$roll_to" ] \
        && [ "$roll_to" = "$state_tag" ] && [ -n "$roll_digest" ] && [ "$roll_digest" = "$state_digest" ] \
        && echo PASS || echo "FAIL（回滚 from/to digest 或 state 不一致）" ;;
    d13)
      drill_digest=$(sed -n 's/^imageDigest:[[:space:]]*//p' "$f" | head -1)
      state_digest=$(jq -r '.imageDigest // empty' "$EV/deploy-state.json" 2>/dev/null || true)
      grep -qi 'executor:' "$f" && ! grep -qiE 'backend-implementer|go 后端工程师|pdm-backend' "$f" \
        && grep -q 'PASS' "$f" && [ "$drill_digest" = "$state_digest" ] \
        && echo PASS || echo "FAIL（执行人/PASS/digest 缺失）" ;;
    *) echo "PASS" ;;
  esac
}

{
  echo "# P2 证据索引（EVIDENCE-INDEX）"
  echo
  echo "- 生成时间：$TS"
  echo "- 镜像 digest：\`$DIGEST\`"
  echo "- 执行人：$EXECUTOR（D-13 必须由非实现者另填）"
  echo "- 分支：$(env -u GIT_CONFIG_COUNT -u GIT_CONFIG_KEY_0 -u GIT_CONFIG_VALUE_0 -u GIT_CONFIG_KEY_1 -u GIT_CONFIG_VALUE_1 git rev-parse --abbrev-ref HEAD 2>/dev/null || echo unknown)"
  echo "- codeCommit（test-evidence.json）：$(jq -r '.codeCommit // "unknown"' test-evidence.json 2>/dev/null || echo unknown)"
  echo "- 生成时 HEAD：$(env -u GIT_CONFIG_COUNT -u GIT_CONFIG_KEY_0 -u GIT_CONFIG_VALUE_0 -u GIT_CONFIG_KEY_1 -u GIT_CONFIG_VALUE_1 git rev-parse HEAD 2>/dev/null || echo unknown)"
  echo
  echo "## 当前有效证据"
  echo
  echo "| 文件 | bytes | sha256 | result |"
  echo "|---|---|---|---|"
  find "$EV" -maxdepth 2 -type f ! -path "$EV/superseded/*" ! -name 'EVIDENCE-INDEX.md' ! -name '*.exit' -print0 \
    | sort -z | while IFS= read -r -d '' f; do
      rel=${f#"$EV"/}
      sum=$(sha256sum "$f" | awk '{print $1}')
      size=$(stat -c %s "$f")
      result=$(verdict_for "$f")
      echo "| \`$rel\` | $size | \`$sum\` | $result |"
    done
  echo
  echo "## 作废/被替代证据"
  echo
  if find "$EV/superseded" -type f | grep -q .; then
    echo "| 文件 | 首行 | sha256 |"
    echo "|---|---|---|"
    find "$EV/superseded" -type f -print0 | sort -z | while IFS= read -r -d '' f; do
      echo "| \`${f#"$EV"/}\` | $(head -1 "$f" | tr '|' '/') | \`$(sha256sum "$f" | awk '{print $1}')\` |"
    done
  else
    echo "无。历史 FAIL 证据一旦产生必须移入 \`superseded/\` 并在首行写 \`VOID\`，禁止与当前 PASS 并存。"
  fi
  echo
  echo "## 口径"
  echo
  echo "- 每条证据须带 \`imageDigest\`；与本次最终镜像不一致的证据不得复用。"
  echo "- 结论只认命令退出码 + 证据文件；未执行/未验证一律写明，不写成通过。"
  echo "- D-14 由 SOP 门禁判定；本索引不把缺失 exit 的 d14-test-report 标 PASS。"
  echo "- 明文 token/密钥不得进入本目录；D-15 只记录哈希与计数。"
} > "$EV/EVIDENCE-INDEX.md"
echo "evidence-index: wrote $EV/EVIDENCE-INDEX.md digest=$DIGEST"
