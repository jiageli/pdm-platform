#!/usr/bin/env python3
"""P2 acceptance matrix driver (D-01..D-06, D-15).

The script talks to a running PDM stack over HTTP and, where a negative DB
assertion is part of the criterion, through the MySQL container. It never
writes a plaintext device token, platform token or password to evidence.
"""
import hashlib
import hmac
import json
import os
import re
import subprocess
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from datetime import datetime, timezone

BASE = os.environ.get("PDM_BASE_URL", "http://127.0.0.1:30030").rstrip("/")
TOKEN = os.environ.get("PDM_PLATFORM_TOKEN", "")
STREAM_TOKEN = os.environ.get("PDM_PLATFORM_STREAM_TOKEN", "")
SECRET = os.environ.get("PDM_PLATFORM_SIGNING_SECRET", "")
SEED_PASSWORD = os.environ.get("PDM_SEED_PASSWORD", "")
ROOT_DIR = os.environ.get("PDM_REPO_ROOT", os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "..")))
EVIDENCE = os.environ.get("PDM_EVIDENCE_DIR", os.path.join(ROOT_DIR, "artifacts", "p2"))
FIXTURE = os.path.join(ROOT_DIR, "backend", "testdata", "integration", "sync-1000.json")
MENU_FIXTURE = os.path.join(ROOT_DIR, "backend", "testdata", "integration", "menu-tree.json")
MYSQL_CONTAINER = os.environ.get("PDM_MYSQL_CONTAINER", "pdm-mysql")
DB_ROOT_PASSWORD = os.environ.get("PDM_DB_ROOT_PASSWORD", "")
DB_NAME = os.environ.get("PDM_DB_NAME", "pdm")
ITEM = sys.argv[1] if len(sys.argv) > 1 else ""
os.makedirs(EVIDENCE, exist_ok=True)
# Evidence must name the image that is actually serving. The compose default
# is all-zero, so fall back to deploy-state instead of recording that sentinel.
_digest = os.environ.get("PDM_IMAGE_DIGEST", "")
if not _digest or _digest == "sha256:" + "0" * 64:
    try:
        _state = json.load(open(os.path.join(EVIDENCE, "deploy-state.json")))
        if _state.get("imageDigest"):
            os.environ["PDM_IMAGE_DIGEST"] = _state["imageDigest"]
    except Exception:
        pass


class CheckError(Exception):
    pass


def check(cond, msg):
    if not cond:
        raise CheckError(msg)


def now():
    return datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def http(method, path, body=None, headers=None, redirect=False):
    url = path if path.startswith("http") else BASE + path
    data = None
    if body is not None:
        data = body if isinstance(body, bytes) else json.dumps(body, ensure_ascii=False).encode()
    req = urllib.request.Request(url, data=data, method=method)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    for k, v in (headers or {}).items():
        req.add_header(k, v)
    opener = urllib.request.build_opener(urllib.request.HTTPRedirectHandler() if redirect else NoRedirect())
    try:
        resp = opener.open(req, timeout=60)
        return resp.status, dict(resp.headers), resp.read()
    except urllib.error.HTTPError as e:
        return e.code, dict(e.headers), e.read()


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


def json_body(raw):
    if not raw:
        return {}
    try:
        return json.loads(raw.decode())
    except Exception:
        return {}


def login(username="admin"):
    code, _, raw = http("POST", "/api/v1/auth/login", {"username": username, "password": SEED_PASSWORD})
    body = json_body(raw)
    check(code == 200 and body.get("token"), "login %s failed: %s %s" % (username, code, body.get("code")))
    return body


def signed(method, path, payload=None, nonce=None):
    body = b"" if payload is None else json.dumps(payload, ensure_ascii=False, separators=(",", ":")).encode()
    ts = str(int(time.time()))
    nonce = nonce or ("acc-%d" % time.time_ns())
    sig = hmac.new(SECRET.encode(), (ts + ".").encode() + body, hashlib.sha256).hexdigest()
    headers = {
        "X-Platform-Token": TOKEN,
        "X-Platform-Timestamp": ts,
        "X-Platform-Nonce": nonce,
        "X-Platform-Signature": sig,
    }
    code, hdrs, raw = http(method, path, body, headers)
    return code, hdrs, raw, json_body(raw)


def sql(query):
    if not DB_ROOT_PASSWORD:
        raise CheckError("PDM_DB_ROOT_PASSWORD is required for DB assertions")
    cmd = ["docker", "exec", "-i", MYSQL_CONTAINER, "mysql", "-uroot", "-p" + DB_ROOT_PASSWORD,
           "-N", "-B", DB_NAME, "-e", query]
    p = subprocess.run(cmd, capture_output=True, text=True, timeout=120)
    if p.returncode != 0:
        raise CheckError("mysql query failed: %s" % p.stderr.replace(DB_ROOT_PASSWORD, "***")[:400])
    return p.stdout.strip()


def sql_int(query):
    out = sql(query)
    return int(out.splitlines()[0]) if out else 0


def sso_flow(uid="platform-uid-0001"):
    code, _, raw = http("GET", "/api/v1/auth/sso/authorize?redirect=/dashboard")
    body = json_body(raw)
    check(code == 200 and body.get("mock") is True, "authorize not mock/200: %s %s" % (code, body))
    state, nonce = body.get("state", ""), body.get("nonce", "")
    check(re.fullmatch(r"[0-9a-f]{32}", state or "") is not None, "state is not 32 hex")
    check(re.fullmatch(r"[0-9a-f]{32}", nonce or "") is not None, "nonce is not 32 hex")
    mock_url = (body.get("authorizeUrl", "") + "&uid=" + urllib.parse.quote(uid))
    code, hdrs, raw = http("GET", mock_url)
    check(code == 302, "mock authorize status=%s" % code)
    loc = urllib.parse.urlparse(hdrs.get("Location", ""))
    code, hdrs, raw = http("GET", loc.path + "?" + loc.query)
    check(code == 302, "callback status=%s body=%s" % (code, raw[:200]))
    check(not hdrs.get("Set-Cookie"), "callback must not set a cookie")
    ticket = urllib.parse.parse_qs(urllib.parse.urlparse(hdrs.get("Location", "")).query).get("ticket", [""])[0]
    check(ticket, "callback produced no ticket")
    code, _, raw = http("POST", "/api/v1/auth/sso/exchange", {"ticket": ticket})
    session = json_body(raw)
    return state, nonce, ticket, code, session, body


def write(item, result, checks, extra=None):
    doc = {"item": item.upper(), "result": result, "checkedAt": now(), "baseUrl": BASE,
           "imageDigest": os.environ.get("PDM_IMAGE_DIGEST", ""), "checks": checks}
    if extra:
        doc.update(extra)
    path = os.path.join(EVIDENCE, "%s.json" % item)
    with open(path, "w") as f:
        json.dump(doc, f, ensure_ascii=False, indent=1)
    with open(os.path.join(EVIDENCE, "%s.exit" % item), "w") as f:
        f.write("0\n" if result == "PASS" else "1\n")
    print("%s: %s (%s)" % (item, result, path))


def d01():
    state, nonce, ticket, code, session, auth = sso_flow()
    checks = {
        "authorizeMock": True, "stateLen": len(state), "nonceLen": len(nonce),
        "exchangeStatus": code, "user": session.get("user", {}).get("username"),
        "orgId": session.get("user", {}).get("orgId"), "roles": session.get("user", {}).get("roles"),
        "menusRoot": (session.get("menus") or [{}])[0].get("code"),
    }
    check(code == 200, "exchange status=%s" % code)
    check(session.get("user", {}).get("username") == "admin", "user mapping is not admin")
    check(session.get("user", {}).get("orgId") == "1", "org mapping is not HQ (1)")
    check(session.get("user", {}).get("roles") == ["ADMIN"], "role mapping is not ADMIN")
    check(checks["menusRoot"] == "pdm", "session menus are not mounted under pdm")
    check(auth.get("mock") is True, "SSO authorize is not explicitly mock")
    write("d01", "PASS", checks, {"mock": auth.get("mock"), "mockVersion": auth.get("mockVersion"),
                                  "source": "mock" if auth.get("mock") else "real"})


def d02():
    def success_count():
        code, _, raw = http("GET", "/metrics")
        m = re.search(r'pdm_sso_login_total\{result="success"\}\s+([0-9.]+)', raw.decode())
        return float(m.group(1)) if m else 0.0
    before = success_count()
    code, hdrs, raw = http("GET", "/api/v1/auth/sso/callback?code=deadbeefdeadbeefdeadbeef&state=" + "f" * 32)
    check(code == 401, "bad state status=%s" % code)
    check(not hdrs.get("Set-Cookie"), "bad state set a cookie")
    c2, _, raw2 = http("GET", "/api/v1/auth/sso/authorize")
    b2 = json_body(raw2)
    code3, _, raw3 = http("GET", "/api/v1/_mock/sso/authorize?state=%s&nonce=%s" % (b2.get("state"), "0" * 32))
    check(code3 == 401, "bad nonce status=%s" % code3)
    # Correct state but an unknown code: still 401 and no ticket.
    code4, hdrs4, raw4 = http("GET", "/api/v1/auth/sso/callback?code=deadbeefdeadbeefdeadbeef&state=" + b2.get("state", ""))
    check(code4 == 401 and not hdrs4.get("Location"), "forged code produced a redirect")
    after = success_count()
    check(before == after, "LOGIN_SUCCESS counter changed on failure: %s -> %s" % (before, after))
    write("d02", "PASS", {"badState": code, "badNonce": code3, "forgedCode": code4,
                           "setCookie": False, "loginSuccessBefore": before, "loginSuccessAfter": after},
          {"mock": b2.get("mock"), "mockVersion": b2.get("mockVersion"),
           "source": "mock" if b2.get("mock") else "real"})


def d03():
    fixture = json.load(open(FIXTURE))
    code, _, raw, body = signed("POST", "/api/v1/integration/sync/org-users", fixture)
    check(code == 200 and body.get("status") == "APPLIED", "sync failed: %s %s" % (code, body.get("code")))
    check(body.get("duplicate") is False, "first sync reported duplicate")
    check(body.get("orgsUpserted") == 50 and body.get("usersUpserted") == 1000, "sync counts: %s" % body)
    closure = sql_int("SELECT COUNT(*) FROM org_closure")
    orgs = sql_int("SELECT COUNT(*) FROM org_nodes")
    users = sql_int("SELECT COUNT(*) FROM users WHERE external_id IS NOT NULL")
    check(closure == 146, "closure rows=%d want 146" % closure)
    check(orgs == 50 and users == 1000, "db orgs=%d users=%d" % (orgs, users))
    code2, _, _, body2 = signed("POST", "/api/v1/integration/sync/org-users", fixture)
    check(code2 == 200 and body2.get("duplicate") is True, "duplicate replay: %s %s" % (code2, body2))
    # Disabled platform user cannot complete SSO.
    _, _, _, _, _ = (0, 0, 0, 0, 0)
    code3, _, raw3 = http("GET", "/api/v1/auth/sso/authorize")
    b3 = json_body(raw3)
    code4, hdrs4, _ = http("GET", "/api/v1/_mock/sso/authorize?state=%s&nonce=%s&uid=platform-uid-1000" % (b3.get("state"), b3.get("nonce")))
    loc = urllib.parse.urlparse(hdrs4.get("Location", ""))
    code5, _, raw5 = http("GET", loc.path + "?" + loc.query)
    check(code5 == 401, "disabled user callback status=%s" % code5)
    # Unknown role is rejected with zero writes.
    bad = {"batchId": "batch-p2-accept-bad-role", "mode": "DELTA",
           "orgs": [{"externalId": "acc-bad-org", "name": "bad"}],
           "users": [{"externalId": "acc-bad-user", "username": "accbaduser", "displayName": "bad",
                      "orgExternalId": "acc-bad-org", "roles": ["SUPERUSER"]}]}
    code6, _, _, body6 = signed("POST", "/api/v1/integration/sync/org-users", bad)
    check(code6 == 422 and body6.get("code") == "UNKNOWN_ROLE", "unknown role: %s %s" % (code6, body6))
    check(sql_int("SELECT COUNT(*) FROM org_nodes WHERE external_id='acc-bad-org'") == 0, "rejected batch wrote org")
    write("d03", "PASS", {"orgs": orgs, "users": users, "closureRows": closure,
                           "duplicate": True, "disabledUserStatus": code5, "unknownRoleStatus": code6},
          {"mock": body.get("mock"), "mockVersion": body.get("mockVersion"),
           "source": "mock" if body.get("mock") else "real"})


def d04():
    fixture = json.load(open(MENU_FIXTURE))
    expected = {i["code"]: (i.get("parentCode") or "") for i in fixture["items"]}
    code, _, _, first = signed("POST", "/api/v1/integration/menus/sync")
    check(code == 200 and first.get("synced") == len(fixture["items"]), "menu sync: %s %s" % (code, first))
    check(first.get("mock") is True and first.get("source") == "mock", "menu sync not labelled mock")
    code, _, _, second = signed("POST", "/api/v1/integration/menus/sync", nonce="acc-menu-%d" % time.time_ns())
    check(code == 200 and second.get("created") == 0 and second.get("updated") == len(fixture["items"]),
          "menu re-sync not idempotent: %s" % second)
    session = login("admin")
    hdr = {"Authorization": "Bearer " + session["token"]}
    code, _, raw = http("GET", "/api/v1/menus", headers=hdr)
    body = json_body(raw)
    check(code == 200, "menus status=%s" % code)
    seen = {}

    def walk(nodes, parent):
        last = -1
        for n in nodes:
            c = n.get("code", "")
            check(c not in seen, "duplicate menu code %s" % c)
            seen[c] = parent
            check(expected.get(c) == parent, "menu %s parent=%s want=%s" % (c, parent, expected.get(c)))
            check(int(n.get("sort", 0)) >= last, "menu %s sort out of order" % c)
            last = int(n.get("sort", 0))
            walk(n.get("children") or [], c)
    items = body.get("items") or []
    check(len(items) == 1 and items[0].get("code") == "pdm", "menu root is not pdm")
    walk(items, "")
    check(seen == expected, "menu topology mismatch: %s" % sorted(set(expected) - set(seen)))
    viewer = login("viewer")
    code, _, raw = http("GET", "/api/v1/menus", headers={"Authorization": "Bearer " + viewer["token"]})
    raw_text = raw.decode()
    for forbidden in ("audits", "import", "group-governance"):
        check(forbidden not in raw_text, "viewer menu leaked %s" % forbidden)
    write("d04", "PASS", {"synced": first.get("synced"), "createdFirst": first.get("created"),
                           "createdSecond": second.get("created"), "nodes": len(seen),
                           "root": "pdm", "viewerFiltered": True},
          {"mock": first.get("mock"), "mockVersion": first.get("mockVersion"),
           "source": first.get("source")})


def insert_alarm(level="CRITICAL", tag="d05"):
    suffix = str(int(time.time() * 1000))
    sql("INSERT INTO equipments (org_id, code, name, type, status, health_status, tags, version, created_at, updated_at) "
        "VALUES (1,'ACC-%s-%s','acceptance-%s','PUMP','RUNNING','HEALTHY','[]',1,NOW(3),NOW(3))" % (tag, suffix, tag))
    eq = sql_int("SELECT id FROM equipments WHERE code='ACC-%s-%s'" % (tag, suffix))
    sql("INSERT INTO alarms (dedup_key, equipment_id, param_code, alarm_type, level, status, value, first_ts, last_ts, "
        "occurrence_count, score_delta, deduction_applied, restored, version, created_at, updated_at) "
        "VALUES ('acc-%s-%s',%d,'TEMP','THRESHOLD','%s','OPEN',88.0,NOW(3),NOW(3),3,0,0,0,1,NOW(3),NOW(3))"
        % (tag, suffix, eq, level))
    return sql_int("SELECT id FROM alarms WHERE dedup_key='acc-%s-%s'" % (tag, suffix))


def wait_outbox(batch, token, want="SENT", seconds=25):
    deadline = time.time() + seconds
    last = {}
    while time.time() < deadline:
        code, _, raw = http("GET", "/api/v1/integration/alarms/outbox/" + batch, headers={"Authorization": "Bearer " + token})
        last = json_body(raw)
        items = last.get("items") or []
        if code == 200 and items and all(i.get("status") == want for i in items):
            return last
        time.sleep(1)
    raise CheckError("outbox did not reach %s: %s" % (want, last))


def d05():
    session = login("admin")
    hdr = {"Authorization": "Bearer " + session["token"]}
    http("POST", "/api/v1/_mock/platform/alarms/reset")
    before = json_body(http("GET", "/api/v1/_mock/platform/alarms")[2]).get("total", 0)
    alarm_id = insert_alarm()
    batch = "acc-batch-%d" % time.time_ns()
    payload = {"batchKey": batch, "alarmIds": [str(alarm_id)]}
    code, _, _, first = signed("POST", "/api/v1/integration/alarms/push", payload)
    check(code == 200 and first.get("accepted") == 1 and first.get("duplicate") is False, "first push: %s %s" % (code, first))
    code, _, _, second = signed("POST", "/api/v1/integration/alarms/push", payload)
    check(code == 200 and second.get("accepted") == 0 and second.get("duplicate") is True, "duplicate push: %s %s" % (code, second))
    status = wait_outbox(batch, session["token"])
    inbox = json_body(http("GET", "/api/v1/_mock/platform/alarms")[2])
    check(inbox.get("total") == before + 1, "mock sink total=%s want %s" % (inbox.get("total"), before + 1))
    event_ids = [i.get("eventId") for i in inbox.get("items", [])]
    check(len(event_ids) == len(set(event_ids)), "mock sink received duplicate eventId")
    check(sql_int("SELECT COUNT(*) FROM alarm_outbox WHERE batch_key='%s'" % batch) == 1, "outbox rows != 1")
    write("d05", "PASS", {"batchKey": batch, "accepted": first.get("accepted"), "duplicate": True,
                           "outboxStatus": status.get("items", [{}])[0].get("status"),
                           "sinkTotal": inbox.get("total"), "eventIdsUnique": True},
          {"mock": first.get("mock"), "mockVersion": first.get("mockVersion"),
           "source": "mock" if first.get("mock") else "real"})


def d06():
    before = sql_int("SELECT COUNT(*) FROM ai_advice_tasks WHERE status <> 'PENDING'")
    code, _, raw = http("POST", "/api/v1/_mock/model/failures", {"count": 3})
    st = json_body(raw)
    check(code == 200 and st.get("circuit") == "OPEN", "circuit inject: %s %s" % (code, st))
    alarm_id = insert_alarm(tag="d06")
    sql("INSERT INTO ai_advice_tasks (alarm_id, equipment_id, status, attempts, next_run_at, last_error_code, created_at, updated_at) "
        "SELECT %d, equipment_id, 'PENDING', 0, NOW(3), '', NOW(3), NOW(3) FROM alarms WHERE id=%d "
        "ON DUPLICATE KEY UPDATE status='PENDING', attempts=0, next_run_at=NOW(3), locked_until=NULL, locked_by=''"
        % (alarm_id, alarm_id))
    time.sleep(5)
    pending = sql_int("SELECT COUNT(*) FROM ai_advice_tasks WHERE alarm_id=%d AND status='PENDING'" % alarm_id)
    after = sql_int("SELECT COUNT(*) FROM ai_advice_tasks WHERE status <> 'PENDING'")
    check(pending == 1, "advice task left PENDING while circuit OPEN (pending=%d)" % pending)
    check(after == before, "advice processing advanced while OPEN: %d -> %d" % (before, after))
    code, _, raw = http("POST", "/api/v1/_mock/model/recover")
    rec = json_body(raw)
    check(code == 200 and rec.get("circuit") == "CLOSED", "recover: %s %s" % (code, rec))
    write("d06", "PASS", {"openCircuit": st.get("circuit"), "consecutiveFailures": st.get("consecutiveFailures"),
                           "pendingTask": pending, "processedBefore": before, "processedAfter": after,
                           "recovered": rec.get("circuit"), "mock": True, "mockVersion": st.get("mockVersion")})


def dump_device_credentials():
    if not DB_ROOT_PASSWORD:
        raise CheckError("PDM_DB_ROOT_PASSWORD required")
    cmd = ["docker", "exec", "-i", MYSQL_CONTAINER, "mysqldump", "-uroot", "-p" + DB_ROOT_PASSWORD,
           "--single-transaction", "--no-tablespaces", DB_NAME, "device_credentials"]
    p = subprocess.run(cmd, capture_output=True, text=True, timeout=180)
    if p.returncode != 0:
        raise CheckError("mysqldump failed: %s" % p.stderr.replace(DB_ROOT_PASSWORD, "***")[:300])
    return p.stdout


def d15():
    session = login("admin")
    hdr = {"Authorization": "Bearer " + session["token"]}
    suffix = str(int(time.time()))
    code, _, raw = http("POST", "/api/v1/equipments", {"code": "D15-EQ-" + suffix, "name": "d15", "type": "PUMP", "orgId": "1"}, headers=hdr)
    eq = json_body(raw)
    check(code == 201, "create equipment: %s %s" % (code, eq))
    code, _, raw = http("POST", "/api/v1/equipments/%s/tokens" % eq["id"], {"name": "d15-token"}, headers=hdr)
    tok = json_body(raw)
    check(code == 201 and tok.get("token"), "issuer did not return plaintext once: %s %s" % (code, tok))
    plain = tok["token"]
    digest = hashlib.sha256(plain.encode()).hexdigest()
    row = sql("SELECT token_sha256, token_prefix FROM device_credentials WHERE equipment_id=%s ORDER BY id DESC LIMIT 1" % eq["id"]).split("\t")
    check(len(row) == 2 and row[0] == digest, "stored digest mismatch")
    check(len(row[1]) <= 12, "token_prefix len=%d > 12" % len(row[1]))
    plain_eq = sql_int("SELECT COUNT(*) FROM device_credentials WHERE token_sha256='%s' OR token_prefix='%s'" % (plain, plain))
    hash_eq = sql_int("SELECT COUNT(*) FROM device_credentials WHERE token_sha256='%s'" % digest)
    dump = dump_device_credentials()
    dump_hits = dump.count(plain)
    check(plain_eq == 0, "plaintext equality query hit %d rows" % plain_eq)
    check(hash_eq == 1, "sha256 equality query hit %d rows" % hash_eq)
    check(dump_hits == 0, "dump contains plaintext token %d times" % dump_hits)
    # The response is the only place the plaintext may appear; evidence omits it.
    write("d15", "PASS", {"tokenOnce": True, "prefixLen": len(row[1]), "sha256Length": len(row[0]),
                           "plaintextEqualityRows": plain_eq, "sha256EqualityRows": hash_eq,
                           "dumpPlaintextHits": dump_hits, "digest": digest})


def d13():
    path = os.path.join(EVIDENCE, "d13-runbook-drill.md")
    check(os.path.isfile(path) and os.path.getsize(path) > 0, "D-13 evidence is absent: runbook must be executed by a non-implementer")
    text = open(path, encoding="utf-8").read()
    lower = text.lower()
    check("executor:" in lower, "D-13 evidence has no executor record")
    for forbidden in ("backend-implementer", "go 后端工程师", "pdm-backend"):
        check(forbidden not in lower, "D-13 executor must not be the backend implementer (%s)" % forbidden)
    executor = ""
    m = re.search(r"^\s*executor:\s*(\S.*)$", text, re.M)
    if m:
        executor = m.group(1).strip()
    check(executor, "D-13 evidence has an empty executor record")
    check("PASS" in text, "D-13 evidence has no PASS marker")

    def section(name):
        m = re.search(r"^\s*-?\s*%s[^:]*:\s*(\S.*)$" % re.escape(name), text, re.I | re.M)
        return m.group(1).strip() if m else ""

    start = section("Drill start")
    end = section("Drill end")
    check(start and end, "D-13 evidence needs drill start/end timestamps")
    try:
        from datetime import datetime
        st = datetime.fromisoformat(start.replace("Z", "+00:00"))
        en = datetime.fromisoformat(end.replace("Z", "+00:00"))
    except Exception as e:
        raise CheckError("D-13 invalid start/end timestamp: %s" % e)
    check(en >= st, "D-13 end time precedes start time")

    image_digest = ""
    m = re.search(r"^\s*imageDigest:\s*(sha256:[0-9a-f]{64})\s*$", text, re.M)
    if m:
        image_digest = m.group(1)
    state_digest = ""
    try:
        state = json.load(open(os.path.join(EVIDENCE, "deploy-state.json")))
        state_digest = state.get("imageDigest", "")
    except Exception:
        state_digest = os.environ.get("PDM_IMAGE_DIGEST", "")
    check(image_digest, "D-13 evidence has no imageDigest")
    check(image_digest == state_digest,
          "D-13 imageDigest %s != deploy-state %s" % (image_digest, state_digest))

    rows = []
    for line in text.splitlines():
        if not re.match(r"^\s*\|\s*\d+\s*\|", line):
            continue
        m = re.search(r"\|\s*(\d+)\s*\|\s*[^|]*$", line)
        if m:
            rows.append((line, int(m.group(1))))
    check(len(rows) >= 5, "D-13 drill needs at least 5 executed runbook steps, found %d" % len(rows))
    bad = [n for _, n in rows if n != 0]
    check(not bad, "D-13 steps with non-zero exit: %s" % bad)
    commit = section("Commit")
    if commit:
        current = subprocess.run(
            ["env", "-u", "GIT_CONFIG_COUNT", "-u", "GIT_CONFIG_KEY_0", "-u", "GIT_CONFIG_VALUE_0",
             "-u", "GIT_CONFIG_KEY_1", "-u", "GIT_CONFIG_VALUE_1", "git", "rev-parse", "HEAD"],
            capture_output=True, text=True, cwd=ROOT_DIR).stdout.strip()
        check(not current or commit.startswith(current[:12]) or current.startswith(commit[:12]),
              "D-13 commit %s does not match current HEAD %s" % (commit[:12], current[:12]))
    write("d13", "PASS", {"evidence": "d13-runbook-drill.md", "nonImplementer": True,
                          "executor": executor, "startedAt": start, "finishedAt": end,
                          "steps": len(rows), "imageDigest": image_digest})


CASES = {"d01": d01, "d02": d02, "d03": d03, "d04": d04, "d05": d05,
         "d06": d06, "d13": d13, "d15": d15}


def main():
    if ITEM not in CASES:
        print("usage: p2_acceptance.sh {%s}" % "|".join(sorted(CASES)), file=sys.stderr)
        return 2
    exit_path = os.path.join(EVIDENCE, "%s.exit" % ITEM)
    try:
        os.remove(exit_path)
    except FileNotFoundError:
        pass
    try:
        CASES[ITEM]()
        return 0
    except Exception as e:
        write(ITEM, "FAIL", {"error": str(e)[:1500]})
        print("%s: FAIL: %s" % (ITEM, e), file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
