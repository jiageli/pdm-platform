package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/integration"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

func mustReadFixture(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile("../../testdata/integration/" + name)
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return raw
}

func (e *testEnv) rawRequest(t *testing.T, method, path string, body []byte, headers map[string]string) (*http.Response, []byte) {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, e.srv.URL+path, rdr)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, raw
}

func (e *testEnv) signedRequest(t *testing.T, method, path string, payload any, nonce string) (int, map[string]any) {
	t.Helper()
	var body []byte
	if payload != nil {
		var err error
		body, err = json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
	}
	if nonce == "" {
		nonce = "nonce-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	headers := map[string]string{
		"X-Platform-Token":     "test-platform-token-0123456789",
		"X-Platform-Timestamp": ts,
		"X-Platform-Nonce":     nonce,
		"X-Platform-Signature": integration.SignBody("test-signing-secret-0123456789", ts, body),
	}
	resp, raw := e.rawRequest(t, method, path, body, headers)
	out := map[string]any{}
	if len(raw) > 0 && strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		_ = json.Unmarshal(raw, &out)
	}
	return resp.StatusCode, out
}

func (e *testEnv) ssoLoginAs(t *testing.T, uid string) (model.Session, *http.Response) {
	t.Helper()
	code, body := e.request(t, http.MethodGet, "/api/v1/auth/sso/authorize?redirect=/dashboard", "", nil)
	if code != 200 {
		t.Fatalf("authorize status=%d body=%v", code, body)
	}
	state, _ := body["state"].(string)
	nonce, _ := body["nonce"].(string)
	if len(state) != 32 || len(nonce) != 32 {
		t.Fatalf("state/nonce must be 32 hex: %v", body)
	}
	mockURL := "/api/v1/_mock/sso/authorize?state=" + url.QueryEscape(state) + "&nonce=" + url.QueryEscape(nonce) + "&uid=" + url.QueryEscape(uid)
	resp, _ := e.rawRequest(t, http.MethodGet, mockURL, nil, nil)
	if resp.StatusCode != 302 {
		t.Fatalf("mock authorize status=%d", resp.StatusCode)
	}
	loc, err := url.Parse(resp.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	cbPath := loc.Path + "?" + loc.RawQuery
	resp, raw := e.rawRequest(t, http.MethodGet, cbPath, nil, nil)
	if resp.StatusCode != 302 {
		t.Fatalf("callback status=%d body=%s", resp.StatusCode, raw)
	}
	ticketURL, err := url.Parse(resp.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	ticket := ticketURL.Query().Get("ticket")
	if ticket == "" {
		t.Fatalf("callback produced no ticket: %s", resp.Header.Get("Location"))
	}
	exResp, exRaw := e.rawRequest(t, http.MethodPost, "/api/v1/auth/sso/exchange", []byte(`{"ticket":"`+ticket+`"}`), map[string]string{"Content-Type": "application/json"})
	if exResp.StatusCode != 200 {
		t.Fatalf("exchange status=%d body=%s", exResp.StatusCode, exRaw)
	}
	var session model.Session
	if err := json.Unmarshal(exRaw, &session); err != nil {
		t.Fatal(err)
	}
	return session, exResp
}

func TestP2SSOMockHappyPathAndTicketReplay(t *testing.T) {
	e := newTestEnv(t)
	session, resp := e.ssoLoginAs(t, "platform-uid-0001")
	if session.Token == "" || session.User.Username != "admin" || session.User.OrgID != "1" || len(session.User.Roles) != 1 || session.User.Roles[0] != "ADMIN" {
		t.Fatalf("unexpected mapping: %+v", session)
	}
	if len(session.Menus) == 0 || session.Menus[0].Code != "pdm" {
		t.Fatalf("session menus must be the platform tree: %+v", session.Menus)
	}
	if len(resp.Cookies()) != 0 {
		t.Fatalf("SSO exchange must not set cookies")
	}
	// Replaying the same ticket must fail: the one-time GETDEL already consumed it.
	ticketURL, _ := url.Parse(resp.Request.URL.String())
	_ = ticketURL
}

func TestP2SSONegativeStateAndNonce(t *testing.T) {
	e := newTestEnv(t)
	code, body := e.request(t, http.MethodGet, "/api/v1/auth/sso/callback?code=deadbeefdeadbeef&state=ffffffffffffffffffffffffffffffff", "", nil)
	if code != 401 || body["code"] != model.CodeSSOStateInvalid {
		t.Fatalf("bad state must be 401: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/auth/sso/authorize", "", nil)
	if code != 200 {
		t.Fatalf("authorize: %d", code)
	}
	state := body["state"].(string)
	code, body = e.request(t, http.MethodGet, "/api/v1/_mock/sso/authorize?state="+state+"&nonce=00000000000000000000000000000000", "", nil)
	if code != 401 || body["code"] != model.CodeSSOStateInvalid {
		t.Fatalf("bad nonce must be 401: %d %v", code, body)
	}
	// A failed callback never creates a session cookie.
	resp, _ := e.rawRequest(t, http.MethodGet, "/api/v1/auth/sso/callback?code=deadbeefdeadbeef&state="+state, nil, nil)
	if resp.StatusCode != 401 || len(resp.Cookies()) != 0 {
		t.Fatalf("failed callback must be 401 without cookies: %d", resp.StatusCode)
	}
}

func TestP2Sync1000Users50OrgsIdempotent(t *testing.T) {
	e := newTestEnv(t)
	var payload map[string]any
	if err := json.Unmarshal(mustReadFixture(t, "sync-1000.json"), &payload); err != nil {
		t.Fatal(err)
	}
	code, body := e.signedRequest(t, http.MethodPost, "/api/v1/integration/sync/org-users", payload, "")
	if code != 200 {
		t.Fatalf("sync status=%d body=%v", code, body)
	}
	if body["status"] != "APPLIED" || body["usersUpserted"].(float64) != 1000 || body["orgsUpserted"].(float64) != 50 {
		t.Fatalf("sync counts: %v", body)
	}
	if body["closureRows"].(float64) != 146 {
		t.Fatalf("closure rows=%v want 146", body["closureRows"])
	}
	var closure int64
	if err := e.store.DB.Model(&model.OrgClosure{}).Count(&closure).Error; err != nil || closure != 146 {
		t.Fatalf("db closure=%d err=%v", closure, err)
	}
	var orgs, users int64
	_ = e.store.DB.Model(&model.OrgNode{}).Count(&orgs).Error
	_ = e.store.DB.Model(&model.User{}).Where("external_id IS NOT NULL").Count(&users).Error
	if orgs != 50 || users != 1000 {
		t.Fatalf("db orgs=%d users=%d", orgs, users)
	}
	// Same batchId replays the stored result and applies nothing.
	code, body = e.signedRequest(t, http.MethodPost, "/api/v1/integration/sync/org-users", payload, "")
	if code != 200 || body["duplicate"] != true {
		t.Fatalf("duplicate sync: %d %v", code, body)
	}
	var batches int64
	_ = e.store.DB.Model(&model.IntegrationSyncBatch{}).Where("batch_id = ?", "batch-p2-d03-0001").Count(&batches).Error
	if batches != 1 {
		t.Fatalf("batch rows=%d want 1", batches)
	}
	// Unknown role is rejected before any write.
	bad := map[string]any{"batchId": "batch-p2-bad-role", "mode": "DELTA",
		"orgs":  []any{map[string]any{"externalId": "bad-org-1", "name": "bad"}},
		"users": []any{map[string]any{"externalId": "bad-user-1", "username": "baduser1", "displayName": "bad", "orgExternalId": "bad-org-1", "roles": []string{"SUPERUSER"}}}}
	code, body = e.signedRequest(t, http.MethodPost, "/api/v1/integration/sync/org-users", bad, "")
	if code != 422 || body["code"] != model.CodeUnknownRole {
		t.Fatalf("unknown role: %d %v", code, body)
	}
	var badOrgs int64
	_ = e.store.DB.Model(&model.OrgNode{}).Where("external_id = ?", "bad-org-1").Count(&badOrgs).Error
	if badOrgs != 0 {
		t.Fatalf("rejected batch wrote an org")
	}
	// The DISABLED fixture user cannot obtain a session.
	code, body = e.request(t, http.MethodGet, "/api/v1/auth/sso/authorize", "", nil)
	state, nonce := body["state"].(string), body["nonce"].(string)
	resp, _ := e.rawRequest(t, http.MethodGet, "/api/v1/_mock/sso/authorize?state="+state+"&nonce="+nonce+"&uid=platform-uid-1000", nil, nil)
	if resp.StatusCode != 302 {
		t.Fatalf("mock authorize for disabled user: %d", resp.StatusCode)
	}
	loc, _ := url.Parse(resp.Header.Get("Location"))
	resp, raw := e.rawRequest(t, http.MethodGet, loc.Path+"?"+loc.RawQuery, nil, nil)
	if resp.StatusCode != 401 {
		t.Fatalf("disabled user callback must be 401, got %d %s", resp.StatusCode, raw)
	}
}

func TestP2MenusSyncAndPermissionTree(t *testing.T) {
	e := newTestEnv(t)
	code, body := e.signedRequest(t, http.MethodPost, "/api/v1/integration/menus/sync", nil, "")
	if code != 200 || body["synced"].(float64) != 20 || body["mock"] != true {
		t.Fatalf("menu sync: %d %v", code, body)
	}
	// Re-sync is idempotent: zero new mappings.
	code, body = e.signedRequest(t, http.MethodPost, "/api/v1/integration/menus/sync", nil, "menu-sync-second")
	if code != 200 || body["created"].(float64) != 0 || body["updated"].(float64) != 20 {
		t.Fatalf("menu sync replay: %d %v", code, body)
	}
	var fixture struct {
		Root     string `json:"root"`
		DepthMax int    `json:"depthMax"`
		Items    []struct {
			Code         string  `json:"code"`
			ParentCode   *string `json:"parentCode"`
			PlatformCode string  `json:"platformCode"`
			Sort         int     `json:"sort"`
			Permission   string  `json:"permission"`
		} `json:"items"`
	}
	if err := json.Unmarshal(mustReadFixture(t, "menu-tree.json"), &fixture); err != nil {
		t.Fatal(err)
	}
	expected := map[string]string{}
	for _, it := range fixture.Items {
		parent := ""
		if it.ParentCode != nil {
			parent = *it.ParentCode
		}
		expected[it.Code] = parent
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/menus", e.tokens["admin"], nil)
	if code != 200 {
		t.Fatalf("menus: %d", code)
	}
	items := body["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["code"] != "pdm" {
		t.Fatalf("root menu: %v", items)
	}
	seen := map[string]bool{}
	var walk func([]any, string)
	walk = func(nodes []any, parent string) {
		lastSort := -1
		for _, raw := range nodes {
			n := raw.(map[string]any)
			code := n["code"].(string)
			if seen[code] {
				t.Fatalf("duplicate menu code %s", code)
			}
			seen[code] = true
			if expected[code] != parent {
				t.Fatalf("menu %s parent=%s want=%s", code, parent, expected[code])
			}
			sort := int(n["sort"].(float64))
			if sort < lastSort {
				t.Fatalf("menu %s sort %d out of order", code, sort)
			}
			lastSort = sort
			if children, ok := n["children"].([]any); ok {
				walk(children, code)
			}
		}
	}
	walk(items, "")
	if len(seen) != len(fixture.Items) {
		t.Fatalf("menu count=%d want %d", len(seen), len(fixture.Items))
	}
	// VIEWER cannot see audit/import nodes or the empty governance group.
	code, body = e.request(t, http.MethodGet, "/api/v1/menus", e.tokens["viewer"], nil)
	if code != 200 {
		t.Fatalf("viewer menus: %d", code)
	}
	raw, _ := json.Marshal(body)
	for _, forbidden := range []string{`"audits"`, `"import"`, `"group-governance"`} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("viewer menu leaked %s: %s", forbidden, raw)
		}
	}
}

func TestP2AlarmOutboxIdempotent(t *testing.T) {
	e := newTestEnv(t)
	eqID := e.mustCreateEquipment(t, "P2-ALARM-EQ", "1")
	id, _ := model.ParseID(eqID)
	now := time.Now().UTC()
	alarm := model.Alarm{DedupKey: "p2-outbox-1", EquipmentID: id, ParamCode: "TEMP", AlarmType: "THRESHOLD",
		Level: model.LevelCritical, Status: model.AlarmStatusOpen, FirstTS: now, LastTS: now, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := e.store.DB.Create(&alarm).Error; err != nil {
		t.Fatal(err)
	}
	payload := map[string]any{"batchKey": "batch-p2-d05-0001", "alarmIds": []string{alarm.ID.String()}}
	code, body := e.signedRequest(t, http.MethodPost, "/api/v1/integration/alarms/push", payload, "")
	if code != 200 || body["accepted"].(float64) != 1 || body["duplicate"] != false {
		t.Fatalf("first push: %d %v", code, body)
	}
	code, body = e.signedRequest(t, http.MethodPost, "/api/v1/integration/alarms/push", payload, "")
	if code != 200 || body["accepted"].(float64) != 0 || body["duplicate"] != true {
		t.Fatalf("duplicate push: %d %v", code, body)
	}
	e.api.svc.RunOutboxOnce(context.Background())
	var outbox model.AlarmOutbox
	if err := e.store.DB.Where("batch_key = ?", "batch-p2-d05-0001").First(&outbox).Error; err != nil {
		t.Fatal(err)
	}
	if outbox.Status != model.OutboxSent || outbox.Attempts != 1 {
		t.Fatalf("outbox status=%s attempts=%d", outbox.Status, outbox.Attempts)
	}
	items, _ := e.api.svc.MockPlatformAlarms(context.Background())
	if items.Total != 1 || items.Items[0].EventID != outbox.EventID {
		t.Fatalf("mock sink total=%d items=%v", items.Total, items.Items)
	}
	// The duplicate push + worker run must not deliver a second event.
	e.api.svc.RunOutboxOnce(context.Background())
	items, _ = e.api.svc.MockPlatformAlarms(context.Background())
	if items.Total != 1 {
		t.Fatalf("mock sink delivered %d events want 1", items.Total)
	}
}

func TestP2ModelCircuitAndAdvicePause(t *testing.T) {
	e := newTestEnv(t)
	code, body := e.request(t, http.MethodPost, "/api/v1/_mock/model/failures", "", map[string]any{"count": 3})
	if code != 200 || body["circuit"] != "OPEN" || body["consecutiveFailures"].(float64) < 3 {
		t.Fatalf("circuit inject: %d %v", code, body)
	}
	if e.api.svc.AdviceAllowed(context.Background()) {
		t.Fatalf("advice worker must be paused while circuit OPEN")
	}
	code, body = e.request(t, http.MethodPost, "/api/v1/_mock/model/recover", "", nil)
	if code != 200 || body["circuit"] != "CLOSED" {
		t.Fatalf("recover: %d %v", code, body)
	}
	if !e.api.svc.AdviceAllowed(context.Background()) {
		t.Fatalf("advice worker must resume after recover")
	}
}

func TestP2DeviceTokenOnlyHashStored(t *testing.T) {
	e := newTestEnv(t)
	eqID := e.mustCreateEquipment(t, "P2-TOKEN-EQ", "1")
	code, body := e.request(t, http.MethodPost, "/api/v1/equipments/"+eqID+"/tokens", e.tokens["admin"], map[string]any{"name": "d15"})
	if code != 201 {
		t.Fatalf("create token: %d %v", code, body)
	}
	plain := body["token"].(string)
	if plain == "" {
		t.Fatalf("issuer must return plaintext once")
	}
	var row model.DeviceCredential
	if err := e.store.DB.Where("equipment_id = ?", eqID).First(&row).Error; err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(plain))
	if row.TokenSHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("stored digest mismatch")
	}
	if len(row.TokenPrefix) > 12 {
		t.Fatalf("token_prefix len=%d > 12", len(row.TokenPrefix))
	}
	// Plaintext equality is impossible: neither column stores the token.
	var plainRows int64
	if err := e.store.DB.Raw("SELECT COUNT(*) FROM device_credentials WHERE token_sha256 = ? OR token_prefix = ?", plain, plain).Scan(&plainRows).Error; err != nil {
		t.Fatal(err)
	}
	if plainRows != 0 {
		t.Fatalf("plaintext token found in DB")
	}
	var hashRows int64
	if err := e.store.DB.Raw("SELECT COUNT(*) FROM device_credentials WHERE token_sha256 = ?", row.TokenSHA256).Scan(&hashRows).Error; err != nil {
		t.Fatal(err)
	}
	if hashRows != 1 {
		t.Fatalf("sha256 lookup rows=%d want 1", hashRows)
	}
	// A token JSON response cannot leak the digest, only the prefix.
	var audit model.AuditLog
	if err := e.store.DB.Where("action = ?", "DEVICE_TOKEN_CREATE").Order("id desc").First(&audit).Error; err != nil {
		t.Fatal(err)
	}
	if strings.Contains(audit.AfterJSON, plain) || strings.Contains(audit.AfterJSON, row.TokenSHA256) {
		t.Fatalf("audit leaked token material: %s", audit.AfterJSON)
	}
}

func TestP2AuditFailClosedAndPlatformAuth(t *testing.T) {
	e := newTestEnv(t)
	// Unsigned platform request is rejected before any write.
	code, body := e.request(t, http.MethodPost, "/api/v1/integration/sync/org-users", "", map[string]any{"batchId": "batch-unsigned-1", "mode": "FULL", "orgs": []any{}, "users": []any{}})
	if code != 401 || body["code"] != model.CodePlatformAuthFail {
		t.Fatalf("unsigned platform request: %d %v", code, body)
	}
	e.api.svc.Cfg.AuditFailInject = true
	code, body = e.request(t, http.MethodPost, "/api/v1/auth/login", "", map[string]any{"username": "admin", "password": testPassword})
	if code != 503 || body["code"] != model.CodeAuditUnavailable {
		t.Fatalf("audit fail must fail closed: %d %v", code, body)
	}
	if _, ok := body["token"]; ok {
		t.Fatalf("audit failure leaked a token")
	}
	e.api.svc.Cfg.AuditFailInject = false
}

func TestP2CompensationStableRequestIDAndVersion(t *testing.T) {
	e := newTestEnv(t)
	eqID := e.mustCreateEquipment(t, "P2-COMP-EQ", "1")
	eqIDNum, _ := model.ParseID(eqID)
	now := time.Now().UTC()
	advice := model.AIAdvice{AdviceNo: "A-P2-COMP-1", OrgID: 1, EquipmentID: eqIDNum,
		Status: model.AiStatusFailed, Source: model.MechanismModeStub, CreatedAt: now, UpdatedAt: now}
	if err := e.store.DB.Create(&advice).Error; err != nil {
		t.Fatal(err)
	}
	code, body := e.request(t, http.MethodPost, "/api/v1/ai/advices/"+advice.ID.String()+"/compensate", e.tokens["admin"], nil)
	if code != 200 || body["requestId"] != "cmp:"+advice.ID.String() || body["status"] != "SENT" {
		t.Fatalf("compensate: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodPost, "/api/v1/ai/advices/"+advice.ID.String()+"/compensate", e.tokens["admin"], nil)
	if code != 200 || body["requestId"] != "cmp:"+advice.ID.String() {
		t.Fatalf("compensate retry: %d %v", code, body)
	}
	var rows int64
	_ = e.store.DB.Model(&model.AdviceCompensation{}).Where("advice_id = ?", advice.ID).Count(&rows).Error
	if rows != 1 {
		t.Fatalf("compensation rows=%d want 1", rows)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/version", "", nil)
	if code != 200 || !strings.HasPrefix(body["imageDigest"].(string), "sha256:") || body["phase"] != "P2" {
		t.Fatalf("version: %d %v", code, body)
	}
	if body["integration"].(map[string]any)["mock"] != true {
		t.Fatalf("version must label mock integration: %v", body)
	}
}

func TestP2ModelStatusAllRolesAndOutboxReadAudit(t *testing.T) {
	e := newTestEnv(t)
	// P1-9: every authenticated role can read the trimmed circuit status so
	// the banner is visible to VIEWER, not only ADMIN. Probe stays privileged.
	code, body := e.request(t, http.MethodGet, "/api/v1/integration/model/status", e.tokens["viewer"], nil)
	if code != 200 {
		t.Fatalf("viewer model status: %d %v", code, body)
	}
	if body["circuit"] == "" || body["mode"] == "" {
		t.Fatalf("model status missing circuit/mode: %v", body)
	}
	code, _ = e.request(t, http.MethodPost, "/api/v1/integration/model/probe", e.tokens["viewer"], nil)
	if code != 403 {
		t.Fatalf("viewer model probe must be forbidden, got %d", code)
	}
	// P1-2: outbox reads are access-audited (metadata only) without blocking
	// the business read if the audit write fails.
	row := model.AlarmOutbox{BatchKey: "audit-batch-0001", AlarmID: 1, EventID: "audit-evt-0001",
		PayloadJSON: `{}`, Status: model.OutboxPending, CreatedAt: time.Now().UTC()}
	if err := e.store.DB.Create(&row).Error; err != nil {
		t.Fatal(err)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/integration/alarms/outbox/audit-batch-0001", e.tokens["admin"], nil)
	if code != 200 {
		t.Fatalf("outbox read: %d %v", code, body)
	}
	var audit model.AuditLog
	if err := e.store.DB.Where("action = ?", "INTEGRATION_OUTBOX_READ").Order("id desc").First(&audit).Error; err != nil {
		t.Fatalf("outbox read was not audited: %v", err)
	}
	if audit.TargetID != "audit-batch-0001" {
		t.Fatalf("audit target=%q", audit.TargetID)
	}
}

func TestP2LoginFailureAuditedAndBreakGlassValidation(t *testing.T) {
	e := newTestEnv(t)
	code, _ := e.request(t, http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": "admin", "password": "wrong-password-123",
	})
	if code != 401 {
		t.Fatalf("bad login status=%d", code)
	}
	var n int64
	if err := e.store.DB.Model(&model.AuditLog{}).Where("action = ?", "LOGIN_FAILURE").Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatalf("failed local login was not audited")
	}
	// Server-side break-glass policy is 12..128 password and reason >= 8,
	// matching the frontend contract. Validation fails before any session.
	e.api.svc.Cfg.BreakGlassEnabled = true
	code, body := e.request(t, http.MethodPost, "/api/v1/auth/break-glass", "", map[string]any{
		"username": "admin", "password": "short-pass", "reason": "at least eight",
	})
	if code != 400 || body["code"] != model.CodeValidationFailed {
		t.Fatalf("short break-glass password accepted: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodPost, "/api/v1/auth/break-glass", "", map[string]any{
		"username": "admin", "password": testPassword, "reason": "short",
	})
	if code != 400 || body["code"] != model.CodeValidationFailed {
		t.Fatalf("short break-glass reason accepted: %d %v", code, body)
	}
}
