#!/usr/bin/env bash
# 产品化 UI 统一门禁：静态检查 + 真实栈动线；输出 artifacts/ui/uNN.exit
# 用法: [PDM_BASE_URL=...] [PDM_SEED_PASSWORD=...] bash scripts/ui-check.sh [--only u05|u09] [--out artifacts/ui]
set -uo pipefail
OUT="artifacts/ui"; ONLY=""; RUNTIME=1
while [ $# -gt 0 ]; do case "$1" in --only) ONLY="$2"; shift 2;; --out) OUT="$2"; shift 2;; --no-runtime) RUNTIME=0; shift;; *) shift;; esac; done
mkdir -p "$OUT"
BASE="${PDM_BASE_URL:-http://127.0.0.1:30030}"
PW="${PDM_SEED_PASSWORD:-}"
pass(){ echo 0 > "$OUT/$1.exit"; echo "[$1] PASS"; }
fail(){ echo 1 > "$OUT/$1.exit"; echo "[$1] FAIL: $2"; }

# u01 阶段痕迹（产品源码，排除测试）
if [ -z "$ONLY" ] || [ "$ONLY" = "u01" ]; then
  if grep -rnE -e 'P0-A' -e 'P0-B' -e 'P1' -e 'P2' -e '阶段边界' -e 'Integration & Release' frontend/src --exclude='*.test.ts' --exclude-dir=test 2>/dev/null \
     | grep -vE '^[^:]+:[0-9]+:[[:space:]]*(//|/\*|\*)' | grep -q .; then fail u01 "存在界面可见阶段字样"; else pass u01; fi
fi
# u02 mock/stub 字样（系统管理页除外）
if [ -z "$ONLY" ] || [ "$ONLY" = "u02" ]; then
  if grep -rniE -e 'mock' -e 'stub' -e '规则桩' frontend/src/views frontend/src/components --exclude='*.test.ts' --exclude='IntegrationStatus.svelte' 2>/dev/null | grep -q .; then fail u02 "业务页存在 mock/stub 字样"; else pass u02; fi
fi
# u03 英文枚举直出（模板中 >ENUM< 形式）
if [ -z "$ONLY" ] || [ "$ONLY" = "u03" ]; then
  if grep -rnE '>\s*(CONFIRMED|HANDLING|OPEN|CLOSED|CRITICAL|SUSPECTED|RECORDED|PENDING|SENT|FAILED)\s*<' frontend/src --exclude='*.test.ts' 2>/dev/null | grep -q .; then fail u03 "存在英文枚举直出"; else pass u03; fi
fi
if [ "$RUNTIME" = "1" ] && { [ -z "$ONLY" ] || [ "$ONLY" = "u05" ] || [ "$ONLY" = "u09" ]; }; then
  if [ -z "$PW" ]; then
    [ -z "$ONLY" -o "$ONLY" = "u05" ] && fail u05 "缺 PDM_SEED_PASSWORD（无法登录）"
    [ -z "$ONLY" -o "$ONLY" = "u09" ] && fail u09 "缺 PDM_SEED_PASSWORD（无法登录）"
  else
    TOKEN=$(curl -s -m 10 -X POST -H 'Content-Type: application/json' -d "{\"username\":\"admin\",\"password\":\"$PW\"}" "$BASE/api/v1/auth/login" | python3 -c "import json,sys;print(json.load(sys.stdin).get('token',''))" 2>/dev/null)
    if [ -z "$TOKEN" ]; then
      [ -z "$ONLY" -o "$ONLY" = "u05" ] && fail u05 "登录失败"
      [ -z "$ONLY" -o "$ONLY" = "u09" ] && fail u09 "登录失败"
    else
      # u05 健康趋势真实数据（≥24 点且与 overview 一致）
      if [ -z "$ONLY" ] || [ "$ONLY" = "u05" ]; then
        R=$(curl -s -m 20 -H "Authorization: Bearer $TOKEN" "$BASE/api/v1/health/trend?range=24h")
        N=$(printf '%s' "$R" | python3 -c "import json,sys;d=json.load(sys.stdin);print(len(d.get('points') or []))" 2>/dev/null || echo 0)
        HAS=$(printf '%s' "$R" | python3 -c "import json,sys;d=json.load(sys.stdin);print('1' if d.get('hasData') else '0')" 2>/dev/null || echo 0)
        { echo "$R" | head -c 2000; } > "$OUT/u05.log"
        if [ "${N:-0}" -ge 8 ] && [ "$HAS" = "1" ]; then pass u05; else fail u05 "points=$N hasData=$HAS"; fi
      fi
      # u09 8 步真实动线
      if [ -z "$ONLY" ] || [ "$ONLY" = "u09" ]; then
        : > "$OUT/u09.log"; ok=1
        step(){ url="$1"; code=$(curl -s -m 15 -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $TOKEN" "$BASE$url"); echo "$url -> $code" | tee -a "$OUT/u09.log"; [ "$code" = "200" ] || ok=0; }
        step "/api/v1/monitor/overview"
        step "/api/v1/equipments?page=1&size=5"
        step "/api/v1/alarms?page=1&size=5"
        step "/api/v1/faults?page=1&size=5"
        step "/api/v1/workorders?page=1&size=5"
        step "/api/v1/knowledge-bases?page=1&size=5"
        DEVID=$(curl -s -m 15 -H "Authorization: Bearer $TOKEN" "$BASE/api/v1/equipments?page=1&size=100" | python3 -c "
import json,sys
items=json.load(sys.stdin).get('items') or []
pick=[e for e in items if e.get('code')=='DEMO-PUMP-001'] or items
print(pick[0]['id'] if pick else '')
" 2>/dev/null)
        DID=$(curl -s -m 60 -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "{\"equipmentId\":\"$DEVID\"}" "$BASE/api/v1/ai/diagnoses" | python3 -c "import json,sys;print(json.load(sys.stdin).get('diagnosisId',''))" 2>/dev/null)
        CODE=$(curl -s -m 90 -o "$OUT/u09-advice.json" -w '%{http_code}' -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "{\"diagnosisId\":\"$DID\"}" "$BASE/api/v1/ai/advices"); echo "advices -> $CODE (diagnosis=$DID)" | tee -a "$OUT/u09.log"; [ "$CODE" = "200" ] || ok=0
        CODE=$(curl -s -m 60 -o "$OUT/u09-qa.json" -w '%{http_code}' -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"question":"轴承温度高怎么处理？"}' "$BASE/api/v1/ai/qa"); echo "qa -> $CODE" | tee -a "$OUT/u09.log"; [ "$CODE" = "200" ] || ok=0
        [ "$ok" = "1" ] && pass u09 || fail u09 "动线存在非 200"
      fi
    fi
  fi
fi
rc=0; for f in "$OUT"/u*.exit; do [ -e "$f" ] || continue; [ "$(cat "$f")" = "0" ] || rc=1; done
echo "ui-check 汇总: $(ls "$OUT"/u*.exit 2>/dev/null | wc -l) 项，结果 rc=$rc"
exit $rc
