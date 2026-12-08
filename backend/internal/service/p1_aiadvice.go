package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/ai"
	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

type diagnosisContext struct {
	Equipment model.Equipment
	Telemetry []ai.Observation
	Alarms    []ai.AlarmObservation
	SpeedHz   *float64
}

func (s *Service) buildDiagnosisContext(ctx context.Context, eq model.Equipment) diagnosisContext {
	out := diagnosisContext{Equipment: eq, Telemetry: []ai.Observation{}, Alarms: []ai.AlarmObservation{}}
	var points []model.Point
	_ = s.Store.DB.WithContext(ctx).Where("equipment_id = ? AND deleted_at IS NULL", eq.ID).
		Order("id asc").Limit(40).Find(&points).Error
	pointIDs := make([]model.ID, 0, len(points))
	for _, p := range points {
		pointIDs = append(pointIDs, p.ID)
		if out.SpeedHz == nil && p.SpeedHz != nil {
			v := *p.SpeedHz
			out.SpeedHz = &v
		}
	}
	if len(pointIDs) > 0 {
		var latest []model.TelemetryLatest
		_ = s.Store.DB.WithContext(ctx).Where("equipment_id = ? AND point_id IN ?", eq.ID, pointIDs).Find(&latest).Error
		byPoint := make(map[model.ID]model.TelemetryLatest, len(latest))
		for _, l := range latest {
			byPoint[l.PointID] = l
		}
		var thresholds []model.Threshold
		_ = s.Store.DB.WithContext(ctx).Where("point_id IN ? AND enabled = ?", pointIDs, true).Find(&thresholds).Error
		thByPoint := make(map[model.ID]model.Threshold)
		for _, t := range thresholds {
			if old, ok := thByPoint[t.PointID]; !ok || levelRank(t.Level) > levelRank(old.Level) {
				thByPoint[t.PointID] = t
			}
		}
		for _, p := range points {
			item := ai.Observation{PointID: p.ID.String(), ParamCode: p.ParamCode, Name: p.Name, Unit: p.Unit}
			if l, ok := byPoint[p.ID]; ok {
				item.Value = l.Value
				item.Quality = l.Quality
			}
			if t, ok := thByPoint[p.ID]; ok {
				item.Threshold = t.Value
				item.Direction = t.Direction
			}
			out.Telemetry = append(out.Telemetry, item)
		}
	}
	var alarms []model.Alarm
	_ = s.Store.DB.WithContext(ctx).Where("equipment_id = ? AND status = ?", eq.ID, model.AlarmStatusOpen).
		Order("last_ts desc, id desc").Limit(10).Find(&alarms).Error
	for _, a := range alarms {
		item := ai.AlarmObservation{AlarmID: a.ID.String(), Level: a.Level, Type: a.AlarmType,
			ParamCode: a.ParamCode, Value: a.Value, TS: timeString(a.LastTS)}
		if a.ThresholdValue != nil {
			item.ThresholdValue = *a.ThresholdValue
		}
		item.Message = fmt.Sprintf("%s %s", a.Level, a.ParamCode)
		out.Alarms = append(out.Alarms, item)
	}
	return out
}

func levelRank(level string) int {
	switch level {
	case model.LevelStop:
		return 4
	case model.LevelCritical:
		return 3
	case model.LevelAlarm:
		return 2
	case model.LevelWarning:
		return 1
	default:
		return 0
	}
}

func (s *Service) Diagnose(ctx context.Context, p *auth.Principal, in model.DiagnosisRequest, m Meta) (model.DiagnosisDetail, *model.AppError) {
	if strings.TrimSpace(in.EquipmentID) == "" {
		return model.DiagnosisDetail{}, model.FieldError("equipmentId", "REQUIRED", "equipmentId 不能为空")
	}
	if in.MockScenario != "" && s.Cfg.MechanismMode == "remote" {
		return model.DiagnosisDetail{}, model.NewError(400, model.CodeMockForbidden, "mockScenario 仅在 PDM_MECHANISM_MODE=mock 时可用")
	}
	eq, aerr := s.loadEquipmentInScope(ctx, p, in.EquipmentID)
	if aerr != nil {
		return model.DiagnosisDetail{}, aerr
	}
	var alarmID *model.ID
	if strings.TrimSpace(in.AlarmID) != "" {
		id, aerr := pathID(in.AlarmID)
		if aerr != nil {
			return model.DiagnosisDetail{}, model.FieldError("alarmId", "INVALID", "alarmId 不合法")
		}
		var alarm model.Alarm
		if err := s.Store.DB.WithContext(ctx).Where("id = ?", id).First(&alarm).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return model.DiagnosisDetail{}, model.NotFound("告警不存在")
			}
			return model.DiagnosisDetail{}, model.NewError(500, model.CodeInternal, "查询告警失败")
		}
		if alarm.EquipmentID != eq.ID {
			return model.DiagnosisDetail{}, model.FieldError("alarmId", "MISMATCH", "告警不属于该设备")
		}
		alarmID = &id
	}
	dc := s.buildDiagnosisContext(ctx, eq)
	mech := s.Mechanism.Analyze(ctx, ai.MechanismInput{
		EquipmentID: eq.ID.String(), EquipmentName: eq.Name, EquipmentType: eq.Type,
		SpeedHz: dc.SpeedHz, Telemetry: dc.Telemetry, Alarms: dc.Alarms, MockScenario: in.MockScenario,
	})
	top := 0.0
	if len(mech.Faults) > 0 {
		top = mech.Faults[0].Probability
	}
	status := model.AiStatusNoMechanism
	if len(mech.Faults) > 0 {
		status = model.AiStatusOK
	}
	now := time.Now().UTC()
	mechJSON, _ := json.Marshal(mech)
	diag := model.AIDiagnosis{
		DiagnosisNo: nextBusinessNo("D"), OrgID: eq.OrgID, EquipmentID: eq.ID, AlarmID: alarmID,
		MechanismMode: mech.Mode, ModelVersion: mech.ModelVersion, Condition: mech.Condition,
		DiagnosisEligible: mech.DiagnosisEligible, Confidence: top, ConfidenceLabel: model.ConfidenceFor(top),
		Status: status, FaultIDs: model.StringList{}, MechanismJSON: string(mechJSON),
		Degraded: false, LLMCalled: false, CreatedBy: p.UserID, CreatedAt: now,
	}
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		if err := tx.Create(&diag).Error; err != nil {
			return err
		}
		for i, c := range mech.Faults {
			if c.Probability < 0.60 {
				continue
			}
			if alarmID != nil {
				var existing model.FaultEvent
				if err := tx.Where("alarm_id = ? AND source = ?", *alarmID, model.FaultSourceMechanism).First(&existing).Error; err == nil {
					diag.FaultIDs = append(diag.FaultIDs, existing.ID.String())
					continue
				} else if !errors.Is(err, gorm.ErrRecordNotFound) {
					return err
				}
			}
			fstatus := model.FaultStatusObserving
			if c.ConfidenceLabel == model.ConfidenceConfirmed {
				fstatus = model.FaultStatusConfirmed
			} else if c.ConfidenceLabel == model.ConfidenceRecorded {
				fstatus = model.FaultStatusRecorded
			}
			fault := model.FaultEvent{
				FaultNo: nextBusinessNo("F"), OrgID: eq.OrgID, EquipmentID: eq.ID,
				Source: model.FaultSourceMechanism, SourceID: diag.DiagnosisNo + ":" + c.FaultCode,
				AlarmID: alarmID, FaultCode: c.FaultCode, FaultName: c.Name, Confidence: c.Probability,
				ConfidenceLabel: c.ConfidenceLabel, Severity: c.Severity, Status: fstatus,
				Description: strings.Join(c.Evidence, "；"), Evidence: model.StringList(c.Evidence),
				MechanismMode: mech.Mode, ModelVersion: mech.ModelVersion,
				OccurredAt: now, Version: 1, CreatedBy: p.UserID, CreatedAt: now, UpdatedAt: now,
			}
			if err := tx.Create(&fault).Error; err != nil {
				return err
			}
			diag.FaultIDs = append(diag.FaultIDs, fault.ID.String())
			if i == 0 && c.ConfidenceLabel == model.ConfidenceConfirmed {
				if _, err := s.applyHealthDelta(tx, eq, -30, "FAULT", fault.ID.String(), "DIAG:"+diag.DiagnosisNo+":FAULT", "机理诊断故障扣分", now); err != nil {
					return err
				}
			}
			if err := s.writeEquipmentEvent(tx, eq, model.ArchiveFault, "FAULT", fault.ID.String(), "机理诊断故障："+fault.FaultName, fault.Description, now); err != nil {
				return err
			}
		}
		if len(diag.FaultIDs) > 0 {
			if err := tx.Model(&model.AIDiagnosis{}).Where("id = ?", diag.ID).Update("fault_ids_json", diag.FaultIDs).Error; err != nil {
				return err
			}
		}
		meta := map[string]any{
			"status": diag.Status, "confidence": diag.Confidence, "confidenceLabel": diag.ConfidenceLabel,
			"mechanismMode": diag.MechanismMode, "modelVersion": diag.ModelVersion,
			"diagnosisEligible": diag.DiagnosisEligible, "faultCount": len(diag.FaultIDs),
			"llmCalled": false, "degraded": diag.Degraded, "condition": diag.Condition,
		}
		return writeAudit(tx, m, "AI_DIAGNOSE", "ai_diagnosis", diag.ID.String(), &eq.OrgID, nil, meta)
	})
	if err != nil {
		return model.DiagnosisDetail{}, model.NewError(500, model.CodeInternal, "生成诊断失败")
	}
	return diagnosisDetail(diag, mech), nil
}

func diagnosisDetail(diag model.AIDiagnosis, mech model.MechanismResult) model.DiagnosisDetail {
	faultIDs := []string(diag.FaultIDs)
	if faultIDs == nil {
		faultIDs = []string{}
	}
	disp := "RECORDED"
	switch diag.ConfidenceLabel {
	case model.ConfidenceConfirmed:
		disp = "CONFIRMED"
	case model.ConfidenceSuspected:
		disp = "OBSERVING"
	}
	return model.DiagnosisDetail{
		DiagnosisID: diag.ID.String(), DiagnosisNo: diag.DiagnosisNo, EquipmentID: diag.EquipmentID.String(),
		AlarmID: strPtrOrNil(diag.AlarmID), Status: diag.Status, Confidence: diag.Confidence,
		ConfidenceLabel: diag.ConfidenceLabel, Disposition: disp, Mechanism: mech, FaultIDs: faultIDs,
		Degraded: diag.Degraded, DegradedReason: diag.DegradedReason, LLMCalled: diag.LLMCalled,
		CreatedAt: timeString(diag.CreatedAt),
	}
}

func (s *Service) GetDiagnosis(ctx context.Context, p *auth.Principal, rawID string) (model.DiagnosisDetail, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.DiagnosisDetail{}, aerr
	}
	var row model.AIDiagnosis
	if err := s.Store.DB.WithContext(ctx).Where("id = ?", id).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.DiagnosisDetail{}, model.NotFound("诊断不存在")
		}
		return model.DiagnosisDetail{}, model.NewError(500, model.CodeInternal, "查询诊断失败")
	}
	if _, aerr := s.loadEquipmentInScope(ctx, p, row.EquipmentID.String()); aerr != nil {
		return model.DiagnosisDetail{}, aerr
	}
	var mech model.MechanismResult
	if row.MechanismJSON != "" {
		_ = json.Unmarshal([]byte(row.MechanismJSON), &mech)
	}
	return diagnosisDetail(row, mech), nil
}

// adviceContext resolves the mandatory mechanism conclusion. A MANUAL fault
// without a mechanism is rejected before any LLM call (C-07).
type adviceContext struct {
	Equipment model.Equipment
	Mechanism model.MechanismResult
	Diagnosis *model.AIDiagnosis
	Fault     *model.FaultEvent
	Alarm     *model.Alarm
	Telemetry []ai.Observation
	Alarms    []ai.AlarmObservation
}

func (s *Service) resolveAdviceContext(ctx context.Context, p *auth.Principal, in model.AdviceGenerateRequest) (adviceContext, *model.AppError) {
	var out adviceContext
	if in.DiagnosisID != "" {
		id, aerr := pathID(in.DiagnosisID)
		if aerr != nil {
			return out, aerr
		}
		var d model.AIDiagnosis
		if err := s.Store.DB.WithContext(ctx).Where("id = ?", id).First(&d).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return out, model.NotFound("诊断不存在")
			}
			return out, model.NewError(500, model.CodeInternal, "查询诊断失败")
		}
		out.Diagnosis = &d
		// Scope is resolved and enforced before any mechanism decision, so a
		// cross-org id can never fall through to the 409/audit branch.
		deq, aerr := s.loadEquipmentInScope(ctx, p, d.EquipmentID.String())
		if aerr != nil {
			return out, aerr
		}
		out.Equipment = deq
		if d.MechanismJSON == "" {
			return out, model.MechanismRequired("缺少机理结论，请先完成设备诊断")
		}
		_ = json.Unmarshal([]byte(d.MechanismJSON), &out.Mechanism)
		if len(out.Mechanism.Faults) == 0 || out.Mechanism.Faults[0].Probability < 0.60 {
			return out, model.MechanismRequired("机理结论置信度不足，请先完成有效诊断")
		}
	}
	if in.FaultID != "" {
		id, aerr := pathID(in.FaultID)
		if aerr != nil {
			return out, aerr
		}
		var f model.FaultEvent
		if err := s.Store.DB.WithContext(ctx).Where("id = ?", id).First(&f).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return out, model.NotFound("故障不存在")
			}
			return out, model.NewError(500, model.CodeInternal, "查询故障失败")
		}
		out.Fault = &f
		if len(out.Mechanism.Faults) == 0 {
			if m, ok := s.latestEligibleMechanism(ctx, f.EquipmentID); ok {
				out.Mechanism = m
			}
		}
		feq, aerr := s.loadEquipmentInScope(ctx, p, f.EquipmentID.String())
		if aerr != nil {
			return out, aerr
		}
		if out.Equipment.ID != 0 && out.Equipment.ID != feq.ID {
			return out, model.FieldError("faultId", "MISMATCH", "faultId 与 diagnosisId 不属于同一设备")
		}
		out.Equipment = feq
		if f.MechanismMode == model.MechanismModeManual || f.Source == model.FaultSourceManual || f.Confidence < 0.60 {
			return out, model.MechanismRequired("该故障没有机理结论，请先诊断后再生成建议")
		}
		if len(out.Mechanism.Faults) == 0 {
			out.Mechanism = model.MechanismResult{
				Mode: f.MechanismMode, Mock: f.MechanismMode != model.MechanismModeModel,
				ModelVersion: f.ModelVersion, Condition: "ALARM", DiagnosisEligible: true,
				Faults: []model.MechanismCandidate{{
					FaultCode: f.FaultCode, Name: f.FaultName, Probability: f.Confidence,
					ConfidenceLabel: f.ConfidenceLabel, Severity: f.Severity, Evidence: []string(f.Evidence),
				}}, Source: f.Source,
			}
		}
	}
	if in.AlarmID != "" {
		id, aerr := pathID(in.AlarmID)
		if aerr != nil {
			return out, aerr
		}
		var a model.Alarm
		if err := s.Store.DB.WithContext(ctx).Where("id = ?", id).First(&a).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return out, model.NotFound("告警不存在")
			}
			return out, model.NewError(500, model.CodeInternal, "查询告警失败")
		}
		out.Alarm = &a
		aeq, aerr := s.loadEquipmentInScope(ctx, p, a.EquipmentID.String())
		if aerr != nil {
			return out, aerr
		}
		if out.Equipment.ID != 0 && out.Equipment.ID != aeq.ID {
			return out, model.FieldError("alarmId", "MISMATCH", "alarmId 与其他来源不属于同一设备")
		}
		out.Equipment = aeq
		if len(out.Mechanism.Faults) == 0 {
			if m, ok := s.latestEligibleMechanism(ctx, aeq.ID); ok {
				out.Mechanism = m
			}
		}
		if out.Mechanism.Faults == nil {
			p := 0.60
			switch a.Level {
			case model.LevelStop:
				p = 0.92
			case model.LevelCritical:
				p = 0.86
			case model.LevelAlarm:
				p = 0.74
			}
			out.Mechanism = model.MechanismResult{Mode: model.MechanismModeStub, Mock: true,
				ModelVersion: "rules-stub-v1", Condition: "ALARM", DiagnosisEligible: p >= 0.60,
				Faults: []model.MechanismCandidate{{FaultCode: "PROCESS_ANOMALY", Name: "工艺参数异常",
					Probability: p, ConfidenceLabel: model.ConfidenceFor(p), Severity: model.SeverityForAlarm(a.Level),
					Evidence: []string{fmt.Sprintf("告警 %s %s", a.Level, a.ParamCode)}}}, Source: "RULE_STUB"}
		}
	}
	eqID := ""
	switch {
	case out.Diagnosis != nil:
		eqID = out.Diagnosis.EquipmentID.String()
	case out.Fault != nil:
		eqID = out.Fault.EquipmentID.String()
	case out.Alarm != nil:
		eqID = out.Alarm.EquipmentID.String()
	}
	if eqID == "" {
		return out, model.FieldError("diagnosisId", "REQUIRED", "diagnosisId/faultId/alarmId 至少提供一个")
	}
	if out.Equipment.ID == 0 {
		eq, aerr := s.loadEquipmentInScope(ctx, p, eqID)
		if aerr != nil {
			return out, aerr
		}
		out.Equipment = eq
	}
	dc := s.buildDiagnosisContext(ctx, out.Equipment)
	out.Telemetry = dc.Telemetry
	out.Alarms = dc.Alarms
	return out, nil
}

type adviceResult struct {
	status, source, modelVersion, analysis, safetyNotice, citationMode, reason, reasonCode string
	suggestions                                                                            []string
	actions                                                                                []model.SuggestionAction
	citations                                                                              []model.Citation
	degraded                                                                               bool
	retryable                                                                              bool
	llmCalled                                                                              bool
	safetyRetries                                                                          int
	latencyMs                                                                              int
}

func normalizeSuggestions(list []string) ([]string, bool) {
	out := make([]string, 0, len(list))
	for i, raw := range list {
		text := strings.TrimSpace(raw)
		if text == "" {
			continue
		}
		if !ai.IsNumbered(text) {
			text = fmt.Sprintf("%d. %s", i+1, text)
		}
		out = append(out, clampText(text, 300))
	}
	if len(out) == 0 {
		return nil, false
	}
	return out, true
}

func validateAdviceResult(r adviceResult) bool {
	if strings.TrimSpace(r.analysis) == "" || len([]rune(r.analysis)) > 300 {
		return false
	}
	if len(r.suggestions) == 0 {
		return false
	}
	for _, s := range r.suggestions {
		if !ai.IsNumbered(s) {
			return false
		}
	}
	if len(r.actions) == 0 {
		return false
	}
	for i, a := range r.actions {
		if strings.TrimSpace(a.Action) == "" || strings.TrimSpace(a.Object) == "" ||
			strings.TrimSpace(a.Frequency) == "" || strings.TrimSpace(a.Deadline) == "" {
			return false
		}
		r.actions[i].Index = i + 1
	}
	if !ai.CheckOutput(r.analysis + " " + strings.Join(r.suggestions, " ")).OK {
		return false
	}
	return true
}

func localAdvice(ctx adviceContext, hits []model.KnowledgeHit, reason string, status string) adviceResult {
	top := ctx.Mechanism.Faults[0]
	eqName := ctx.Equipment.Name
	if eqName == "" {
		eqName = ctx.Equipment.ID.String()
	}
	analysis := fmt.Sprintf("工况 %s；%s 置信度 %.2f（%s）。", ctx.Mechanism.Condition, top.Name, top.Probability, top.ConfidenceLabel)
	if len(top.Evidence) > 0 {
		analysis += "证据：" + top.Evidence[0] + "。"
	}
	if ctx.Mechanism.Mock {
		analysis += "结论来自机理规则桩 " + ctx.Mechanism.ModelVersion + "，非训练模型。"
	} else {
		analysis += "结论来自机理模型 " + ctx.Mechanism.ModelVersion + "。"
	}
	analysis = clampText(analysis, 300)
	actions := actionsFor(top.FaultCode, eqName)
	suggestions := make([]string, 0, len(actions))
	for i, a := range actions {
		suggestions = append(suggestions, fmt.Sprintf("%d. %s，对象：%s；频次：%s；时限：%s。", i+1, a.Action, a.Object, a.Frequency, a.Deadline))
	}
	cites := make([]model.Citation, 0, len(hits))
	for _, h := range hits {
		cites = append(cites, h.Citation)
	}
	mode := model.CitationModeGeneral
	if len(cites) > 0 {
		mode = model.CitationModeKB
	}
	return adviceResult{
		status: status, source: model.AiSourceRules, modelVersion: ctx.Mechanism.ModelVersion,
		analysis: analysis, suggestions: suggestions, actions: actions,
		safetyNotice: ai.SafetyNotice(analysis + " " + top.Name), citationMode: mode, citations: cites,
		degraded: status != model.AiStatusOK, reason: reason, retryable: status == model.AiStatusDegraded,
	}
}

func actionsFor(code, equipment string) []model.SuggestionAction {
	templates := [][4]string{
		{"复测并记录振动与温度", equipment + " 轴承/驱动端", "每 8 小时 1 次", "48 小时内完成趋势复核"},
		{"检查润滑脂/润滑油状态并补充或更换", equipment + " 轴承润滑点", "每 7 日 1 次", "3 个工作日内完成首次检查"},
	}
	switch code {
	case "BEARING_WEAR":
	case "GEAR_TOOTH_BREAKAGE":
		templates = [][4]string{
			{"复测齿轮箱振动边带与温升", equipment + " 齿轮箱", "每 4 小时 1 次", "24 小时内完成复核"},
			{"取样检查润滑油金属颗粒并安排停机开箱检查", equipment + " 齿轮箱润滑系统", "每 24 小时 1 次", "7 日内完成停机检查"},
		}
	case "MISALIGNMENT":
		templates = [][4]string{{"激光对中复测并紧固地脚螺栓", equipment + " 联轴器及地脚", "每 24 小时 1 次", "72 小时内完成"}}
	case "IMBALANCE":
		templates = [][4]string{{"检查叶轮结垢/缺损并安排动平衡复核", equipment + " 转子与叶轮", "每 24 小时 1 次", "7 日内完成"}}
	case "LUBRICATION_FAILURE":
		templates = [][4]string{{"检查油位油质并按周期换油", equipment + " 润滑系统", "每 8 小时 1 次", "24 小时内完成取样"}}
	case "COOLING_BLOCKAGE":
		templates = [][4]string{{"清理冷却器/滤网并复测温升", equipment + " 冷却系统", "每 8 小时 1 次", "48 小时内完成清理"}}
	case "SEAL_LEAK":
		templates = [][4]string{{"检查机械密封/法兰泄漏并记录泄漏量", equipment + " 密封与法兰", "每 4 小时 1 次", "当班内完成隔离处置"}}
	case "MOTOR_OVERLOAD":
		templates = [][4]string{{"复测电流电压与负载并核对工况", equipment + " 电机及供电回路", "每 2 小时 1 次", "当班内完成负载复核"}}
	}
	out := make([]model.SuggestionAction, 0, len(templates))
	for i, t := range templates {
		text := fmt.Sprintf("%s，对象：%s；频次：%s；时限：%s。", t[0], t[1], t[2], t[3])
		out = append(out, model.SuggestionAction{Index: i + 1, Action: t[0], Object: t[1], Frequency: t[2], Deadline: t[3], Text: text})
	}
	return out
}


// latestEligibleMechanism 取该设备最近一次有效诊断的机理结论。
// 故障/告警入口本身不带工况，直接合成 mechanism 会让 AI 只能给通用建议；
// 复用最近有效诊断后即可正常调用模型。
func (s *Service) latestEligibleMechanism(ctx context.Context, equipmentID model.ID) (model.MechanismResult, bool) {
	var d model.AIDiagnosis
	if err := s.Store.DB.WithContext(ctx).Where("equipment_id = ?", equipmentID).Order("id desc").First(&d).Error; err != nil {
		return model.MechanismResult{}, false
	}
	if d.MechanismJSON == "" {
		return model.MechanismResult{}, false
	}
	var m model.MechanismResult
	if err := json.Unmarshal([]byte(d.MechanismJSON), &m); err != nil {
		return model.MechanismResult{}, false
	}
	if !m.DiagnosisEligible || len(m.Faults) == 0 {
		return model.MechanismResult{}, false
	}
	return m, true
}

func (s *Service) GenerateAdvice(ctx context.Context, p *auth.Principal, in model.AdviceGenerateRequest, m Meta, attempt int) (model.AdviceOut, *model.AppError) {
	actx, aerr := s.resolveAdviceContext(ctx, p, in)
	if aerr != nil {
		if aerr.Code == model.CodeMechanismRequired {
			m.Actor = p
			_ = s.Store.Tx(ctx, func(tx *gorm.DB) error {
				target := ""
				if actx.Fault != nil {
					target = actx.Fault.ID.String()
				} else if actx.Diagnosis != nil {
					target = actx.Diagnosis.ID.String()
				} else if actx.Alarm != nil {
					target = actx.Alarm.ID.String()
				}
				var org *model.ID
				if actx.Equipment.OrgID != 0 {
					id := actx.Equipment.OrgID
					org = &id
				}
				return writeAudit(tx, m, "AI_ADVICE", "ai_advice", target, org, nil,
					map[string]any{"status": "REJECTED", "llmCalled": false, "degradedReasonCode": "MECHANISM_REQUIRED"})
			})
		}
		return model.AdviceOut{}, aerr
	}
	started := time.Now()
	inputText := actx.Equipment.Name + " " + actx.Equipment.Type
	if actx.Fault != nil {
		inputText += " " + actx.Fault.FaultName + " " + actx.Fault.Description
	}
	var result adviceResult
	if safety := ai.CheckInput(inputText); !safety.OK {
		result = adviceResult{status: model.AiStatusBlocked, source: model.AiSourceRules, modelVersion: "safety-guard-v1",
			analysis: "请求包含带电或超范围作业描述，已拦截，未调用大模型。", safetyNotice: ai.SafetyNotice(inputText),
			citationMode: model.CitationModeGeneral, degraded: true, reason: "安全拦截：未生成内容", retryable: false}
	} else {
		hits, _, raerr := s.retrieveKnowledge(ctx, adviceRetrievalQuery(actx), in.KnowledgeBaseIDs, 3)
		if raerr != nil {
			return model.AdviceOut{}, raerr
		}
		if s.AI.Enabled() {
			callCtx, cancel := context.WithTimeout(ctx, s.Cfg.AITimeout)
			res, err := s.AI.Diagnose(callCtx, ai.DiagnosisAIRequest{
				EquipmentID: actx.Equipment.ID.String(), EquipmentName: actx.Equipment.Name,
				EquipmentType: actx.Equipment.Type, Condition: actx.Mechanism.Condition,
				Telemetry: actx.Telemetry, Alarms: actx.Alarms, Mechanism: actx.Mechanism,
				KnowledgeBaseIDs: append([]string{}, in.KnowledgeBaseIDs...), WebEnabled: false, TopK: 3,
			})
			cancel()
			if err != nil {
				// 首调失败常见于瞬时超时或熔断半开：重试一次再降级，避免"直接生成失败、点重试却成功"
				retryCtx, retryCancel := context.WithTimeout(ctx, s.Cfg.AITimeout)
				res, err = s.AI.Diagnose(retryCtx, ai.DiagnosisAIRequest{
					EquipmentID: actx.Equipment.ID.String(), EquipmentName: actx.Equipment.Name,
					EquipmentType: actx.Equipment.Type, Condition: actx.Mechanism.Condition,
					Telemetry: actx.Telemetry, Alarms: actx.Alarms, Mechanism: actx.Mechanism,
					KnowledgeBaseIDs: append([]string{}, in.KnowledgeBaseIDs...), WebEnabled: false, TopK: 3,
				})
				retryCancel()
			}
			if err != nil {
				code := "LLM_UNAVAILABLE"
				if errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "deadline") {
					code = "LLM_TIMEOUT"
				}
				result = localAdvice(actx, hits, "AI 服务暂不可用："+code+"，已返回规则建议", model.AiStatusDegraded)
			} else if res.Status == model.AiStatusBlocked {
				result = adviceResult{status: model.AiStatusBlocked, source: model.AiSourceRules, modelVersion: "safety-guard-v1",
					analysis: "请求命中安全规则，已拦截，未生成危险操作步骤。", safetyNotice: ai.SafetyNotice(inputText),
					citationMode: model.CitationModeGeneral, degraded: true, reason: "安全拦截：未生成内容"}
			} else {
				actions := make([]model.SuggestionAction, 0, len(res.Actions))
				for _, a := range res.Actions {
					actions = append(actions, model.SuggestionAction{Index: a.Index, Action: a.Action, Object: a.Object, Frequency: a.Frequency, Deadline: a.Deadline, Text: a.Text})
				}
				sugs, ok := normalizeSuggestions(res.Suggestions)
				cites, badCitation := whitelistAICitations(res.Citations, hits)
				if res.Degraded && res.Status == model.AiStatusDegraded && res.Analysis != "" && ok && len(actions) > 0 {
					reason := res.DegradedReason
					if reason == "" {
						reason = "AI 生成失败：模型降级，已返回规则建议"
					}
					if !strings.Contains(reason, "AI 生成失败") {
						reason = "AI 生成失败：" + reason
					}
					mode := model.CitationModeGeneral
					if len(cites) > 0 {
						mode = model.CitationModeKB
					}
					result = adviceResult{status: model.AiStatusDegraded, source: model.AiSourceRules, modelVersion: res.ModelVersion,
						analysis: res.Analysis, suggestions: sugs, actions: actions, safetyNotice: res.SafetyNotice,
						citationMode: mode, citations: cites, degraded: true, reason: reason,
						reasonCode: res.DegradedReasonCode, retryable: true, llmCalled: res.LlmCalled}
					if result.safetyNotice == "" {
						result.safetyNotice = ai.SafetyNotice(result.analysis)
					}
				} else {
					result = adviceResult{status: model.AiStatusOK, source: model.AiSourceModel, modelVersion: res.ModelVersion,
						analysis: clampText(res.Analysis, 300), suggestions: sugs, actions: actions,
						safetyNotice: res.SafetyNotice, citationMode: model.CitationModeKB, citations: cites,
						reasonCode: res.DegradedReasonCode, llmCalled: res.LlmCalled}
					if badCitation != "" {
						result = localAdvice(actx, hits, "AI 生成失败：CITATION_OUT_OF_SCOPE（"+badCitation+"），已返回规则建议", model.AiStatusDegraded)
						result.llmCalled, result.reasonCode = res.LlmCalled, "CITATION_OUT_OF_SCOPE"
					} else if !validateAdviceResult(result) {
						result = localAdvice(actx, hits, "AI 生成失败：OUTPUT_INCOMPLETE，已返回规则建议", model.AiStatusDegraded)
						result.llmCalled, result.reasonCode = res.LlmCalled, "OUTPUT_INCOMPLETE"
					} else if len(cites) == 0 {
						result.citations = citationsFromHits(hits)
						result.citationMode = model.CitationModeKB
						if len(result.citations) == 0 {
							result.citationMode = model.CitationModeGeneral
						}
					}
				}
			}
		} else {
			result = localAdvice(actx, hits, "AI 生成失败：LLM_NOT_CONFIGURED，已返回规则建议", model.AiStatusDegraded)
		}
	}
	if result.status != model.AiStatusBlocked && !validateAdviceResult(result) {
		// A local rule template must still be complete. If it is not, the
		// status is FAILED, never a fabricated OK.
		result = localAdvice(actx, nil, "AI 生成失败：规则建议生成失败", model.AiStatusFailed)
		if !validateAdviceResult(result) {
			return model.AdviceOut{}, model.NewError(500, model.CodeInternal, "规则建议不完整")
		}
	}
	now := time.Now().UTC()
	advice := model.AIAdvice{
		AdviceNo: nextBusinessNo("A"), OrgID: actx.Equipment.OrgID, EquipmentID: actx.Equipment.ID,
		Status: result.status, Source: result.source, ModelVersion: result.modelVersion,
		Analysis: result.analysis, Suggestions: model.StringList(result.suggestions),
		Actions: model.ActionList(result.actions), SafetyNotice: result.safetyNotice,
		Citations: model.CitationList(result.citations), CitationMode: result.citationMode,
		DegradedReason: clampText(result.reason, 255), Retryable: result.retryable,
		SafetyRetries: result.safetyRetries, LatencyMs: int(time.Since(started).Milliseconds()),
		OutputHash: outputHash(result.analysis, strings.Join(result.suggestions, "|")),
		Attempt:    attempt, CreatedBy: p.UserID, CreatedAt: now, UpdatedAt: now,
	}
	if actx.Diagnosis != nil {
		advice.DiagnosisID = &actx.Diagnosis.ID
	}
	if actx.Fault != nil {
		advice.FaultID = &actx.Fault.ID
		advice.AlarmID = actx.Fault.AlarmID
	}
	if actx.Alarm != nil {
		advice.AlarmID = &actx.Alarm.ID
	}
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		if err := tx.Create(&advice).Error; err != nil {
			return err
		}
		if err := s.writeEquipmentEvent(tx, actx.Equipment, model.ArchiveAdvice, "ADVICE", advice.ID.String(), "AI 检修建议", advice.Analysis, now); err != nil {
			return err
		}
		return writeAudit(tx, m, "AI_ADVICE", "ai_advice", advice.ID.String(), &actx.Equipment.OrgID, nil,
			map[string]any{
				"status": advice.Status, "source": advice.Source, "analysisLength": len([]rune(advice.Analysis)),
				"citationIds": citationIDs(result.citations), "modelVersion": advice.ModelVersion,
				"provider": providerOf(advice.ModelVersion), "llmCalled": result.llmCalled,
				"durationMs": advice.LatencyMs, "degraded": advice.DegradedReason != "",
				"degradedReasonCode": adviceReasonCode(result.reasonCode, advice.DegradedReason), "retryable": advice.Retryable,
				"diagnosisId": strPtrOrNil(advice.DiagnosisID), "faultId": strPtrOrNil(advice.FaultID), "alarmId": strPtrOrNil(advice.AlarmID),
			})
	})
	if err != nil {
		return model.AdviceOut{}, model.NewError(500, model.CodeInternal, "保存 AI 建议失败")
	}
	return adviceOut(advice), nil
}

func adviceRetrievalQuery(ctx adviceContext) string {
	parts := []string{ctx.Equipment.Name, ctx.Equipment.Type, ctx.Mechanism.Condition}
	for i := range ctx.Mechanism.Faults {
		if ctx.Mechanism.Faults[i].Evidence == nil {
			ctx.Mechanism.Faults[i].Evidence = []string{}
		}
	}
	for _, f := range ctx.Mechanism.Faults {
		parts = append(parts, f.Name, f.FaultCode)
	}
	return strings.Join(parts, " ")
}

func whitelistAICitations(list []ai.AIResponseCitation, hits []model.KnowledgeHit) ([]model.Citation, string) {
	allowed := make(map[string]model.Citation, len(hits))
	for _, h := range hits {
		allowed[h.Citation.ChunkID] = h.Citation
	}
	out := make([]model.Citation, 0, len(list))
	for _, c := range list {
		if hit, ok := allowed[c.ChunkID]; ok {
			out = append(out, hit)
		} else if c.ChunkID != "" {
			return out, c.ChunkID
		}
	}
	return out, ""
}

func citationsFromHits(hits []model.KnowledgeHit) []model.Citation {
	out := make([]model.Citation, 0, len(hits))
	for _, h := range hits {
		out = append(out, h.Citation)
	}
	return out
}

func adviceOut(row model.AIAdvice) model.AdviceOut {
	cites := []model.Citation(row.Citations)
	if cites == nil {
		cites = []model.Citation{}
	}
	acts := []model.SuggestionAction(row.Actions)
	if acts == nil {
		acts = []model.SuggestionAction{}
	}
	return model.AdviceOut{
		ID: row.ID.String(), AdviceNo: row.AdviceNo, EquipmentID: row.EquipmentID.String(),
		DiagnosisID: strPtrOrNil(row.DiagnosisID), FaultID: strPtrOrNil(row.FaultID), AlarmID: strPtrOrNil(row.AlarmID),
		Status: row.Status, Source: row.Source, ModelVersion: row.ModelVersion, Analysis: row.Analysis,
		Suggestions: []string(row.Suggestions), Actions: acts, SafetyNotice: row.SafetyNotice,
		Citations: cites, CitationMode: row.CitationMode, Degraded: row.DegradedReason != "",
		DegradedReason: row.DegradedReason, Retryable: row.Retryable, SafetyRetries: row.SafetyRetries,
		LatencyMs: row.LatencyMs, GeneratedAt: timeString(row.UpdatedAt), CreatedAt: timeString(row.CreatedAt),
	}
}

type AdviceFilter struct {
	EquipmentID string
	AlarmID     string
	FaultID     string
	DiagnosisID string
	Status      string
	Page        int
	Size        int
}

func (s *Service) ListAdvices(ctx context.Context, p *auth.Principal, f AdviceFilter) (model.Page[model.AdviceOut], *model.AppError) {
	page, size, aerr := pagination(f.Page, f.Size)
	if aerr != nil {
		return model.Page[model.AdviceOut]{}, aerr
	}
	if f.Status != "" && !validEnum(f.Status, []string{model.AiStatusOK, model.AiStatusDegraded, model.AiStatusFailed, model.AiStatusBlocked, model.AiStatusNoHit, model.AiStatusNoMechanism}) {
		return model.Page[model.AdviceOut]{}, model.FieldError("status", "ENUM", "status 不合法")
	}
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.Page[model.AdviceOut]{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	q := s.applyEquipmentScope(s.Store.DB.WithContext(ctx).Model(&model.AIAdvice{}), sc, "org_id")
	if f.EquipmentID != "" {
		eq, aerr := s.loadEquipmentInScope(ctx, p, f.EquipmentID)
		if aerr != nil {
			return model.Page[model.AdviceOut]{}, aerr
		}
		q = q.Where("equipment_id = ?", eq.ID)
	}
	for _, pair := range [][2]string{{"alarm_id", f.AlarmID}, {"fault_id", f.FaultID}, {"diagnosis_id", f.DiagnosisID}} {
		if pair[1] != "" {
			id, aerr := pathID(pair[1])
			if aerr != nil {
				return model.Page[model.AdviceOut]{}, aerr
			}
			q = q.Where(pair[0]+" = ?", id)
		}
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return model.Page[model.AdviceOut]{}, model.NewError(500, model.CodeInternal, "查询建议失败")
	}
	var rows []model.AIAdvice
	if err := q.Order("created_at desc, id desc").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return model.Page[model.AdviceOut]{}, model.NewError(500, model.CodeInternal, "查询建议失败")
	}
	items := make([]model.AdviceOut, 0, len(rows))
	for _, r := range rows {
		items = append(items, adviceOut(r))
	}
	return model.Page[model.AdviceOut]{Items: items, Total: total, Page: page, Size: size}, nil
}

func (s *Service) GetAdvice(ctx context.Context, p *auth.Principal, rawID string) (model.AdviceOut, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.AdviceOut{}, aerr
	}
	var row model.AIAdvice
	if err := s.Store.DB.WithContext(ctx).Where("id = ?", id).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.AdviceOut{}, model.NotFound("建议不存在")
		}
		return model.AdviceOut{}, model.NewError(500, model.CodeInternal, "查询建议失败")
	}
	if _, aerr := s.loadEquipmentInScope(ctx, p, row.EquipmentID.String()); aerr != nil {
		return model.AdviceOut{}, aerr
	}
	return adviceOut(row), nil
}

func (s *Service) RetryAdvice(ctx context.Context, p *auth.Principal, rawID string, m Meta) (model.AdviceOut, *model.AppError) {
	id, aerr := pathID(rawID)
	if aerr != nil {
		return model.AdviceOut{}, aerr
	}
	var row model.AIAdvice
	if err := s.Store.DB.WithContext(ctx).Where("id = ?", id).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.AdviceOut{}, model.NotFound("建议不存在")
		}
		return model.AdviceOut{}, model.NewError(500, model.CodeInternal, "查询建议失败")
	}
	if _, aerr := s.loadEquipmentInScope(ctx, p, row.EquipmentID.String()); aerr != nil {
		return model.AdviceOut{}, aerr
	}
	in := model.AdviceGenerateRequest{}
	if row.DiagnosisID != nil {
		in.DiagnosisID = row.DiagnosisID.String()
	} else if row.FaultID != nil {
		in.FaultID = row.FaultID.String()
	} else if row.AlarmID != nil {
		in.AlarmID = row.AlarmID.String()
	} else {
		return model.AdviceOut{}, model.FieldError("id", "NO_CONTEXT", "建议缺少可重试上下文")
	}
	return s.GenerateAdvice(ctx, p, in, m, row.Attempt+1)
}
