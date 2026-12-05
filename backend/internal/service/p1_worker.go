package service

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

// StartP1Workers runs the severe-alarm outbox. It is deliberately a single
// instance loop: each task is claimed with a conditional UPDATE so a second
// replica cannot generate the same advice twice.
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
	var tasks []model.AIAdviceTask
	now := time.Now().UTC()
	if err := s.Store.DB.WithContext(ctx).Where("status IN ? AND next_run_at <= ?", []string{model.AdviceTaskPending, model.AdviceTaskRetry}, now).
		Order("next_run_at asc, id asc").Limit(5).Find(&tasks).Error; err != nil {
		s.Log.Warn("p1 outbox poll failed", "error", err.Error())
		return
	}
	for _, task := range tasks {
		s.processAdviceTask(ctx, task, now)
	}
}

func (s *Service) ensureSevereAlarmTasks(ctx context.Context) error {
	var alarms []model.Alarm
	if err := s.Store.DB.WithContext(ctx).Where("status = ? AND level IN ?", model.AlarmStatusOpen, []string{model.LevelCritical, model.LevelStop}).
		Order("last_ts desc, id desc").Limit(20).Find(&alarms).Error; err != nil {
		return err
	}
	for _, alarm := range alarms {
		task := model.AIAdviceTask{AlarmID: alarm.ID, EquipmentID: alarm.EquipmentID, Status: model.AdviceTaskPending, NextRunAt: time.Now().UTC()}
		if err := s.Store.DB.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&task).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) processAdviceTask(ctx context.Context, task model.AIAdviceTask, now time.Time) {
	res := s.Store.DB.WithContext(ctx).Model(&model.AIAdviceTask{}).
		Where("id = ? AND status IN ?", task.ID, []string{model.AdviceTaskPending, model.AdviceTaskRetry}).
		Updates(map[string]any{"status": model.AdviceTaskProcessing, "updated_at": now})
	if res.Error != nil || res.RowsAffected == 0 {
		return
	}
	var alarm model.Alarm
	if err := s.Store.DB.WithContext(ctx).Where("id = ?", task.AlarmID).First(&alarm).Error; err != nil {
		s.finishAdviceTask(ctx, task, model.AdviceTaskFailed, "ALARM_NOT_FOUND", nil)
		return
	}
	// The worker has no interactive user. ADMIN scope is the least surprising
	// choice for a system-generated task; the advice row keeps created_by=0 so
	// it is never attributed to a real person.
	principal := &auth.Principal{OrgID: alarm.EquipmentID, Roles: []string{model.RoleAdmin}, Permissions: auth.PermissionsFor([]string{model.RoleAdmin})}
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
	}
	if adviceID != nil {
		updates["advice_id"] = *adviceID
	}
	_ = s.Store.DB.WithContext(ctx).Model(&model.AIAdviceTask{}).Where("id = ?", task.ID).Updates(updates).Error
}

var _ = gorm.ErrRecordNotFound
