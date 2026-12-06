package service

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

type PlatformAlarmEvent struct {
	Seq           uint64 `json:"-"`
	AlarmID       string `json:"alarmId"`
	EventID       string `json:"eventId"`
	EquipmentCode string `json:"equipmentCode"`
	Severity      string `json:"severity"`
	Status        string `json:"status"`
	OccurredAt    string `json:"occurredAt"`
	Version       int    `json:"version"`
}

// PlatformAlarmEvents reads alarm_changes in bounded seq order. Last-Event-ID
// accepts either the raw seq or the documented "<alarmId>:<version>" form;
// the latter resumes after the latest change of that alarm.
func (s *Service) PlatformAlarmEvents(ctx context.Context, lastID string, limit int) ([]PlatformAlarmEvent, string, *model.AppError) {
	if limit <= 0 || limit > 200 {
		limit = 200
	}
	var cursor uint64
	lastID = strings.TrimSpace(lastID)
	if lastID != "" {
		if n, err := strconv.ParseUint(lastID, 10, 64); err == nil {
			cursor = n
		} else if parts := strings.Split(lastID, ":"); len(parts) >= 2 {
			if alarmID, err := model.ParseID(parts[0]); err == nil {
				var maxSeq uint64
				if err := s.Store.DB.WithContext(ctx).Model(&model.AlarmChange{}).
					Where("alarm_id = ?", alarmID).Select("COALESCE(MAX(seq),0)").Scan(&maxSeq).Error; err != nil {
					return nil, lastID, model.NewError(500, model.CodeInternal, "读取告警游标失败")
				}
				cursor = maxSeq
			}
		}
	}
	var changes []model.AlarmChange
	if err := s.Store.DB.WithContext(ctx).Where("seq > ?", cursor).Order("seq asc").Limit(limit).Find(&changes).Error; err != nil {
		return nil, lastID, model.NewError(500, model.CodeInternal, "读取告警变更失败")
	}
	if len(changes) == 0 {
		return []PlatformAlarmEvent{}, lastID, nil
	}
	ids := make([]model.ID, 0, len(changes))
	for _, c := range changes {
		ids = append(ids, c.AlarmID)
	}
	var alarms []model.Alarm
	if err := s.Store.DB.WithContext(ctx).Where("id IN ?", ids).Find(&alarms).Error; err != nil {
		return nil, lastID, model.NewError(500, model.CodeInternal, "读取告警失败")
	}
	alarmByID := map[model.ID]model.Alarm{}
	for _, a := range alarms {
		alarmByID[a.ID] = a
	}
	eqIDs := make([]model.ID, 0, len(alarms))
	for _, a := range alarms {
		eqIDs = append(eqIDs, a.EquipmentID)
	}
	var eqs []model.Equipment
	if err := s.Store.DB.WithContext(ctx).Select("id, code").Where("id IN ?", eqIDs).Find(&eqs).Error; err != nil {
		return nil, lastID, model.NewError(500, model.CodeInternal, "读取设备失败")
	}
	eqCode := map[model.ID]string{}
	for _, e := range eqs {
		eqCode[e.ID] = e.Code
	}
	out := make([]PlatformAlarmEvent, 0, len(changes))
	next := cursor
	for _, c := range changes {
		a, ok := alarmByID[c.AlarmID]
		if !ok {
			if c.Seq > next {
				next = c.Seq
			}
			continue
		}
		out = append(out, PlatformAlarmEvent{
			Seq: c.Seq, AlarmID: a.ID.String(), EventID: outboxEventID(a),
			EquipmentCode: eqCode[a.EquipmentID], Severity: model.SeverityForAlarm(a.Level),
			Status: a.Status, OccurredAt: a.FirstTS.UTC().Format(time.RFC3339), Version: a.Version,
		})
		if c.Seq > next {
			next = c.Seq
		}
	}
	return out, strconv.FormatUint(next, 10), nil
}
