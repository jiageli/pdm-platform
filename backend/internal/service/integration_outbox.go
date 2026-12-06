package service

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiageli/pdm-platform/backend/internal/integration"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

var outboxBatchPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{8,64}$`)

const (
	outboxScanBatch   = 200
	outboxMaxAttempts = 3
)

func outboxEventID(a model.Alarm) string {
	return "alarm-" + a.ID.String() + "-v" + strconv.Itoa(a.Version)
}

func outboxPayload(a model.Alarm, eq model.Equipment) ([]byte, error) {
	return json.Marshal(map[string]any{
		"alarmId": a.ID.String(), "eventId": outboxEventID(a),
		"equipmentCode": eq.Code, "severity": model.SeverityForAlarm(a.Level),
		"level": a.Level, "status": a.Status, "occurredAt": a.FirstTS.UTC().Format(time.RFC3339),
		"version": a.Version,
	})
}

func (s *Service) PushAlarms(ctx context.Context, req model.AlarmPushRequest, meta Meta) (model.AlarmPushResponse, *model.AppError) {
	if meta.Actor == nil {
		sys := s.systemMeta(ctx)
		sys.RequestID, sys.IP, sys.UserAgent = meta.RequestID, meta.IP, meta.UserAgent
		meta = sys
	}
	req.BatchKey = stringsTrim(req.BatchKey)
	if !outboxBatchPattern.MatchString(req.BatchKey) {
		return model.AlarmPushResponse{}, model.FieldError("batchKey", "PATTERN", "batchKey 必须为 8-64 位字母/数字/._:-")
	}
	if len(req.AlarmIDs) == 0 || len(req.AlarmIDs) > 500 {
		return model.AlarmPushResponse{}, model.FieldError("alarmIds", "LENGTH", "alarmIds 必须为 1-500 个")
	}
	ids := make([]model.ID, 0, len(req.AlarmIDs))
	seen := map[model.ID]bool{}
	for i, raw := range req.AlarmIDs {
		id, err := model.ParseID(raw)
		if err != nil {
			return model.AlarmPushResponse{}, model.FieldError("alarmIds["+strconv.Itoa(i)+"]", "PATTERN", "告警 ID 必须为十进制字符串")
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	var alarms []model.Alarm
	if err := s.Store.DB.WithContext(ctx).Where("id IN ?", ids).Find(&alarms).Error; err != nil {
		return model.AlarmPushResponse{}, model.NewError(500, model.CodeInternal, "读取告警失败")
	}
	if len(alarms) != len(ids) {
		return model.AlarmPushResponse{}, model.NewError(422, model.CodeValidationFailed, "告警不存在")
	}
	eqIDs := make([]model.ID, 0, len(alarms))
	for _, a := range alarms {
		eqIDs = append(eqIDs, a.EquipmentID)
	}
	var eqs []model.Equipment
	if err := s.Store.DB.WithContext(ctx).Select("id, code").Where("id IN ?", eqIDs).Find(&eqs).Error; err != nil {
		return model.AlarmPushResponse{}, model.NewError(500, model.CodeInternal, "读取设备失败")
	}
	eqByID := map[model.ID]model.Equipment{}
	for _, e := range eqs {
		eqByID[e.ID] = e
	}
	now := time.Now().UTC()
	accepted := 0
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		for _, a := range alarms {
			eq, ok := eqByID[a.EquipmentID]
			if !ok {
				return model.NewError(422, model.CodeValidationFailed, "告警设备不存在")
			}
			payload, err := outboxPayload(a, eq)
			if err != nil {
				return err
			}
			row := model.AlarmOutbox{
				BatchKey: req.BatchKey, AlarmID: a.ID, EventID: outboxEventID(a),
				PayloadJSON: string(payload), Status: model.OutboxPending, CreatedAt: now,
			}
			res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row)
			if res.Error != nil {
				return res.Error
			}
			accepted += int(res.RowsAffected)
		}
		return nil
	})
	if err != nil {
		if aerr, ok := err.(*model.AppError); ok {
			return model.AlarmPushResponse{}, aerr
		}
		return model.AlarmPushResponse{}, model.NewError(500, model.CodeInternal, "告警入队失败")
	}
	status, aerr := s.OutboxStatus(ctx, req.BatchKey)
	if aerr != nil {
		return model.AlarmPushResponse{}, aerr
	}
	s.auditBestEffort(ctx, meta, "OUTBOX_PUSH", "alarm_outbox", req.BatchKey, nil, nil, map[string]any{
		"accepted": accepted, "alarmCount": len(ids), "mock": s.Platform.Mock(),
	})
	return model.AlarmPushResponse{
		BatchKey: req.BatchKey, Accepted: accepted, Duplicate: accepted == 0,
		Pending: status.Pending, Sent: status.Sent, Failed: status.Failed,
		Mock: s.Platform.Mock(), MockVersion: s.Platform.MockVersion(),
	}, nil
}

func (s *Service) OutboxStatus(ctx context.Context, batchKey string) (model.OutboxStatus, *model.AppError) {
	if !outboxBatchPattern.MatchString(batchKey) {
		return model.OutboxStatus{}, model.FieldError("batchKey", "PATTERN", "batchKey 非法")
	}
	var rows []model.AlarmOutbox
	if err := s.Store.DB.WithContext(ctx).Where("batch_key = ?", batchKey).Order("id asc").Limit(500).Find(&rows).Error; err != nil {
		return model.OutboxStatus{}, model.NewError(500, model.CodeInternal, "查询出站批次失败")
	}
	if len(rows) == 0 {
		return model.OutboxStatus{}, model.NotFound("出站批次不存在")
	}
	out := model.OutboxStatus{BatchKey: batchKey, Mock: s.Platform.Mock(), Items: make([]model.OutboxItem, 0, len(rows))}
	for _, r := range rows {
		item := model.OutboxItem{
			AlarmID: r.AlarmID.String(), EventID: r.EventID, Status: r.Status, Attempts: r.Attempts,
		}
		if r.LastError != "" {
			v := r.LastError
			item.LastError = &v
		}
		if r.NextRetryAt != nil {
			v := r.NextRetryAt.UTC().Format(time.RFC3339)
			item.NextRetryAt = &v
		}
		if r.ReceiptJSON != "" {
			_ = json.Unmarshal([]byte(r.ReceiptJSON), &item.Receipt)
		}
		switch r.Status {
		case model.OutboxSent:
			out.Sent++
		case model.OutboxFailed:
			out.Failed++
		default:
			out.Pending++
		}
		out.Items = append(out.Items, item)
	}
	out.Total = len(rows)
	if s.Metrics != nil {
		var pending int64
		_ = s.Store.DB.WithContext(ctx).Model(&model.AlarmOutbox{}).
			Where("status IN ?", []string{model.OutboxPending, model.OutboxSending}).Count(&pending).Error
		s.Metrics.OutboxPending.Set(float64(pending))
	}
	return out, nil
}

// RunOutboxOnce is a single bounded worker pass. Rows are claimed and sent
// outside a long transaction; each successful/failed delivery is persisted.
func (s *Service) RunOutboxOnce(ctx context.Context) {
	now := time.Now().UTC()
	var rows []model.AlarmOutbox
	if err := s.Store.DB.WithContext(ctx).
		Where("(status = ? AND (next_retry_at IS NULL OR next_retry_at <= ?)) OR (status = ? AND next_retry_at IS NOT NULL AND next_retry_at <= ?)",
			model.OutboxPending, now, model.OutboxSending, now).
		Order("id asc").Limit(outboxScanBatch).Find(&rows).Error; err != nil {
		s.Log.Warn("outbox scan failed", "error", err.Error())
		return
	}
	for _, row := range rows {
		// Claim before the network call so overlapping workers cannot send the
		// same event twice. A crashed SENDING row becomes eligible after 5 min.
		claimUntil := time.Now().UTC().Add(5 * time.Minute)
		res := s.Store.DB.WithContext(ctx).Model(&model.AlarmOutbox{}).
			Where("id = ? AND (status = ? OR (status = ? AND next_retry_at <= ?))",
				row.ID, model.OutboxPending, model.OutboxSending, time.Now().UTC()).
			Updates(map[string]any{"status": model.OutboxSending, "next_retry_at": claimUntil})
		if res.Error != nil || res.RowsAffected == 0 {
			continue
		}
		var payload struct {
			EventID       string `json:"eventId"`
			BatchKey      string `json:"batchKey"`
			AlarmID       string `json:"alarmId"`
			EquipmentCode string `json:"equipmentCode"`
			Severity      string `json:"severity"`
			Status        string `json:"status"`
			OccurredAt    string `json:"occurredAt"`
			Version       int    `json:"version"`
		}
		if err := json.Unmarshal([]byte(row.PayloadJSON), &payload); err != nil {
			s.finishOutbox(ctx, row, errors.New("outbox payload corrupt"))
			continue
		}
		occurred, _ := time.Parse(time.RFC3339, payload.OccurredAt)
		receipt, err := s.Platform.SendAlarm(ctx, integration.OutboundAlarm{
			EventID: payload.EventID, BatchKey: payload.BatchKey, AlarmID: row.AlarmID,
			EquipmentCode: payload.EquipmentCode, Severity: payload.Severity, Status: payload.Status,
			OccurredAt: occurred, Version: payload.Version,
		})
		if err != nil {
			s.finishOutbox(ctx, row, err)
			continue
		}
		raw, _ := json.Marshal(receipt)
		now := time.Now().UTC()
		if err := s.Store.DB.WithContext(ctx).Model(&model.AlarmOutbox{}).Where("id = ?", row.ID).Updates(map[string]any{
			"status": model.OutboxSent, "attempts": row.Attempts + 1, "sent_at": now,
			"receipt_json": string(raw), "last_error": "",
		}).Error; err != nil {
			s.Log.Warn("outbox persist success failed", "id", row.ID.String(), "error", err.Error())
			continue
		}
		if s.Metrics != nil {
			s.Metrics.OutboxSent.WithLabelValues("success").Inc()
		}
	}
}

func (s *Service) finishOutbox(ctx context.Context, row model.AlarmOutbox, sendErr error) {
	attempts := row.Attempts + 1
	update := map[string]any{"attempts": attempts, "last_error": clampText(sendErr.Error(), 512)}
	if attempts >= outboxMaxAttempts {
		update["status"] = model.OutboxFailed
		update["next_retry_at"] = nil
	} else {
		backoff := time.Duration(1<<uint(attempts-1)) * time.Second
		next := time.Now().UTC().Add(backoff)
		update["status"] = model.OutboxPending
		update["next_retry_at"] = next
	}
	if err := s.Store.DB.WithContext(ctx).Model(&model.AlarmOutbox{}).Where("id = ?", row.ID).Updates(update).Error; err != nil {
		s.Log.Warn("outbox persist failure failed", "id", row.ID.String(), "error", err.Error())
		return
	}
	if s.Metrics != nil {
		s.Metrics.OutboxSent.WithLabelValues("failed").Inc()
	}
}

func (s *Service) RetryOutbox(ctx context.Context, batchKey string, meta Meta) (model.OutboxStatus, *model.AppError) {
	if meta.Actor == nil {
		sys := s.systemMeta(ctx)
		sys.RequestID, sys.IP, sys.UserAgent = meta.RequestID, meta.IP, meta.UserAgent
		meta = sys
	}
	if !outboxBatchPattern.MatchString(batchKey) {
		return model.OutboxStatus{}, model.FieldError("batchKey", "PATTERN", "batchKey 非法")
	}
	res := s.Store.DB.WithContext(ctx).Model(&model.AlarmOutbox{}).
		Where("batch_key = ? AND status = ?", batchKey, model.OutboxFailed).
		Updates(map[string]any{"status": model.OutboxPending, "attempts": 0, "next_retry_at": nil, "last_error": ""})
	if res.Error != nil {
		return model.OutboxStatus{}, model.NewError(500, model.CodeInternal, "重试入队失败")
	}
	if res.RowsAffected == 0 {
		if _, aerr := s.OutboxStatus(ctx, batchKey); aerr != nil {
			return model.OutboxStatus{}, aerr
		}
		return model.OutboxStatus{}, model.NewError(409, model.CodeVersionConflict, "批次没有 FAILED 项，无需重试")
	}
	s.auditBestEffort(ctx, meta, "OUTBOX_RETRY", "alarm_outbox", batchKey, nil, nil, map[string]any{"retried": res.RowsAffected})
	return s.OutboxStatus(ctx, batchKey)
}

func (s *Service) MockPlatformAlarms(ctx context.Context) (model.MockAlarmsResponse, *model.AppError) {
	if !s.MockEndpointsAllowed() || !s.Platform.Mock() {
		return model.MockAlarmsResponse{}, model.NotFound("mock 端点未启用")
	}
	sink, ok := s.Platform.(interface {
		Sink() *integration.MockAlarmSink
	})
	if !ok {
		return model.MockAlarmsResponse{}, model.NotFound("mock sink 不存在")
	}
	items := sink.Sink().List()
	if items == nil {
		items = []model.MockAlarmItem{}
	}
	return model.MockAlarmsResponse{Items: items, Total: len(items), Mock: true, MockVersion: s.Platform.MockVersion()}, nil
}

func (s *Service) ResetMockPlatform(ctx context.Context) *model.AppError {
	if !s.MockEndpointsAllowed() || !s.Platform.Mock() {
		return model.NotFound("mock 端点未启用")
	}
	sink, ok := s.Platform.(interface {
		Sink() *integration.MockAlarmSink
	})
	if !ok {
		return model.NotFound("mock sink 不存在")
	}
	sink.Sink().Reset()
	return nil
}

func stringsTrim(v string) string {
	for len(v) > 0 && (v[0] == ' ' || v[0] == '\t' || v[0] == '\n' || v[0] == '\r') {
		v = v[1:]
	}
	for len(v) > 0 && (v[len(v)-1] == ' ' || v[len(v)-1] == '\t' || v[len(v)-1] == '\n' || v[len(v)-1] == '\r') {
		v = v[:len(v)-1]
	}
	return v
}
