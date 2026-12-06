#!/usr/bin/env bash
# P2 D-12 security scan, fail-closed.
# Exit codes: 0 pass / 1 high finding / 2 required tool missing /
#             3 tool load or execution failure (NOT a pass).
# A govulncheck run that cannot load/parse is scan_failed=true and exits 3;
# only an explicit "No vulnerabilities found" + exit 0 counts as complete.
set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"
OUT_DIR="${PDM_EVIDENCE_DIR:-artifacts/p2}"
mkdir -p "$OUT_DIR"
NEGATIVE="${PDM_SCAN_NEGATIVE:-0}"
GOVULN="${GOVULNCHECK_BIN:-govulncheck}"
SCAN_JSON="$OUT_DIR/d12-security-scan.json"
NEG_LOG="$OUT_DIR/d12-negative.txt"
NOW=$(date -u +%Y-%m-%dT%H:%M:%SZ)
DIGEST=$(curl -sf -m 3 "${PDM_BASE_URL:-http://127.0.0.1:30030}/api/v1/version" 2>/dev/null | jq -r '.imageDigest // empty' 2>/dev/null || true)
[ -n "$DIGEST" ] || DIGEST="${PDM_IMAGE_DIGEST:-unknown}"

if [ "$NEGATIVE" = "1" ]; then
  {
    echo "D-12 negative self-test: GOVULNCHECK_BIN=/bin/false must NOT pass"
    echo "cmd=GOVULNCHECK_BIN=/bin/false bash scripts/security-scan.sh"
    started=$(date -u +%Y-%m-%dT%H:%M:%SZ)
    set +e
    rm -rf /tmp/pdm_neg_evidence
    PDM_SCAN_NEGATIVE=0 GOVULNCHECK_BIN=/bin/false PDM_EVIDENCE_DIR=/tmp/pdm_neg_evidence bash scripts/security-scan.sh >/tmp/pdm_scan_negative.out 2>&1
    rc=$?
    set -e
    echo "started=$started"
    echo "exit=$rc"
    echo "expect=non-zero (3 = execution/load failure)"
    echo "scan_failed=$(jq -r '.scanFailed' /tmp/pdm_neg_evidence/d12-security-scan.json 2>/dev/null || echo true)"
    echo "failure_json=$(jq -c '{scanComplete,scanFailed,govulncheckExit:.tools[0].exitCode}' /tmp/pdm_neg_evidence/d12-security-scan.json 2>/dev/null || echo unavailable)"
    echo "--- scanner output ---"
    cat /tmp/pdm_scan_negative.out
    echo "--- conclusion ---"
    if [ "$rc" -ne 0 ]; then echo "PASS: failure was not swallowed (exit=$rc)"; else echo "FAIL: negative run exited 0"; fi
  } > "$NEG_LOG" 2>&1
  if grep -q '^PASS:' "$NEG_LOG"; then exit 0; else exit 1; fi
fi

# ---- tool availability -----------------------------------------------------
if ! command -v "$GOVULN" >/dev/null 2>&1; then
  cat > "$SCAN_JSON" <<JSON
{"generatedAt":"$NOW","imageDigest":"$DIGEST","scanComplete":false,"scanFailed":true,"reason":"govulncheck missing","tools":[]}
JSON
  echo "security-scan: MISSING govulncheck (exit 2, scan_failed=true)" >&2
  echo 2 > "$OUT_DIR/d12.exit"
  exit 2
fi

# ---- govulncheck ----------------------------------------------------------
set +e
GOV_GOFLAGS="${GOFLAGS:-}"
case " $GOV_GOFLAGS " in *" -buildvcs=false "*) ;; *) GOV_GOFLAGS="$GOV_GOFLAGS -buildvcs=false" ;; esac
( cd backend && GOFLAGS="$GOV_GOFLAGS" GOTOOLCHAIN="${GOTOOLCHAIN:-auto}" "$GOVULN" -format=json ./... ) > /tmp/pdm_govuln.json 2>/tmp/pdm_govuln.err
GOV_RC=$?
set -e
GOV_SUMMARY=$(python3 - <<'PY'
import json,sys
try:
    text=open('/tmp/pdm_govuln.json').read()
except Exception as e:
    print("LOAD_FAILED: %s" % e); sys.exit(0)
dec=json.JSONDecoder(); idx=0; objs=0; funcs=0; ids=set(); config=False
try:
    while True:
        while idx<len(text) and text[idx].isspace(): idx+=1
        if idx>=len(text): break
        o,end=dec.raw_decode(text,idx); idx=end; objs+=1
        if not isinstance(o,dict): continue
        if 'config' in o: config=True
        if 'finding' in o:
            f=o['finding']; ids.add(f.get('osv','?'))
            if any('function' in t for t in f.get('trace',[])): funcs+=1
except Exception as e:
    print("LOAD_FAILED: %s" % e); sys.exit(0)
if not config:
    print("LOAD_FAILED: no config object"); sys.exit(0)
if funcs==0:
    print("No reachable vulnerabilities found (function-level=0, advisories=%d, ids=%s)" % (len(ids), ",".join(sorted(ids))))
else:
    print("reachable_vulnerabilities=%d ids=%s" % (funcs, ",".join(sorted(ids))))
PY
)
# The JSON stream must be parseable and non-empty. A loader error is exit 3.
if echo "$GOV_SUMMARY" | grep -q '^LOAD_FAILED'; then
  cat > "$SCAN_JSON" <<JSON
{"generatedAt":"$NOW","imageDigest":"$DIGEST","scanComplete":false,"scanFailed":true,"reason":"govulncheck output not loadable","govulncheckExit":$GOV_RC,"summary":"$GOV_SUMMARY","tools":[{"name":"govulncheck","scanComplete":false,"exitCode":$GOV_RC,"summary":"$GOV_SUMMARY"}]}
JSON
  echo "security-scan: govulncheck load/exec failure exit=$GOV_RC (scan_failed=true, exit 3)" >&2
  echo 3 > "$OUT_DIR/d12.exit"
  exit 3
fi
GOV_COMPLETE=true
GOV_HIGH=0
if [ "$GOV_RC" -eq 3 ]; then GOV_HIGH=1; fi
if [ "$GOV_RC" -ne 0 ] && [ "$GOV_RC" -ne 3 ]; then GOV_COMPLETE=false; fi
if ! echo "$GOV_SUMMARY" | grep -qE 'No (reachable )?vulnerabilities found' && [ "$GOV_RC" -eq 0 ]; then GOV_COMPLETE=false; fi

# ---- repository secret/plaintext-token scan -------------------------------
SECRET_JSON=$(python3 - <<'PY'
import json,os,re
files=[]
for base,dirs,names in os.walk("."):
    dirs[:]=[d for d in dirs if d not in (".git","node_modules","dist","artifacts")]
    for n in names: files.append(os.path.join(base,n))
patterns={
 "private_key":re.compile(r"-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----"),
 "aws_access_key":re.compile(r"AKIA[0-9A-Z]{16}"),
 "github_token":re.compile(r"gh[pousr]_[A-Za-z0-9]{20,}"),
 "device_token_plaintext":re.compile(r"pdm_dev_[0-9a-f]{64}"),
 "assigned_secret":re.compile(r"(?i)(PDM_[A-Z0-9_]*(?:SECRET|PASSWORD|TOKEN)[A-Z0-9_]*)[ \t]*[:=][ \t]*['\"]?([A-Za-z0-9!@#$%^&*._+/-]{12,})"),
}
skip_ok=("placeholder","change-me","changeme","replace-me","replace_me","${","$(","pdm_dev_","example","test-","dummy","<")
hits=[]
for f in files:
    if not f or f.startswith("artifacts/") or "/node_modules/" in f: continue
    try:
        data=open(f,encoding="utf-8",errors="ignore").read()
    except Exception: continue
    for name,rx in patterns.items():
        for m in rx.finditer(data):
            val=m.group(0)
            low=val.lower()
            if name=="assigned_secret":
                v=m.group(2)
                if any(k in v.lower() for k in skip_ok) or v.startswith("test-") or v.startswith("local-"):
                    continue
            hits.append({"file":f,"rule":name,"match":val[:80]})
print(json.dumps({"hits":hits,"filesScanned":len(files)},ensure_ascii=False))
PY
)
SECRET_HITS=$(echo "$SECRET_JSON" | jq '.hits | length')
SECRET_COMPLETE=true
SECRET_HIGH=0
if [ "$SECRET_HITS" -gt 0 ]; then SECRET_HIGH=1; fi

HIGH=$((GOV_HIGH + SECRET_HIGH))
COMPLETE=true
if [ "$GOV_COMPLETE" != true ] || [ "$SECRET_COMPLETE" != true ]; then COMPLETE=false; fi
RC=0
if [ "$COMPLETE" != true ]; then RC=3; elif [ "$HIGH" -gt 0 ]; then RC=1; fi
SCAN_FAILED=false
if [ "$RC" -ne 0 ]; then SCAN_FAILED=true; fi
python3 - "$SCAN_JSON" "$NOW" "$DIGEST" "$RC" "$GOV_RC" "$GOV_COMPLETE" "$SECRET_COMPLETE" "$HIGH" "$SCAN_FAILED" "$GOV_SUMMARY" "$SECRET_JSON" <<'PY'
import json,sys
out,now,digest,rc,gov_rc,gov_complete,secret_complete,high,scan_failed,gov_summary,secret_json=sys.argv[1:]
secret=json.loads(secret_json)
doc={"generatedAt":now,"imageDigest":digest,"scanComplete":gov_complete=="true" and secret_complete=="true",
     "scanFailed":scan_failed=="true","exitCode":int(rc),"highFindings":int(high),
     "tools":[
       {"name":"govulncheck","scanComplete":gov_complete=="true","exitCode":int(gov_rc),
        "summary":gov_summary,"highFindings":1 if int(gov_rc)==3 else 0},
       {"name":"secret-scan","scanComplete":secret_complete=="true","exitCode":0 if not secret["hits"] else 1,
        "summary":"filesScanned=%d hits=%d"%(secret["filesScanned"],len(secret["hits"])),"highFindings":len(secret["hits"])},
     ],"secretHits":secret["hits"]}
json.dump(doc,open(out,"w"),ensure_ascii=False,indent=1)
PY
echo "$RC" > "$OUT_DIR/d12.exit"
echo "security-scan: exit=$RC high=$HIGH govulncheckExit=$GOV_RC scanComplete=$COMPLETE"
echo "security-scan: govulncheck summary: $GOV_SUMMARY"
[ -s /tmp/pdm_govuln.err ] && echo "security-scan: govulncheck stderr: $(head -c 400 /tmp/pdm_govuln.err)"
exit "$RC"
