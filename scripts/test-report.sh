#!/usr/bin/env bash
# 产品化验收报告生成器：输出 U-01～U-14 矩阵（本 loop 唯一权威报告）
# 用法: [PDM_EVIDENCE_DIR=artifacts/ui] bash scripts/test-report.sh
set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd); cd "$ROOT"
EV="${PDM_EVIDENCE_DIR:-artifacts/ui}"; mkdir -p "$EV"
COMMIT=$(env -u GIT_CONFIG_COUNT git rev-parse HEAD 2>/dev/null || echo unknown)
BRANCH=$(env -u GIT_CONFIG_COUNT git rev-parse --abbrev-ref HEAD 2>/dev/null || echo unknown)
DIGEST=$(cat artifacts/p2/image-digest.txt 2>/dev/null || echo UNVERIFIED)

# 静态项（可独立复算）
u01=FAIL; grep -rnE -e 'P0-A' -e 'P0-B' -e 'P1' -e 'P2' -e '阶段边界' -e 'Integration & Release' frontend/src \
  --exclude='*.test.ts' --exclude-dir=test 2>/dev/null | grep -vE '^[^:]+:[0-9]+:[[:space:]]*(//|/\*|\*)' | grep -q . || u01=PASS
u02=FAIL; grep -rniE -e 'mock' -e 'stub' -e '规则桩' frontend/src/views frontend/src/components \
  --exclude='*.test.ts' --exclude='IntegrationStatus.svelte' 2>/dev/null | grep -q . || u02=PASS
u03=FAIL; grep -rnE '>\s*(CONFIRMED|HANDLING|OPEN|CLOSED|CRITICAL|SUSPECTED|RECORDED|PENDING|SENT|FAILED)\s*<' frontend/src \
  --exclude='*.test.ts' 2>/dev/null | grep -q . || u03=PASS

row() { # 编号 名称 证据 exit文件
  local id="$1" name="$2" evf="$3" ex="$4" concl="UNVERIFIED" code="-"
  if [ -f "$EV/$id.exit" ]; then code=$(cat "$EV/$id.exit"); [ "$code" = "0" ] && concl="PASS" || concl="FAIL"; fi
  printf '| %s | %s | `%s` | %s | %s |\n' "$id" "$name" "$evf" "$code" "$concl"
}

{
echo "# PDM 产品化验收报告（U-01～U-14）"
echo
echo "- 生成时间：$(date -u +%Y-%m-%dT%H:%M:%SZ)"
echo "- 分支：$BRANCH"
echo "- 代码提交（codeCommit）：$COMMIT"
echo "- 镜像 digest：\`$DIGEST\`"
echo "- 证据目录：\`$EV\`"
echo
echo "## 验收矩阵"
echo
echo "| 编号 | 验收项 | 证据文件 | 退出码 | 结论 |"
echo "| --- | --- | --- | --- | --- |"
row u01 "产品界面无阶段字样" "" "$u01"
row u02 "无 mock/stub/规则桩（系统管理页除外）" "" "$u02"
row u03 "状态/等级/类型无英文枚举直出" "" "$u03"
for id in u04 u05 u06 u07 u08 u09 u10 u11 u12 u13 u14; do
  case "$id" in
    u04) n="首页三图非平直（含告警标记）";; u05) n="健康趋势真实数据（≥8 点）";;
    u06) n="设备趋势聚焦异常";; u07) n="侧边栏无重叠";;
    u08) n="空/错/加载/无权限四态齐备";; u09) n="八步真实动线全 200";;
    u10) n="视觉一致性";; u11) n="docs/ui-spec.md 七章";;
    u12) n="ui-report 页面×条款对照";; u13) n="演示数据脚本幂等";;
    u14) n="改前/改后截图对照";;
  esac
  row "$id" "$n" "$EV/$id.exit" ""
done
echo
echo "## 门禁摘要"
echo
if [ -f test-gates.md ]; then
  grep -E "^### |^- 结果|^结论|PASS（|FAIL" test-gates.md | head -20
else
  echo "- 未找到 test-gates.md"
fi
echo
echo "## 结论"
FAILS=""
[ "$u01" = "PASS" ] || FAILS="$FAILS u01"; [ "$u02" = "PASS" ] || FAILS="$FAILS u02"; [ "$u03" = "PASS" ] || FAILS="$FAILS u03"
for f in "$EV"/u*.exit; do [ -e "$f" ] || continue; [ "$(cat "$f")" = "0" ] || FAILS="$FAILS $(basename "$f" .exit)"; done
MISSING=""
for id in u04 u05 u06 u07 u08 u09 u10 u11 u12 u13 u14; do [ -f "$EV/$id.exit" ] || MISSING="$MISSING $id"; done
if [ -n "$FAILS" ] || [ -n "$MISSING" ]; then
  echo "FAIL：未通过$FAILS；缺失证据$MISSING"
else
  echo "PASS（U-01～U-14 全部有证据且 exit=0）"
fi
} > test-report.md
echo "test-report: wrote test-report.md commit=$COMMIT u01=$u01 u02=$u02 u03=$u03"
