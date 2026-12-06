package service

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

// CompensateAdvice calls the model adapter with the stable requestId
// "cmp:<adviceId>". The id is persisted and reused on every retry; a second
// call for a SENT compensation returns the stored result without re-sending.
func (s *Service) CompensateAdvice(ctx context.Context, p *auth.Principal, rawID string, meta Meta) (model.CompensateResponse, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.CompensateResponse{}, aerr
	}
	var advice model.AIAdvice
	if err := s.Store.DB.WithContext(ctx).Where("id = ?", id).First(&advice).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.CompensateResponse{}, model.NotFound("建议不存在")
		}
		return model.CompensateResponse{}, model.NewError(500, model.CodeInternal, "读取建议失败")
	}
	if _, aerr := s.loadEquipmentInScope(ctx, p, advice.EquipmentID.String()); aerr != nil {
		return model.CompensateResponse{}, aerr
	}
	if advice.Status == model.AiStatusBlocked {
		return model.CompensateResponse{}, model.NewError(409, model.CodeCompensationConflict, "建议状态不允许补偿")
	}
	requestID := "cmp:" + advice.ID.String()
	var comp model.AdviceCompensation
	err := s.Store.DB.WithContext(ctx).Where("advice_id = ?", advice.ID).First(&comp).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		comp = model.AdviceCompensation{AdviceID: advice.ID, RequestID: requestID, Status: model.CompensationPending, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
		if err := s.Store.DB.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&comp).Error; err != nil {
			return model.CompensateResponse{}, model.NewError(500, model.CodeInternal, "创建补偿记录失败")
		}
		// A concurrent create may have won; reload so both callers use one key.
		if err := s.Store.DB.WithContext(ctx).Where("advice_id = ?", advice.ID).First(&comp).Error; err != nil {
			return model.CompensateResponse{}, model.NewError(500, model.CodeInternal, "读取补偿记录失败")
		}
	} else if err != nil {
		return model.CompensateResponse{}, model.NewError(500, model.CodeInternal, "读取补偿记录失败")
	}
	if comp.RequestID != requestID {
		// Never let a historical/adversarial row change the idempotency key.
		return model.CompensateResponse{}, model.NewError(409, model.CodeCompensationConflict, "补偿幂等键与建议不一致")
	}
	if comp.Status == model.CompensationSent {
		return compensationResponse(comp, s.Model.Mock()), nil
	}
	_, sendErr := s.Model.Compensate(ctx, comp.RequestID, uint64(advice.ID))
	now := time.Now().UTC()
	attempts := comp.Attempts + 1
	status := model.CompensationSent
	if sendErr != nil {
		status = model.CompensationPending
		if attempts >= 3 {
			status = model.CompensationFailed
		}
	}
	if err := s.Store.DB.WithContext(ctx).Model(&model.AdviceCompensation{}).Where("id = ?", comp.ID).Updates(map[string]any{
		"status": status, "attempts": attempts, "last_error": clampText(errText(sendErr), 512), "updated_at": now,
	}).Error; err != nil {
		return model.CompensateResponse{}, model.NewError(500, model.CodeInternal, "更新补偿记录失败")
	}
	comp.Status, comp.Attempts, comp.UpdatedAt = status, attempts, now
	s.auditBestEffort(ctx, meta, "COMPENSATE", "ai_advice", advice.ID.String(), &advice.OrgID, nil, map[string]any{
		"adviceId": advice.ID.String(), "requestId": requestID, "status": status, "attempts": attempts,
	})
	if sendErr != nil {
		return model.CompensateResponse{}, &model.AppError{
			Status: 503, Code: model.CodeModelUnavailable, Message: "模型服务不可用，已记录失败次数",
			Details: map[string]any{"adviceId": advice.ID.String(), "requestId": requestID, "attempts": attempts, "status": status},
		}
	}
	return compensationResponse(comp, s.Model.Mock()), nil
}

func compensationResponse(c model.AdviceCompensation, mock bool) model.CompensateResponse {
	return model.CompensateResponse{
		AdviceID: c.AdviceID.String(), RequestID: c.RequestID, Status: c.Status,
		Attempts: c.Attempts, Mock: mock, UpdatedAt: c.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func (s *Service) MockModelFailures(ctx context.Context, count int) (model.ModelStatus, *model.AppError) {
	if !s.MockEndpointsAllowed() || !s.Model.Mock() {
		return model.ModelStatus{}, model.NotFound("mock 端点未启用")
	}
	if count < 1 || count > 10 {
		return model.ModelStatus{}, model.FieldError("count", "RANGE", "count 必须在 1-10 之间")
	}
	s.Model.InjectFailures(count)
	var st model.ModelStatus
	for i := 0; i < count; i++ {
		var err error
		st, err = s.ProbeModel(ctx)
		if err != nil {
			continue
		}
	}
	return st, nil
}

func (s *Service) MockModelRecover(ctx context.Context) (model.ModelStatus, *model.AppError) {
	if !s.MockEndpointsAllowed() || !s.Model.Mock() {
		return model.ModelStatus{}, model.NotFound("mock 端点未启用")
	}
	s.Model.Recover()
	s.modelMu.Lock()
	s.saveModelState(ctx, modelState{Circuit: model.CircuitClosed})
	s.modelMu.Unlock()
	return s.ModelStatus(ctx), nil
}

// StartP2Workers starts the outbox and model heartbeat loops. Each loop is
// bounded and respects the configured intervals; shutdown is context-driven.
func (s *Service) StartP2Workers(ctx context.Context) {
	if !s.Cfg.IntegrationWorkerEnabled {
		return
	}
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.RunOutboxOnce(ctx)
			}
		}
	}()
	go func() {
		ticker := time.NewTicker(s.Cfg.ModelProbeInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if !s.ProbeDue(ctx) {
					continue
				}
				if _, err := s.ProbeModel(ctx); err != nil {
					s.Log.Warn("model heartbeat failed", "error", err.Error(), "mock", s.Model.Mock())
				}
			}
		}
	}()
}
