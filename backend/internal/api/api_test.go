package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/config"
	"github.com/jiageli/pdm-platform/backend/internal/observability"
	"github.com/jiageli/pdm-platform/backend/internal/service"
	"github.com/jiageli/pdm-platform/backend/internal/store"
)

// test-only fixture; production passwords come from PDM_SEED_PASSWORD only.
const testPassword = "Passw0rd!123"

type testEnv struct {
	srv    *httptest.Server
	store  *store.Store
	api    *API
	tokens map[string]string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	return newTestEnvWith(t, nil)
}

func newTestEnvWith(t *testing.T, mutate func(*config.Config)) *testEnv {
	t.Helper()
	dir := t.TempDir()
	cfg := &config.Config{
		Env: "test", Addr: ":0", DBDriver: "sqlite", DBDSN: filepath.Join(dir, "test.db"),
		AutoMigrate: true, RedisMode: "memory", JWTSecret: []byte("0123456789abcdef0123456789abcdef"),
		JWTTTL: time.Hour, SeedPassword: testPassword, SeedEnabled: true, SSOMode: "mock",
		ImportDir: filepath.Join(dir, "imports"), MaxUploadBytes: 50 << 20, MaxImportRows: 10000,
		MaxExportRows: 50000, LoginRateLimit: 1000, RequestTimeout: 30 * time.Second,
		ShutdownTimeout: 5 * time.Second, LogLevel: "error", MetricsEnabled: true,
		PublicBaseURL: "http://127.0.0.1:30030", FrontendURL: "http://127.0.0.1:30030",
		PlatformMode: "mock", PlatformToken: "test-platform-token-0123456789",
		PlatformSigningSecret: "test-signing-secret-0123456789", PlatformStreamToken: "test-stream-token-0123456789",
		MockAllow: true, ModelMode: "stub", ModelProbeInterval: 30 * time.Second,
		ModelCircuitCooldown: 60 * time.Second, ModelFailureThreshold: 3,
		ImageDigest:  "sha256:0000000000000000000000000000000000000000000000000000000000000000",
		BuildVersion: "0.3.0-p2", BuildCommit: "test", BuildBuiltAt: "2026-01-01T00:00:00Z",
	}
	if mutate != nil {
		mutate(cfg)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	st, err := store.Open(cfg, log)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := st.Seed(context.Background(), testPassword); err != nil {
		t.Fatalf("seed: %v", err)
	}
	am := auth.NewManager(cfg.JWTSecret, cfg.JWTTTL, st)
	svc := service.New(st, cfg, am, log)
	a := New(svc, cfg, log, observability.NewMetrics("test"))
	srv := httptest.NewServer(a.Handler())
	env := &testEnv{srv: srv, store: st, api: a, tokens: map[string]string{}}
	t.Cleanup(func() {
		srv.Close()
		_ = st.Close()
	})
	for _, u := range []string{"admin", "mgr-a", "mgr-b", "operator", "viewer"} {
		env.tokens[u] = env.login(t, u)
	}
	return env
}

func (e *testEnv) login(t *testing.T, user string) string {
	t.Helper()
	code, body := e.request(t, http.MethodPost, "/api/v1/auth/login", "", map[string]any{"username": user, "password": testPassword})
	if code != 200 {
		t.Fatalf("login %s status=%d body=%v", user, code, body)
	}
	tok, _ := body["token"].(string)
	if tok == "" {
		t.Fatalf("login %s returned no token", user)
	}
	return tok
}

func (e *testEnv) request(t *testing.T, method, path, token string, payload any) (int, map[string]any) {
	t.Helper()
	return e.requestWithHeaders(t, method, path, token, payload, nil)
}

func (e *testEnv) requestWithHeaders(t *testing.T, method, path, token string, payload any, headers map[string]string) (int, map[string]any) {
	t.Helper()
	var body io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, e.srv.URL+path, body)
	if err != nil {
		t.Fatal(err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	out := map[string]any{}
	if len(raw) > 0 && strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		_ = json.Unmarshal(raw, &out)
	}
	return resp.StatusCode, out
}

func (e *testEnv) mustCreateEquipment(t *testing.T, code string, org string) string {
	t.Helper()
	codeStatus, body := e.request(t, http.MethodPost, "/api/v1/equipments", e.tokens["admin"],
		map[string]any{"code": code, "name": code, "type": "PUMP", "orgId": org})
	if codeStatus != 201 {
		t.Fatalf("create equipment %s status=%d body=%v", code, codeStatus, body)
	}
	return body["id"].(string)
}

func TestHealthAndAuthBoundary(t *testing.T) {
	e := newTestEnv(t)
	code, body := e.request(t, http.MethodGet, "/api/v1/health", "", nil)
	if code != 200 || body["status"] != "UP" {
		t.Fatalf("health: %d %v", code, body)
	}
	components, _ := body["components"].(map[string]any)
	if components == nil || components["db"] != "UP" || components["redis"] != "MEMORY" {
		t.Fatalf("dev memory health must report redis=MEMORY, got %v", body["components"])
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/equipments", "", nil)
	if code != 401 || body["code"] != "UNAUTHORIZED" {
		t.Fatalf("anonymous list: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodPost, "/api/v1/equipments", e.tokens["viewer"],
		map[string]any{"code": "V-1", "name": "v", "type": "PUMP", "orgId": "1"})
	if code != 403 || body["code"] != "FORBIDDEN" {
		t.Fatalf("viewer write: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/auth/me", e.tokens["viewer"], nil)
	if code != 200 {
		t.Fatalf("me: %d %v", code, body)
	}
	perms := body["permissions"].([]any)
	if len(perms) == 0 {
		t.Fatalf("expected viewer permissions")
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/menus", e.tokens["viewer"], nil)
	if code != 200 {
		t.Fatalf("menus: %d", code)
	}
	for _, raw := range body["items"].([]any) {
		item := raw.(map[string]any)
		if item["path"] == "/orgs" || item["id"] == "orgs" {
			t.Fatalf("orgs menu must not be advertised: %v", item)
		}
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/auth/me", e.tokens["mgr-a"], nil)
	if code != 200 {
		t.Fatalf("manager me: %d", code)
	}
	for _, raw := range body["permissions"].([]any) {
		if raw == "parameter:write" {
			t.Fatalf("device manager must not own parameter:write")
		}
	}
}

func TestEquipmentCrossCompanyAndLifecycle(t *testing.T) {
	e := newTestEnv(t)
	eqB := e.mustCreateEquipment(t, "B-EQ", "3")
	code, body := e.request(t, http.MethodGet, "/api/v1/equipments/"+eqB, e.tokens["mgr-a"], nil)
	if code != 403 || body["code"] != "FORBIDDEN" {
		t.Fatalf("cross company: %d %v", code, body)
	}
	code, _ = e.request(t, http.MethodPost, "/api/v1/equipments", e.tokens["admin"],
		map[string]any{"code": "PUMP-2026-0001", "name": "泵1", "type": "PUMP", "orgId": "1"})
	if code != 201 {
		t.Fatalf("first create: %d", code)
	}
	code, body = e.request(t, http.MethodPost, "/api/v1/equipments", e.tokens["admin"],
		map[string]any{"code": "PUMP-2026-0001", "name": "泵1", "type": "PUMP", "orgId": "1"})
	if code != 409 || body["code"] != "DUPLICATED" {
		t.Fatalf("duplicate create: %d %v", code, body)
	}
	eq := e.mustCreateEquipment(t, "A08-EQ", "1")
	code, body = e.request(t, http.MethodPut, "/api/v1/equipments/"+eq, e.tokens["admin"],
		map[string]any{"code": "CHANGED", "name": "A08-EQ", "type": "PUMP", "version": 1})
	if code != 400 || body["code"] != "CODE_IMMUTABLE" {
		t.Fatalf("code immutable: %d %v", code, body)
	}
	code, _ = e.request(t, http.MethodPut, "/api/v1/equipments/"+eq, e.tokens["admin"],
		map[string]any{"name": "A08-v2", "type": "PUMP", "version": 1})
	if code != 200 {
		t.Fatalf("first update: %d", code)
	}
	code, body = e.request(t, http.MethodPut, "/api/v1/equipments/"+eq, e.tokens["admin"],
		map[string]any{"name": "A08-v3", "type": "PUMP", "version": 1})
	if code != 409 || body["code"] != "VERSION_CONFLICT" {
		t.Fatalf("version conflict: %d %v", code, body)
	}
	eq11 := e.mustCreateEquipment(t, "A11-EQ", "1")
	code, _ = e.request(t, http.MethodDelete, "/api/v1/equipments/"+eq11, e.tokens["admin"], nil)
	if code != 204 {
		t.Fatalf("delete: %d", code)
	}
	code, _ = e.request(t, http.MethodGet, "/api/v1/equipments/"+eq11, e.tokens["admin"], nil)
	if code != 404 {
		t.Fatalf("deleted detail: %d", code)
	}
	code, body = e.request(t, http.MethodPost, "/api/v1/equipments/"+eq11+"/restore", e.tokens["admin"], map[string]any{"version": 1})
	if code != 200 || body["deletedAt"] != nil {
		t.Fatalf("restore: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/audits?action=EQUIPMENT_DELETE", e.tokens["admin"], nil)
	if code != 200 {
		t.Fatalf("audit list: %d", code)
	}
	items := body["items"].([]any)
	if len(items) == 0 {
		t.Fatal("missing EQUIPMENT_DELETE audit")
	}
	first := items[0].(map[string]any)
	if first["requestId"] == "" || first["ip"] == "" || first["before"] == nil || first["after"] == nil {
		t.Fatalf("audit payload incomplete: %v", first)
	}
}

func TestReferencesAndThresholdValidation(t *testing.T) {
	e := newTestEnv(t)
	eq := e.mustCreateEquipment(t, "A10-EQ", "1")
	_, p := e.request(t, http.MethodPost, "/api/v1/parameters", e.tokens["admin"],
		map[string]any{"paramCode": "A10_P", "name": "A10_P", "unit": "mm/s", "valueType": "FLOAT"})
	_, sn := e.request(t, http.MethodPost, "/api/v1/sensors", e.tokens["admin"],
		map[string]any{"sensorSn": "A10-S", "type": "VIBRATION", "equipmentId": eq, "paramCodes": []string{"A10_P"}})
	_, pt := e.request(t, http.MethodPost, "/api/v1/points", e.tokens["admin"],
		map[string]any{"equipmentId": eq, "pointCode": "A10-PT", "name": "A10-PT", "sensorId": sn["id"], "paramCode": p["paramCode"]})
	code, body := e.request(t, http.MethodDelete, "/api/v1/equipments/"+eq, e.tokens["admin"], nil)
	if code != 409 || body["code"] != "REFERENCED" {
		t.Fatalf("referenced delete: %d %v", code, body)
	}
	details := body["details"].(map[string]any)
	if details["references"] == nil {
		t.Fatalf("missing references: %v", body)
	}
	invalid := map[string]any{"version": 1, "levels": []map[string]any{
		{"level": "WARNING", "direction": "HIGH", "op": "GT", "value": 80, "durationPoints": 1},
		{"level": "ALARM", "direction": "HIGH", "op": "GT", "value": 70, "durationPoints": 1},
		{"level": "CRITICAL", "direction": "HIGH", "op": "GT", "value": 90, "durationPoints": 1},
		{"level": "STOP", "direction": "HIGH", "op": "GT", "value": 95, "durationPoints": 1},
	}}
	code, body = e.request(t, http.MethodPut, "/api/v1/points/"+pt["id"].(string)+"/thresholds", e.tokens["admin"], invalid)
	if code != 400 || body["code"] != "VALIDATION_FAILED" {
		t.Fatalf("invalid threshold: %d %v", code, body)
	}
	if field := body["details"].(map[string]any)["field"]; field != "levels[1].value" {
		t.Fatalf("wrong conflict field: %v", field)
	}
	valid := map[string]any{"version": 1, "levels": []map[string]any{
		{"level": "WARNING", "direction": "HIGH", "op": "GT", "value": 70, "durationPoints": 1},
		{"level": "ALARM", "direction": "HIGH", "op": "GT", "value": 80, "durationPoints": 1},
		{"level": "CRITICAL", "direction": "HIGH", "op": "GT", "value": 90, "durationPoints": 1},
		{"level": "STOP", "direction": "HIGH", "op": "GT", "value": 95, "durationPoints": 1},
	}}
	code, body = e.request(t, http.MethodPut, "/api/v1/points/"+pt["id"].(string)+"/thresholds", e.tokens["admin"], valid)
	if code != 200 || body["version"].(float64) != 2 {
		t.Fatalf("valid threshold: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/audits?action=THRESHOLD_UPDATE", e.tokens["admin"], nil)
	if code != 200 || len(body["items"].([]any)) == 0 {
		t.Fatalf("threshold audit missing: %d %v", code, body)
	}
}

func (e *testEnv) upload(t *testing.T, path, file string) (int, map[string]any) {
	t.Helper()
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile("file", filepath.Base(file))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(part, f); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest(http.MethodPost, e.srv.URL+path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+e.tokens["admin"])
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	return resp.StatusCode, out
}

func TestImportTwoPhaseIdempotentAndHeaderError(t *testing.T) {
	e := newTestEnv(t)
	base := "../../testdata/import"
	code, body := e.upload(t, "/api/v1/equipments/import/validate", filepath.Join(base, "missing-code.zip"))
	if code != 400 || body["code"] != "IMPORT_HEADER_MISSING" {
		t.Fatalf("missing header: %d %v", code, body)
	}
	details := body["details"].(map[string]any)
	if details["field"] != "设备编号" || details["rowNo"].(float64) != 1 {
		t.Fatalf("header details: %v", details)
	}
	code, body = e.upload(t, "/api/v1/equipments/import/validate", filepath.Join(base, "valid.zip"))
	if code != 200 || body["validRows"].(float64) != 1 {
		t.Fatalf("valid validate: %d %v", code, body)
	}
	batch := body["batchNo"].(string)
	code, body = e.request(t, http.MethodPost, "/api/v1/equipments/import/commit", e.tokens["admin"], map[string]any{"batchNo": batch})
	if code != 200 || body["inserted"].(float64) != 1 || body["idempotent"].(bool) {
		t.Fatalf("first commit: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodPost, "/api/v1/equipments/import/commit", e.tokens["admin"], map[string]any{"batchNo": batch})
	if code != 200 || body["inserted"].(float64) != 0 || !body["idempotent"].(bool) {
		t.Fatalf("second commit: %d %v", code, body)
	}
	var count int64
	if err := e.store.DB.Table("equipments").Where("code = ?", "IMP-2026-0001").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected exactly one imported row, got %d", count)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/equipments/import/"+batch, e.tokens["admin"], nil)
	if code != 200 || body["status"] != "COMMITTED" {
		t.Fatalf("batch report: %d %v", code, body)
	}
}

func TestExportBOMAndVisibleScope(t *testing.T) {
	e := newTestEnv(t)
	e.mustCreateEquipment(t, "A15-EQ", "2")
	e.mustCreateEquipment(t, "A15-OTHER", "3")
	req, _ := http.NewRequest(http.MethodGet, e.srv.URL+"/api/v1/equipments/export?format=csv", nil)
	req.Header.Set("Authorization", "Bearer "+e.tokens["mgr-a"])
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		t.Fatalf("export status=%d", resp.StatusCode)
	}
	if !bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatalf("missing UTF-8 BOM: %x", data[:3])
	}
	lines := bytes.Count(data, []byte("\n"))
	if lines != 2 {
		t.Fatalf("expected header + 1 visible equipment, got %d lines: %s", lines, string(data))
	}
	if !strings.Contains(string(data), "A15-EQ") || strings.Contains(string(data), "A15-OTHER") {
		t.Fatalf("scope leak or missing row: %s", string(data))
	}
}

func TestPaginationAndUnknownField(t *testing.T) {
	e := newTestEnv(t)
	code, body := e.request(t, http.MethodGet, "/api/v1/equipments?page=0", e.tokens["admin"], nil)
	if code != 400 || body["code"] != "VALIDATION_FAILED" {
		t.Fatalf("bad page: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/equipments?size=201", e.tokens["admin"], nil)
	if code != 400 {
		t.Fatalf("bad size: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodPost, "/api/v1/equipments", e.tokens["admin"],
		map[string]any{"code": "BAD-1", "name": "bad", "type": "PUMP", "orgId": "1", "unknownField": true})
	if code != 400 || body["code"] != "VALIDATION_FAILED" {
		t.Fatalf("unknown field: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodPost, "/api/v1/equipments", e.tokens["admin"],
		map[string]any{"code": "BAD-2", "name": "bad", "type": "PUMP", "orgId": "1", "healthStatus": "FAULT"})
	if code != 400 || body["code"] != "READ_ONLY_FIELD" {
		t.Fatalf("read-only health: %d %v", code, body)
	}
}

func TestBatchMaxAndStats(t *testing.T) {
	e := newTestEnv(t)
	items := make([]map[string]any, 201)
	for i := range items {
		items[i] = map[string]any{"code": fmt.Sprintf("BATCH-%04d", i), "name": "b", "type": "PUMP", "orgId": "1"}
	}
	code, body := e.request(t, http.MethodPost, "/api/v1/equipments/batch", e.tokens["admin"], map[string]any{"items": items})
	if code != 400 || body["code"] != "BATCH_TOO_LARGE" {
		t.Fatalf("batch too large: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/stats/overview", e.tokens["admin"], nil)
	if code != 200 {
		t.Fatalf("stats: %d %v", code, body)
	}
	for _, k := range []string{"configuredSensors", "parameterTotal", "modelTotal"} {
		if _, ok := body[k]; !ok {
			t.Fatalf("stats missing %s: %v", k, body)
		}
	}
}

func TestLogoutMetricsSSOAndViewerScope(t *testing.T) {
	e := newTestEnv(t)
	resp, err := http.Get(e.srv.URL + "/metrics")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(raw), "pdm_http_requests_total") {
		t.Fatalf("metrics: %d %s", resp.StatusCode, string(raw)[:min(200, len(raw))])
	}
	code, body := e.request(t, http.MethodGet, "/api/v1/auth/sso/authorize?redirect=/dashboard", "", nil)
	if code != 200 || body["mode"] != "mock" || !strings.Contains(body["authorizeUrl"].(string), "/api/v1/_mock/sso/authorize") {
		t.Fatalf("sso mock: %d %v", code, body)
	}
	e.mustCreateEquipment(t, "SCOPE-ORG3", "3")
	code, body = e.request(t, http.MethodGet, "/api/v1/equipments", e.tokens["viewer"], nil)
	if code != 200 || body["total"].(float64) != 0 {
		t.Fatalf("viewer scope leaked org3: %d %v", code, body)
	}
	e.mustCreateEquipment(t, "SCOPE-ORG2", "2")
	code, body = e.request(t, http.MethodGet, "/api/v1/equipments", e.tokens["viewer"], nil)
	if code != 200 || body["total"].(float64) != 1 {
		t.Fatalf("viewer own org missing: %d %v", code, body)
	}
	code, _ = e.request(t, http.MethodPost, "/api/v1/auth/logout", e.tokens["viewer"], nil)
	if code != 204 {
		t.Fatalf("logout: %d", code)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/auth/me", e.tokens["viewer"], nil)
	if code != 401 || body["code"] != "UNAUTHORIZED" {
		t.Fatalf("revoked token still accepted: %d %v", code, body)
	}
}

func TestPointDeleteCascadesThresholdsWithAudit(t *testing.T) {
	e := newTestEnv(t)
	eq := e.mustCreateEquipment(t, "CASCADE-EQ", "1")
	_, _ = e.request(t, http.MethodPost, "/api/v1/parameters", e.tokens["admin"],
		map[string]any{"paramCode": "CASCADE_P", "name": "CASCADE_P", "unit": "mm/s", "valueType": "FLOAT"})
	_, sn := e.request(t, http.MethodPost, "/api/v1/sensors", e.tokens["admin"],
		map[string]any{"sensorSn": "CASCADE-S", "type": "VIBRATION", "equipmentId": eq, "paramCodes": []string{"CASCADE_P"}})
	_, pt := e.request(t, http.MethodPost, "/api/v1/points", e.tokens["admin"],
		map[string]any{"equipmentId": eq, "pointCode": "CASCADE-PT", "name": "CASCADE-PT", "sensorId": sn["id"], "paramCode": "CASCADE_P"})
	pointID := pt["id"].(string)
	valid := map[string]any{"version": 1, "levels": []map[string]any{
		{"level": "WARNING", "direction": "HIGH", "op": "GT", "value": 70, "durationPoints": 1},
		{"level": "ALARM", "direction": "HIGH", "op": "GT", "value": 80, "durationPoints": 1},
		{"level": "CRITICAL", "direction": "HIGH", "op": "GT", "value": 90, "durationPoints": 1},
		{"level": "STOP", "direction": "HIGH", "op": "GT", "value": 95, "durationPoints": 1},
	}}
	code, body := e.request(t, http.MethodPut, "/api/v1/points/"+pointID+"/thresholds", e.tokens["admin"], valid)
	if code != 200 {
		t.Fatalf("threshold setup: %d %v", code, body)
	}
	code, _ = e.request(t, http.MethodDelete, "/api/v1/points/"+pointID, e.tokens["admin"], nil)
	if code != 204 {
		t.Fatalf("delete point: %d", code)
	}
	code, _ = e.request(t, http.MethodGet, "/api/v1/points/"+pointID+"/thresholds", e.tokens["admin"], nil)
	if code != 404 {
		t.Fatalf("thresholds not cascaded: %d", code)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/audits?action=POINT_DELETE", e.tokens["admin"], nil)
	if code != 200 || len(body["items"].([]any)) == 0 {
		t.Fatalf("point delete audit missing: %d %v", code, body)
	}
	first := body["items"].([]any)[0].(map[string]any)
	before := first["before"].(map[string]any)
	if before["thresholds"] == nil || len(before["thresholds"].([]any)) != 4 {
		t.Fatalf("audit lacks threshold snapshot: %v", before)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestUpdateValidationGaps(t *testing.T) {
	e := newTestEnv(t)
	eq := e.mustCreateEquipment(t, "A21-EQ", "1")
	_, pbody := e.request(t, http.MethodPost, "/api/v1/parameters", e.tokens["admin"],
		map[string]any{"paramCode": "A21_P", "name": "A21_P", "unit": "mm/s", "valueType": "FLOAT"})
	_, sbody := e.request(t, http.MethodPost, "/api/v1/sensors", e.tokens["admin"],
		map[string]any{"sensorSn": "A21-S", "type": "VIBRATION", "equipmentId": eq, "paramCodes": []string{"A21_P"}})
	sensorID := sbody["id"].(string)
	_, ptbody := e.request(t, http.MethodPost, "/api/v1/points", e.tokens["admin"],
		map[string]any{"equipmentId": eq, "pointCode": "A21-PT", "name": "A21-PT", "sensorId": sensorID, "paramCode": pbody["paramCode"]})
	pointID := ptbody["id"].(string)

	code, body := e.request(t, http.MethodPut, "/api/v1/sensors/"+sensorID, e.tokens["admin"],
		map[string]any{"version": 1, "paramCodes": []string{}})
	if code != 400 || body["code"] != "VALIDATION_FAILED" {
		t.Fatalf("empty paramCodes accepted: %d %v", code, body)
	}
	if field := body["details"].(map[string]any)["field"]; field != "paramCodes" {
		t.Fatalf("sensor field=%v", field)
	}
	_, body = e.request(t, http.MethodGet, "/api/v1/sensors/"+sensorID, e.tokens["admin"], nil)
	if got := body["paramCodes"].([]any); len(got) != 1 {
		t.Fatalf("sensor params mutated: %v", got)
	}

	code, body = e.request(t, http.MethodPut, "/api/v1/points/"+pointID, e.tokens["admin"],
		map[string]any{"version": 1, "pointCode": ""})
	if code != 400 || body["details"].(map[string]any)["field"] != "pointCode" {
		t.Fatalf("empty pointCode accepted: %d %v", code, body)
	}
	_, body = e.request(t, http.MethodGet, "/api/v1/points/"+pointID, e.tokens["admin"], nil)
	if body["pointCode"] != "A21-PT" {
		t.Fatalf("pointCode mutated: %v", body["pointCode"])
	}

	code, body = e.request(t, http.MethodPut, "/api/v1/equipments/"+eq, e.tokens["admin"],
		map[string]any{"version": 1, "ratedVoltageV": -5})
	if code != 400 || body["details"].(map[string]any)["field"] != "ratedVoltageV" {
		t.Fatalf("negative voltage accepted: %d %v", code, body)
	}
	_, body = e.request(t, http.MethodGet, "/api/v1/equipments/"+eq, e.tokens["admin"], nil)
	if body["ratedVoltageV"] != nil {
		t.Fatalf("voltage mutated: %v", body["ratedVoltageV"])
	}

	code, body = e.request(t, http.MethodPost, "/api/v1/equipments", e.tokens["admin"],
		map[string]any{"code": "A21-H", "name": "h", "type": "PUMP", "orgId": "1", "healthStatus": nil})
	if code != 400 || body["code"] != "READ_ONLY_FIELD" || body["details"].(map[string]any)["field"] != "healthStatus" {
		t.Fatalf("healthStatus null accepted: %d %v", code, body)
	}
}

func TestParameterAdminOnlyAndRelatedModels(t *testing.T) {
	e := newTestEnv(t)
	code, body := e.request(t, http.MethodPost, "/api/v1/parameters", e.tokens["admin"], map[string]any{
		"paramCode": "RM_P", "name": "RM_P", "unit": "mm/s", "valueType": "FLOAT",
		"relatedModels": []map[string]any{{"modelCode": "M-1", "modelName": "型号1"}, {"modelCode": "M-2", "modelName": "型号2"}},
	})
	if code != 201 {
		t.Fatalf("create parameter: %d %v", code, body)
	}
	paramID := body["id"].(string)
	if len(body["relatedModels"].([]any)) != 2 || body["referenceCount"].(float64) != 2 {
		t.Fatalf("related models not returned: %v", body)
	}
	code, body = e.request(t, http.MethodPut, "/api/v1/parameters/"+paramID, e.tokens["mgr-a"],
		map[string]any{"version": 1, "name": "by-manager"})
	if code != 403 || body["code"] != "FORBIDDEN" {
		t.Fatalf("manager parameter write: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodDelete, "/api/v1/parameters/"+paramID, e.tokens["mgr-a"], nil)
	if code != 403 {
		t.Fatalf("manager parameter delete: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodPost, "/api/v1/parameters", e.tokens["operator"],
		map[string]any{"paramCode": "RM_OP", "name": "p", "unit": "u", "valueType": "FLOAT"})
	if code != 403 {
		t.Fatalf("operator parameter write: %d %v", code, body)
	}
	code, _ = e.request(t, http.MethodGet, "/api/v1/parameters", e.tokens["viewer"], nil)
	if code != 200 {
		t.Fatalf("viewer parameter read: %d", code)
	}
	code, body = e.request(t, http.MethodPut, "/api/v1/parameters/"+paramID, e.tokens["admin"], map[string]any{
		"version": 1, "relatedModels": []map[string]any{{"modelCode": "M-3", "modelName": "型号3"}},
	})
	if code != 200 || len(body["relatedModels"].([]any)) != 1 {
		t.Fatalf("replace related models: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/audits?targetType=parameter", e.tokens["admin"], nil)
	if code != 200 || body["total"].(float64) < 1 {
		t.Fatalf("admin parameter audit: %d %v", code, body)
	}
	first := body["items"].([]any)[0].(map[string]any)
	before := first["before"].(map[string]any)
	after := first["after"].(map[string]any)
	if len(before["relatedModels"].([]any)) != 2 || len(after["relatedModels"].([]any)) != 1 {
		t.Fatalf("parameter audit models snapshot: before=%v after=%v", before, after)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/audits?targetType=parameter", e.tokens["mgr-a"], nil)
	if code != 200 || body["total"].(float64) != 0 {
		t.Fatalf("manager saw parameter audit: %d %v", code, body)
	}
}

func TestAuditIPIgnoresUntrustedForwardedFor(t *testing.T) {
	e := newTestEnv(t)
	code, body := e.requestWithHeaders(t, http.MethodPost, "/api/v1/equipments", e.tokens["admin"],
		map[string]any{"code": "A22-EQ", "name": "x", "type": "PUMP", "orgId": "1"},
		map[string]string{"X-Forwarded-For": "203.0.113.9", "X-Real-IP": "203.0.113.8"})
	if code != 201 {
		t.Fatalf("create: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/audits?action=EQUIPMENT_CREATE&size=1", e.tokens["admin"], nil)
	if code != 200 {
		t.Fatalf("audit: %d", code)
	}
	ip := body["items"].([]any)[0].(map[string]any)["ip"]
	if ip == "203.0.113.9" || ip == "203.0.113.8" {
		t.Fatalf("forged forwarding header trusted: %v", ip)
	}
	if ip != "127.0.0.1" {
		t.Fatalf("expected RemoteAddr ip, got %v", ip)
	}
}

func TestClientIPTrustedProxyToggle(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:5555"
	req.Header.Set("X-Forwarded-For", "203.0.113.9")
	a := &API{}
	if got := a.clientIP(req); got != "127.0.0.1" {
		t.Fatalf("untrusted peer forwarded header used: %s", got)
	}
	a.trustedProxies = []*net.IPNet{{IP: net.ParseIP("127.0.0.1").To4(), Mask: net.CIDRMask(32, 32)}}
	if got := a.clientIP(req); got != "203.0.113.9" {
		t.Fatalf("trusted proxy xff not honored: %s", got)
	}
	req.Header.Set("X-Forwarded-For", "not-an-ip")
	req.Header.Set("X-Real-IP", "198.51.100.7")
	if got := a.clientIP(req); got != "198.51.100.7" {
		t.Fatalf("trusted proxy x-real-ip fallback: %s", got)
	}
}

// R-02: an unbound sensor is not a cross-organization shared pool. It belongs
// to its creator's org (ADMIN-created rows are global and ADMIN-only), and all
// sensor reads/writes are constrained by org ownership.
func TestUnboundSensorOwnershipScope(t *testing.T) {
	e := newTestEnv(t)
	code, body := e.request(t, http.MethodPost, "/api/v1/parameters", e.tokens["admin"],
		map[string]any{"paramCode": "UNBOUND_P", "name": "UNBOUND_P", "unit": "mm/s", "valueType": "FLOAT"})
	if code != 201 {
		t.Fatalf("create parameter: %d %v", code, body)
	}

	// ADMIN-created unbound sensor: global pool, invisible/unwritable to managers.
	code, body = e.request(t, http.MethodPost, "/api/v1/sensors", e.tokens["admin"],
		map[string]any{"sensorSn": "GLOBAL-S", "type": "VIBRATION", "paramCodes": []string{"UNBOUND_P"}})
	if code != 201 {
		t.Fatalf("admin unbound create: %d %v", code, body)
	}
	globalID := body["id"].(string)
	if body["equipmentId"] != nil {
		t.Fatalf("expected unbound sensor, got %v", body["equipmentId"])
	}
	for _, tc := range []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/sensors/" + globalID, nil},
		{http.MethodPut, "/api/v1/sensors/" + globalID, map[string]any{"version": 1, "type": "TEMP"}},
		{http.MethodDelete, "/api/v1/sensors/" + globalID, nil},
	} {
		code, body = e.request(t, tc.method, tc.path, e.tokens["mgr-b"], tc.body)
		if code != 403 || body["code"] != "FORBIDDEN" {
			t.Fatalf("mgr-b %s global unbound sensor: %d %v", tc.method, code, body)
		}
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/sensors?size=200", e.tokens["mgr-b"], nil)
	if code != 200 || body["total"].(float64) != 0 {
		t.Fatalf("mgr-b saw global pool: %d %v", code, body)
	}

	// Non-admin unbound sensor: owned by mgr-a's org (2), not visible to org 3.
	code, body = e.request(t, http.MethodPost, "/api/v1/sensors", e.tokens["mgr-a"],
		map[string]any{"sensorSn": "ORG2-S", "type": "VIBRATION", "paramCodes": []string{"UNBOUND_P"}})
	if code != 201 {
		t.Fatalf("mgr-a unbound create: %d %v", code, body)
	}
	org2ID := body["id"].(string)
	code, body = e.request(t, http.MethodGet, "/api/v1/sensors/"+org2ID, e.tokens["mgr-a"], nil)
	if code != 200 {
		t.Fatalf("mgr-a own unbound read: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/sensors/"+org2ID, e.tokens["mgr-b"], nil)
	if code != 403 || body["code"] != "FORBIDDEN" {
		t.Fatalf("mgr-b cross-org unbound read: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodPut, "/api/v1/sensors/"+org2ID, e.tokens["mgr-b"],
		map[string]any{"version": 1, "type": "TEMP"})
	if code != 403 || body["code"] != "FORBIDDEN" {
		t.Fatalf("mgr-b cross-org unbound write: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodDelete, "/api/v1/sensors/"+org2ID, e.tokens["mgr-b"], nil)
	if code != 403 || body["code"] != "FORBIDDEN" {
		t.Fatalf("mgr-b cross-org unbound delete: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/sensors?size=200", e.tokens["mgr-a"], nil)
	if code != 200 || body["total"].(float64) != 1 {
		t.Fatalf("mgr-a own list: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/sensors?size=200", e.tokens["mgr-b"], nil)
	if code != 200 || body["total"].(float64) != 0 {
		t.Fatalf("mgr-b cross-org list: %d %v", code, body)
	}
	code, _ = e.request(t, http.MethodDelete, "/api/v1/sensors/"+org2ID, e.tokens["mgr-a"], nil)
	if code != 204 {
		t.Fatalf("mgr-a own unbound delete: %d", code)
	}
}

// R-03: deploy/nginx.conf must not turn the edge into a forwarding-header
// trust boundary. It must overwrite both headers with $remote_addr.
func TestNginxEdgeDoesNotTrustForwardedHeaders(t *testing.T) {
	raw, err := os.ReadFile("../../../deploy/nginx.conf")
	if err != nil {
		t.Fatalf("read nginx.conf: %v", err)
	}
	// Only active directives count; comments may document the exact-CIDR rule.
	var active []string
	for _, line := range strings.Split(string(raw), "\n") {
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		if strings.TrimSpace(line) != "" {
			active = append(active, line)
		}
	}
	conf := strings.Join(active, "\n")
	for _, forbidden := range []string{"set_real_ip_from", "real_ip_header", "real_ip_recursive", "$http_x_forwarded_for"} {
		if strings.Contains(conf, forbidden) {
			t.Fatalf("nginx.conf must not trust client forwarding headers, found active directive %q", forbidden)
		}
	}
	for _, required := range []string{
		"proxy_set_header X-Forwarded-For $remote_addr;",
		"proxy_set_header X-Real-IP $remote_addr;",
	} {
		if !strings.Contains(conf, required) {
			t.Fatalf("nginx.conf missing edge overwrite: %q", required)
		}
	}
}

// R-03 runtime model: a client sends a forged XFF to the edge; the edge (like
// nginx without real_ip) overwrites it with the peer address. The backend trusts
// that proxy address, so the audit row must contain the real client IP rather
// than the forged value.
func TestForgedXFFThroughEdgeProxyKeepsRealAuditIP(t *testing.T) {
	e := newTestEnvWith(t, func(cfg *config.Config) {
		cfg.TrustedProxies = []string{"127.0.0.1/32"}
	})
	target, err := url.Parse(e.srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	edge := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		// nginx.conf: proxy_set_header X-Forwarded-For $remote_addr; and
		// X-Real-IP $remote_addr; — overwrite, never append.
		r.Header.Set("X-Forwarded-For", host)
		r.Header.Set("X-Real-IP", host)
		proxy.ServeHTTP(w, r)
	}))
	defer edge.Close()

	payload, _ := json.Marshal(map[string]any{"code": "R03-EQ", "name": "r03", "type": "PUMP", "orgId": "1"})
	req, err := http.NewRequest(http.MethodPost, edge.URL+"/api/v1/equipments", bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+e.tokens["admin"])
	req.Header.Set("X-Forwarded-For", "203.0.113.9")
	req.Header.Set("X-Real-IP", "203.0.113.8")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 201 {
		raw, _ := io.ReadAll(resp.Body)
		t.Fatalf("edge create status=%d body=%s", resp.StatusCode, raw)
	}

	code, body := e.request(t, http.MethodGet, "/api/v1/audits?action=EQUIPMENT_CREATE&size=1", e.tokens["admin"], nil)
	if code != 200 {
		t.Fatalf("audit: %d %v", code, body)
	}
	ip := body["items"].([]any)[0].(map[string]any)["ip"].(string)
	if ip != "127.0.0.1" {
		t.Fatalf("edge audit ip=%q, want real peer 127.0.0.1 (forged 203.0.113.9 must not leak)", ip)
	}
}

func TestAuditScopeForManagerBatch(t *testing.T) {
	e := newTestEnv(t)
	code, body := e.request(t, http.MethodPost, "/api/v1/equipments/batch", e.tokens["mgr-a"],
		map[string]any{"items": []map[string]any{{"code": "MB-1", "name": "mb", "type": "PUMP", "orgId": "2"}}})
	if code != 201 {
		t.Fatalf("manager batch: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/audits?action=EQUIPMENT_BATCH_CREATE", e.tokens["mgr-a"], nil)
	if code != 200 || body["total"].(float64) < 1 {
		t.Fatalf("manager own audit: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/audits?action=EQUIPMENT_BATCH_CREATE", e.tokens["mgr-b"], nil)
	if code != 200 || body["total"].(float64) != 0 {
		t.Fatalf("cross-org batch audit leaked: %d %v", code, body)
	}
}

func TestRedisOutageFailsClosed(t *testing.T) {
	e := newTestEnvWith(t, func(cfg *config.Config) {
		cfg.RedisMode = "redis"
		cfg.RedisAddr = "127.0.0.1:1"
		cfg.RedisPassword = "redis-password-for-test"
	})
	code, body := e.request(t, http.MethodGet, "/api/v1/equipments", e.tokens["admin"], nil)
	if code != 503 || body["code"] != "DEPENDENCY_UNAVAILABLE" {
		t.Fatalf("redis outage not fail-closed: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/health", "", nil)
	if code != 503 || body["status"] != "DOWN" {
		t.Fatalf("health lied about redis outage: %d %v", code, body)
	}
	components, _ := body["components"].(map[string]any)
	if components == nil || components["redis"] != "DOWN" {
		t.Fatalf("health must report redis=DOWN, got %v", body["components"])
	}
}
