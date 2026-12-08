package model

import "encoding/json"

// OptionalString distinguishes an absent JSON field from an explicit null.
// The equipment healthStatus field is read-only, so even null must be
// rejected with READ_ONLY_FIELD instead of silently ignored.
type OptionalString struct {
	Present bool
	Value   *string
}

func (o OptionalString) MarshalJSON() ([]byte, error) {
	if !o.Present || o.Value == nil {
		return []byte("null"), nil
	}
	return json.Marshal(*o.Value)
}

func (o *OptionalString) UnmarshalJSON(b []byte) error {
	o.Present = true
	if string(b) == "null" {
		o.Value = nil
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	o.Value = &s
	return nil
}

// Page is the paginated envelope mandated by openapi.yaml.
type Page[T any] struct {
	Items []T   `json:"items"`
	Total int64 `json:"total"`
	Page  int   `json:"page"`
	Size  int   `json:"size"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	OrgID    string `json:"orgId,omitempty"`
}

type UserOut struct {
	ID          string   `json:"id"`
	Username    string   `json:"username"`
	DisplayName string   `json:"displayName"`
	OrgID       string   `json:"orgId"`
	OrgName     string   `json:"orgName,omitempty"`
	Roles       []string `json:"roles"`
}

type MenuItem struct {
	ID           string     `json:"id"`
	Code         string     `json:"code,omitempty"`
	ParentCode   *string    `json:"parentCode"`
	Title        string     `json:"title"`
	Path         string     `json:"path,omitempty"`
	Icon         string     `json:"icon,omitempty"`
	Sort         int        `json:"sort"`
	Permission   string     `json:"permission"`
	PlatformCode string     `json:"platformCode,omitempty"`
	Visible      bool       `json:"visible"`
	Children     []MenuItem `json:"children,omitempty"`
}

type Session struct {
	Token       string     `json:"token"`
	ExpiresAt   string     `json:"expiresAt"`
	User        UserOut    `json:"user"`
	Permissions []string   `json:"permissions"`
	Menus       []MenuItem `json:"menus"`
}

type MeResponse struct {
	User        UserOut    `json:"user"`
	Permissions []string   `json:"permissions"`
	Menus       []MenuItem `json:"menus"`
}

type OrgNodeOut struct {
	ID       string       `json:"id"`
	ParentID *string      `json:"parentId"`
	Name     string       `json:"name"`
	Code     string       `json:"code"`
	Path     string       `json:"path,omitempty"`
	Level    int          `json:"level"`
	Children []OrgNodeOut `json:"children,omitempty"`
}

type OrgTreeResponse struct {
	Items []OrgNodeOut `json:"items"`
}

type MenuResponse struct {
	Items []MenuItem `json:"items"`
}

type EquipmentCreate struct {
	OrgID          string         `json:"orgId"`
	Code           string         `json:"code"`
	Name           string         `json:"name"`
	Type           string         `json:"type"`
	Model          string         `json:"model,omitempty"`
	Manufacturer   string         `json:"manufacturer,omitempty"`
	CommissionDate *string        `json:"commissionDate,omitempty"`
	Location       string         `json:"location,omitempty"`
	Line           string         `json:"line,omitempty"`
	RatedPowerKw   *float64       `json:"ratedPowerKw,omitempty"`
	RatedSpeedRpm  *int           `json:"ratedSpeedRpm,omitempty"`
	RatedVoltageV  *float64       `json:"ratedVoltageV,omitempty"`
	RatedCurrentA  *float64       `json:"ratedCurrentA,omitempty"`
	Status         string         `json:"status,omitempty"`
	HealthStatus   OptionalString `json:"healthStatus,omitempty"`
	Tags           []string       `json:"tags,omitempty"`
	Remark         string         `json:"remark,omitempty"`
}

type EquipmentUpdate struct {
	Version        int            `json:"version"`
	Code           *string        `json:"code,omitempty"`
	Name           *string        `json:"name,omitempty"`
	Type           *string        `json:"type,omitempty"`
	Model          *string        `json:"model,omitempty"`
	Manufacturer   *string        `json:"manufacturer,omitempty"`
	CommissionDate *string        `json:"commissionDate,omitempty"`
	Location       *string        `json:"location,omitempty"`
	Line           *string        `json:"line,omitempty"`
	RatedPowerKw   *float64       `json:"ratedPowerKw,omitempty"`
	RatedSpeedRpm  *int           `json:"ratedSpeedRpm,omitempty"`
	RatedVoltageV  *float64       `json:"ratedVoltageV,omitempty"`
	RatedCurrentA  *float64       `json:"ratedCurrentA,omitempty"`
	Status         *string        `json:"status,omitempty"`
	HealthStatus   OptionalString `json:"healthStatus,omitempty"`
	Tags           *[]string      `json:"tags,omitempty"`
	Remark         *string        `json:"remark,omitempty"`
}

type EquipmentBatchCreate struct {
	Items []EquipmentCreate `json:"items"`
}

type EquipmentBatchResult struct {
	Created int         `json:"created"`
	Items   []Equipment `json:"items"`
}

type VersionRequest struct {
	Version int `json:"version"`
}

type ParameterCreate struct {
	ParamCode     string     `json:"paramCode"`
	Name          string     `json:"name"`
	Unit          string     `json:"unit"`
	ValueType     string     `json:"valueType"`
	RangeMin      *float64   `json:"rangeMin,omitempty"`
	RangeMax      *float64   `json:"rangeMax,omitempty"`
	Precision     *int       `json:"precision,omitempty"`
	Description   string     `json:"description,omitempty"`
	RelatedModels []ModelRef `json:"relatedModels,omitempty"`
}

type ParameterUpdate struct {
	Version       int         `json:"version"`
	Name          *string     `json:"name,omitempty"`
	Unit          *string     `json:"unit,omitempty"`
	ValueType     *string     `json:"valueType,omitempty"`
	RangeMin      *float64    `json:"rangeMin,omitempty"`
	RangeMax      *float64    `json:"rangeMax,omitempty"`
	Precision     *int        `json:"precision,omitempty"`
	Description   *string     `json:"description,omitempty"`
	RelatedModels *[]ModelRef `json:"relatedModels,omitempty"`
}

type ParameterReferences struct {
	ReferenceCount int               `json:"referenceCount"`
	Points         []ParameterPoint  `json:"points"`
	Sensors        []ParameterSensor `json:"sensors"`
	Models         []ModelRef        `json:"models"`
}

type ParameterPoint struct {
	ID          string `json:"id"`
	PointCode   string `json:"pointCode"`
	EquipmentID string `json:"equipmentId"`
}

type ParameterSensor struct {
	ID       string `json:"id"`
	SensorSN string `json:"sensorSn"`
}

type SensorCreate struct {
	SensorSN        string   `json:"sensorSn"`
	Type            string   `json:"type"`
	Manufacturer    string   `json:"manufacturer,omitempty"`
	Model           string   `json:"model,omitempty"`
	EquipmentID     *string  `json:"equipmentId,omitempty"`
	ParamCodes      []string `json:"paramCodes"`
	InstallPosition string   `json:"installPosition,omitempty"`
	Status          string   `json:"status,omitempty"`
}

type SensorUpdate struct {
	Version         int       `json:"version"`
	Type            *string   `json:"type,omitempty"`
	Manufacturer    *string   `json:"manufacturer,omitempty"`
	Model           *string   `json:"model,omitempty"`
	EquipmentID     *string   `json:"equipmentId,omitempty"`
	ClearEquipment  bool      `json:"-"`
	ParamCodes      *[]string `json:"paramCodes,omitempty"`
	InstallPosition *string   `json:"installPosition,omitempty"`
	Status          *string   `json:"status,omitempty"`
}

type PointCreate struct {
	EquipmentID string   `json:"equipmentId"`
	PointCode   string   `json:"pointCode"`
	Name        string   `json:"name"`
	SensorID    string   `json:"sensorId"`
	ParamCode   string   `json:"paramCode"`
	Unit        string   `json:"unit,omitempty"`
	SpeedHz     *float64 `json:"speedHz,omitempty"`
	Status      string   `json:"status,omitempty"`
}

type PointUpdate struct {
	Version     int      `json:"version"`
	EquipmentID *string  `json:"equipmentId,omitempty"`
	PointCode   *string  `json:"pointCode,omitempty"`
	Name        *string  `json:"name,omitempty"`
	SensorID    *string  `json:"sensorId,omitempty"`
	ParamCode   *string  `json:"paramCode,omitempty"`
	Unit        *string  `json:"unit,omitempty"`
	SpeedHz     *float64 `json:"speedHz,omitempty"`
	Status      *string  `json:"status,omitempty"`
}

type ThresholdInput struct {
	Level          string   `json:"level"`
	Direction      string   `json:"direction"`
	Op             string   `json:"op"`
	Value          *float64 `json:"value"`
	ValueHigh      *float64 `json:"valueHigh,omitempty"`
	DurationPoints *int     `json:"durationPoints"`
	Enabled        *bool    `json:"enabled,omitempty"`
}

type ThresholdUpdateRequest struct {
	Version int              `json:"version"`
	Levels  []ThresholdInput `json:"levels"`
}

type ThresholdSet struct {
	PointID   string      `json:"pointId"`
	Version   int         `json:"version"`
	Levels    []Threshold `json:"levels"`
	UpdatedAt *string     `json:"updatedAt,omitempty"`
}

type ImportRowError struct {
	RowNo     int     `json:"rowNo"`
	Sheet     string  `json:"sheet"`
	Field     string  `json:"field"`
	Value     *string `json:"value"`
	ErrorCode string  `json:"errorCode"`
	Message   string  `json:"message"`
}

type ImportReport struct {
	BatchNo     string           `json:"batchNo"`
	Status      string           `json:"status"`
	FileName    string           `json:"fileName"`
	TotalRows   int              `json:"totalRows"`
	ValidRows   int              `json:"validRows"`
	InvalidRows int              `json:"invalidRows"`
	Rows        []ImportRowError `json:"rows"`
	CreatedAt   string           `json:"createdAt"`
}

type ImportCommitRequest struct {
	BatchNo string `json:"batchNo"`
}

type ImportCommitResult struct {
	BatchNo     string  `json:"batchNo"`
	Status      string  `json:"status"`
	Inserted    int     `json:"inserted"`
	Skipped     int     `json:"skipped"`
	Idempotent  bool    `json:"idempotent"`
	CommittedAt *string `json:"committedAt,omitempty"`
}

type StatsOverview struct {
	ConfiguredSensors int   `json:"configuredSensors"`
	ParameterTotal    int64 `json:"parameterTotal"`
	ModelTotal        int64 `json:"modelTotal"`
	EquipmentTotal    int64 `json:"equipmentTotal,omitempty"`
}

type HealthResponse struct {
	Status     string            `json:"status"`
	Service    string            `json:"service"`
	Phase      string            `json:"phase"`
	Time       string            `json:"time"`
	Components map[string]string `json:"components"`
}

// HealthTrendPoint is one fixed-width bucket of the read-only health ledger
// aggregation. Score is the bucket AVG(health_changes.score_after); empty
// buckets carry the previous score forward with Samples=0.
type HealthTrendPoint struct {
	TS      string  `json:"ts"`
	Score   float64 `json:"score"`
	Samples int64   `json:"samples"`
	Delta   int64   `json:"delta"`
}

// HealthTrendSummary is computed from the raw ledger rows, never from a
// client-side accumulation, so it reconciles with health_changes by SQL.
type HealthTrendSummary struct {
	AvgScore       float64 `json:"avgScore"`
	MinScore       int     `json:"minScore"`
	MaxScore       int     `json:"maxScore"`
	Change         float64 `json:"change"`
	SampleCount    int64   `json:"sampleCount"`
	EquipmentCount int64   `json:"equipmentCount"`
}

type HealthTrendResponse struct {
	Range       string              `json:"range"`
	Bucket      string              `json:"bucket"`
	GeneratedAt string              `json:"generatedAt"`
	HasData     bool                `json:"hasData"`
	Points      []HealthTrendPoint  `json:"points"`
	Summary     *HealthTrendSummary `json:"summary,omitempty"`
}
