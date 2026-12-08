package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

type p0bFixture struct {
	eqID, eq2ID, pointID, param, token string
}

func setupP0B(t *testing.T, e *testEnv) p0bFixture {
	t.Helper()
	eqID := e.mustCreateEquipment(t, "B-EQ", "2")
	eq2ID := e.mustCreateEquipment(t, "B-EQ2", "2")
	_, p := e.request(t, http.MethodPost, "/api/v1/parameters", e.tokens["admin"],
		map[string]any{"paramCode": "B_VIB", "name": "振动", "unit": "mm/s", "valueType": "FLOAT", "rangeMin": 0, "rangeMax": 200})
	if p["paramCode"] != "B_VIB" {
		t.Fatalf("create param: %v", p)
	}
	code, sn := e.request(t, http.MethodPost, "/api/v1/sensors", e.tokens["admin"],
		map[string]any{"sensorSn": "B-SN", "type": "VIBRATION", "equipmentId": eqID, "paramCodes": []string{"B_VIB"}})
	if code != 201 {
		t.Fatalf("create sensor: %d %v", code, sn)
	}
	code, pt := e.request(t, http.MethodPost, "/api/v1/points", e.tokens["admin"],
		map[string]any{"equipmentId": eqID, "pointCode": "B-PT", "name": "B-PT", "sensorId": sn["id"], "paramCode": "B_VIB", "speedHz": 30})
	if code != 201 {
		t.Fatalf("create point: %d %v", code, pt)
	}
	pointID := pt["id"].(string)
	levels := []map[string]any{
		{"level": "WARNING", "direction": "HIGH", "op": "GT", "value": 70, "durationPoints": 3},
		{"level": "ALARM", "direction": "HIGH", "op": "GT", "value": 80, "durationPoints": 3},
		{"level": "CRITICAL", "direction": "HIGH", "op": "GT", "value": 90, "durationPoints": 3},
		{"level": "STOP", "direction": "HIGH", "op": "GT", "value": 95, "durationPoints": 3},
	}
	code, body := e.request(t, http.MethodPut, "/api/v1/points/"+pointID+"/thresholds", e.tokens["admin"],
		map[string]any{"version": 1, "levels": levels})
	if code != 200 {
		t.Fatalf("thresholds: %d %v", code, body)
	}
	code, tok := e.request(t, http.MethodPost, "/api/v1/equipments/"+eqID+"/tokens", e.tokens["admin"],
		map[string]any{"name": "test-agent", "ttlDays": 1})
	if code != 201 {
		t.Fatalf("create token: %d %v", code, tok)
	}
	return p0bFixture{eqID: eqID, eq2ID: eq2ID, pointID: pointID, param: "B_VIB", token: tok["token"].(string)}
}

func (e *testEnv) devicePush(t *testing.T, f p0bFixture, batchID, ts string, value float64, quality string) (int, map[string]any) {
	t.Helper()
	pt := map[string]any{"pointId": f.pointID, "ts": ts, "value": value}
	if quality != "" {
		pt["quality"] = quality
	}
	return e.requestWithHeaders(t, http.MethodPost, "/api/v1/telemetry/points", "", map[string]any{
		"batchId": batchID, "mode": "REALTIME", "deviceId": f.eqID, "points": []any{pt},
	}, map[string]string{"X-Device-Token": f.token})
}

func (e *testEnv) alarmPage(t *testing.T, f p0bFixture, query string) map[string]any {
	t.Helper()
	code, body := e.request(t, http.MethodGet, "/api/v1/alarms?deviceId="+f.eqID+query, e.tokens["admin"], nil)
	if code != 200 {
		t.Fatalf("alarm list %s: %d %v", query, code, body)
	}
	return body
}

// TestP0BIngestIdempotencyOutOfOrderAndAuth covers B-01, B-02, B-10, B-14, D-01.
func TestP0BIngestIdempotencyOutOfOrderAndAuth(t *testing.T) {
	e := newTestEnv(t)
	f := setupP0B(t, e)
	now := time.Now().UTC()
	ts := now.Format(time.RFC3339Nano)
	code, body := e.requestWithHeaders(t, http.MethodPost, "/api/v1/telemetry/points", "", map[string]any{
		"batchId": "b01-batch-0001", "mode": "REALTIME", "deviceId": f.eqID,
		"points": []any{
			map[string]any{"pointId": f.pointID, "ts": ts, "value": 1, "quality": "GOOD"},
			map[string]any{"pointId": f.pointID, "ts": ts, "value": 1, "quality": "GOOD"},
			map[string]any{"pointId": f.pointID, "ts": ts, "value": 1, "quality": "GOOD"},
		},
	}, map[string]string{"X-Device-Token": f.token})
	if code != 200 || body["accepted"].(float64) != 1 || body["rejected"].(float64) != 2 || body["duplicates"].(float64) != 2 {
		t.Fatalf("B-01: %d %v", code, body)
	}
	var raw int64
	if err := e.store.DB.Model(&model.TelemetryRaw{}).Where("point_id = ? AND ts = ?", f.pointID, now.Truncate(time.Millisecond)).Count(&raw).Error; err != nil || raw != 1 {
		t.Fatalf("B-01 raw count=%d err=%v", raw, err)
	}

	// B-02: new value then a point 10 s earlier; latest stays 7 and an
	// OUT_OF_ORDER quality event is recorded.
	newTS := time.Now().UTC().Add(time.Second)
	if code, body = e.devicePush(t, f, "b02-new-0001", newTS.Format(time.RFC3339Nano), 7, "GOOD"); code != 200 {
		t.Fatalf("B-02 new: %d %v", code, body)
	}
	oldTS := newTS.Add(-10 * time.Second)
	if code, body = e.devicePush(t, f, "b02-old-0001", oldTS.Format(time.RFC3339Nano), 3, "GOOD"); code != 200 ||
		body["accepted"].(float64) != 1 || body["outOfOrder"].(float64) != 1 {
		t.Fatalf("B-02 old: %d %v", code, body)
	}
	code, latest := e.request(t, http.MethodGet, "/api/v1/telemetry/latest?deviceId="+f.eqID+"&pointId="+f.pointID, e.tokens["admin"], nil)
	if code != 200 {
		t.Fatalf("latest: %d %v", code, latest)
	}
	items := latest["items"].([]any)
	if len(items) == 0 || items[0].(map[string]any)["value"].(float64) != 7 {
		t.Fatalf("B-02 latest=%v", latest)
	}
	code, q := e.request(t, http.MethodGet, "/api/v1/telemetry/quality?type=OUT_OF_ORDER", e.tokens["admin"], nil)
	if code != 200 || q["total"].(float64) < 1 {
		t.Fatalf("B-02 quality: %d %v", code, q)
	}

	// B-10: identical batch replay is idempotent and does not add raw rows.
	replayTS := time.Now().UTC().Add(2 * time.Second)
	payload := map[string]any{"batchId": "b10-batch-0001", "mode": "REALTIME", "deviceId": f.eqID,
		"points": []any{map[string]any{"pointId": f.pointID, "ts": replayTS.Format(time.RFC3339Nano), "value": 1, "quality": "GOOD"}}}
	code, first := e.requestWithHeaders(t, http.MethodPost, "/api/v1/telemetry/points", "", payload, map[string]string{"X-Device-Token": f.token})
	if code != 200 {
		t.Fatalf("B-10 first: %d %v", code, first)
	}
	var before, after int64
	_ = e.store.DB.Model(&model.TelemetryRaw{}).Where("point_id = ?", f.pointID).Count(&before).Error
	code, second := e.requestWithHeaders(t, http.MethodPost, "/api/v1/telemetry/points", "", payload, map[string]string{"X-Device-Token": f.token})
	_ = e.store.DB.Model(&model.TelemetryRaw{}).Where("point_id = ?", f.pointID).Count(&after).Error
	if code != 200 || second["idempotent"] != true || before != after {
		t.Fatalf("B-10 replay: %d %v before=%d after=%d", code, second, before, after)
	}

	// B-14: device token cannot read, and cannot write another device.
	code, _ = e.requestWithHeaders(t, http.MethodGet, "/api/v1/alarms", "Bearer "+f.token, nil, nil)
	if code != 401 {
		t.Fatalf("B-14 bearer device token read status=%d", code)
	}
	code, _ = e.requestWithHeaders(t, http.MethodGet, "/api/v1/alarms", "", nil, map[string]string{"X-Device-Token": f.token})
	if code != 401 {
		t.Fatalf("B-14 device header read status=%d", code)
	}
	code, body = e.requestWithHeaders(t, http.MethodPost, "/api/v1/telemetry/points", "", map[string]any{
		"batchId": "b14-other-0001", "mode": "REALTIME", "deviceId": f.eq2ID,
		"points": []any{map[string]any{"pointId": f.pointID, "ts": time.Now().UTC().Format(time.RFC3339Nano), "value": 1}},
	}, map[string]string{"X-Device-Token": f.token})
	if code != 403 || body["code"] != "DEVICE_SCOPE" {
		t.Fatalf("B-14 scope: %d %v", code, body)
	}

	// D-01: bad quality and out-of-range are rejected with reasons.
	d1 := time.Now().UTC().Add(3 * time.Second)
	d2 := d1.Add(time.Second)
	code, body = e.requestWithHeaders(t, http.MethodPost, "/api/v1/telemetry/points", "", map[string]any{
		"batchId": "dq-bad-0001", "mode": "REALTIME", "deviceId": f.eqID,
		"points": []any{
			map[string]any{"pointId": f.pointID, "ts": d1.Format(time.RFC3339Nano), "value": 1, "quality": "BAD"},
			map[string]any{"pointId": f.pointID, "ts": d2.Format(time.RFC3339Nano), "value": 300, "quality": "GOOD"},
		},
	}, map[string]string{"X-Device-Token": f.token})
	rawReasons, _ := body["rejections"].([]any)
	joined := fmt.Sprint(rawReasons)
	if code != 200 || body["accepted"].(float64) != 0 || body["rejected"].(float64) != 2 ||
		!contains(joined, "BAD_QUALITY") || !contains(joined, "OUT_OF_RANGE") {
		t.Fatalf("D-01: %d %v", code, body)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || (len(s) > 0 && indexOf(s, sub) >= 0))
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// TestP0BAlarmLifecycleHealthAndOffline covers B-03, B-05..B-09, B-13, D-02, D-03, D-05.
func TestP0BAlarmLifecycleHealthAndOffline(t *testing.T) {
	e := newTestEnv(t)
	f := setupP0B(t, e)
	base := time.Now().UTC().Add(10 * time.Second)
	seq := 0
	push := func(v float64) {
		seq++
		ts := base.Add(time.Duration(seq) * time.Second)
		code, body := e.devicePush(t, f, fmt.Sprintf("alarm-%04d-01", seq), ts.Format(time.RFC3339Nano), v, "GOOD")
		if code != 200 || body["accepted"].(float64) != 1 {
			t.Fatalf("push %d: %d %v", seq, code, body)
		}
	}

	// B-05: only two consecutive points.
	push(85)
	push(85)
	if page := e.alarmPage(t, f, "&type=THRESHOLD"); page["total"].(float64) != 0 {
		t.Fatalf("B-05 unexpected alarm: %v", page)
	}
	push(1)

	// B-06: three consecutive points create exactly one ALARM.
	push(85)
	push(85)
	push(85)
	page := e.alarmPage(t, f, "&type=THRESHOLD")
	if page["total"].(float64) != 1 {
		t.Fatalf("B-06 total: %v", page)
	}
	alarm := page["items"].([]any)[0].(map[string]any)
	if alarm["level"] != "ALARM" {
		t.Fatalf("B-06 level: %v", alarm)
	}

	// B-07: 50 same-key occurrences collapse into one row and one deduction.
	for i := 0; i < 50; i++ {
		push(85)
	}
	page = e.alarmPage(t, f, "&type=THRESHOLD")
	if page["total"].(float64) != 1 || page["items"].([]any)[0].(map[string]any)["occurrenceCount"].(float64) < 50 {
		t.Fatalf("B-07: %v", page)
	}
	code, mon := e.request(t, http.MethodGet, "/api/v1/monitor/devices/"+f.eqID, e.tokens["admin"], nil)
	if code != 200 || mon["healthScore"].(float64) != 90 {
		t.Fatalf("B-07 health: %d %v", code, mon)
	}

	// B-08: escalation to CRITICAL creates a new alarm row but the health chain
	// tops up only the level difference (-5), never the full -15 again (S2b).
	push(92)
	push(92)
	push(92)
	crit := e.alarmPage(t, f, "&type=THRESHOLD&level=CRITICAL")
	if crit["total"].(float64) != 1 {
		t.Fatalf("B-08 critical: %v", crit)
	}
	code, changes := e.request(t, http.MethodGet, "/api/v1/alarms/changes?since=0", e.tokens["admin"], nil)
	if code != 200 || !containsChanges(changes, "CRITICAL") {
		t.Fatalf("B-08 changes: %d %v", code, changes)
	}
	code, mon = e.request(t, http.MethodGet, "/api/v1/monitor/devices/"+f.eqID, e.tokens["admin"], nil)
	if code != 200 || mon["healthScore"].(float64) != 85 {
		t.Fatalf("B-08 health: %d %v", code, mon)
	}

	// B-09: handling restores exactly the CRITICAL deduction once.
	alarmID := crit["items"].([]any)[0].(map[string]any)["id"].(string)
	maint := e.login(t, "maint")
	code, handled := e.request(t, http.MethodPost, "/api/v1/alarms/"+alarmID+"/handle", maint, map[string]any{"note": "已处理"})
	if code != 200 || handled["status"] != "HANDLED" || handled["scoreRestored"].(float64) != 15 {
		t.Fatalf("B-09 first: %d %v", code, handled)
	}
	code, handledAgain := e.request(t, http.MethodPost, "/api/v1/alarms/"+alarmID+"/handle", maint, map[string]any{"note": "重复"})
	if code != 200 || handledAgain["idempotent"] != true {
		t.Fatalf("B-09 repeat: %d %v", code, handledAgain)
	}
	code, mon = e.request(t, http.MethodGet, "/api/v1/monitor/devices/"+f.eqID, e.tokens["admin"], nil)
	if code != 200 || mon["healthScore"].(float64) != 100 {
		t.Fatalf("B-09 health: %d %v", code, mon)
	}

	// D-02: a completed 10 s window with no data records WINDOW_SKIPPED_MISSING.
	jobNow := base.Add(200 * time.Second).Truncate(10 * time.Second)
	if err := e.api.svc.Ingest.RunQualityWindows(context.Background(), jobNow); err != nil {
		t.Fatal(err)
	}
	code, q := e.request(t, http.MethodGet, "/api/v1/telemetry/quality?type=WINDOW_SKIPPED_MISSING", e.tokens["admin"], nil)
	if code != 200 || q["total"].(float64) < 1 {
		t.Fatalf("D-02: %d %v", code, q)
	}

	// D-03: 20 flat points produce FLAT_VALUES without a new threshold alarm.
	before := e.alarmPage(t, f, "&type=THRESHOLD")["total"].(float64)
	flatBase := time.Now().UTC().Add(200 * time.Second)
	for i := 0; i < 20; i++ {
		ts := flatBase.Add(time.Duration(i) * time.Second)
		code, body := e.devicePush(t, f, fmt.Sprintf("dq-flat-%02d-01", i), ts.Format(time.RFC3339Nano), 50, "GOOD")
		if code != 200 || body["accepted"].(float64) != 1 {
			t.Fatalf("D-03 push: %d %v", code, body)
		}
	}
	if err := e.api.svc.Ingest.RunQualityWindows(context.Background(), flatBase.Add(10*time.Second)); err != nil {
		t.Fatal(err)
	}
	code, q = e.request(t, http.MethodGet, "/api/v1/telemetry/quality?type=FLAT_VALUES", e.tokens["admin"], nil)
	if code != 200 || q["total"].(float64) < 1 {
		t.Fatalf("D-03 quality: %d %v", code, q)
	}
	if after := e.alarmPage(t, f, "&type=THRESHOLD")["total"].(float64); after != before {
		t.Fatalf("D-03 threshold count changed %v -> %v", before, after)
	}

	// D-05: heartbeat is accepted, carries traceId and does not reset offline.
	code, hb := e.requestWithHeaders(t, http.MethodPost, "/api/v1/telemetry/heartbeat", "", map[string]any{
		"deviceId": f.eqID, "agentVersion": "accept", "buffered": 0, "sentAt": time.Now().UTC().Format(time.RFC3339Nano),
	}, map[string]string{"X-Device-Token": f.token})
	if code != 200 || hb["accepted"] != true || hb["offline"] != false || hb["traceId"] == "" {
		t.Fatalf("D-05: %d %v", code, hb)
	}

	// B-03: force last_seen past 60 s, run the offline sweep, then verify the
	// device and all its points are greyed out with lastSeenAt retained.
	past := time.Now().UTC().Add(-61 * time.Second)
	if err := e.store.DB.Model(&model.TelemetryLatest{}).Where("equipment_id = ?", f.eqID).
		Update("last_seen_at", past).Error; err != nil {
		t.Fatal(err)
	}
	if err := e.api.svc.Ingest.RunOfflineCheck(context.Background(), time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	off := e.alarmPage(t, f, "&type=OFFLINE")
	if off["total"].(float64) != 1 {
		t.Fatalf("B-03 offline alarms: %v", off)
	}
	code, mon = e.request(t, http.MethodGet, "/api/v1/monitor/devices/"+f.eqID, e.tokens["admin"], nil)
	if code != 200 || mon["online"] != false || mon["lastSeenAt"] == nil {
		t.Fatalf("B-03 monitor: %d %v", code, mon)
	}
	for _, raw := range mon["points"].([]any) {
		if raw.(map[string]any)["online"] != false {
			t.Fatalf("B-03 point not greyed: %v", raw)
		}
	}

	// B-13: monitor page contains alarmFlag=true and a non-null updatedAt.
	code, devices := e.request(t, http.MethodGet, "/api/v1/monitor/devices?page=1&size=200", e.tokens["admin"], nil)
	if code != 200 {
		t.Fatalf("B-13 list: %d %v", code, devices)
	}
	found := false
	for _, raw := range devices["items"].([]any) {
		item := raw.(map[string]any)
		if item["id"] == f.eqID {
			found = item["updatedAt"] != nil && item["alarmFlag"] == true
		}
	}
	if !found {
		t.Fatalf("B-13 device missing/flag wrong: %v", devices)
	}
}

func containsChanges(page map[string]any, level string) bool {
	items, _ := page["items"].([]any)
	for _, raw := range items {
		if raw.(map[string]any)["level"] == level {
			return true
		}
	}
	return false
}

// TestP0BAlarmChangesOrgScope covers P1-3: the organization filter is applied
// in SQL JOINs, so a manager never receives another org's change events.
func TestP0BAlarmChangesOrgScope(t *testing.T) {
	e := newTestEnv(t)
	f := setupP0B(t, e)
	org3Eq := e.mustCreateEquipment(t, "B-EQ-ORG3", "3")
	now := time.Now().UTC()
	alarm := model.Alarm{
		DedupKey:    "org3-dedup-key-0000000000000000000000000000000000000000000000000",
		EquipmentID: model.ID(parseTestID(t, org3Eq)), ParamCode: "OFFLINE", AlarmType: model.AlarmTypeOffline,
		Level: model.LevelAlarm, Status: model.AlarmStatusOpen, FirstTS: now, LastTS: now,
		OccurrenceCount: 1, Version: 1, CreatedAt: now, UpdatedAt: now,
	}
	if err := e.store.DB.Create(&alarm).Error; err != nil {
		t.Fatal(err)
	}
	if err := e.store.DB.Create(&model.AlarmChange{AlarmID: alarm.ID, ChangeType: model.ChangeCreated, CreatedAt: now}).Error; err != nil {
		t.Fatal(err)
	}
	code, body := e.request(t, http.MethodGet, "/api/v1/alarms/changes?since=0", e.tokens["mgr-a"], nil)
	if code != 200 {
		t.Fatalf("mgr-a changes: %d %v", code, body)
	}
	for _, it := range body["items"].([]any) {
		if it.(map[string]any)["id"] == alarm.ID.String() {
			t.Fatalf("mgr-a saw org3 alarm %s", alarm.ID)
		}
	}
	code, body = e.request(t, http.MethodGet, "/api/v1/alarms/changes?since=0", e.tokens["mgr-b"], nil)
	if code != 200 {
		t.Fatalf("mgr-b changes: %d %v", code, body)
	}
	found := false
	for _, it := range body["items"].([]any) {
		if it.(map[string]any)["id"] == alarm.ID.String() {
			found = true
		}
	}
	if !found {
		t.Fatalf("mgr-b (org3) did not receive own change: %v", body)
	}
	_ = f
}

func parseTestID(t *testing.T, raw string) uint64 {
	t.Helper()
	var n uint64
	if _, err := fmt.Sscanf(raw, "%d", &n); err != nil {
		t.Fatalf("parse id %q: %v", raw, err)
	}
	return n
}
