package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
	"github.com/jiageli/pdm-platform/backend/internal/service/health"
)

func (s *Service) HealthSnapshot(ctx context.Context, p *auth.Principal, rawID string) (model.HealthSnapshot, *model.AppError) {
	eq, aerr := s.loadEquipmentInScope(ctx, p, rawID)
	if aerr != nil {
		return model.HealthSnapshot{}, aerr
	}
	var hs model.HealthScore
	score := health.ScoreInitial
	level := health.LevelForScore(score)
	last := time.Now().UTC()
	if err := s.Store.DB.WithContext(ctx).Where("equipment_id = ?", eq.ID).First(&hs).Error; err == nil {
		score, level = health.Normalize(hs.Score, hs.Level)
		last = hs.UpdatedAt
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return model.HealthSnapshot{}, model.NewError(500, model.CodeInternal, "查询健康度失败")
	}
	deductions, total, err := s.loadHealthLedger(ctx, eq.ID, nil, 200)
	if err != nil {
		return model.HealthSnapshot{}, model.NewError(500, model.CodeInternal, "查询扣分明细失败")
	}
	return model.HealthSnapshot{
		EquipmentID: eq.ID.String(), Score: score, Level: level,
		Deductions: deductions, DeductionTotal: total,
		ScoreReconciled: health.Apply(health.ScoreInitial, total) == score,
		SameDayDedup:    true, LastCalculatedAt: timeString(last),
	}, nil
}

func (s *Service) HealthHistory(ctx context.Context, p *auth.Principal, rawID string, page, size int) (model.Page[model.HealthChangeOut], *model.AppError) {
	page, size, aerr := pagination(page, size)
	if aerr != nil {
		return model.Page[model.HealthChangeOut]{}, aerr
	}
	eq, aerr := s.loadEquipmentInScope(ctx, p, rawID)
	if aerr != nil {
		return model.Page[model.HealthChangeOut]{}, aerr
	}
	q := s.Store.DB.WithContext(ctx).Model(&model.HealthChange{}).Where("equipment_id = ?", eq.ID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.Page[model.HealthChangeOut]{}, model.NewError(500, model.CodeInternal, "查询健康分变化失败")
	}
	var rows []model.HealthChange
	if err := q.Order("created_at desc, id desc").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return model.Page[model.HealthChangeOut]{}, model.NewError(500, model.CodeInternal, "查询健康分变化失败")
	}
	items := make([]model.HealthChangeOut, 0, len(rows))
	for _, r := range rows {
		items = append(items, model.HealthChangeOut{
			ID: r.ID.String(), ScoreBefore: r.ScoreBefore, ScoreAfter: r.ScoreAfter, Delta: r.Delta,
			ReasonType: r.ReasonType, ReasonID: r.ReasonID, Note: r.Note, CreatedAt: timeString(r.CreatedAt),
		})
	}
	return model.Page[model.HealthChangeOut]{Items: items, Total: total, Page: page, Size: size}, nil
}

func (s *Service) HealthReport(ctx context.Context, p *auth.Principal, rawID string, windowDays int) (model.HealthReport, *model.AppError) {
	if windowDays == 0 {
		windowDays = 30
	}
	if windowDays < 1 || windowDays > 90 {
		return model.HealthReport{}, model.FieldError("windowDays", "RANGE", "windowDays 必须在 1-90")
	}
	eq, aerr := s.loadEquipmentInScope(ctx, p, rawID)
	if aerr != nil {
		return model.HealthReport{}, aerr
	}
	snap, aerr := s.HealthSnapshot(ctx, p, rawID)
	if aerr != nil {
		return model.HealthReport{}, aerr
	}
	since := time.Now().UTC().AddDate(0, 0, -windowDays)
	// Display rows are window-bounded, but deductionTotal is the lifetime
	// ledger sum so `clamp(100+delta) == score` remains checkable even when
	// the report window excludes older adjustments.
	deductions, total, err := s.loadHealthLedger(ctx, eq.ID, &since, 500)
	if err != nil {
		return model.HealthReport{}, model.NewError(500, model.CodeInternal, "查询扣分历史失败")
	}
	var faults []model.FaultEvent
	if err := s.Store.DB.WithContext(ctx).Where("equipment_id = ?", eq.ID).
		Order("confidence desc, occurred_at desc").Limit(3).Find(&faults).Error; err != nil {
		return model.HealthReport{}, model.NewError(500, model.CodeInternal, "查询故障失败")
	}
	if faults == nil {
		faults = []model.FaultEvent{}
	}
	recommendations := reportRecommendations(faults, snap.Score)
	return model.HealthReport{
		EquipmentID: eq.ID.String(), GeneratedAt: timeString(time.Now().UTC()),
		Score: snap.Score, Level: snap.Level, WindowDays: windowDays,
		Deductions: deductions, DeductionTotal: total,
		ScoreReconciled: health.Apply(health.ScoreInitial, total) == snap.Score,
		TopFaults:       faults, Recommendations: recommendations,
		Disclaimer: "报告基于告警、故障、隐患与健康分规则生成，不调用大模型；内容为维护建议，不替代现场专业判断。",
	}, nil
}

func reportRecommendations(faults []model.FaultEvent, score int) []string {
	codes := make([]string, 0, len(faults))
	for _, f := range faults {
		codes = append(codes, f.FaultCode)
	}
	sort.Strings(codes)
	out := []string{}
	if score < 60 {
		out = append(out, "健康分处于严重故障区间，建议立即安排停机检查并复核算点数据。")
	}
	seen := map[string]bool{}
	for _, code := range codes {
		if seen[code] {
			continue
		}
		seen[code] = true
		switch code {
		case "GEAR_TOOTH_BREAKAGE":
			out = append(out, "复核齿轮箱振动边带与润滑油金属颗粒，安排停机开箱检查，拆解前执行能量隔离。")
		case "BEARING_WEAR":
			out = append(out, "复测轴承振动与温度趋势，检查润滑状态；必要时停机更换轴承。")
		case "MISALIGNMENT":
			out = append(out, "安排激光对中复测与地脚螺栓紧固检查。")
		case "IMBALANCE":
			out = append(out, "检查叶轮结垢/缺损并安排动平衡复核。")
		case "LUBRICATION_FAILURE":
			out = append(out, "检查油位、油质并按周期换油，复测轴承温升。")
		case "COOLING_BLOCKAGE":
			out = append(out, "清理冷却器与滤网，复测温升。")
		}
	}
	if len(out) == 0 {
		out = append(out, "保持当前巡检与趋势复核周期，关注振动、温度与润滑状态。")
	}
	return out
}

func (s *Service) Archive(ctx context.Context, p *auth.Principal, rawID string, eventTypes, fromRaw, toRaw string, page, size int) (model.Page[model.ArchiveEventOut], *model.AppError) {
	page, size, aerr := pagination(page, size)
	if aerr != nil {
		return model.Page[model.ArchiveEventOut]{}, aerr
	}
	eq, aerr := s.loadEquipmentInScope(ctx, p, rawID)
	if aerr != nil {
		return model.Page[model.ArchiveEventOut]{}, aerr
	}
	q := s.Store.DB.WithContext(ctx).Model(&model.EquipmentEvent{}).Where("equipment_id = ?", eq.ID)
	if strings.TrimSpace(eventTypes) != "" {
		parts := strings.Split(eventTypes, ",")
		allowed := make([]string, 0, len(parts))
		for _, part := range parts {
			v := strings.ToUpper(strings.TrimSpace(part))
			if v == "" {
				continue
			}
			if !validEnum(v, []string{model.ArchiveAlarm, model.ArchiveFault, model.ArchiveHazard, model.ArchiveWorkOrder, model.ArchiveHealth, model.ArchiveAdvice}) {
				return model.Page[model.ArchiveEventOut]{}, model.FieldError("eventTypes", "ENUM", "eventTypes 含非法值")
			}
			allowed = append(allowed, v)
		}
		if len(allowed) > 0 {
			q = q.Where("event_type IN ?", allowed)
		}
	}
	from, aerr := parseOptionalTime(fromRaw, "from")
	if aerr != nil {
		return model.Page[model.ArchiveEventOut]{}, aerr
	}
	to, aerr := parseOptionalTime(toRaw, "to")
	if aerr != nil {
		return model.Page[model.ArchiveEventOut]{}, aerr
	}
	if from != nil {
		q = q.Where("occurred_at >= ?", *from)
	}
	if to != nil {
		q = q.Where("occurred_at <= ?", *to)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.Page[model.ArchiveEventOut]{}, model.NewError(500, model.CodeInternal, "查询运行档案失败")
	}
	var rows []model.EquipmentEvent
	if err := q.Order("occurred_at desc, seq desc").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return model.Page[model.ArchiveEventOut]{}, model.NewError(500, model.CodeInternal, "查询运行档案失败")
	}
	items := make([]model.ArchiveEventOut, 0, len(rows))
	for _, r := range rows {
		items = append(items, model.ArchiveEventOut{
			Seq: r.Seq, EventType: r.EventType, RefType: r.RefType, RefID: r.RefID,
			Title: r.Title, Summary: r.Summary, OccurredAt: timeString(r.OccurredAt),
		})
	}
	return model.Page[model.ArchiveEventOut]{Items: items, Total: total, Page: page, Size: size}, nil
}

var _ = fmt.Sprintf
var _ = strconv.Itoa
