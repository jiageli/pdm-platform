package api

import (
	"encoding/json"
	"net/http"
	"testing"
)

func (e *testEnv) userID(t *testing.T, token string) string {
	t.Helper()
	code, me := e.request(t, http.MethodGet, "/api/v1/auth/me", token, nil)
	if code != 200 {
		t.Fatalf("me: %d %v", code, me)
	}
	return me["user"].(map[string]any)["id"].(string)
}

// TestP1CrossOrgWritesAreForbidden locks the P0 finding: every mutation must
// validate org scope under the row lock before writing, so a cross-org caller
// receives 403 and the target row/health/archive/audit are untouched.
func TestP1CrossOrgWritesAreForbidden(t *testing.T) {
	e := newTestEnv(t)
	eqB := e.mustCreateEquipment(t, "SCOPE-B-EQ", "3")

	code, fault := e.request(t, http.MethodPost, "/api/v1/faults", e.tokens["admin"],
		map[string]any{"equipmentId": eqB, "faultCode": "SCOPE-B-F", "faultName": "华南故障"})
	if code != 201 {
		t.Fatalf("create fault: %d %v", code, fault)
	}
	faultID := fault["id"].(string)
	code, hazard := e.request(t, http.MethodPost, "/api/v1/hazards", e.tokens["admin"],
		map[string]any{"equipmentId": eqB, "title": "华南隐患", "sourceType": "MANUAL", "sourceId": "SCOPE-B-H-SRC"})
	if code != 201 {
		t.Fatalf("create hazard: %d %v", code, hazard)
	}
	hazardID := hazard["id"].(string)
	code, wo := e.request(t, http.MethodPost, "/api/v1/workorders", e.tokens["admin"],
		map[string]any{"equipmentId": eqB, "title": "华南工单"})
	if code != 201 {
		t.Fatalf("create workorder: %d %v", code, wo)
	}
	woID := wo["id"].(string)
	mgrA := e.userID(t, e.tokens["mgr-a"])

	counts := func() [3]int64 {
		var audits, events, changes int64
		e.store.DB.Table("audit_logs").Count(&audits)
		e.store.DB.Table("equipment_events").Count(&events)
		e.store.DB.Table("health_changes").Count(&changes)
		return [3]int64{audits, events, changes}
	}
	before := counts()

	cases := []struct {
		name   string
		method string
		path   string
		body   any
	}{
		{"fault-update", http.MethodPut, "/api/v1/faults/" + faultID, map[string]any{"status": "CONFIRMED", "version": 1}},
		{"fault-close", http.MethodPost, "/api/v1/faults/" + faultID + "/close", map[string]any{"version": 1, "closeNote": "hijack"}},
		{"hazard-update", http.MethodPut, "/api/v1/hazards/" + hazardID, map[string]any{"status": "HANDLING", "version": 1}},
		{"hazard-close", http.MethodPost, "/api/v1/hazards/" + hazardID + "/close", map[string]any{"version": 1, "closeNote": "hijack"}},
		{"workorder-update", http.MethodPut, "/api/v1/workorders/" + woID, map[string]any{"title": "hijack", "version": 1}},
		{"workorder-assign", http.MethodPost, "/api/v1/workorders/" + woID + "/transitions", map[string]any{"action": "ASSIGN", "version": 1, "assigneeId": mgrA}},
	}
	for _, tc := range cases {
		code, body := e.request(t, tc.method, tc.path, e.tokens["mgr-a"], tc.body)
		if code != 403 || body["code"] != "FORBIDDEN" {
			t.Fatalf("%s: want 403 FORBIDDEN, got %d %v", tc.name, code, body)
		}
	}

	// No row, health snapshot, archive event or audit row may change.
	code, f := e.request(t, http.MethodGet, "/api/v1/faults/"+faultID, e.tokens["admin"], nil)
	if code != 200 || f["status"] != "RECORDED" || int(f["version"].(float64)) != 1 {
		t.Fatalf("fault changed by cross-org write: %d %v", code, f)
	}
	code, h := e.request(t, http.MethodGet, "/api/v1/hazards/"+hazardID, e.tokens["admin"], nil)
	if code != 200 || h["status"] != "OPEN" || int(h["version"].(float64)) != 1 {
		t.Fatalf("hazard changed by cross-org write: %d %v", code, h)
	}
	code, w := e.request(t, http.MethodGet, "/api/v1/workorders/"+woID, e.tokens["admin"], nil)
	if code != 200 || w["status"] != "PENDING" || int(w["version"].(float64)) != 1 || w["assigneeId"] != nil {
		t.Fatalf("workorder changed by cross-org write: %d %v", code, w)
	}
	if after := counts(); after != before {
		t.Fatalf("cross-org write produced side effects: before=%v after=%v", before, after)
	}
}

// TestP1MaintainerCannotSelfAssign covers P1-1: ASSIGN requires
// workorder:write; MAINTAINER can only START/COMPLETE/CLOSE its own order.
func TestP1MaintainerCannotSelfAssign(t *testing.T) {
	e := newTestEnv(t)
	eq := e.mustCreateEquipment(t, "MAINT-SELF-EQ", "2")
	maint := e.login(t, "maint")
	maintID := e.userID(t, maint)

	code, wo := e.request(t, http.MethodPost, "/api/v1/workorders", e.tokens["admin"],
		map[string]any{"equipmentId": eq, "title": "自派测试"})
	if code != 201 {
		t.Fatalf("create workorder: %d %v", code, wo)
	}
	woID := wo["id"].(string)
	code, body := e.request(t, http.MethodPost, "/api/v1/workorders/"+woID+"/transitions", maint,
		map[string]any{"action": "ASSIGN", "version": 1, "assigneeId": maintID})
	if code != 403 || body["code"] != "FORBIDDEN" {
		t.Fatalf("MAINTAINER ASSIGN must be 403, got %d %v", code, body)
	}
	code, cur := e.request(t, http.MethodGet, "/api/v1/workorders/"+woID, e.tokens["admin"], nil)
	if code != 200 || cur["status"] != "PENDING" || int(cur["version"].(float64)) != 1 || cur["assigneeId"] != nil {
		t.Fatalf("self-assign changed workorder: %d %v", code, cur)
	}

	// ADMIN dispatch remains allowed, after which MAINTAINER may process it.
	code, assigned := e.request(t, http.MethodPost, "/api/v1/workorders/"+woID+"/transitions", e.tokens["admin"],
		map[string]any{"action": "ASSIGN", "version": 1, "assigneeId": maintID})
	if code != 200 || assigned["status"] != "ASSIGNED" {
		t.Fatalf("admin assign: %d %v", code, assigned)
	}
	for _, action := range []string{"START", "COMPLETE", "CLOSE"} {
		code, cur = e.request(t, http.MethodGet, "/api/v1/workorders/"+woID, e.tokens["admin"], nil)
		if code != 200 {
			t.Fatalf("get workorder: %d %v", code, cur)
		}
		body := map[string]any{"action": action, "version": int(cur["version"].(float64))}
		code, body = e.request(t, http.MethodPost, "/api/v1/workorders/"+woID+"/transitions", maint, body)
		if code != 200 {
			t.Fatalf("MAINTAINER %s own order: %d %v", action, code, body)
		}
	}
	code, done := e.request(t, http.MethodGet, "/api/v1/workorders/"+woID, e.tokens["admin"], nil)
	if code != 200 || done["status"] != "CLOSED" {
		t.Fatalf("workorder not closed: %d %v", code, done)
	}

	// MAINTAINER must not START an order assigned to somebody else.
	adminID := e.userID(t, e.tokens["admin"])
	code, other := e.request(t, http.MethodPost, "/api/v1/workorders", e.tokens["admin"],
		map[string]any{"equipmentId": eq, "title": "他人工单", "assigneeId": adminID})
	if code != 201 {
		t.Fatalf("create other workorder: %d %v", code, other)
	}
	otherID := other["id"].(string)
	code, body = e.request(t, http.MethodPost, "/api/v1/workorders/"+otherID+"/transitions", maint,
		map[string]any{"action": "START", "version": 1})
	if code != 403 || body["code"] != "FORBIDDEN" {
		t.Fatalf("MAINTAINER START other's order must be 403, got %d %v", code, body)
	}
}

// TestP1HazardFaultIdempotencyCrossOrgNoLeak covers P1-4: a guessed sourceId
// from another org must not return that org's record.
func TestP1HazardFaultIdempotencyCrossOrgNoLeak(t *testing.T) {
	e := newTestEnv(t)
	eqB := e.mustCreateEquipment(t, "IDEM-B-EQ", "3")
	eqA := e.mustCreateEquipment(t, "IDEM-A-EQ", "2")

	code, hb := e.request(t, http.MethodPost, "/api/v1/hazards", e.tokens["admin"],
		map[string]any{"equipmentId": eqB, "title": "ORG-B-HAZARD-SECRET", "sourceType": "MANUAL", "sourceId": "SRC-CROSS-HAZARD"})
	if code != 201 {
		t.Fatalf("org B hazard: %d %v", code, hb)
	}
	code, body := e.request(t, http.MethodPost, "/api/v1/hazards", e.tokens["operator"],
		map[string]any{"equipmentId": eqA, "title": "org A hazard", "sourceType": "MANUAL", "sourceId": "SRC-CROSS-HAZARD"})
	if code != 409 || body["code"] != "DUPLICATED" {
		t.Fatalf("cross-org hazard source: want 409 DUPLICATED, got %d %v", code, body)
	}
	for _, leak := range []string{"ORG-B-HAZARD-SECRET"} {
		if contains(toString(body), leak) {
			t.Fatalf("cross-org hazard response leaked %q: %v", leak, body)
		}
	}
	if _, ok := body["equipmentId"]; ok {
		t.Fatalf("cross-org hazard response contains equipmentId: %v", body)
	}

	code, fb := e.request(t, http.MethodPost, "/api/v1/faults", e.tokens["admin"],
		map[string]any{"equipmentId": eqB, "faultCode": "ORG-B-FAULT-SECRET", "faultName": "ORG-B-FAULT-SECRET", "clientRequestId": "REQ-CROSS-FAULT"})
	if code != 201 {
		t.Fatalf("org B fault: %d %v", code, fb)
	}
	code, body = e.request(t, http.MethodPost, "/api/v1/faults", e.tokens["operator"],
		map[string]any{"equipmentId": eqA, "faultCode": "orgA", "faultName": "orgA", "clientRequestId": "REQ-CROSS-FAULT"})
	if code != 409 && code != 403 {
		t.Fatalf("cross-org fault source: want 409/403, got %d %v", code, body)
	}
	if code == 409 && body["code"] != "DUPLICATED" {
		t.Fatalf("cross-org fault source code: %d %v", code, body)
	}
	for _, leak := range []string{"ORG-B-FAULT-SECRET"} {
		if contains(toString(body), leak) {
			t.Fatalf("cross-org fault response leaked %q: %v", leak, body)
		}
	}
	if _, ok := body["equipmentId"]; ok {
		t.Fatalf("cross-org fault response contains equipmentId: %v", body)
	}

	var hazards, faults int64
	e.store.DB.Table("hazards").Where("source_id = ? AND org_id = ?", "SRC-CROSS-HAZARD", 3).Count(&hazards)
	e.store.DB.Table("fault_events").Where("source_id = ? AND org_id = ?", "REQ-CROSS-FAULT", 3).Count(&faults)
	if hazards != 1 || faults != 1 {
		t.Fatalf("cross-org conflict created/changed rows: hazards=%d faults=%d", hazards, faults)
	}
}

func toString(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
