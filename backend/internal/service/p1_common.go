package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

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

func healthDeductionsFor(changes []model.HealthChange) []model.HealthDeductionOut {
	out := make([]model.HealthDeductionOut, 0, len(changes))
	for _, c := range changes {
		out = append(out, model.HealthDeductionOut{
			RuleCode: c.ReasonType, Delta: c.Delta, Reason: c.Note, ReasonID: c.ReasonID,
			OccurredAt: timeString(c.CreatedAt),
		})
	}
	return out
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
