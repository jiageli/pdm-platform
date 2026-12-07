package api

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

func (e *testEnv) seedHealthChange(t *testing.T, key string, orgID, equipmentID model.ID, scoreBefore, scoreAfter, delta int, at time.Time) {
	t.Helper()
	row := model.HealthChange{
		EquipmentID: equipmentID, OrgID: orgID, Delta: delta,
		ScoreBefore: scoreBefore, ScoreAfter: scoreAfter,
		ReasonType: "TREND_TEST", ReasonID: key, DedupKey: key, CreatedAt: at,
	}
	if err := e.store.DB.Create(&row).Error; err != nil {
		t.Fatalf("seed health change %s: %v", key, err)
	}
}

func trendPoints(t *testing.T, body map[string]any) []any {
	t.Helper()
	points, ok := body["points"].([]any)
	if !ok {
		t.Fatalf("points is not an array: %v", body["points"])
	}
	return points
}

func trendSummary(t *testing.T, body map[string]any) map[string]any {
	t.Helper()
	summary, ok := body["summary"].(map[string]any)
	if !ok {
		t.Fatalf("summary missing: %v", body)
	}
	return summary
}

// TestHealthTrendAggregationAndScope locks U-05: the endpoint is read-only,
// org-scoped, returns 24 one-hour points once the ledger covers the window
// start, forward-fills empty buckets and reconciles summary with the ledger.
func TestHealthTrendAggregationAndScope(t *testing.T) {
	e := newTestEnv(t)
	now := time.Now().UTC()
	windowStart := now.Truncate(time.Hour).Add(-23 * time.Hour)
	e.seedHealthChange(t, "TREND-001", 2, 101, 100, 90, -10, windowStart.Add(2*time.Minute))
	e.seedHealthChange(t, "TREND-002", 2, 102, 90, 70, -20, windowStart.Add(5*time.Hour+5*time.Minute))
	e.seedHealthChange(t, "TREND-003", 2, 101, 70, 80, 10, windowStart.Add(10*time.Hour))
	e.seedHealthChange(t, "TREND-004", 3, 103, 90, 60, -30, windowStart.Add(10*time.Hour))

	var before int64
	if err := e.store.DB.Model(&model.HealthChange{}).Count(&before).Error; err != nil {
		t.Fatal(err)
	}

	code, body := e.request(t, http.MethodGet, "/api/v1/health/trend?range=24h", e.tokens["admin"], nil)
	if code != http.StatusOK {
		t.Fatalf("health/trend admin: %d %v", code, body)
	}
	if body["range"] != "24h" || body["bucket"] != "1h" || body["hasData"] != true {
		t.Fatalf("unexpected envelope: %v", body)
	}
	if body["generatedAt"] == "" || body["generatedAt"] == nil {
		t.Fatalf("generatedAt missing: %v", body)
	}
	points := trendPoints(t, body)
	if len(points) != 24 {
		t.Fatalf("24h trend must return 24 points, got %d", len(points))
	}
	if got := points[0].(map[string]any)["ts"]; got != windowStart.Format(time.RFC3339) {
		t.Fatalf("first point ts=%v want %s", got, windowStart.Format(time.RFC3339))
	}
	if got := points[0].(map[string]any)["score"].(float64); got != 90 {
		t.Fatalf("first score=%v want 90", got)
	}
	if got := points[5].(map[string]any)["score"].(float64); got != 70 {
		t.Fatalf("bucket 5 score=%v want 70", got)
	}
	// Bucket 10 has two admin-visible rows (80 and 60) => AVG 70.
	if got := points[10].(map[string]any)["score"].(float64); got != 70 {
		t.Fatalf("bucket 10 score=%v want 70", got)
	}
	if got := points[10].(map[string]any)["samples"].(float64); got != 2 {
		t.Fatalf("bucket 10 samples=%v want 2", got)
	}
	// Empty buckets after the last sample are forward-filled with samples=0.
	if got := points[23].(map[string]any)["score"].(float64); got != 70 {
		t.Fatalf("forward-filled last score=%v want 70", got)
	}
	if got := points[23].(map[string]any)["samples"].(float64); got != 0 {
		t.Fatalf("forward-filled samples=%v want 0", got)
	}
	var sampleSum int64
	for _, raw := range points {
		sampleSum += int64(raw.(map[string]any)["samples"].(float64))
	}
	summary := trendSummary(t, body)
	if summary["sampleCount"].(float64) != float64(before) || sampleSum != before {
		t.Fatalf("sampleCount=%v sampleSum=%d ledger=%d", summary["sampleCount"], sampleSum, before)
	}
	if summary["minScore"].(float64) != 60 || summary["maxScore"].(float64) != 90 {
		t.Fatalf("summary min/max=%v/%v", summary["minScore"], summary["maxScore"])
	}
	if summary["avgScore"].(float64) != 75 {
		t.Fatalf("summary avg=%v want 75", summary["avgScore"])
	}
	if summary["equipmentCount"].(float64) != 3 {
		t.Fatalf("summary equipmentCount=%v want 3", summary["equipmentCount"])
	}
	if summary["change"].(float64) != -20 {
		t.Fatalf("summary change=%v want -20", summary["change"])
	}

	// VIEWER is restricted to its own organization (org 2), so the org 3 row
	// must not leak into points or summary.
	code, viewerBody := e.request(t, http.MethodGet, "/api/v1/health/trend?range=24h", e.tokens["viewer"], nil)
	if code != http.StatusOK {
		t.Fatalf("health/trend viewer: %d %v", code, viewerBody)
	}
	viewerSummary := trendSummary(t, viewerBody)
	if viewerSummary["sampleCount"].(float64) != 3 || viewerSummary["equipmentCount"].(float64) != 2 ||
		viewerSummary["minScore"].(float64) != 70 || viewerSummary["avgScore"].(float64) != 80 {
		t.Fatalf("viewer scope leaked: %v", viewerSummary)
	}
	if got := trendPoints(t, viewerBody)[10].(map[string]any)["score"].(float64); got != 80 {
		t.Fatalf("viewer bucket 10 score=%v want 80", got)
	}

	code, _ = e.request(t, http.MethodGet, "/api/v1/health/trend?range=24h", "", nil)
	if code != http.StatusUnauthorized {
		t.Fatalf("anonymous trend status=%d want 401", code)
	}
	code, invalid := e.request(t, http.MethodGet, "/api/v1/health/trend?range=30d", e.tokens["admin"], nil)
	if code != http.StatusBadRequest || invalid["code"] != model.CodeValidationFailed {
		t.Fatalf("invalid range: %d %v", code, invalid)
	}
	var after int64
	if err := e.store.DB.Model(&model.HealthChange{}).Count(&after).Error; err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("read-only trend changed ledger rows: before=%d after=%d", before, after)
	}
}

// TestHealthTrendEmptyRangeAndDependencyFailure covers honest empty responses
// (no fake line) and the 503 mapping when the ledger is unavailable.
func TestHealthTrendEmptyRangeAndDependencyFailure(t *testing.T) {
	e := newTestEnv(t)
	cases := map[string]string{"": "1h", "6h": "30m", "24h": "1h", "7d": "6h"}
	for rng, bucket := range cases {
		path := "/api/v1/health/trend"
		if rng != "" {
			path += "?range=" + rng
		}
		code, body := e.request(t, http.MethodGet, path, e.tokens["admin"], nil)
		if code != http.StatusOK {
			t.Fatalf("empty %q: %d %v", rng, code, body)
		}
		if body["hasData"] != false || body["bucket"] != bucket {
			t.Fatalf("empty %q envelope: %v", rng, body)
		}
		if points := trendPoints(t, body); len(points) != 0 {
			t.Fatalf("empty %q must not fabricate points: %v", rng, points)
		}
		if body["summary"] != nil {
			t.Fatalf("empty %q must omit summary: %v", rng, body["summary"])
		}
	}

	if err := e.store.DB.Exec("DROP TABLE health_changes").Error; err != nil {
		t.Fatalf("drop ledger: %v", err)
	}
	code, body := e.request(t, http.MethodGet, "/api/v1/health/trend?range=24h", e.tokens["admin"], nil)
	if code != http.StatusServiceUnavailable || body["code"] != model.CodeDependencyUnavailable {
		t.Fatalf("ledger outage: %d %v", code, body)
	}
	if body["requestId"] == "" || body["message"] == "" {
		t.Fatalf("503 must keep the unified error body: %v", body)
	}
}

// TestHealthTrendRangeBucketShape verifies the frozen range/bucket matrix and
// the <=168 point cap without depending on wall-clock bucket boundaries.
func TestHealthTrendRangeBucketShape(t *testing.T) {
	e := newTestEnv(t)
	longest := "/api/v1/health/trend?range=7d"
	code, body := e.request(t, http.MethodGet, longest, e.tokens["admin"], nil)
	if code != http.StatusOK {
		t.Fatalf("7d: %d %v", code, body)
	}
	if body["bucket"] != "6h" {
		t.Fatalf("7d bucket=%v want 6h", body["bucket"])
	}
	if points := trendPoints(t, body); len(points) > 168 {
		t.Fatalf("7d returned %d points, contract cap is 168", len(points))
	}
	if fmt.Sprint(body["range"]) != "7d" {
		t.Fatalf("range echo=%v", body["range"])
	}
}
