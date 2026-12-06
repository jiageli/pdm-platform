#!/usr/bin/env bash
# Build artifacts/p2/EVIDENCE-INDEX.md for the current valid evidence set.
# Old FAIL/superseded evidence must be moved to artifacts/p2/superseded/ with
# a first line "VOID"; this script lists such files separately.
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"
EV="artifacts/p2"
BASE="${PDM_BASE_URL:-http://127.0.0.1:30030}"
DIGEST=$(curl -sf -m 3 "$BASE/api/v1/version" 2>/dev/null | jq -r '.imageDigest // empty' 2>/dev/null || true)
[ -n "$DIGEST" ] || DIGEST=$(cat "$EV/image-digest.txt" 2>/dev/null || echo "unknown")
EXECUTOR="${PDM_EVIDENCE_EXECUTOR:-backend-implementer}"
TS=$(date -u +%Y-%m-%dT%H:%M:%SZ)
mkdir -p "$EV/superseded"
{
  echo "# P2 证据索引（EVIDENCE-INDEX）"
  echo
  echo "- 生成时间：$TS"
  echo "- 镜像 digest：\`$DIGEST\`"
  echo "- 执行人：$EXECUTOR（D-13 必须由非实现者另填）"
  echo "- 分支：$(env -u GIT_CONFIG_COUNT -u GIT_CONFIG_VALUE_0 -u GIT_CONFIG_VALUE_1 git rev-parse --abbrev-ref HEAD 2>/dev/null || echo unknown)"
  echo "- 提交：$(env -u GIT_CONFIG_COUNT -u GIT_CONFIG_VALUE_0 -u GIT_CONFIG_VALUE_1 git rev-parse --short HEAD 2>/dev/null || echo unknown)"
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
      result="PASS"
      if echo "$f" | grep -q '\.json$'; then
        r=$(jq -r '.result // (if .scanFailed == false and .scanComplete == true then "PASS" else empty end)' "$f" 2>/dev/null || true)
        [ -n "$r" ] && result="$r"
      else
        base=$(basename "$f"); item=$(echo "$base" | sed -E 's/^(d[0-9]+).*/\1/')
        if [ -f "$EV/$item.exit" ]; then
          [ "$(tr -d ' \n' < "$EV/$item.exit")" = "0" ] && result="PASS" || result="FAIL"
        fi
      fi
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
  echo "- 明文 token/密钥不得进入本目录；D-15 只记录哈希与计数。"
} > "$EV/EVIDENCE-INDEX.md"
echo "evidence-index: wrote $EV/EVIDENCE-INDEX.md digest=$DIGEST"
