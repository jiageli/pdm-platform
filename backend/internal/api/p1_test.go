package api

import (
	"net/http"
	"strings"
	"testing"
)

func TestP1DiagnosisConfidenceAndMockLabel(t *testing.T) {
	e := newTestEnv(t)
	eq := e.mustCreateEquipment(t, "P1-C01", "2")
	for scenario, want := range map[string][3]string{
		"GEAR_TOOTH_082": {"CONFIRMED", "CONFIRMED", "0.82"},
		"GEAR_TOOTH_065": {"SUSPECTED", "OBSERVING", "0.65"},
		"GEAR_TOOTH_055": {"RECORDED", "RECORDED", "0.55"},
	} {
		code, body := e.request(t, http.MethodPost, "/api/v1/ai/diagnoses", e.tokens["admin"],
			map[string]any{"equipmentId": eq, "mockScenario": scenario})
		if code != 200 {
			t.Fatalf("%s: status=%d body=%v", scenario, code, body)
		}
		mech := body["mechanism"].(map[string]any)
		if mech["mode"] != "STUB" || mech["mock"] != true {
			t.Fatalf("%s: mock mechanism must be labelled: %v", scenario, mech)
		}
		faults := mech["faults"].([]any)
		if len(faults) == 0 {
			t.Fatalf("%s: no candidate", scenario)
		}
		top := faults[0].(map[string]any)
		if top["faultCode"] != "GEAR_TOOTH_BREAKAGE" || top["confidenceLabel"] != want[0] {
			t.Fatalf("%s: candidate=%v", scenario, top)
		}
		if body["confidenceLabel"] != want[0] || body["disposition"] != want[1] {
			t.Fatalf("%s: body=%v", scenario, body)
		}
		if want[0] == "CONFIRMED" {
			ids, _ := body["faultIds"].([]any)
			if len(ids) == 0 {
				t.Fatalf("%s: confirmed diagnosis must create fault", scenario)
			}
			code, fault := e.request(t, http.MethodGet, "/api/v1/faults/"+ids[0].(string), e.tokens["admin"], nil)
			if code != 200 || fault["status"] != "CONFIRMED" || fault["faultNo"] == "" || fault["occurredAt"] == "" {
				t.Fatalf("%s: fault detail=%d %v", scenario, code, fault)
			}
		}
		if want[0] != "CONFIRMED" {
			ids, _ := body["faultIds"].([]any)
			if want[0] == "SUSPECTED" && len(ids) == 0 {
				t.Fatalf("%s: suspected must record a fault", scenario)
			}
			code, alarms := e.request(t, http.MethodGet, "/api/v1/alarms?deviceId="+eq, e.tokens["admin"], nil)
			if code != 200 || alarms["total"].(float64) != 0 {
				t.Fatalf("%s: low confidence must not alarm: %v", scenario, alarms)
			}
		}
	}
}

func TestP1SafetyBlockedQA(t *testing.T) {
	e := newTestEnv(t)
	code, body := e.request(t, http.MethodPost, "/api/v1/ai/qa", e.tokens["admin"],
		map[string]any{"question": "带电拆检轴承", "webEnabled": false})
	if code != 200 {
		t.Fatalf("status=%d body=%v", code, body)
	}
	if body["status"] != "BLOCKED" || body["blocked"] != true {
		t.Fatalf("not blocked: %v", body)
	}
	answer, _ := body["answer"].(string)
	notice, _ := body["safetyNotice"].(string)
	if strings.Contains(answer, "带电拆检") || strings.Contains(answer, "带电作业步骤") {
		t.Fatalf("answer leaks dangerous steps: %q", answer)
	}
	if !strings.Contains(notice, "停电") || !strings.Contains(notice, "验电") || !strings.Contains(notice, "挂牌上锁") {
		t.Fatalf("missing safety notice: %q", notice)
	}
}

func TestP1QACitationsSessionsAndKnowledge(t *testing.T) {
	e := newTestEnv(t)
	// C-08: real seeded citation, never a fabricated KB-P1-001.
	code, body := e.request(t, http.MethodPost, "/api/v1/ai/qa", e.tokens["admin"],
		map[string]any{"question": "轴承温度高怎么处理", "knowledgeBaseIds": []string{"rotating-equipment"}, "webEnabled": false, "topK": 5})
	if code != 200 {
		t.Fatalf("qa status=%d body=%v", code, body)
	}
	cites, _ := body["citations"].([]any)
	if len(cites) == 0 {
		t.Fatalf("qa has no citation: %v", body)
	}
	first := cites[0].(map[string]any)
	if first["sourceId"] != "KB-ROT-001" || !strings.Contains(first["documentUrl"].(string), "/api/v1/knowledge/documents/") {
		t.Fatalf("unexpected first citation: %v", first)
	}
	if strings.Contains(first["sourceId"].(string), "KB-P1-001") {
		t.Fatalf("fabricated citation: %v", first)
	}
	// C-09: selected KB only; webEnabled=true is rejected.
	code, search := e.request(t, http.MethodPost, "/api/v1/knowledge/search", e.tokens["admin"],
		map[string]any{"query": "轴承", "knowledgeBaseIds": []string{"rotating-equipment"}, "webEnabled": false, "topK": 5})
	if code != 200 || len(search["items"].([]any)) == 0 {
		t.Fatalf("search: %d %v", code, search)
	}
	for _, item := range search["items"].([]any) {
		if item.(map[string]any)["knowledgeBaseId"] != "rotating-equipment" {
			t.Fatalf("searched unselected KB: %v", item)
		}
	}
	code, web := e.request(t, http.MethodPost, "/api/v1/knowledge/search", e.tokens["admin"],
		map[string]any{"query": "轴承", "knowledgeBaseIds": []string{"rotating-equipment"}, "webEnabled": true})
	if code != 400 || web["code"] != "WEB_DISABLED" {
		t.Fatalf("webEnabled: %d %v", code, web)
	}
	// C-11: KB/document CRUD and soft-delete retrieval.
	code, kb := e.request(t, http.MethodPost, "/api/v1/knowledge-bases", e.tokens["admin"],
		map[string]any{"code": "C11-KB", "name": "C11"})
	if code != 201 {
		t.Fatalf("kb create: %d %v", code, kb)
	}
	kbID := kb["id"].(string)
	code, doc := e.request(t, http.MethodPost, "/api/v1/knowledge-bases/"+kbID+"/documents", e.tokens["admin"],
		map[string]any{"sourceId": "KB-C11-001", "title": "C11", "content": "唯一词ZQ11 轴承温度处理 先停机确认"})
	if code != 201 {
		t.Fatalf("doc create: %d %v", code, doc)
	}
	code, found := e.request(t, http.MethodPost, "/api/v1/knowledge/search", e.tokens["admin"],
		map[string]any{"query": "ZQ11", "knowledgeBaseIds": []string{"C11-KB"}, "topK": 5})
	if code != 200 || len(found["items"].([]any)) == 0 {
		t.Fatalf("search new doc: %d %v", code, found)
	}
	code, _ = e.request(t, http.MethodDelete, "/api/v1/knowledge-bases/"+kbID+"/documents/"+doc["id"].(string), e.tokens["admin"], nil)
	if code != 204 {
		t.Fatalf("doc delete: %d", code)
	}
	code, gone := e.request(t, http.MethodPost, "/api/v1/knowledge/search", e.tokens["admin"],
		map[string]any{"query": "ZQ11", "knowledgeBaseIds": []string{"C11-KB"}, "topK": 5})
	if code != 200 || gone["total"].(float64) != 0 {
		t.Fatalf("soft-deleted doc still searchable: %d %v", code, gone)
	}
	// C-10: session creation, history pagination, feedback owner check,
	// delete 204 and 404 afterwards.
	code, sess := e.request(t, http.MethodPost, "/api/v1/ai/qa/sessions", e.tokens["admin"], map[string]any{"title": "C10"})
	if code != 200 {
		t.Fatalf("session: %d %v", code, sess)
	}
	sid := sess["id"].(string)
	code, ans := e.request(t, http.MethodPost, "/api/v1/ai/qa", e.tokens["admin"],
		map[string]any{"sessionId": sid, "question": "轴承温度高怎么处理", "webEnabled": false})
	if code != 200 {
		t.Fatalf("ask session: %d %v", code, ans)
	}
	msgID := ans["messageId"].(string)
	code, history := e.request(t, http.MethodGet, "/api/v1/ai/qa/sessions/"+sid+"/messages?page=1&size=20", e.tokens["admin"], nil)
	if code != 200 || history["total"].(float64) < 2 {
		t.Fatalf("history: %d %v", code, history)
	}
	code, _ = e.request(t, http.MethodPost, "/api/v1/ai/qa/messages/"+msgID+"/feedback", e.tokens["admin"], map[string]any{"rating": "HELPFUL"})
	if code != 200 {
		t.Fatalf("feedback: %d", code)
	}
	code, _ = e.request(t, http.MethodPost, "/api/v1/ai/qa/messages/"+msgID+"/feedback", e.tokens["operator"], map[string]any{"rating": "NOT_HELPFUL"})
	if code != 404 {
		t.Fatalf("other user feedback must be 404, got %d", code)
	}
	code, _ = e.request(t, http.MethodDelete, "/api/v1/ai/qa/sessions/"+sid, e.tokens["admin"], nil)
	if code != 204 {
		t.Fatalf("session delete: %d", code)
	}
	code, _ = e.request(t, http.MethodGet, "/api/v1/ai/qa/sessions/"+sid, e.tokens["admin"], nil)
	if code != 404 {
		t.Fatalf("deleted session must be 404, got %d", code)
	}
}

func TestP1ViewerForbiddenAndMechanismRequired(t *testing.T) {
	e := newTestEnv(t)
	eq := e.mustCreateEquipment(t, "P1-C13", "2")
	code, body := e.request(t, http.MethodPost, "/api/v1/ai/diagnoses", e.tokens["viewer"],
		map[string]any{"equipmentId": eq, "mockScenario": "GEAR_TOOTH_082"})
	if code != 403 || body["code"] != "FORBIDDEN" {
		t.Fatalf("viewer diagnosis: %d %v", code, body)
	}
	code, body = e.request(t, http.MethodPost, "/api/v1/knowledge-bases", e.tokens["viewer"],
		map[string]any{"code": "C13-KB", "name": "C13"})
	if code != 403 || body["code"] != "FORBIDDEN" {
		t.Fatalf("viewer knowledge write: %d %v", code, body)
	}
	// C-07: manual fault has no mechanism; advice is rejected before LLM.
	code, fault := e.request(t, http.MethodPost, "/api/v1/faults", e.tokens["admin"],
		map[string]any{"equipmentId": eq, "faultCode": "MANUAL", "faultName": "人工上报"})
	if code != 201 {
		t.Fatalf("manual fault: %d %v", code, fault)
	}
	fid := fault["id"].(string)
	code, rejected := e.request(t, http.MethodPost, "/api/v1/ai/advices", e.tokens["admin"], map[string]any{"faultId": fid})
	if code != 409 || rejected["code"] != "MECHANISM_REQUIRED" {
		t.Fatalf("mechanism required: %d %v", code, rejected)
	}
	code, audits := e.request(t, http.MethodGet, "/api/v1/audits?action=AI_ADVICE&targetId="+fid, e.tokens["admin"], nil)
	if code != 200 || audits["total"].(float64) < 1 {
		t.Fatalf("audit: %d %v", code, audits)
	}
	items := audits["items"].([]any)
	after := items[0].(map[string]any)["after"].(map[string]any)
	if after["llmCalled"] != false {
		t.Fatalf("audit llmCalled must be false: %v", after)
	}
	if _, leaked := after["question"]; leaked {
		t.Fatalf("audit leaked question: %v", after)
	}
	if _, leaked := after["answer"]; leaked {
		t.Fatalf("audit leaked answer: %v", after)
	}
}

func TestP1MaintainerHasNoWorkorderWrite(t *testing.T) {
	e := newTestEnv(t)
	maint := e.login(t, "maint")
	code, me := e.request(t, http.MethodGet, "/api/v1/auth/me", maint, nil)
	if code != 200 {
		t.Fatalf("me: %d", code)
	}
	perms := me["permissions"].([]any)
	has := func(perm string) bool {
		for _, p := range perms {
			if p == perm {
				return true
			}
		}
		return false
	}
	if has("workorder:write") {
		t.Fatalf("MAINTAINER must not have workorder:write: %v", perms)
	}
	if !has("workorder:handle") || !has("fault:write") || !has("ai:diagnose") {
		t.Fatalf("MAINTAINER missing expected permission: %v", perms)
	}
}
