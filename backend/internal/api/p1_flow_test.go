package api

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// TestP1AlarmFaultWorkOrderArchive covers C-04 and C-12 end to end against the
// real HTTP surface and the SQLite test fallback.
func TestP1AlarmFaultWorkOrderArchive(t *testing.T) {
	e := newTestEnv(t)
	f := setupP0B(t, e)
	e.api.svc.Cfg.P1WorkerEnabled = true
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go e.api.svc.StartP1Workers(ctx)

	base := time.Now().UTC()
	for i := 1; i <= 3; i++ {
		ts := base.Add(time.Duration(i) * time.Second).Format(time.RFC3339Nano)
		if code, body := e.devicePush(t, f, "p1-c04-"+string(rune('0'+i)), ts, 96, "GOOD"); code != 200 {
			t.Fatalf("push %d: %d %v", i, code, body)
		}
	}
	code, alarms := e.request(t, http.MethodGet, "/api/v1/alarms?deviceId="+f.eqID+"&level=STOP", e.tokens["admin"], nil)
	if code != 200 || alarms["total"].(float64) == 0 {
		t.Fatalf("STOP alarm: %d %v", code, alarms)
	}
	alarmID := alarms["items"].([]any)[0].(map[string]any)["id"].(string)

	var adviceID string
	for i := 0; i < 8; i++ {
		code, advices := e.request(t, http.MethodGet, "/api/v1/ai/advices?alarmId="+alarmID, e.tokens["admin"], nil)
		if code != 200 {
			t.Fatalf("advices: %d %v", code, advices)
		}
		items, _ := advices["items"].([]any)
		if len(items) > 0 {
			adviceID = items[0].(map[string]any)["id"].(string)
			break
		}
		time.Sleep(2 * time.Second)
	}
	if adviceID == "" {
		var tasks []map[string]any
		e.store.DB.Table("ai_advice_tasks").Find(&tasks)
		var adviceCount int64
		e.store.DB.Table("ai_advices").Count(&adviceCount)
		t.Fatalf("severe alarm did not produce advice tasks=%v adviceCount=%d", tasks, adviceCount)
	}
	code, advice := e.request(t, http.MethodGet, "/api/v1/ai/advices/"+adviceID, e.tokens["admin"], nil)
	if code != 200 {
		t.Fatalf("advice detail: %d %v", code, advice)
	}
	analysis := advice["analysis"].(string)
	actions, _ := advice["actions"].([]any)
	suggestions, _ := advice["suggestions"].([]any)
	if len([]rune(analysis)) > 300 || len(actions) == 0 || len(suggestions) == 0 {
		t.Fatalf("C-04 incomplete advice: %v", advice)
	}
	firstAction := actions[0].(map[string]any)
	for _, key := range []string{"action", "object", "frequency", "deadline"} {
		if firstAction[key] == "" || firstAction[key] == nil {
			t.Fatalf("C-04 action missing %s: %v", key, firstAction)
		}
	}
	if advice["status"] != "DEGRADED" || advice["degradedReason"] == "" {
		t.Fatalf("AI-less advice must be honestly degraded: %v", advice["status"])
	}

	// C-12: alarm -> fault -> workorder -> transitions -> close -> archive.
	code, fault := e.request(t, http.MethodPost, "/api/v1/alarms/"+alarmID+"/fault", e.tokens["admin"], map[string]any{})
	if code != 201 {
		t.Fatalf("alarm to fault: %d %v", code, fault)
	}
	faultID := fault["id"].(string)
	code, wo := e.request(t, http.MethodPost, "/api/v1/workorders", e.tokens["admin"],
		map[string]any{"faultId": faultID, "title": "C12检修", "priority": "HIGH"})
	if code != 201 {
		t.Fatalf("workorder create: %d %v", code, wo)
	}
	woID := wo["id"].(string)
	adminID := e.mustMe(t)
	// R5-3/N-15: the linked fault must be HANDLING before the work order may
	// start; the work order CLOSE then cascades the close and writes FAULT_CLOSE.
	code, curFault := e.request(t, http.MethodGet, "/api/v1/faults/"+faultID, e.tokens["admin"], nil)
	if code != 200 {
		t.Fatalf("get fault: %d %v", code, curFault)
	}
	code, curFault = e.request(t, http.MethodPut, "/api/v1/faults/"+faultID, e.tokens["admin"],
		map[string]any{"status": "HANDLING", "version": int(curFault["version"].(float64))})
	if code != 200 || curFault["status"] != "HANDLING" {
		t.Fatalf("fault to HANDLING: %d %v", code, curFault)
	}
	for _, action := range []string{"ASSIGN", "START", "COMPLETE", "CLOSE"} {
		code, cur := e.request(t, http.MethodGet, "/api/v1/workorders/"+woID, e.tokens["admin"], nil)
		if code != 200 {
			t.Fatalf("workorder get: %d %v", code, cur)
		}
		version := int(cur["version"].(float64))
		code, body := e.request(t, http.MethodPost, "/api/v1/workorders/"+woID+"/transitions", e.tokens["admin"],
			map[string]any{"action": action, "version": version, "assigneeId": adminID})
		if code != 200 {
			t.Fatalf("transition %s: %d %v", action, code, body)
		}
	}
	code, closed := e.request(t, http.MethodGet, "/api/v1/faults/"+faultID, e.tokens["admin"], nil)
	if code != 200 || closed["status"] != "CLOSED" {
		t.Fatalf("fault not closed: %d %v", code, closed)
	}
	eqID := closed["equipmentId"].(string)
	code, archive := e.request(t, http.MethodGet, "/api/v1/equipments/"+eqID+"/archive?eventTypes=FAULT,WORKORDER&page=1&size=50", e.tokens["admin"], nil)
	if code != 200 {
		t.Fatalf("archive: %d %v", code, archive)
	}
	types := map[string]bool{}
	for _, item := range archive["items"].([]any) {
		types[item.(map[string]any)["eventType"].(string)] = true
	}
	if !types["FAULT"] || !types["WORKORDER"] {
		t.Fatalf("archive missing events: %v", types)
	}
	code, audits := e.request(t, http.MethodGet, "/api/v1/audits?action=FAULT_CLOSE&targetId="+faultID+"&size=5", e.tokens["admin"], nil)
	if code != 200 || audits["total"].(float64) < 1 {
		t.Fatalf("workorder close did not write FAULT_CLOSE audit: %d %v", code, audits)
	}
}

func (e *testEnv) mustMe(t *testing.T) string {
	t.Helper()
	code, me := e.request(t, http.MethodGet, "/api/v1/auth/me", e.tokens["admin"], nil)
	if code != 200 {
		t.Fatalf("me: %d", code)
	}
	return me["user"].(map[string]any)["id"].(string)
}
