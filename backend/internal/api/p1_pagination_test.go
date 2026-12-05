package api

import (
	"net/http"
	"testing"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

// TestP1MessagePaginationKeepsNewest pins the review #8 contract: page=1 is
// the newest N messages, rendered chronologically, and page=2 is older.
func TestP1MessagePaginationKeepsNewest(t *testing.T) {
	e := newTestEnv(t)
	adminID := e.mustMe(t)
	uid, err := model.ParseID(adminID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	sess := model.QaSession{OrgID: 1, UserID: uid, Title: "page", Status: "ACTIVE", CreatedAt: now, UpdatedAt: now}
	if err := e.store.DB.Create(&sess).Error; err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 25; i++ {
		msg := model.QaMessage{
			SessionID: sess.ID, OrgID: 1, UserID: uid,
			Role: model.QaRoleAssistant, Content: "message-" + string(rune('A'+i-1)),
			Citations: model.CitationList{}, CreatedAt: now.Add(time.Duration(i) * time.Second),
		}
		if err := e.store.DB.Create(&msg).Error; err != nil {
			t.Fatal(err)
		}
	}
	code, page1 := e.request(t, http.MethodGet, "/api/v1/ai/qa/sessions/"+sess.ID.String()+"/messages?page=1&size=20", e.tokens["admin"], nil)
	if code != 200 {
		t.Fatalf("page1: %d %v", code, page1)
	}
	items1 := page1["items"].([]any)
	if len(items1) != 20 || page1["total"].(float64) != 25 {
		t.Fatalf("page1 size/total: %v", page1)
	}
	if items1[0].(map[string]any)["content"] != "message-F" {
		t.Fatalf("page1 must start at the newest-20 boundary (F), got %v", items1[0])
	}
	if items1[19].(map[string]any)["content"] != "message-Y" {
		t.Fatalf("page1 must keep the newest message (Y), got %v", items1[19])
	}
	code, page2 := e.request(t, http.MethodGet, "/api/v1/ai/qa/sessions/"+sess.ID.String()+"/messages?page=2&size=20", e.tokens["admin"], nil)
	if code != 200 {
		t.Fatalf("page2: %d %v", code, page2)
	}
	items2 := page2["items"].([]any)
	if len(items2) != 5 || items2[0].(map[string]any)["content"] != "message-A" || items2[4].(map[string]any)["content"] != "message-E" {
		t.Fatalf("page2 must be the older 5: %v", items2)
	}
}
