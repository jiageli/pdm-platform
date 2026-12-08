package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiageli/pdm-platform/backend/internal/alarm"
	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/service/health"
)

var p1Seq atomic.Uint64

func init() { p1Seq.Store(uint64(time.Now().UnixNano() % 900000)) }

func nextBusinessNo(kind string) string {
	seq := p1Seq.Add(1) % 1000000
	if seq == 0 {
		seq = 1
	}
	return fmt.Sprintf("P1-%s-%s-%06d", kind, time.Now().UTC().Format("20060102"), seq)
}

// statusLabel renders workflow statuses in the user's language. API errors and
// generated prose must never expose raw enums such as OPEN/HANDLING/ASSIGNED
// (requirement §8, OPEN-P0A-07); the enum remains the machine contract.
func statusLabel(code string) string {
	switch code {
	case model.AlarmStatusOpen:
		return "待处理"
	case model.AlarmStatusHandled:
		return "已处理"
	case model.FaultStatusRecorded:
		return "已记录"
	case model.FaultStatusObserving:
		return "观察中"
	case model.FaultStatusConfirmed:
		return "已确认"
	case model.FaultStatusHandling:
		return "处理中"
	case model.FaultStatusClosed:
		return "已关闭"
	case model.FaultStatusIgnored:
		return "已忽略"
	case model.WorkOrderStatusPending:
		return "待派工"
	case model.WorkOrderStatusAssigned:
		return "已派工"
	case model.WorkOrderStatusInProgress:
		return "处理中"
	case model.WorkOrderStatusDone:
		return "已完成"
	case model.WorkOrderStatusCancelled:
		return "已取消"
	default:
		return code
	}
}

// levelLabel maps alarm/threshold levels to the same Chinese words used by the
// frontend label table (ui-spec UI-T-01).
func levelLabel(level string) string {
	if label, ok := levelChinese[level]; ok {
		return label
	}
	return level
}

// confidenceLabel maps mechanism confidence enums for generated prose.
func confidenceLabel(code string) string {
	switch code {
	case model.ConfidenceConfirmed:
		return "已确认"
	case model.ConfidenceSuspected:
		return "疑似"
	case model.ConfidenceRecorded:
		return "已记录"
	default:
		return code
	}
}

// conditionLabel keeps AI prose readable without changing the machine-readable
// mechanism.condition field in the API contract.
func conditionLabel(condition string) string {
	raw := strings.ToUpper(strings.TrimSpace(condition))
	switch raw {
	case "", "UNKNOWN":
		return "工况未知"
	case "ALARM":
		return "告警工况"
	}
	if strings.HasSuffix(raw, "HZ") {
		return strings.TrimSuffix(raw, "HZ") + " Hz 工况"
	}
	return condition
}

func strPtrOrNil(id *model.ID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

func timeString(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

func timePtrString(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.UTC().Format(time.RFC3339Nano)
	return &s
}

func clampText(s string, limit int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= limit {
		return string(r)
	}
	if limit <= 1 {
		return string(r[:limit])
	}
	return string(r[:limit-1]) + "…"
}

func outputHash(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:])
}

func (s *Service) loadScopedEquipment(ctx context.Context, p *auth.Principal, rawID string) (model.Equipment, *model.AppError) {
	return s.loadEquipmentInScope(ctx, p, rawID)
}

// applyHealthDelta writes a health_changes ledger row first (unique dedup_key)
// and only then updates the snapshot. Replays are idempotent and never add or
// deduct twice. The score is always clamped to [0,100].
func (s *Service) applyHealthDelta(tx *gorm.DB, eq model.Equipment, delta int, reasonType, reasonID, dedupKey, note string, now time.Time) (bool, error) {
	var existing int64
	if err := tx.Model(&model.HealthChange{}).Where("dedup_key = ?", dedupKey).Count(&existing).Error; err != nil {
		return false, err
	}
	if existing > 0 {
		return false, nil
	}
	var hs model.HealthScore
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("equipment_id = ?", eq.ID).First(&hs).Error
	exists := err == nil
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}
	if !exists {
		hs = model.HealthScore{EquipmentID: eq.ID, Score: health.ScoreInitial, Level: health.LevelForScore(health.ScoreInitial), Version: 1}
	}
	before := hs.Score
	after := health.Apply(before, delta)
	row := model.HealthChange{
		EquipmentID: eq.ID, OrgID: eq.OrgID, Delta: delta, ScoreBefore: before, ScoreAfter: after,
		ReasonType: reasonType, ReasonID: reasonID, DedupKey: dedupKey, Note: clampText(note, 255), CreatedAt: now,
	}
	if err := tx.Create(&row).Error; err != nil {
		if isDuplicate(err) {
			return false, nil
		}
		return false, err
	}
	hs.Score = after
	hs.Level = health.LevelForScore(after)
	hs.UpdatedAt = now
	hs.Version++
	if !exists {
		if err := tx.Create(&hs).Error; err != nil {
			return false, err
		}
	} else if err := tx.Save(&hs).Error; err != nil {
		return false, err
	}
	return true, nil
}

// healthChainBaseKey implements the S2b merge identity for the P1 ledger:
// 设备+来源类型+FaultCode/测点参数+UTC 日. Levels and business ids are not part
// of the key, so a diagnosis and the fault row created from the same alarm can
// only deduct once per day.
func healthChainBaseKey(equipmentID model.ID, sourceType, pointOrParam string, at time.Time) string {
	return alarm.DeductionKey(equipmentID.String(), sourceType, pointOrParam, at)
}

// applyHealthChainDelta writes one chain-level deduction per UTC day. A replay
// or a second source (alarm -> fault -> diagnosis) hits the unique dedup_key
// and adds no score change.
func (s *Service) applyHealthChainDelta(tx *gorm.DB, eq model.Equipment, delta int, reasonType, reasonID, sourceType, pointOrParam, note string, now time.Time) (bool, error) {
	key := healthChainBaseKey(eq.ID, sourceType, pointOrParam, now) + ":DEDUCT"
	return s.applyHealthDelta(tx, eq, delta, reasonType, reasonID, key, note, now)
}

// restoreHealthChainDelta restores at most the amount actually deducted for the
// chain, once. It never invents a +30 restore for an event that was deduped,
// and it finds legacy FAULT:<id>:DEDUCT rows so pre-change data still closes.
func (s *Service) restoreHealthChainDelta(tx *gorm.DB, eq model.Equipment, maxDelta int, reasonType, reasonID, sourceType, pointOrParam, note string, deductedAt, now time.Time) (bool, error) {
	base := healthChainBaseKey(eq.ID, sourceType, pointOrParam, deductedAt)
	deductKey := base + ":DEDUCT"
	restoreKey := base + ":RESTORE"
	var applied int
	if err := tx.Model(&model.HealthChange{}).Where("equipment_id = ? AND dedup_key = ?", eq.ID, deductKey).
		Select("COALESCE(-SUM(delta),0)").Scan(&applied).Error; err != nil {
		return false, err
	}
	if applied == 0 {
		legacyPrefix := sourceType
		if sourceType == "HIDDEN" {
			legacyPrefix = "HAZARD"
		}
		legacyDeduct := legacyPrefix + ":" + reasonID + ":DEDUCT"
		if err := tx.Model(&model.HealthChange{}).Where("equipment_id = ? AND dedup_key = ?", eq.ID, legacyDeduct).
			Select("COALESCE(-SUM(delta),0)").Scan(&applied).Error; err != nil {
			return false, err
		}
		if applied > 0 {
			deductKey = legacyDeduct
			restoreKey = strings.TrimSuffix(legacyDeduct, ":DEDUCT") + ":RESTORE"
		}
	}
	if applied <= 0 {
		return false, nil
	}
	var restored int64
	if err := tx.Model(&model.HealthChange{}).Where("equipment_id = ? AND dedup_key = ?", eq.ID, restoreKey).Count(&restored).Error; err != nil {
		return false, err
	}
	if restored > 0 {
		return false, nil
	}
	amount := maxDelta
	if amount > applied {
		amount = applied
	}
	if amount <= 0 {
		return false, nil
	}
	return s.applyHealthDelta(tx, eq, amount, reasonType, reasonID, restoreKey, note, now)
}

// faultChainParam returns the stable chain parameter for a fault: the linked
// alarm's parameter when present, otherwise the fault code. Restores use the
// same value so they can find the original deduction.
func (s *Service) faultChainParam(tx *gorm.DB, f model.FaultEvent) string {
	if f.AlarmID != nil {
		var a model.Alarm
		if err := tx.Where("id = ?", *f.AlarmID).First(&a).Error; err == nil && strings.TrimSpace(a.ParamCode) != "" {
			return a.ParamCode
		}
	}
	return f.FaultCode
}

func (s *Service) writeEquipmentEvent(tx *gorm.DB, eq model.Equipment, eventType, refType, refID, title, summary string, occurredAt time.Time) error {
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	row := model.EquipmentEvent{
		OrgID: eq.OrgID, EquipmentID: eq.ID, EventType: eventType, RefType: refType,
		RefID: clampText(refID, 64), Title: clampText(title, 128), Summary: clampText(summary, 512),
		OccurredAt: occurredAt.UTC(), CreatedAt: time.Now().UTC(),
	}
	return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error
}

// healthLedgerRow keeps the sort timestamp next to the API projection.
type healthLedgerRow struct {
	out model.HealthDeductionOut
	at  time.Time
}

// loadHealthLedger merges the P1 health_changes ledger with the P0-B
// health_deductions (alarm) ledger. Both tables are read with a bounded
// ORDER BY ... LIMIT; totals come from SQL SUM so a truncated display never
// fabricates a reconciled score. restored alarm rows map to a positive
// RESTORE delta, matching the actual health_scores adjustment.
func (s *Service) loadHealthLedger(ctx context.Context, equipmentID model.ID, since *time.Time, limit int) ([]model.HealthDeductionOut, int, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	db := s.Store.DB.WithContext(ctx)
	// Build a fresh query for each statement: GORM query objects are mutable,
	// and reusing one after Select would leak the aggregate projection into
	// the following Find.
	changesQ := func() *gorm.DB {
		q := db.Model(&model.HealthChange{}).Where("equipment_id = ?", equipmentID)
		if since != nil {
			q = q.Where("created_at >= ?", since.UTC())
		}
		return q
	}
	alarmsQ := func() *gorm.DB {
		q := db.Model(&model.HealthDeduction{}).Where("equipment_id = ?", equipmentID)
		if since != nil {
			q = q.Where("created_at >= ?", since.UTC())
		}
		return q
	}
	var changeTotal, alarmTotal int
	if err := changesQ().Select("COALESCE(SUM(delta),0)").Scan(&changeTotal).Error; err != nil {
		return nil, 0, err
	}
	if err := alarmsQ().Select("COALESCE(SUM(CASE WHEN restored THEN -delta ELSE delta END),0)").Scan(&alarmTotal).Error; err != nil {
		return nil, 0, err
	}
	var changes []model.HealthChange
	if err := changesQ().Order("created_at desc, id desc").Limit(limit).Find(&changes).Error; err != nil {
		return nil, 0, err
	}
	var alarms []model.HealthDeduction
	if err := alarmsQ().Order("created_at desc, id desc").Limit(limit).Find(&alarms).Error; err != nil {
		return nil, 0, err
	}
	rows := make([]healthLedgerRow, 0, len(changes)+len(alarms))
	for _, c := range changes {
		sourceType := "FAULT"
		if strings.HasPrefix(c.ReasonType, "HIDDEN") || strings.HasPrefix(c.ReasonType, "HAZARD") {
			sourceType = "HAZARD"
		}
		kind := model.HealthKindDeduct
		if c.Delta > 0 {
			kind = model.HealthKindRestore
		}
		rows = append(rows, healthLedgerRow{at: c.CreatedAt, out: model.HealthDeductionOut{
			SourceType: sourceType, SourceID: c.ReasonID, Kind: kind, Restored: kind == model.HealthKindRestore,
			RuleCode: c.ReasonType, Delta: c.Delta, Reason: c.Note, ReasonID: c.ReasonID,
			OccurredAt: timeString(c.CreatedAt),
		}})
	}
	for _, d := range alarms {
		delta := d.Delta
		kind := model.HealthKindDeduct
		reason := "告警扣分"
		if d.Restored {
			// P0-B stores a negative Delta and flips restored; the score got
			// back -Delta, so the ledger projection is a positive RESTORE.
			delta = -d.Delta
			kind = model.HealthKindRestore
			reason = "告警关闭回补"
		}
		sourceID := ""
		if d.AlarmID != 0 {
			sourceID = d.AlarmID.String()
		}
		rows = append(rows, healthLedgerRow{at: d.CreatedAt, out: model.HealthDeductionOut{
			SourceType: model.HealthSourceAlarm, SourceID: sourceID, Kind: kind, Restored: d.Restored,
			RuleCode: d.RuleCode, Delta: delta, Reason: reason, ReasonID: sourceID,
			OccurredAt: timeString(d.CreatedAt),
		}})
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].at.Equal(rows[j].at) {
			return rows[i].out.SourceID > rows[j].out.SourceID
		}
		return rows[i].at.After(rows[j].at)
	})
	if len(rows) > limit {
		rows = rows[:limit]
	}
	out := make([]model.HealthDeductionOut, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.out)
	}
	return out, changeTotal + alarmTotal, nil
}

func severityValid(v string) bool {
	return validEnum(v, []string{model.SeverityCritical, model.SeverityHigh, model.SeverityMedium, model.SeverityLow})
}

func derefString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
