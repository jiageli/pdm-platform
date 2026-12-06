package service

import (
	"context"
	"fmt"
	"os"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

const (
	adviceAlarmBatch = 500
	adviceTaskBatch  = 5
	adviceLease      = 90 * time.Second
)

var adviceWorkerID = func() string {
	host, _ := os.Hostname()
	if host == "" {
		host = "backend"
	}
	return fmt.Sprintf("%s/%d", host, os.Getpid())
}()

// StartP1Workers runs the severe-alarm outbox. Task claiming uses a
// conditional UPDATE plus a locked_until lease so a second replica (or a
// restarted process) cannot duplicate or permanently strand a task.
func (s *Service) StartP1Workers(ctx context.Context) {
	if !s.Cfg.P1WorkerEnabled {
		return
	}
	s.runAdviceOutbox(ctx)
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.runAdviceOutbox(ctx)
		}
	}
}

func (s *Service) runAdviceOutbox(ctx context.Context) {
	if err := s.ensureSevereAlarmTasks(ctx); err != nil {
		s.Log.Warn("p1 outbox scan failed", "error", err.Error())
	}
	// P2 FR-22: an open model circuit pauses automatic advice. Tasks stay
	// PENDING; nothing is fabricated and no LLM call is made.
	if !s.AdviceAllowed(ctx) {
		s.Log.Warn("advice worker paused: model circuit open")
		return
	}
	var tasks []model.AIAdviceTask
	now := time.Now().UTC()
	if err := s.Store.DB.WithContext(ctx).
		Where("(status IN ? AND next_run_at <= ?) OR (status = ? AND (locked_until IS NULL OR locked_until <= ?))",
			[]string{model.AdviceTaskPending, model.AdviceTaskRetry}, now, model.AdviceTaskProcessing, now).
		Order("next_run_at asc, id asc").Limit(adviceTaskBatch).Find(&tasks).Error; err != nil {
		s.Log.Warn("p1 outbox poll failed", "error", err.Error())
		return
	}
	for _, task := range tasks {
		s.processAdviceTask(ctx, task, now)
	}
}

// ensureSevereAlarmTasks scans OPEN CRITICAL/STOP alarms in bounded id-ordered
// batches. NOT EXISTS skips alarms that already have a task, so the scan is
// complete even when there are far more than one page of severe alarms.
func (s *Service) ensureSevereAlarmTasks(ctx context.Context) error {
	var cursor model.ID
	for {
		var alarms []model.Alarm
		err := s.Store.DB.WithContext(ctx).
			Where("status = ? AND level IN ? AND id > ?", model.AlarmStatusOpen, []string{model.LevelCritical, model.LevelStop}, cursor).
			Where("NOT EXISTS (SELECT 1 FROM ai_advice_tasks t WHERE t.alarm_id = alarms.id)").
			Order("id asc").Limit(adviceAlarmBatch).Find(&alarms).Error
		if err != nil {
			return err
		}
		if len(alarms) == 0 {
			return nil
		}
		for _, alarm := range alarms {
			task := model.AIAdviceTask{AlarmID: alarm.ID, EquipmentID: alarm.EquipmentID, Status: model.AdviceTaskPending, NextRunAt: time.Now().UTC()}
			if err := s.Store.DB.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&task).Error; err != nil {
				return err
			}
		}
		cursor = alarms[len(alarms)-1].ID
		if len(alarms) < adviceAlarmBatch {
			return nil
		}
	}
}

func (s *Service) claimAdviceTask(ctx context.Context, task model.AIAdviceTask, now time.Time) bool {
	res := s.Store.DB.WithContext(ctx).Model(&model.AIAdviceTask{}).
		Where("id = ? AND ((status IN ? AND next_run_at <= ?) OR (status = ? AND (locked_until IS NULL OR locked_until <= ?)))",
			task.ID, []string{model.AdviceTaskPending, model.AdviceTaskRetry}, now, model.AdviceTaskProcessing, now).
		Updates(map[string]any{
			"status": model.AdviceTaskProcessing, "locked_until": now.Add(adviceLease),
			"locked_by": adviceWorkerID, "updated_at": now,
		})
	return res.Error == nil && res.RowsAffected == 1
}

func (s *Service) processAdviceTask(ctx context.Context, task model.AIAdviceTask, now time.Time) {
	if !s.claimAdviceTask(ctx, task, now) {
		return
	}
	var alarm model.Alarm
	if err := s.Store.DB.WithContext(ctx).Where("id = ?", task.AlarmID).First(&alarm).Error; err != nil {
		s.finishAdviceTask(ctx, task, model.AdviceTaskFailed, "ALARM_NOT_FOUND", nil)
		return
	}
	// A system task has no interactive user. Use the alarm equipment's real
	// organization (not equipment_id, which is a different id space) and the
	// ADMIN role so the system principal can read its own organization.
	var eq model.Equipment
	if err := s.Store.DB.WithContext(ctx).Select("id, org_id").Where("id = ?", alarm.EquipmentID).First(&eq).Error; err != nil {
		s.finishAdviceTask(ctx, task, model.AdviceTaskFailed, "EQUIPMENT_NOT_FOUND", nil)
		return
	}
	principal := &auth.Principal{OrgID: eq.OrgID, Roles: []string{model.RoleAdmin}, Permissions: auth.PermissionsFor([]string{model.RoleAdmin})}
	advice, aerr := s.GenerateAdvice(ctx, principal, model.AdviceGenerateRequest{AlarmID: alarm.ID.String()}, Meta{
		RequestID: "worker-advice-" + task.AlarmID.String(), IP: "worker",
	}, 1)
	if aerr != nil {
		attempts := task.Attempts + 1
		status := model.AdviceTaskRetry
		if attempts >= 3 {
			status = model.AdviceTaskFailed
		}
		s.finishAdviceTask(ctx, task, status, aerr.Code, nil)
		return
	}
	id, _ := model.ParseID(advice.ID)
	s.finishAdviceTask(ctx, task, model.AdviceTaskSuccess, "", &id)
}

func (s *Service) finishAdviceTask(ctx context.Context, task model.AIAdviceTask, status, code string, adviceID *model.ID) {
	attempts := task.Attempts + 1
	next := time.Now().UTC().Add(2 * time.Second)
	updates := map[string]any{
		"status": status, "attempts": attempts, "last_error_code": clampText(code, 64),
		"next_run_at": next, "updated_at": time.Now().UTC(),
		"locked_until": nil, "locked_by": "",
	}
	if adviceID != nil {
		updates["advice_id"] = *adviceID
	}
	_ = s.Store.DB.WithContext(ctx).Model(&model.AIAdviceTask{}).
		Where("id = ? AND locked_by = ?", task.ID, adviceWorkerID).Updates(updates).Error
}

var _ = gorm.ErrRecordNotFound
