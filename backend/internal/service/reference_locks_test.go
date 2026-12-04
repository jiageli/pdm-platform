package service

import (
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/config"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/store"
)

// newReferenceTestService builds a real SQLite-backed service so the lock
// paths, version checks and audit writes are exercised end to end on the same
// SQL that production MySQL receives (with FOR UPDATE only on MySQL).
func newReferenceTestService(t *testing.T) (*Service, *auth.Principal) {
	t.Helper()
	dir := t.TempDir()
	cfg := &config.Config{
		Env: "test", Addr: ":0", DBDriver: "sqlite", DBDSN: filepath.Join(dir, "test.db"),
		AutoMigrate: true, RedisMode: "memory", JWTSecret: []byte("0123456789abcdef0123456789abcdef"),
		JWTTTL: time.Hour, SeedPassword: "Passw0rd!123", SeedEnabled: true, SSOMode: "mock",
		ImportDir: filepath.Join(dir, "imports"), MaxUploadBytes: 50 << 20, MaxImportRows: 10000,
		MaxExportRows: 50000, LoginRateLimit: 1000, RequestTimeout: 30 * time.Second,
		ShutdownTimeout: 5 * time.Second, LogLevel: "error",
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	st, err := store.Open(cfg, log)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := st.Seed(context.Background(), cfg.SeedPassword); err != nil {
		t.Fatalf("seed: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	svc := New(st, cfg, auth.NewManager(cfg.JWTSecret, cfg.JWTTTL, st), log)
	roles := []string{model.RoleAdmin}
	p := &auth.Principal{
		UserID: 1, Username: "admin", DisplayName: "系统管理员", OrgID: 1,
		Roles: roles, Permissions: auth.PermissionsFor(roles),
	}
	return svc, p
}

func testMeta(p *auth.Principal) Meta {
	return Meta{RequestID: "test-request", IP: "127.0.0.1", UserAgent: "go-test", Actor: p}
}

func seedEquipParamSensorPoint(t *testing.T, svc *Service, p *auth.Principal, prefix string) (model.Equipment, model.Parameter, model.Sensor, model.Point) {
	t.Helper()
	ctx := context.Background()
	eq, aerr := svc.CreateEquipment(ctx, p, model.EquipmentCreate{
		OrgID: "1", Code: prefix + "-EQ", Name: prefix + "-EQ", Type: model.EquipmentTypePUMP,
	}, testMeta(p))
	if aerr != nil {
		t.Fatalf("create equipment: %v", aerr)
	}
	param, aerr := svc.CreateParameter(ctx, p, model.ParameterCreate{
		ParamCode: prefix + "_P", Name: prefix + "_P", Unit: "mm/s", ValueType: model.ValueTypeFloat,
	}, testMeta(p))
	if aerr != nil {
		t.Fatalf("create parameter: %v", aerr)
	}
	eqID := eq.ID.String()
	sn, aerr := svc.CreateSensor(ctx, p, model.SensorCreate{
		SensorSN: prefix + "-S", Type: "VIBRATION", EquipmentID: &eqID, ParamCodes: []string{param.ParamCode},
	}, testMeta(p))
	if aerr != nil {
		t.Fatalf("create sensor: %v", aerr)
	}
	pt, aerr := svc.CreatePoint(ctx, p, model.PointCreate{
		EquipmentID: eq.ID.String(), PointCode: prefix + "-PT", Name: prefix + "-PT",
		SensorID: sn.ID.String(), ParamCode: param.ParamCode,
	}, testMeta(p))
	if aerr != nil {
		t.Fatalf("create point: %v", aerr)
	}
	return eq, param, sn, pt
}

func validThresholdRequest(version int) model.ThresholdUpdateRequest {
	v := func(x float64) *float64 { return &x }
	d := func(x int) *int { return &x }
	return model.ThresholdUpdateRequest{Version: version, Levels: []model.ThresholdInput{
		{Level: model.LevelWarning, Direction: model.DirectionHigh, Op: model.OpGT, Value: v(70), DurationPoints: d(1)},
		{Level: model.LevelAlarm, Direction: model.DirectionHigh, Op: model.OpGT, Value: v(80), DurationPoints: d(1)},
		{Level: model.LevelCritical, Direction: model.DirectionHigh, Op: model.OpGT, Value: v(90), DurationPoints: d(1)},
		{Level: model.LevelStop, Direction: model.DirectionHigh, Op: model.OpGT, Value: v(95), DurationPoints: d(1)},
	}}
}

// TestUpdateThresholdsRejectsDeletedPoint is the executable A-30 regression:
// after a point soft delete, a threshold PUT must return 404 and must not
// resurrect any threshold row. The point row lock used by UpdateThresholds
// filters deleted_at IS NULL (see lockPoint).
func TestUpdateThresholdsRejectsDeletedPoint(t *testing.T) {
	svc, p := newReferenceTestService(t)
	ctx := context.Background()
	_, _, _, pt := seedEquipParamSensorPoint(t, svc, p, "A30")

	if _, aerr := svc.UpdateThresholds(ctx, p, pt.ID.String(), validThresholdRequest(1), testMeta(p)); aerr != nil {
		t.Fatalf("initial thresholds: %v", aerr)
	}
	if aerr := svc.DeletePoint(ctx, p, pt.ID.String(), testMeta(p)); aerr != nil {
		t.Fatalf("delete point: %v", aerr)
	}
	if _, aerr := svc.UpdateThresholds(ctx, p, pt.ID.String(), validThresholdRequest(2), testMeta(p)); aerr == nil {
		t.Fatal("threshold update on deleted point was accepted")
	} else if aerr.Status != 404 || aerr.Code != model.CodeNotFound {
		t.Fatalf("expected 404 NOT_FOUND, got %d %s", aerr.Status, aerr.Code)
	}
	var count int64
	if err := svc.Store.DB.Model(&model.Threshold{}).Where("point_id = ?", pt.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("threshold rows written back to deleted point: %d", count)
	}
	var audits int64
	if err := svc.Store.DB.Model(&model.AuditLog{}).
		Where("action = ? AND target_id = ?", "THRESHOLD_UPDATE", pt.ID.String()).Count(&audits).Error; err != nil {
		t.Fatal(err)
	}
	if audits != 1 {
		t.Fatalf("expected exactly one THRESHOLD_UPDATE audit, got %d", audits)
	}
}

// TestReferenceLocksFilterDeleted verifies that soft-deleted equipment,
// parameter and sensor rows cannot be used as effective references by the
// creation paths (which lock and filter deleted_at IS NULL in one transaction).
func TestReferenceLocksFilterDeleted(t *testing.T) {
	svc, p := newReferenceTestService(t)
	ctx := context.Background()
	meta := testMeta(p)

	eq, aerr := svc.CreateEquipment(ctx, p, model.EquipmentCreate{OrgID: "1", Code: "RL-EQ", Name: "RL-EQ", Type: model.EquipmentTypePUMP}, meta)
	if aerr != nil {
		t.Fatalf("create equipment: %v", aerr)
	}
	param, aerr := svc.CreateParameter(ctx, p, model.ParameterCreate{ParamCode: "RL_P", Name: "RL_P", Unit: "mm/s", ValueType: model.ValueTypeFloat}, meta)
	if aerr != nil {
		t.Fatalf("create parameter: %v", aerr)
	}

	// Soft-deleted parameter cannot back a new sensor.
	if aerr := svc.DeleteParameter(ctx, p, param.ID.String(), meta); aerr != nil {
		t.Fatalf("delete parameter: %v", aerr)
	}
	eqID := eq.ID.String()
	if _, aerr := svc.CreateSensor(ctx, p, model.SensorCreate{
		SensorSN: "RL-S-DELETED-PARAM", Type: "VIBRATION", EquipmentID: &eqID, ParamCodes: []string{"RL_P"},
	}, meta); aerr == nil || aerr.Status != 400 || aerr.Details["field"] != "paramCodes" {
		t.Fatalf("sensor accepted deleted parameter: %+v", aerr)
	}

	// Soft-deleted equipment cannot back a new sensor.
	eq2, aerr := svc.CreateEquipment(ctx, p, model.EquipmentCreate{OrgID: "1", Code: "RL-EQ2", Name: "RL-EQ2", Type: model.EquipmentTypePUMP}, meta)
	if aerr != nil {
		t.Fatalf("create second equipment: %v", aerr)
	}
	param2, aerr := svc.CreateParameter(ctx, p, model.ParameterCreate{ParamCode: "RL_P2", Name: "RL_P2", Unit: "mm/s", ValueType: model.ValueTypeFloat}, meta)
	if aerr != nil {
		t.Fatalf("create second parameter: %v", aerr)
	}
	if aerr := svc.DeleteEquipment(ctx, p, eq2.ID.String(), meta); aerr != nil {
		t.Fatalf("delete equipment: %v", aerr)
	}
	eq2ID := eq2.ID.String()
	if _, aerr := svc.CreateSensor(ctx, p, model.SensorCreate{
		SensorSN: "RL-S-DELETED-EQ", Type: "VIBRATION", EquipmentID: &eq2ID, ParamCodes: []string{param2.ParamCode},
	}, meta); aerr == nil || aerr.Status != 400 || aerr.Details["field"] != "equipmentId" {
		t.Fatalf("sensor accepted deleted equipment: %+v", aerr)
	}

	// Soft-deleted sensor cannot back a new point.
	sn, aerr := svc.CreateSensor(ctx, p, model.SensorCreate{
		SensorSN: "RL-S", Type: "VIBRATION", EquipmentID: &eqID, ParamCodes: []string{"RL_P2"},
	}, meta)
	if aerr != nil {
		t.Fatalf("create sensor: %v", aerr)
	}
	pt, aerr := svc.CreatePoint(ctx, p, model.PointCreate{
		EquipmentID: eqID, PointCode: "RL-PT", Name: "RL-PT", SensorID: sn.ID.String(), ParamCode: "RL_P2",
	}, meta)
	if aerr != nil {
		t.Fatalf("create point: %v", aerr)
	}
	if aerr := svc.DeleteSensor(ctx, p, sn.ID.String(), meta); aerr == nil || aerr.Status != 409 || aerr.Code != model.CodeReferenced {
		t.Fatalf("sensor referenced by point deletion accepted: %+v", aerr)
	}
	if aerr := svc.DeletePoint(ctx, p, pt.ID.String(), meta); aerr != nil {
		t.Fatalf("delete point: %v", aerr)
	}
	if aerr := svc.DeleteSensor(ctx, p, sn.ID.String(), meta); aerr != nil {
		t.Fatalf("delete unreferenced sensor: %v", aerr)
	}
	if _, aerr := svc.CreatePoint(ctx, p, model.PointCreate{
		EquipmentID: eqID, PointCode: "RL-PT2", Name: "RL-PT2", SensorID: sn.ID.String(), ParamCode: "RL_P2",
	}, meta); aerr == nil || aerr.Status != 400 || aerr.Details["field"] != "sensorId" {
		t.Fatalf("point accepted deleted sensor: %+v", aerr)
	}

	// A point cannot be re-parented onto a sensor of another device.
	eq3, aerr := svc.CreateEquipment(ctx, p, model.EquipmentCreate{OrgID: "1", Code: "RL-EQ3", Name: "RL-EQ3", Type: model.EquipmentTypePUMP}, meta)
	if aerr != nil {
		t.Fatalf("create third equipment: %v", aerr)
	}
	eq3ID := eq3.ID.String()
	sn2, aerr := svc.CreateSensor(ctx, p, model.SensorCreate{
		SensorSN: "RL-S2", Type: "VIBRATION", EquipmentID: &eq3ID, ParamCodes: []string{"RL_P2"},
	}, meta)
	if aerr != nil {
		t.Fatalf("create sensor 2: %v", aerr)
	}
	pt2, aerr := svc.CreatePoint(ctx, p, model.PointCreate{
		EquipmentID: eqID, PointCode: "RL-PT3", Name: "RL-PT3", SensorID: sn2.ID.String(), ParamCode: "RL_P2",
	}, meta)
	if aerr == nil || aerr.Details["field"] != "sensorId" {
		t.Fatalf("cross-device sensor binding accepted: %+v", aerr)
	}
	if pt2.ID != 0 {
		t.Fatal("point created despite cross-device rejection")
	}
}
