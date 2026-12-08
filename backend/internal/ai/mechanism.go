package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

const (
	StubVersion = "rules-stub-v1"
	ConfirmAt   = 0.75
	ObserveAt   = 0.60
)

type Observation struct {
	PointID   string  `json:"pointId,omitempty"`
	ParamCode string  `json:"paramCode,omitempty"`
	Name      string  `json:"name,omitempty"`
	Value     float64 `json:"value"`
	Unit      string  `json:"unit,omitempty"`
	Threshold float64 `json:"threshold,omitempty"`
	Direction string  `json:"direction,omitempty"`
	Quality   string  `json:"quality,omitempty"`
}

type AlarmObservation struct {
	AlarmID        string  `json:"alarmId"`
	Level          string  `json:"level"`
	Type           string  `json:"type"`
	ParamCode      string  `json:"paramCode"`
	Value          float64 `json:"value"`
	ThresholdValue float64 `json:"thresholdValue"`
	Message        string  `json:"message"`
	TS             string  `json:"ts"`
}

type MechanismInput struct {
	EquipmentID   string
	EquipmentName string
	EquipmentType string
	Condition     string
	SpeedHz       *float64
	Telemetry     []Observation
	Alarms        []AlarmObservation
	MockScenario  string
}

type MechanismAdapter struct {
	Mode      string
	RemoteURL string
	Timeout   time.Duration
	Client    *http.Client
}

func conflictLabel(p float64) string { return model.ConfidenceFor(p) }

// Analyze returns a normalized mechanism result. Stub/mock results are always
// marked mock=true and never claim a trained-model accuracy.
func (a MechanismAdapter) Analyze(ctx context.Context, in MechanismInput) model.MechanismResult {
	mode := strings.ToLower(strings.TrimSpace(a.Mode))
	if mode == "" {
		mode = "stub"
	}
	if mode != "remote" && strings.TrimSpace(in.MockScenario) != "" {
		return mockScenario(in)
	}
	if mode == "remote" {
		if strings.TrimSpace(a.RemoteURL) == "" {
			res := stub(in, model.MechanismModeStubFallback)
			res.FallbackReason = "MODEL_SERVICE_UNAVAILABLE"
			res.Notes = append(res.Notes, "未配置机理服务地址，已使用平台内置诊断规则")
			return res
		}
		if res, err := a.remote(ctx, in); err == nil {
			return res
		}
		res := stub(in, model.MechanismModeStubFallback)
		res.FallbackReason = "MODEL_SERVICE_UNAVAILABLE"
		res.Notes = append(res.Notes, "机理服务不可用，已使用平台内置诊断规则")
		return res
	}
	return stub(in, model.MechanismModeStub)
}

func conditionFor(in MechanismInput) string {
	raw := strings.ToUpper(strings.TrimSpace(in.Condition))
	raw = strings.ReplaceAll(raw, " ", "")
	if raw != "" {
		if strings.HasSuffix(raw, "HZ") {
			raw = strings.TrimSuffix(raw, "HZ")
		}
		if v, err := parseFloat(raw); err == nil {
			return matchCondition(v)
		}
	}
	if in.SpeedHz != nil {
		return matchCondition(*in.SpeedHz)
	}
	return "UNKNOWN"
}

func matchCondition(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "UNKNOWN"
	}
	for _, target := range []float64{20, 30, 40} {
		if math.Abs(v-target) <= target*0.05+1e-9 {
			return fmt.Sprintf("%dHZ", int(target))
		}
	}
	return "UNKNOWN"
}

func parseFloat(s string) (float64, error) {
	var v float64
	_, err := fmt.Sscanf(s, "%f", &v)
	return v, err
}

func mockScenario(in MechanismInput) model.MechanismResult {
	p := 0.55
	switch in.MockScenario {
	case "GEAR_TOOTH_082":
		p = 0.82
	case "GEAR_TOOTH_065":
		p = 0.65
	case "GEAR_TOOTH_055":
		p = 0.55
	}
	name := in.EquipmentName
	if name == "" {
		name = "设备"
	}
	return model.MechanismResult{
		Mode: model.MechanismModeStub, Mock: true, ModelVersion: StubVersion,
		Condition: "30HZ", DiagnosisEligible: p >= ObserveAt,
		Faults: []model.MechanismCandidate{{
			FaultCode: "GEAR_TOOTH_BREAKAGE", Name: "齿轮断齿",
			Probability: p, ConfidenceLabel: conflictLabel(p),
			Evidence: []string{fmt.Sprintf("%s 振动频谱出现齿轮啮合频率边带，置信度 %.2f", name, p)},
			Severity: severityFor(p),
		}},
		Notes:  []string{"当前结论由平台内置诊断规则生成，仅供验收参考"},
		Source: "RULE_STUB",
	}
}

func stub(in MechanismInput, mode string) model.MechanismResult {
	condition := conditionFor(in)
	res := model.MechanismResult{
		Mode: mode, Mock: true, ModelVersion: StubVersion, Condition: condition,
		Faults: []model.MechanismCandidate{}, Source: "RULE_STUB",
	}
	if mode == model.MechanismModeStubFallback {
		res.Source = "RULE_STUB_FALLBACK"
	}
	if condition == "UNKNOWN" {
		res.Notes = append(res.Notes, "工况未知或超出 20/30/40Hz ±5%，仅展示数据，不进行故障推理")
		return res
	}
	candidates := map[string]model.MechanismCandidate{}
	add := func(c model.MechanismCandidate) {
		c.Probability = math.Max(0, math.Min(1, c.Probability))
		c.ConfidenceLabel = conflictLabel(c.Probability)
		c.Severity = severityFor(c.Probability)
		if old, ok := candidates[c.FaultCode]; !ok || c.Probability > old.Probability {
			candidates[c.FaultCode] = c
		}
	}
	obs := 0
	for _, item := range in.Telemetry {
		obs++
		kind := classify(item.ParamCode + " " + item.Name)
		if strings.EqualFold(item.Quality, "BAD") || strings.EqualFold(item.Quality, "FLAT_VALUES") {
			add(model.MechanismCandidate{FaultCode: "SENSOR_FAULT", Name: "传感器异常/恒值", Probability: 0.88,
				Evidence: []string{fmt.Sprintf("%s 质量位 %s", firstNonEmpty(item.ParamCode, item.Name, "测点"), item.Quality)}})
			continue
		}
		if item.Threshold == 0 {
			continue
		}
		low := strings.EqualFold(item.Direction, "LOW") || strings.EqualFold(item.Direction, "LT")
		breached := item.Value > item.Threshold
		if low {
			breached = item.Value < item.Threshold
		}
		if !breached {
			continue
		}
		span := math.Max(math.Abs(item.Threshold)*0.2, 1)
		ratio := math.Min(math.Abs(item.Value-item.Threshold)/span, 1)
		base := 0.68 + 0.22*ratio
		templates := faultTemplates(kind)
		for i, t := range templates {
			p := math.Max(0.40, math.Min(0.95, base*t.weight-float64(i)*0.06))
			add(model.MechanismCandidate{FaultCode: t.code, Name: t.name, Probability: p,
				Evidence: []string{fmt.Sprintf("%s %s 当前 %.4g%s，%s阈值 %.4g%s",
					firstNonEmpty(in.EquipmentName, "设备"), firstNonEmpty(item.ParamCode, item.Name, "测点"),
					item.Value, item.Unit, map[bool]string{true: "低于", false: "超过"}[low], item.Threshold, item.Unit)}})
		}
	}
	for _, alarm := range in.Alarms {
		kind := classify(alarm.ParamCode)
		base := 0.60
		switch strings.ToUpper(alarm.Level) {
		case model.LevelWarning:
			base = 0.62
		case model.LevelAlarm:
			base = 0.74
		case model.LevelCritical:
			base = 0.86
		case model.LevelStop:
			base = 0.92
		}
		for i, t := range faultTemplates(kind) {
			p := math.Max(0.40, math.Min(0.95, base*t.weight-float64(i)*0.05))
			add(model.MechanismCandidate{FaultCode: t.code, Name: t.name, Probability: p,
				Evidence: []string{fmt.Sprintf("%s 存在 %s 告警（%s）", firstNonEmpty(in.EquipmentName, "设备"), alarm.Level, firstNonEmpty(alarm.ParamCode, "测点"))}})
		}
	}
	for _, c := range candidates {
		res.Faults = append(res.Faults, c)
	}
	sortCandidates(res.Faults)
	if len(res.Faults) > 3 {
		res.Faults = res.Faults[:3]
	}
	top := 0.0
	if len(res.Faults) > 0 {
		top = res.Faults[0].Probability
	}
	res.DiagnosisEligible = len(res.Faults) > 0 && top >= ObserveAt
	if obs == 0 && len(in.Alarms) == 0 {
		res.Notes = append(res.Notes, "未采集到有效测点或告警证据，仅记录工况")
	} else if len(res.Faults) == 0 {
		res.Notes = append(res.Notes, "未发现越限或有效告警，暂无故障结论")
	} else {
		res.Notes = append(res.Notes, "平台内置诊断规则依据测点与告警生成候选，未使用训练模型")
	}
	return res
}

type template struct {
	code   string
	name   string
	weight float64
}

func faultTemplates(kind string) []template {
	switch kind {
	case "VIBRATION":
		return []template{{"BEARING_WEAR", "轴承磨损/点蚀", 1.0}, {"MISALIGNMENT", "联轴器对中不良", 0.9}, {"IMBALANCE", "转子不平衡", 0.84}}
	case "TEMPERATURE":
		return []template{{"LUBRICATION_FAILURE", "润滑不良", 1.0}, {"COOLING_BLOCKAGE", "冷却系统堵塞", 0.9}, {"BEARING_WEAR", "轴承磨损导致温升", 0.84}}
	case "PRESSURE":
		return []template{{"SEAL_LEAK", "密封泄漏", 1.0}, {"DISCHARGE_BLOCKAGE", "出口管路堵塞", 0.9}}
	case "CURRENT":
		return []template{{"MOTOR_OVERLOAD", "电机过载", 1.0}, {"WINDING_FAULT", "绕组故障", 0.88}}
	case "FLOW":
		return []template{{"SEAL_LEAK", "密封泄漏导致流量下降", 1.0}, {"FILTER_BLOCKAGE", "过滤器/管路堵塞", 0.9}}
	case "SPEED":
		return []template{{"SPEED_DEVIATION", "转速偏离工况", 1.0}}
	default:
		return []template{{"PROCESS_ANOMALY", "工艺参数异常", 1.0}}
	}
}

func classify(text string) string {
	up := strings.ToUpper(text)
	switch {
	case strings.Contains(up, "VIB") || strings.Contains(text, "振动") || strings.Contains(text, "加速度"):
		return "VIBRATION"
	case strings.Contains(up, "TEMP") || strings.Contains(up, "TMP") || strings.Contains(text, "温度") || strings.Contains(text, "温升"):
		return "TEMPERATURE"
	case strings.Contains(up, "PRESS") || strings.Contains(up, "PRES") || strings.Contains(text, "压力") || strings.Contains(text, "压差"):
		return "PRESSURE"
	case strings.Contains(up, "CURR") || strings.Contains(up, "AMP") || strings.Contains(text, "电流"):
		return "CURRENT"
	case strings.Contains(up, "FLOW") || strings.Contains(text, "流量"):
		return "FLOW"
	case strings.Contains(up, "SPEED") || strings.Contains(up, "RPM") || strings.Contains(text, "转速"):
		return "SPEED"
	default:
		return "GENERIC"
	}
}

func severityFor(p float64) string {
	switch {
	case p >= 0.90:
		return model.SeverityCritical
	case p >= 0.75:
		return model.SeverityHigh
	case p >= 0.60:
		return model.SeverityMedium
	default:
		return model.SeverityLow
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func sortCandidates(list []model.MechanismCandidate) {
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && list[j].Probability > list[j-1].Probability; j-- {
			list[j], list[j-1] = list[j-1], list[j]
		}
	}
}

func (a MechanismAdapter) remote(ctx context.Context, in MechanismInput) (model.MechanismResult, error) {
	timeout := a.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	client := a.Client
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}
	body, _ := json.Marshal(map[string]any{
		"equipmentId": in.EquipmentID, "equipmentName": in.EquipmentName,
		"equipmentType": in.EquipmentType, "condition": in.Condition,
		"speedHz": in.SpeedHz, "telemetry": in.Telemetry, "alarms": in.Alarms,
	})
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, a.RemoteURL, bytes.NewReader(body))
	if err != nil {
		return model.MechanismResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return model.MechanismResult{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return model.MechanismResult{}, fmt.Errorf("mechanism status %d", resp.StatusCode)
	}
	var raw struct {
		Mode         string `json:"mode"`
		ModelVersion string `json:"modelVersion"`
		Condition    string `json:"condition"`
		Faults       []struct {
			FaultCode   string   `json:"faultCode"`
			Name        string   `json:"name"`
			Probability float64  `json:"probability"`
			Evidence    []string `json:"evidence"`
			Severity    string   `json:"severity"`
		} `json:"faults"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return model.MechanismResult{}, err
	}
	res := model.MechanismResult{Mode: raw.Mode, ModelVersion: raw.ModelVersion, Condition: raw.Condition, Source: "MODEL", Faults: []model.MechanismCandidate{}}
	if res.Mode == "" {
		res.Mode = model.MechanismModeModel
	}
	res.Mock = res.Mode != model.MechanismModeModel
	for _, f := range raw.Faults {
		res.Faults = append(res.Faults, model.MechanismCandidate{FaultCode: f.FaultCode, Name: f.Name,
			Probability: f.Probability, ConfidenceLabel: conflictLabel(f.Probability), Evidence: f.Evidence, Severity: firstNonEmpty(f.Severity, severityFor(f.Probability))})
	}
	sortCandidates(res.Faults)
	if len(res.Faults) > 3 {
		res.Faults = res.Faults[:3]
	}
	res.DiagnosisEligible = len(res.Faults) > 0 && res.Condition != "UNKNOWN" && res.Faults[0].Probability >= ObserveAt
	return res, nil
}
