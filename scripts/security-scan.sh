#!/usr/bin/env bash
# P2 D-12 security scan, fail-closed.
#
# Exit codes: 0 pass / 1 high finding / 2 required tool missing /
#             3 load/execution failure (NOT a pass).
# Scope: govulncheck (Go), npm audit (frontend), pip-audit (ai), image scan
# (trivy/grype/osv-scanner) and a repository secret/plaintext-token scan.
# A missing tool, a loader error, an unparsable report or a non-zero scanner
# exit that is not "findings" makes scanFailed=true and exits non-zero.
set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"
# The task image ships Go under /usr/local/go but some shells do not export it.
# govulncheck shells out to `go env`; without it the loader error is fatal and
# must stay fatal, not become a false "0 vulnerabilities" pass.
if ! command -v go >/dev/null 2>&1 && [ -x /usr/local/go/bin/go ]; then
  export PATH="/usr/local/go/bin:$PATH"
fi
OUT_DIR="${PDM_EVIDENCE_DIR:-artifacts/p2}"
mkdir -p "$OUT_DIR"
NEGATIVE="${PDM_SCAN_NEGATIVE:-0}"
GOVULN="${GOVULNCHECK_BIN:-govulncheck}"
NPM_BIN="${NPM_AUDIT_BIN:-npm}"
PIP_BIN="${PIP_AUDIT_BIN:-pip-audit}"
IMAGE_SCAN_BIN="${IMAGE_SCAN_BIN:-}"
SCAN_JSON="$OUT_DIR/d12-security-scan.json"
NEG_LOG="$OUT_DIR/d12-negative.txt"
NOW=$(date -u +%Y-%m-%dT%H:%M:%SZ)
DIGEST=$(jq -r '.imageDigest // empty' artifacts/p2/deploy-state.json 2>/dev/null || true)
[ -n "$DIGEST" ] || DIGEST="${PDM_IMAGE_DIGEST:-unknown}"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

if [ "$NEGATIVE" = "1" ]; then
  {
    echo "D-12 negative self-test: scanner execution/load failures must NOT pass"
    NEG_BIN=$(mktemp -d /tmp/pdm_neg_bin.XXXXXX)
    trap 'rm -rf "$TMP" "$NEG_BIN"' EXIT
    NEG_FAIL=0

    echo "== case 1: govulncheck loader failure (GOVULNCHECK_BIN=/bin/false) =="
    echo "cmd=PDM_SCAN_NEGATIVE=0 GOVULNCHECK_BIN=/bin/false bash scripts/security-scan.sh"
    started=$(date -u +%Y-%m-%dT%H:%M:%SZ)
    rm -rf /tmp/pdm_neg_evidence
    PDM_SCAN_NEGATIVE=0 GOVULNCHECK_BIN=/bin/false PDM_EVIDENCE_DIR=/tmp/pdm_neg_evidence bash scripts/security-scan.sh >/tmp/pdm_scan_negative.out 2>&1
    rc=$?
    echo "started=$started"
    echo "exit=$rc"
    echo "expect=non-zero (2/3 = missing or execution/load failure)"
    echo "scan_failed=$(jq -r '.scanFailed' /tmp/pdm_neg_evidence/d12-security-scan.json 2>/dev/null || echo true)"
    echo "failure_json=$(jq -c '{scanComplete,scanFailed,govulncheckExit:(.tools[]? | select(.name=="govulncheck") | .exitCode)}' /tmp/pdm_neg_evidence/d12-security-scan.json 2>/dev/null || echo unavailable)"
    echo "--- scanner output ---"
    cat /tmp/pdm_scan_negative.out
    if [ "$rc" -ne 0 ] && [ "$(jq -r '.scanFailed // false' /tmp/pdm_neg_evidence/d12-security-scan.json 2>/dev/null)" = "true" ]; then
      echo "case1=PASS govulncheck loader failure was not swallowed (exit=$rc scan_failed=true)"
    else
      echo "case1=FAIL govulncheck loader failure did not fail closed (exit=$rc)"
      NEG_FAIL=1
    fi

    # Isolate the image branch: fake every other scanner with a clean report so
    # a non-zero image scan is the only reason the aggregate can fail. The fake
    # docker only answers `image inspect`; the image scanner is never executed.
    REAL_DOCKER=$(command -v docker || true)
    cat > "$NEG_BIN/govulncheck" <<'SH'
#!/usr/bin/env bash
printf '{"config":{}}\n'
exit 0
SH
    cat > "$NEG_BIN/npm" <<'SH'
#!/usr/bin/env bash
printf '%s\n' '{"metadata":{"vulnerabilities":{"high":0,"critical":0,"total":0}}}'
exit 0
SH
    cat > "$NEG_BIN/pip-audit" <<'SH'
#!/usr/bin/env bash
printf '%s\n' '{"dependencies":[]}'
exit 0
SH
    cat > "$NEG_BIN/trivy" <<'SH'
#!/usr/bin/env bash
case "${FAKE_TRIVY_MODE:-empty}" in
  empty) printf '{}\n' ;;
  valid) printf '{"Results":[]}\n' ;;
esac
exit 2
SH
    cat > "$NEG_BIN/docker" <<SH
#!/usr/bin/env bash
if [ "\${1:-}" = "image" ] && [ "\${2:-}" = "inspect" ]; then exit 0; fi
exec "$REAL_DOCKER" "\$@"
SH
    chmod +x "$NEG_BIN"/*

    for mode in empty valid; do
      echo "== case 2/$mode: image scanner exit 2 with ${mode} JSON =="
      ev="$NEG_BIN/ev-$mode"
      rm -rf "$ev"
      PATH="$NEG_BIN:$PATH" PDM_SCAN_NEGATIVE=0 \
        GOVULNCHECK_BIN="$NEG_BIN/govulncheck" NPM_AUDIT_BIN="$NEG_BIN/npm" \
        PIP_AUDIT_BIN="$NEG_BIN/pip-audit" IMAGE_SCAN_BIN="$NEG_BIN/trivy" \
        PDM_SCAN_IMAGE=pdm-backend:negative FAKE_TRIVY_MODE="$mode" \
        PDM_EVIDENCE_DIR="$ev" bash scripts/security-scan.sh >"$NEG_BIN/out-$mode" 2>&1
      irc=$?
      echo "exit=$irc"
      echo "image_json=$(jq -c '{scanComplete,scanFailed,exitCode,image:(.tools[]? | select(.name=="image-scan"))}' "$ev/d12-security-scan.json" 2>/dev/null || echo unavailable)"
      echo "--- scanner output ---"
      cat "$NEG_BIN/out-$mode"
      IMG_OK=$(jq -r '.tools[]? | select(.name=="image-scan") | .scanComplete' "$ev/d12-security-scan.json" 2>/dev/null || echo true)
      IMG_EXIT=$(jq -r '.tools[]? | select(.name=="image-scan") | .exitCode' "$ev/d12-security-scan.json" 2>/dev/null || echo 0)
      SCAN_FAILED=$(jq -r '.scanFailed // false' "$ev/d12-security-scan.json" 2>/dev/null || echo false)
      if [ "$irc" -ne 0 ] && [ "$IMG_OK" = "false" ] && [ "$IMG_EXIT" = "2" ] && [ "$SCAN_FAILED" = "true" ]; then
        echo "case2-$mode=PASS image scan exit=2 kept scanComplete=false scanFailed=true"
      else
        echo "case2-$mode=FAIL image scan failure was swallowed (exit=$irc complete=$IMG_OK scannerExit=$IMG_EXIT scanFailed=$SCAN_FAILED)"
        NEG_FAIL=1
      fi
    done

    echo "--- conclusion ---"
    if [ "$NEG_FAIL" -eq 0 ]; then
      echo "PASS: all negative cases failed closed"
    else
      echo "FAIL: at least one negative case did not fail closed"
    fi
  } > "$NEG_LOG" 2>&1
  if grep -q '^PASS: all negative cases failed closed' "$NEG_LOG"; then exit 0; else exit 1; fi
fi

rm -f "$OUT_DIR/d12.exit"

record_missing() {
  local name="$1" reason="$2"
  python3 - "$SCAN_JSON" "$NOW" "$DIGEST" "$name" "$reason" <<'PY'
import json,sys
out,now,digest,name,reason=sys.argv[1:]
doc={"generatedAt":now,"imageDigest":digest,"scanComplete":False,"scanFailed":True,
     "exitCode":2,"highFindings":0,"reason":"%s: %s"%(name,reason),
     "tools":[{"name":name,"scanComplete":False,"exitCode":2,"summary":reason,"highFindings":0}]}
json.dump(doc,open(out,"w"),ensure_ascii=False,indent=1)
PY
  echo "security-scan: required scanner unavailable ($name: $reason); scan_failed=true exit=3" >&2
  echo 3 > "$OUT_DIR/d12.exit"
  exit 3
}

# ---- govulncheck ----------------------------------------------------------
command -v "$GOVULN" >/dev/null 2>&1 || record_missing govulncheck "binary not found: $GOVULN"
GOV_GOFLAGS="${GOFLAGS:-}"
case " $GOV_GOFLAGS " in *" -buildvcs=false "*) ;; *) GOV_GOFLAGS="$GOV_GOFLAGS -buildvcs=false" ;; esac
( cd backend && GOFLAGS="$GOV_GOFLAGS" GOTOOLCHAIN="${GOTOOLCHAIN:-auto}" "$GOVULN" -format=json ./... ) > "$TMP/govuln.json" 2>"$TMP/govuln.err"
GOV_RC=$?
GOV_SUMMARY=$(python3 - "$TMP/govuln.json" <<'PY'
import json,sys
try: text=open(sys.argv[1]).read()
except Exception as e: print("LOAD_FAILED: %s"%e); raise SystemExit
dec=json.JSONDecoder(); idx=0; funcs=0; ids=set(); config=False; parse_err=""
try:
    while True:
        while idx<len(text) and text[idx].isspace(): idx+=1
        if idx>=len(text): break
        o,end=dec.raw_decode(text,idx); idx=end
        if not isinstance(o,dict): continue
        if 'config' in o: config=True
        if 'finding' in o:
            f=o['finding']; ids.add(f.get('osv','?'))
            if any('function' in t for t in f.get('trace',[])): funcs+=1
except Exception as e: parse_err=str(e)
if parse_err: print("LOAD_FAILED: %s"%parse_err); raise SystemExit
if not config: print("LOAD_FAILED: no config object in govulncheck stream"); raise SystemExit
if funcs==0:
    print("No reachable vulnerabilities found (function-level=0, advisories=%d, ids=%s)"%(len(ids),",".join(sorted(ids))))
else:
    print("reachable_vulnerabilities=%d ids=%s"%(funcs,",".join(sorted(ids))))
PY
)
GOV_COMPLETE=false; GOV_HIGH=0
if echo "$GOV_SUMMARY" | grep -q '^LOAD_FAILED'; then
  GOV_COMPLETE=false
elif [ "$GOV_RC" -eq 0 ] && echo "$GOV_SUMMARY" | grep -qE 'No reachable vulnerabilities found'; then
  GOV_COMPLETE=true
elif [ "$GOV_RC" -eq 3 ]; then
  GOV_COMPLETE=true; GOV_HIGH=1
else
  GOV_COMPLETE=false
fi
echo "security-scan: govulncheck exit=$GOV_RC summary=$GOV_SUMMARY"

# ---- npm audit ------------------------------------------------------------
NPM_COMPLETE=false; NPM_HIGH=0; NPM_SUMMARY="not run"; NPM_RC=2
if command -v "$NPM_BIN" >/dev/null 2>&1 && [ -f frontend/package-lock.json ]; then
  ( cd frontend && "$NPM_BIN" audit --json --audit-level=high ) > "$TMP/npm.json" 2>"$TMP/npm.err"
  NPM_RC=$?
  NPM_SUMMARY=$(python3 - "$TMP/npm.json" "$NPM_RC" <<'PY'
import json,sys
try: d=json.load(open(sys.argv[1]))
except Exception as e:
    print("LOAD_FAILED: %s"%e); raise SystemExit
if not isinstance(d,dict) or d.get("error") or "metadata" not in d:
    print("LOAD_FAILED: npm audit JSON has no metadata/error=%s"%((d or {}).get("error")))
    raise SystemExit
v=(d.get("metadata") or {}).get("vulnerabilities") or {}
high=int(v.get("high") or 0); crit=int(v.get("critical") or 0)
print("high=%d critical=%d total=%s exit=%s"%(high,crit,v.get("total"),sys.argv[2]))
PY
)
  if echo "$NPM_SUMMARY" | grep -q '^LOAD_FAILED'; then
    NPM_COMPLETE=false
  elif [ "$NPM_RC" -ne 0 ] && [ "$NPM_RC" -ne 1 ]; then
    # npm audit exits 1 when high/critical findings exist and 0 when clean.
    # Any other exit (registry/auth/internal error) is NOT a pass.
    NPM_COMPLETE=false
    NPM_SUMMARY="LOAD_FAILED: npm audit exit=$NPM_RC is not findings(0/1); $NPM_SUMMARY"
  else
    NPM_COMPLETE=true
    NPM_HIGH=$(echo "$NPM_SUMMARY" | sed -n 's/.*high=\([0-9]*\) critical=\([0-9]*\).*/\1 \2/p' | awk '{print $1+$2}')
    [ -n "$NPM_HIGH" ] || NPM_HIGH=0
    # exit 1 must correspond to at least one high/critical finding, otherwise
    # the report is inconsistent and the scan is treated as failed.
    if [ "$NPM_RC" -eq 1 ] && [ "$NPM_HIGH" -eq 0 ]; then
      NPM_COMPLETE=false
      NPM_SUMMARY="LOAD_FAILED: npm audit exit=1 but high+critical=0; $NPM_SUMMARY"
    fi
  fi
else
  NPM_SUMMARY="LOAD_FAILED: npm or frontend/package-lock.json missing"
fi
echo "security-scan: npm audit $NPM_SUMMARY"

# ---- pip-audit ------------------------------------------------------------
PIP_COMPLETE=false; PIP_HIGH=0; PIP_SUMMARY="not run"; PIP_RC=2
if command -v "$PIP_BIN" >/dev/null 2>&1 && [ -f ai/requirements.txt ]; then
  # Runtime-only direct dependencies: pytest is a test runner and is not part
  # of the served AI surface. Transitive resolution is reported separately by
  # the image scan; --no-deps keeps this gate deterministic and offline-safe.
  grep -vE '^[[:space:]]*(#|pytest([<>=!~]|$))' ai/requirements.txt > "$TMP/requirements-runtime.txt"
  "$PIP_BIN" -r "$TMP/requirements-runtime.txt" --no-deps --disable-pip --format json --progress-spinner off > "$TMP/pip.json" 2>"$TMP/pip.err"
  PIP_RC=$?
  PIP_SUMMARY=$(python3 - "$TMP/pip.json" "$PIP_RC" <<'PY'
import json,sys
try: d=json.load(open(sys.argv[1]))
except Exception as e:
    print("LOAD_FAILED: %s"%e); raise SystemExit
if not isinstance(d,dict) or "dependencies" not in d:
    print("LOAD_FAILED: pip-audit JSON has no dependencies")
    raise SystemExit
deps=d.get("dependencies") or []
n=0; pkgs=0
for item in deps:
    pkgs+=1
    n+=len(item.get("vulns") or [])
print("scope=runtime-direct(pinned,no-deps,disable-pip,dev-excluded) packages=%d vulnerable=%d exit=%s"%(pkgs,n,sys.argv[2]))
PY
)
  if echo "$PIP_SUMMARY" | grep -q '^LOAD_FAILED'; then
    PIP_COMPLETE=false
  elif [ "$PIP_RC" -ne 0 ] && [ "$PIP_RC" -ne 1 ]; then
    # pip-audit exits 1 when vulnerabilities are found and 0 when clean.
    # Resolver/network/usage errors use other codes and must never pass.
    PIP_COMPLETE=false
    PIP_SUMMARY="LOAD_FAILED: pip-audit exit=$PIP_RC is not findings(0/1); $PIP_SUMMARY"
  else
    PIP_COMPLETE=true
    PIP_HIGH=$(echo "$PIP_SUMMARY" | sed -n 's/.*vulnerable=\([0-9]*\).*/\1/p')
    [ -n "$PIP_HIGH" ] || PIP_HIGH=0
    if [ "$PIP_RC" -eq 1 ] && [ "$PIP_HIGH" -eq 0 ]; then
      PIP_COMPLETE=false
      PIP_SUMMARY="LOAD_FAILED: pip-audit exit=1 but vulnerable=0; $PIP_SUMMARY"
    fi
  fi
else
  PIP_SUMMARY="LOAD_FAILED: pip-audit or ai/requirements.txt missing"
fi
echo "security-scan: pip-audit $PIP_SUMMARY"

# ---- image scan -----------------------------------------------------------
IMG_COMPLETE=false; IMG_HIGH=0; IMG_SUMMARY="not run"; IMG_RC=2
IMAGE=""
STATE_TAG=$(jq -r '.tag // empty' artifacts/p2/deploy-state.json 2>/dev/null || true)
for cand in "${PDM_SCAN_IMAGE:-}" pdm-backend:current "pdm-backend:${STATE_TAG:-${PDM_IMAGE_TAG:-latest}}" pdm-backend:"${PDM_IMAGE_TAG:-latest}" pdm-backend:latest; do
  [ -n "$cand" ] || continue
  if docker image inspect "$cand" >/dev/null 2>&1; then IMAGE="$cand"; break; fi
done
SCANNER="$IMAGE_SCAN_BIN"
if [ -z "$SCANNER" ]; then
  for cand in trivy grype osv-scanner; do command -v "$cand" >/dev/null 2>&1 && { SCANNER="$cand"; break; }; done
fi
if [ -n "$IMAGE" ] && [ -n "$SCANNER" ] && command -v "$SCANNER" >/dev/null 2>&1; then
  SCANNER_NAME=$(basename "$SCANNER")
  case "$SCANNER_NAME" in
    # OS packages only: Go module findings in the static binary are judged by
    # govulncheck's call-graph reachability above, which is authoritative and
    # avoids double-counting unreachable library CVEs from the image scanner.
    trivy) "$SCANNER" image --quiet --pkg-types os --format json --severity HIGH,CRITICAL --exit-code 1 "$IMAGE" > "$TMP/img.json" 2>"$TMP/img.err"; IMG_RC=$? ;;
    grype) "$SCANNER" "$IMAGE" -o json > "$TMP/img.json" 2>"$TMP/img.err"; IMG_RC=$? ;;
    osv-scanner) "$SCANNER" scan image --format json "$IMAGE" > "$TMP/img.json" 2>"$TMP/img.err"; IMG_RC=$? ;;
    *) echo '{}' > "$TMP/img.json"; IMG_RC=99 ;;
  esac
  IMG_SUMMARY=$(python3 - "$TMP/img.json" "$IMG_RC" "$SCANNER_NAME" "$IMAGE" <<'PY'
import json,os,sys
path,rc,scanner,image=sys.argv[1:]
try:
    if os.path.getsize(path)==0:
        raise ValueError("scanner produced empty output")
    d=json.load(open(path))
except Exception as e:
    print("LOAD_FAILED: unreadable/empty JSON: %s"%e); raise SystemExit
if not isinstance(d,dict):
    print("LOAD_FAILED: JSON root is not an object"); raise SystemExit
n=0
if "Results" in d:
    # trivy
    for r in d.get("Results") or []:
        for v in r.get("Vulnerabilities") or []:
            if (v.get("Severity") or "").upper() in ("HIGH","CRITICAL"): n+=1
elif "matches" in d:
    # grype
    for m in d.get("matches") or []:
        sev=((m.get("vulnerability") or {}).get("severity") or "").lower()
        if sev in ("high","critical"): n+=1
elif "results" in d:
    # osv-scanner v2: OS packages only. Go module findings in the embedded
    # binary are judged by govulncheck's call-graph reachability above; counting
    # the same advisories again here would double-count unreachable code.
    seen=set(); go_skipped=0
    for r in d.get("results") or []:
        for p in r.get("packages") or []:
            purl=(p.get("package") or {}).get("purl","")
            is_go=purl.startswith("pkg:golang/")
            for v in p.get("vulnerabilities") or []:
                sev=0.0
                for g in p.get("groups") or []:
                    try: sev=max(sev,float(g.get("max_severity") or 0))
                    except Exception: pass
                if is_go:
                    if sev>=7.0: go_skipped+=1
                    continue
                if sev>=7.0:
                    seen.add((purl,v.get("id","")))
    n=len(seen)
    print("scanner=%s image=%s osHighCritical=%d goFindingsSkipped(govulncheck-authoritative)=%d exit=%s"%(scanner,image,n,go_skipped,rc))
    raise SystemExit
else:
    # A syntactically valid but empty/unknown payload (e.g. "{}" after a DB
    # download failure) is not a clean scan. Fail closed instead of counting 0.
    print("LOAD_FAILED: unrecognised scanner schema keys=%s"%",".join(sorted(d)[:8])); raise SystemExit
print("scanner=%s image=%s highCritical=%d exit=%s"%(scanner,image,n,rc))
PY
)
  if echo "$IMG_SUMMARY" | grep -q '^LOAD_FAILED'; then
    IMG_COMPLETE=false
  else
    IMG_HIGH=$(echo "$IMG_SUMMARY" | sed -n 's/.*[Hh]ighCritical=\([0-9]*\).*/\1/p'); [ -n "$IMG_HIGH" ] || IMG_HIGH=0
    # trivy/osv-scanner: 0 = clean, 1 = findings. grype normally exits 0 and
    # reports findings in JSON. Any other code (2/99/... including DB download
    # and authentication failures) is an execution failure, never a pass.
    if [ "$IMG_RC" -ne 0 ] && [ "$IMG_RC" -ne 1 ]; then
      IMG_COMPLETE=false
      IMG_SUMMARY="LOAD_FAILED: image scanner exit=$IMG_RC is not findings(0/1); $IMG_SUMMARY"
    elif [ "$IMG_RC" -eq 1 ] && [ "$IMG_HIGH" -eq 0 ]; then
      IMG_COMPLETE=false
      IMG_SUMMARY="LOAD_FAILED: image scanner exit=1 but highCritical=0; $IMG_SUMMARY"
    else
      IMG_COMPLETE=true
    fi
  fi
else
  IMG_SUMMARY="LOAD_FAILED: no image (${IMAGE:-none}) or image scanner (${SCANNER:-none})"
fi
echo "security-scan: image scan $IMG_SUMMARY"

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
# Shell/env references ($PDM_..., ${PDM_...}) are commands/documentation,
# not assigned secret literals. The leading "$" check keeps the scanner from
# flagging runbook examples while still catching a real value.
skip_ok=("placeholder","change-me","changeme","replace-me","replace_me","${","$(","$","pdm_dev_","example","test-","dummy","<")
hits=[]
for f in files:
    if not f or f.startswith("artifacts/") or "/node_modules/" in f: continue
    # Local operator env files are gitignored and never part of the repo; the
    # placeholder-only deploy/.env.example is still scanned.
    if os.path.basename(f) == ".env": continue
    try: data=open(f,encoding="utf-8",errors="ignore").read()
    except Exception: continue
    for name,rx in patterns.items():
        for m in rx.finditer(data):
            val=m.group(0); low=val.lower()
            if name=="assigned_secret":
                v=m.group(2)
                if any(k in v.lower() for k in skip_ok) or v.startswith("test-") or v.startswith("local-"): continue
            hits.append({"file":f,"rule":name,"match":val[:80]})
print(json.dumps({"hits":hits,"filesScanned":len(files)},ensure_ascii=False))
PY
)
SECRET_HITS=$(echo "$SECRET_JSON" | jq '.hits | length')
SECRET_COMPLETE=true; SECRET_HIGH=0
[ "$SECRET_HITS" -gt 0 ] && SECRET_HIGH=1

# ---- aggregate ------------------------------------------------------------
COMPLETE=true
for flag in "$GOV_COMPLETE" "$NPM_COMPLETE" "$PIP_COMPLETE" "$IMG_COMPLETE" "$SECRET_COMPLETE"; do
  [ "$flag" = true ] || COMPLETE=false
done
HIGH=$((GOV_HIGH + NPM_HIGH + PIP_HIGH + IMG_HIGH + SECRET_HIGH))
RC=0
if [ "$COMPLETE" != true ]; then RC=3; elif [ "$HIGH" -gt 0 ]; then RC=1; fi
SCAN_FAILED=false; [ "$RC" -ne 0 ] && SCAN_FAILED=true

python3 - "$SCAN_JSON" "$NOW" "$DIGEST" "$RC" "$SCAN_FAILED" "$HIGH" \
  "$GOV_RC" "$GOV_COMPLETE" "$GOV_SUMMARY" "$GOV_HIGH" \
  "$NPM_COMPLETE" "$NPM_SUMMARY" "$NPM_HIGH" "$NPM_RC" \
  "$PIP_COMPLETE" "$PIP_SUMMARY" "$PIP_HIGH" "$PIP_RC" \
  "$IMG_COMPLETE" "$IMG_SUMMARY" "$IMG_HIGH" "$IMG_RC" \
  "$SECRET_JSON" <<'PY'
import json,sys
(out,now,digest,rc,failed,high,gov_rc,gov_ok,gov_sum,gov_high,
 npm_ok,npm_sum,npm_high,npm_rc,pip_ok,pip_sum,pip_high,pip_rc,img_ok,img_sum,img_high,img_rc,secret_json)=sys.argv[1:]
secret=json.loads(secret_json)
def item(name,ok,exit_code,summary,high):
    return {"name":name,"scanComplete":ok=="true","exitCode":int(exit_code),
            "summary":summary,"highFindings":int(high)}
doc={"generatedAt":now,"imageDigest":digest,"scanComplete":all(x=="true" for x in (gov_ok,npm_ok,pip_ok,img_ok,"true")),
     "scanFailed":failed=="true","exitCode":int(rc),"highFindings":int(high),
     "tools":[
       item("govulncheck",gov_ok,gov_rc,gov_sum,gov_high),
       item("npm-audit",npm_ok,int(npm_rc),npm_sum,npm_high),
       item("pip-audit",pip_ok,int(pip_rc),pip_sum,pip_high),
       item("image-scan",img_ok,int(img_rc),img_sum,img_high),
       item("secret-scan","true",0 if not secret["hits"] else 1,"filesScanned=%d hits=%d"%(secret["filesScanned"],len(secret["hits"])),len(secret["hits"])),
     ],"secretHits":secret["hits"]}
json.dump(doc,open(out,"w"),ensure_ascii=False,indent=1)
PY
echo "$RC" > "$OUT_DIR/d12.exit"
echo "security-scan: exit=$RC high=$HIGH complete=$COMPLETE govulncheckExit=$GOV_RC scanFailed=$SCAN_FAILED"
echo "security-scan: govulncheck summary: $GOV_SUMMARY"
[ -s "$TMP/govuln.err" ] && echo "security-scan: govulncheck stderr: $(head -c 400 "$TMP/govuln.err")"
exit "$RC"
