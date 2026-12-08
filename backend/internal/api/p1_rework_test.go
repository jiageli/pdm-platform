package api

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// TestP1CloseRequiresHandling covers R3-2/N-09/N-10: RECORDED faults and OPEN
// hazards cannot jump straight to CLOSED, and a rejected close must not write
// health, archive or audit rows.
func TestP1CloseRequiresHandling(t *testing.T) {
	e := newTestEnv(t)
	eq := e.mustCreateEquipment(t, "CLOSE-STATE-EQ", "2")
	code, fault := e.request(t, http.MethodPost, "/api/v1/faults", e.tokens["admin"],
		map[string]any{"equipmentId": eq, "faultCode": "CLOSE-STATE-F", "faultName": "状态机故障"})
	if code != 201 {
		t.Fatalf("fault create: %d %v", code, fault)
	}
	faultID := fault["id"].(string)
	code, hazard := e.request(t, http.MethodPost, "/api/v1/hazards", e.tokens["admin"],
		map[string]any{"equipmentId": eq, "title": "状态机隐患", "severity": "MEDIUM"})
	if code != 201 {
		t.Fatalf("hazard create: %d %v", code, hazard)
	}
	hazardID := hazard["id"].(string)

	var audits, events, changes int64
	e.store.DB.Table("audit_logs").Count(&audits)
	e.store.DB.Table("equipment_events").Count(&events)
	e.store.DB.Table("health_changes").Count(&changes)

	code, body := e.request(t, http.MethodPost, "/api/v1/faults/"+faultID+"/close", e.tokens["admin"],
		map[string]any{"version": 1, "closeNote": "skip handling"})
	if code != 409 || body["code"] != "INVALID_TRANSITION" {
		t.Fatalf("RECORDED close must be 409 INVALID_TRANSITION: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodPost, "/api/v1/hazards/"+hazardID+"/close", e.tokens["admin"],
		map[string]any{"version": 1, "closeNote": "skip handling"})
	if code != 409 || body["code"] != "INVALID_TRANSITION" {
		t.Fatalf("OPEN hazard close must be 409 INVALID_TRANSITION: %d %v", code, body)
	}

	var audits2, events2, changes2 int64
	e.store.DB.Table("audit_logs").Count(&audits2)
	e.store.DB.Table("equipment_events").Count(&events2)
	e.store.DB.Table("health_changes").Count(&changes2)
	if audits2 != audits || events2 != events || changes2 != changes {
		t.Fatalf("illegal close produced side effects: audit %d->%d event %d->%d change %d->%d",
			audits, audits2, events, events2, changes, changes2)
	}
	code, f := e.request(t, http.MethodGet, "/api/v1/faults/"+faultID, e.tokens["admin"], nil)
	if code != 200 || f["status"] != "RECORDED" || int(f["version"].(float64)) != 1 {
		t.Fatalf("fault changed by illegal close: %d %v", code, f)
	}
	code, h := e.request(t, http.MethodGet, "/api/v1/hazards/"+hazardID, e.tokens["admin"], nil)
	if code != 200 || h["status"] != "OPEN" || int(h["version"].(float64)) != 1 {
		t.Fatalf("hazard changed by illegal close: %d %v", code, h)
	}

	// Legal path: RECORDED -> CONFIRMED -> HANDLING -> CLOSED.
	for i, status := range []string{"CONFIRMED", "HANDLING"} {
		code, body = e.request(t, http.MethodPut, "/api/v1/faults/"+faultID, e.tokens["admin"],
			map[string]any{"version": i + 1, "status": status})
		if code != 200 {
			t.Fatalf("fault transition %s: %d %v", status, code, body)
		}
	}
	code, closedF := e.request(t, http.MethodPost, "/api/v1/faults/"+faultID+"/close", e.tokens["admin"],
		map[string]any{"version": 3, "closeNote": "handled"})
	if code != 200 || closedF["status"] != "CLOSED" {
		t.Fatalf("fault close from HANDLING: %d %v", code, closedF)
	}
	code, body = e.request(t, http.MethodPut, "/api/v1/hazards/"+hazardID, e.tokens["admin"],
		map[string]any{"version": 1, "status": "HANDLING"})
	if code != 200 {
		t.Fatalf("hazard HANDLING: %d %v", code, body)
	}
	code, closedH := e.request(t, http.MethodPost, "/api/v1/hazards/"+hazardID+"/close", e.tokens["admin"],
		map[string]any{"version": 2, "closeNote": "handled"})
	if code != 200 || closedH["status"] != "CLOSED" {
		t.Fatalf("hazard close from HANDLING: %d %v", code, closedH)
	}
	var closeAudit struct {
		BeforeJSON string `gorm:"column:before_json"`
	}
	if err := e.store.DB.Table("audit_logs").Where("action = ? AND target_id = ?", "FAULT_CLOSE", faultID).Order("id desc").First(&closeAudit).Error; err != nil {
		t.Fatalf("fault close audit missing: %v", err)
	}
	if !contains(closeAudit.BeforeJSON, `"status":"HANDLING"`) {
		t.Fatalf("close audit must record the real from-status: %s", closeAudit.BeforeJSON)
	}
}

// TestP1FaultChainDedupsAndRestoresOnce covers S2b: two faults with the same
// equipment/fault-code/day share one deduction key, so the second fault adds no
// score change and closing it cannot over-restore. The chain is restored once.
func TestP1FaultChainDedupsAndRestoresOnce(t *testing.T) {
	e := newTestEnv(t)
	eq := e.mustCreateEquipment(t, "CHAIN-DEDUP-EQ", "2")
	createFault := func() string {
		code, fault := e.request(t, http.MethodPost, "/api/v1/faults", e.tokens["admin"],
			map[string]any{"equipmentId": eq, "faultCode": "CHAIN-F", "faultName": "同链故障"})
		if code != 201 {
			t.Fatalf("fault create: %d %v", code, fault)
		}
		return fault["id"].(string)
	}
	firstID := createFault()
	secondID := createFault()

	code, snap := e.request(t, http.MethodGet, "/api/v1/equipments/"+eq+"/health", e.tokens["admin"], nil)
	if code != 200 || snap["score"].(float64) != 70 {
		t.Fatalf("same-chain second fault deducted twice: %d %v", code, snap)
	}
	var changes int64
	if err := e.store.DB.Table("health_changes").Where("equipment_id = ?", eq).Count(&changes).Error; err != nil {
		t.Fatal(err)
	}
	if changes != 1 {
		t.Fatalf("health_changes rows=%d want 1 (one deduction per chain/day)", changes)
	}

	closeFault := func(id string) {
		for i, status := range []string{"CONFIRMED", "HANDLING"} {
			code, body := e.request(t, http.MethodPut, "/api/v1/faults/"+id, e.tokens["admin"],
				map[string]any{"version": i + 1, "status": status})
			if code != 200 {
				t.Fatalf("fault %s transition %s: %d %v", id, status, code, body)
			}
		}
		code, body := e.request(t, http.MethodPost, "/api/v1/faults/"+id+"/close", e.tokens["admin"],
			map[string]any{"version": 3, "closeNote": "处理完成"})
		if code != 200 || body["status"] != "CLOSED" {
			t.Fatalf("fault %s close: %d %v", id, code, body)
		}
	}
	closeFault(firstID)
	code, snap = e.request(t, http.MethodGet, "/api/v1/equipments/"+eq+"/health", e.tokens["admin"], nil)
	if code != 200 || snap["score"].(float64) != 100 {
		t.Fatalf("chain restore did not return to 100: %d %v", code, snap)
	}
	closeFault(secondID)
	code, snap = e.request(t, http.MethodGet, "/api/v1/equipments/"+eq+"/health", e.tokens["admin"], nil)
	if code != 200 || snap["score"].(float64) != 100 {
		t.Fatalf("second close over-restored beyond 100: %d %v", code, snap)
	}
	if err := e.store.DB.Table("health_changes").Where("equipment_id = ?", eq).Count(&changes).Error; err != nil {
		t.Fatal(err)
	}
	if changes != 2 {
		t.Fatalf("health_changes rows=%d want 2 (one deduct + one restore)", changes)
	}
}

// TestP1HealthLedgerMergesAlarmAndFault covers R3-3/N-11: an alarm deduction
// from P0-B and a P1 fault deduction both appear, and sum to the score.
func TestP1HealthLedgerMergesAlarmAndFault(t *testing.T) {
	e := newTestEnv(t)
	f := setupP0B(t, e)
	base := time.Now().UTC()
	for i := 1; i <= 3; i++ {
		ts := base.Add(time.Duration(i) * time.Second).Format(time.RFC3339Nano)
		if code, body := e.devicePush(t, f, "ledger-"+string(rune('0'+i)), ts, 96, "GOOD"); code != 200 {
			t.Fatalf("push %d: %d %v", i, code, body)
		}
	}
	code, alarms := e.request(t, http.MethodGet, "/api/v1/alarms?deviceId="+f.eqID, e.tokens["admin"], nil)
	if code != 200 || alarms["total"].(float64) == 0 {
		t.Fatalf("alarm not created: %d %v", code, alarms)
	}
	code, fault := e.request(t, http.MethodPost, "/api/v1/faults", e.tokens["admin"],
		map[string]any{"equipmentId": f.eqID, "faultCode": "LEDGER-F", "faultName": "台账故障"})
	if code != 201 {
		t.Fatalf("fault create: %d %v", code, fault)
	}
	code, snap := e.request(t, http.MethodGet, "/api/v1/equipments/"+f.eqID+"/health", e.tokens["admin"], nil)
	if code != 200 {
		t.Fatalf("health snapshot: %d %v", code, snap)
	}
	if snap["score"].(float64) != 50 || snap["deductionTotal"].(float64) != -50 || snap["scoreReconciled"] != true {
		t.Fatalf("health score/ledger not reconciled: %v", snap)
	}
	items := snap["deductions"].([]any)
	sum := 0.0
	types := map[string]bool{}
	for _, raw := range items {
		d := raw.(map[string]any)
		sum += d["delta"].(float64)
		types[d["sourceType"].(string)] = true
		if d["kind"] != "DEDUCT" && d["kind"] != "RESTORE" {
			t.Fatalf("ledger row missing kind: %v", d)
		}
		if d["sourceId"] == "" {
			t.Fatalf("ledger row missing sourceId: %v", d)
		}
	}
	if sum != -50 || !types["ALARM"] || !types["FAULT"] {
		t.Fatalf("ledger rows do not cover ALARM+FAULT: sum=%v types=%v rows=%v", sum, types, items)
	}
	code, report := e.request(t, http.MethodGet, "/api/v1/equipments/"+f.eqID+"/health-report?windowDays=30", e.tokens["admin"], nil)
	if code != 200 || report["deductionTotal"].(float64) != -50 || report["scoreReconciled"] != true {
		t.Fatalf("health report ledger: %d %v", code, report)
	}
}

// TestP1AdviceCrossOrgForbiddenNoAudit covers R3-4/N-12: scope is checked
// before the mechanism decision, so a cross-org manual fault is 403 and does
// not create an audit row or leak the target title.
func TestP1AdviceCrossOrgForbiddenNoAudit(t *testing.T) {
	e := newTestEnv(t)
	eqB := e.mustCreateEquipment(t, "ADVICE-ORG-B-EQ", "3")
	code, fault := e.request(t, http.MethodPost, "/api/v1/faults", e.tokens["admin"],
		map[string]any{"equipmentId": eqB, "faultCode": "ORG-B-ADVICE-SECRET", "faultName": "ORG-B-ADVICE-SECRET"})
	if code != 201 {
		t.Fatalf("fault create: %d %v", code, fault)
	}
	fid := fault["id"].(string)
	auditCount := func() int64 {
		var n int64
		e.store.DB.Table("audit_logs").Where("target_id = ?", fid).Count(&n)
		return n
	}
	before := auditCount()
	code, body := e.request(t, http.MethodPost, "/api/v1/ai/advices", e.tokens["mgr-a"], map[string]any{"faultId": fid})
	if code != 403 || body["code"] != "FORBIDDEN" {
		t.Fatalf("cross-org advice must be 403 FORBIDDEN: %d %v", code, body)
	}
	if after := auditCount(); after != before {
		t.Fatalf("cross-org advice wrote audit rows: %d->%d", before, after)
	}
	if contains(toString(body), "ORG-B-ADVICE-SECRET") {
		t.Fatalf("cross-org advice leaked fault title: %v", body)
	}
}

// TestP1AuditTargetTypeDictionary covers R3-6/N-13: P1 target types are
// accepted instead of returning 400.
func TestP1AuditTargetTypeDictionary(t *testing.T) {
	e := newTestEnv(t)
	eq := e.mustCreateEquipment(t, "AUDIT-TYPE-EQ", "2")
	code, fault := e.request(t, http.MethodPost, "/api/v1/faults", e.tokens["admin"],
		map[string]any{"equipmentId": eq, "faultCode": "AUDIT-TYPE-F", "faultName": "审计类型"})
	if code != 201 {
		t.Fatalf("fault create: %d %v", code, fault)
	}
	for _, tt := range []string{"fault", "hazard", "workorder", "ai_diagnosis", "ai_advice", "qa_message", "knowledge_base", "alarm"} {
		code, body := e.request(t, http.MethodGet, "/api/v1/audits?targetType="+tt+"&size=5", e.tokens["admin"], nil)
		if code != 200 {
			t.Fatalf("targetType=%s rejected: %d %v", tt, code, body)
		}
	}
	code, body := e.request(t, http.MethodGet, "/api/v1/audits?targetType=not_a_type", e.tokens["admin"], nil)
	if code != 400 || body["code"] != "VALIDATION_FAILED" {
		t.Fatalf("unknown targetType must remain 400: %d %v", code, body)
	}
}

// TestP1RegenerateKeepsKnowledgeBaseSelection covers R3-8: regenerating a
// message reuses the original user message's KB codes instead of searching
// every visible KB.
func TestP1RegenerateKeepsKnowledgeBaseSelection(t *testing.T) {
	e := newTestEnv(t)
	createKB := func(code, source, content string) {
		codeStatus, kb := e.request(t, http.MethodPost, "/api/v1/knowledge-bases", e.tokens["admin"],
			map[string]any{"code": code, "name": code})
		if codeStatus != 201 {
			t.Fatalf("kb %s: %d %v", code, codeStatus, kb)
		}
		codeStatus, doc := e.request(t, http.MethodPost, "/api/v1/knowledge-bases/"+kb["id"].(string)+"/documents", e.tokens["admin"],
			map[string]any{"sourceId": source, "title": source, "content": content})
		if codeStatus != 201 {
			t.Fatalf("doc %s: %d %v", source, codeStatus, doc)
		}
	}
	createKB("REGEN-A-KB", "KB-REGEN-A", "轴承温度高处理规程 A库：先停机确认润滑与振动。")
	createKB("REGEN-B-KB", "KB-REGEN-B", "轴承温度高处理规程 B库：仅作外部参考。")
	code, ans := e.request(t, http.MethodPost, "/api/v1/ai/qa", e.tokens["admin"], map[string]any{
		"question": "轴承温度高处理", "knowledgeBaseIds": []string{"REGEN-A-KB"}, "webEnabled": false, "topK": 5,
	})
	if code != 200 {
		t.Fatalf("ask: %d %v", code, ans)
	}
	cites := ans["citations"].([]any)
	if len(cites) == 0 || cites[0].(map[string]any)["knowledgeBaseId"] != "REGEN-A-KB" {
		t.Fatalf("first ask did not use selected KB: %v", ans)
	}
	msgID := ans["messageId"].(string)
	code, regen := e.request(t, http.MethodPost, "/api/v1/ai/qa/messages/"+msgID+"/regenerate", e.tokens["admin"], nil)
	if code != 200 {
		t.Fatalf("regenerate: %d %v", code, regen)
	}
	regenCites := regen["citations"].([]any)
	if len(regenCites) == 0 {
		t.Fatalf("regenerate returned no citation: %v", regen)
	}
	for _, raw := range regenCites {
		if kb := raw.(map[string]any)["knowledgeBaseId"]; kb != "REGEN-A-KB" {
			t.Fatalf("regenerate used unselected KB %v: %v", kb, regen)
		}
	}
}

// TestP1PurgeExpiredQaMessagesByCursor covers R3-8: only messages of sessions
// soft-deleted beyond the 180-day retention are removed, in bounded batches.
func TestP1PurgeExpiredQaMessagesByCursor(t *testing.T) {
	e := newTestEnv(t)
	makeSession := func(title string) (string, string) {
		code, sess := e.request(t, http.MethodPost, "/api/v1/ai/qa/sessions", e.tokens["admin"], map[string]any{"title": title})
		if code != 200 {
			t.Fatalf("session: %d %v", code, sess)
		}
		sid := sess["id"].(string)
		code, ans := e.request(t, http.MethodPost, "/api/v1/ai/qa", e.tokens["admin"],
			map[string]any{"sessionId": sid, "question": "轴承温度高怎么处理", "webEnabled": false})
		if code != 200 {
			t.Fatalf("ask: %d %v", code, ans)
		}
		return sid, ans["messageId"].(string)
	}
	old1, _ := makeSession("old-1")
	old2, _ := makeSession("old-2")
	keep, keepMsg := makeSession("keep")
	old := time.Now().UTC().AddDate(0, 0, -(180 + 2))
	if err := e.store.DB.Table("qa_sessions").Where("id IN ?", []string{old1, old2}).Update("deleted_at", old).Error; err != nil {
		t.Fatalf("age sessions: %v", err)
	}
	n, err := e.api.svc.PurgeExpiredQaMessages(context.Background(), time.Now().UTC())
	if err != nil {
		t.Fatalf("purge: %v", err)
	}
	if n != 4 {
		t.Fatalf("purge removed %d messages, want 4", n)
	}
	var oldCount, keepCount int64
	e.store.DB.Table("qa_messages").Where("session_id IN ?", []string{old1, old2}).Count(&oldCount)
	e.store.DB.Table("qa_messages").Where("session_id = ?", keep).Count(&keepCount)
	if oldCount != 0 || keepCount != 2 {
		t.Fatalf("purge scope wrong: old=%d keep=%d", oldCount, keepCount)
	}
	var stillThere int64
	e.store.DB.Table("qa_messages").Where("id = ?", keepMsg).Count(&stillThere)
	if stillThere != 1 {
		t.Fatalf("active session message was purged")
	}
}
