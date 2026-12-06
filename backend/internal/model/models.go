package model

import "time"

const (
	RoleAdmin         = "ADMIN"
	RoleDeviceManager = "DEVICE_MANAGER"
	RoleOperator      = "OPERATOR"
	RoleMaintainer    = "MAINTAINER"
	RoleViewer        = "VIEWER"

	EquipmentTypePUMP       = "PUMP"
	EquipmentTypeMOTOR      = "MOTOR"
	EquipmentTypeCOMPRESSOR = "COMPRESSOR"
	EquipmentTypeFAN        = "FAN"
	EquipmentTypeOTHER      = "OTHER"

	EquipmentStatusRunning     = "RUNNING"
	EquipmentStatusStopped     = "STOPPED"
	EquipmentStatusMaintenance = "MAINTENANCE"
	EquipmentStatusRetired     = "RETIRED"

	HealthHealthy     = "HEALTHY"
	HealthSubHealthy  = "SUB_HEALTHY"
	HealthFault       = "FAULT"
	HealthSevereFault = "SEVERE_FAULT"

	ValueTypeFloat = "FLOAT"
	ValueTypeInt   = "INT"
	ValueTypeBool  = "BOOL"

	StatusEnabled  = "ENABLED"
	StatusDisabled = "DISABLED"

	LevelWarning  = "WARNING"
	LevelAlarm    = "ALARM"
	LevelCritical = "CRITICAL"
	LevelStop     = "STOP"

	DirectionHigh = "HIGH"
	DirectionLow  = "LOW"
	DirectionBoth = "BOTH"

	OpGT      = "GT"
	OpGE      = "GE"
	OpLT      = "LT"
	OpLE      = "LE"
	OpOutside = "OUTSIDE"
	OpInside  = "INSIDE"

	ImportValidated = "VALIDATED"
	ImportCommitted = "COMMITTED"
	ImportFailed    = "FAILED"

	SoftDeleteRetentionDays = 180
)

type OrgNode struct {
	ID         ID        `gorm:"primaryKey;autoIncrement" json:"id"`
	ParentID   *ID       `gorm:"index" json:"parentId"`
	Name       string    `gorm:"size:128;not null" json:"name"`
	Code       string    `gorm:"size:64;uniqueIndex;not null" json:"code"`
	ExternalID *string   `gorm:"column:external_id;size:64;uniqueIndex:uk_org_nodes_external" json:"externalId,omitempty"`
	Path       string    `gorm:"size:512" json:"path"`
	Level      int       `gorm:"not null" json:"level"`
	Sort       int       `gorm:"not null;default:0" json:"-"`
	CreatedAt  time.Time `json:"-"`
	UpdatedAt  time.Time `json:"-"`
}

type OrgClosure struct {
	AncestorID   ID  `gorm:"primaryKey" json:"ancestorId"`
	DescendantID ID  `gorm:"primaryKey" json:"descendantId"`
	Depth        int `gorm:"not null;default:0" json:"depth"`
}

func (OrgClosure) TableName() string { return "org_closure" }

type User struct {
	ID           ID        `gorm:"primaryKey;autoIncrement" json:"id"`
	Username     string    `gorm:"size:64;uniqueIndex;not null" json:"username"`
	DisplayName  string    `gorm:"size:128;not null" json:"displayName"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"`
	Status       string    `gorm:"size:16;not null;default:ACTIVE" json:"-"`
	OrgID        ID        `gorm:"index;not null" json:"orgId"`
	ExternalID   *string   `gorm:"column:external_id;size:64;uniqueIndex:uk_users_external" json:"externalId,omitempty"`
	Version      int       `gorm:"not null;default:1" json:"-"`
	CreatedAt    time.Time `json:"-"`
	UpdatedAt    time.Time `json:"-"`
}

type Role struct {
	ID          ID        `gorm:"primaryKey;autoIncrement" json:"-"`
	Code        string    `gorm:"size:32;uniqueIndex;not null" json:"code"`
	Name        string    `gorm:"size:64;not null" json:"name"`
	Description string    `gorm:"size:255" json:"-"`
	CreatedAt   time.Time `json:"-"`
	UpdatedAt   time.Time `json:"-"`
}

type UserRole struct {
	UserID ID `gorm:"primaryKey" json:"-"`
	RoleID ID `gorm:"primaryKey" json:"-"`
}

func (UserRole) TableName() string { return "user_roles" }

type Equipment struct {
	ID             ID         `gorm:"primaryKey;autoIncrement" json:"id"`
	OrgID          ID         `gorm:"index;not null" json:"orgId"`
	Code           string     `gorm:"size:64;uniqueIndex;not null" json:"code"`
	Name           string     `gorm:"size:128;not null" json:"name"`
	Type           string     `gorm:"size:32;not null" json:"type"`
	Model          string     `gorm:"size:64" json:"model,omitempty"`
	Manufacturer   string     `gorm:"size:128" json:"manufacturer,omitempty"`
	CommissionDate *Date      `gorm:"type:date" json:"commissionDate"`
	Location       string     `gorm:"size:255" json:"location,omitempty"`
	Line           string     `gorm:"size:128" json:"line,omitempty"`
	RatedPowerKw   *float64   `json:"ratedPowerKw"`
	RatedSpeedRpm  *int       `json:"ratedSpeedRpm"`
	RatedVoltageV  *float64   `json:"ratedVoltageV"`
	RatedCurrentA  *float64   `json:"ratedCurrentA"`
	Status         string     `gorm:"size:32;not null" json:"status"`
	HealthStatus   string     `gorm:"size:32;not null" json:"healthStatus"`
	Tags           StringList `gorm:"type:text" json:"tags"`
	Remark         string     `gorm:"size:512" json:"remark,omitempty"`
	Version        int        `gorm:"not null;default:1" json:"version"`
	DeletedAt      *time.Time `gorm:"index" json:"deletedAt"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
	OrgName        string     `gorm:"-" json:"orgName,omitempty"`
}

func (Equipment) TableName() string { return "equipments" }

type Parameter struct {
	ID             ID         `gorm:"primaryKey;autoIncrement" json:"id"`
	ParamCode      string     `gorm:"size:64;uniqueIndex;not null" json:"paramCode"`
	Name           string     `gorm:"size:128;not null" json:"name"`
	Unit           string     `gorm:"size:32;not null" json:"unit"`
	ValueType      string     `gorm:"size:16;not null" json:"valueType"`
	RangeMin       *float64   `json:"rangeMin"`
	RangeMax       *float64   `json:"rangeMax"`
	Precision      *int       `json:"precision"`
	Description    string     `gorm:"size:512" json:"description,omitempty"`
	Version        int        `gorm:"not null;default:1" json:"version"`
	DeletedAt      *time.Time `gorm:"index" json:"deletedAt"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
	ReferenceCount int        `gorm:"-" json:"referenceCount"`
	RelatedModels  []ModelRef `gorm:"-" json:"relatedModels"`
}

type ModelRef struct {
	ModelCode string `json:"modelCode"`
	ModelName string `json:"modelName,omitempty"`
}

type ParameterModel struct {
	ID          ID     `gorm:"primaryKey;autoIncrement" json:"-"`
	ParameterID ID     `gorm:"uniqueIndex:uk_param_model;not null" json:"-"`
	ModelCode   string `gorm:"size:64;uniqueIndex:uk_param_model;index;not null" json:"modelCode"`
	ModelName   string `gorm:"size:128" json:"modelName,omitempty"`
}

func (ParameterModel) TableName() string { return "parameter_models" }

type Sensor struct {
	ID           ID     `gorm:"primaryKey;autoIncrement" json:"id"`
	SensorSN     string `gorm:"size:64;uniqueIndex;not null" json:"sensorSn"`
	Type         string `gorm:"size:32;not null" json:"type"`
	Manufacturer string `gorm:"size:128" json:"manufacturer,omitempty"`
	Model        string `gorm:"size:64" json:"model,omitempty"`
	EquipmentID  *ID    `gorm:"index" json:"equipmentId"`
	// OrgID is the sensor's data-scope owner. Bound sensors inherit the
	// equipment organization; unbound sensors belong to their creator's
	// organization so DEVICE_MANAGER cannot read/write another org's pool.
	// NULL is reserved for the ADMIN-only global pool.
	OrgID           *ID        `gorm:"index" json:"-"`
	InstallPosition string     `gorm:"size:128" json:"installPosition,omitempty"`
	Status          string     `gorm:"size:16;not null" json:"status"`
	Version         int        `gorm:"not null;default:1" json:"version"`
	DeletedAt       *time.Time `gorm:"index" json:"deletedAt"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
	ParamCodes      []string   `gorm:"-" json:"paramCodes"`
	EquipmentName   string     `gorm:"-" json:"equipmentName,omitempty"`
	EquipmentCount  int        `gorm:"-" json:"equipmentCount"`
}

type SensorParam struct {
	ID        ID     `gorm:"primaryKey;autoIncrement" json:"-"`
	SensorID  ID     `gorm:"uniqueIndex:uk_sensor_param;not null" json:"-"`
	ParamCode string `gorm:"size:64;uniqueIndex:uk_sensor_param;index;not null" json:"paramCode"`
}

func (SensorParam) TableName() string { return "sensor_params" }

type Point struct {
	ID                ID         `gorm:"primaryKey;autoIncrement" json:"id"`
	EquipmentID       ID         `gorm:"index;not null" json:"equipmentId"`
	PointCode         string     `gorm:"size:64;not null" json:"pointCode"`
	Name              string     `gorm:"size:128;not null" json:"name"`
	SensorID          ID         `gorm:"index;not null" json:"sensorId"`
	ParamCode         string     `gorm:"size:64;index;not null" json:"paramCode"`
	Unit              string     `gorm:"size:32" json:"unit,omitempty"`
	SpeedHz           *float64   `json:"speedHz"`
	Status            string     `gorm:"size:16;not null" json:"status"`
	Version           int        `gorm:"not null;default:1" json:"version"`
	DeletedAt         *time.Time `gorm:"index" json:"deletedAt"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`
	EquipmentCode     string     `gorm:"-" json:"equipmentCode,omitempty"`
	SensorSN          string     `gorm:"-" json:"sensorSn,omitempty"`
	DiagnosisEligible bool       `gorm:"-" json:"diagnosisEligible"`
}

type Threshold struct {
	ID             ID        `gorm:"primaryKey;autoIncrement" json:"-"`
	PointID        ID        `gorm:"uniqueIndex:uk_point_level;not null" json:"-"`
	Level          string    `gorm:"size:16;uniqueIndex:uk_point_level;not null" json:"level"`
	Direction      string    `gorm:"size:16;not null" json:"direction"`
	Op             string    `gorm:"size:16;not null" json:"op"`
	Value          float64   `gorm:"not null" json:"value"`
	ValueHigh      *float64  `json:"valueHigh"`
	DurationPoints int       `gorm:"not null" json:"durationPoints"`
	Enabled        bool      `gorm:"not null;default:true" json:"enabled"`
	Version        int       `gorm:"not null;default:1" json:"-"`
	CreatedAt      time.Time `json:"-"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type ImportBatch struct {
	ID          ID         `gorm:"primaryKey;autoIncrement" json:"-"`
	BatchNo     string     `gorm:"size:64;uniqueIndex;not null" json:"batchNo"`
	FileName    string     `gorm:"size:255" json:"fileName"`
	FileSHA256  string     `gorm:"size:64" json:"-"`
	Status      string     `gorm:"size:16;not null" json:"status"`
	TotalRows   int        `gorm:"not null;default:0" json:"totalRows"`
	ValidRows   int        `gorm:"not null;default:0" json:"validRows"`
	InvalidRows int        `gorm:"not null;default:0" json:"invalidRows"`
	ReportJSON  string     `gorm:"type:longtext" json:"-"`
	ResultJSON  string     `gorm:"type:longtext" json:"-"`
	PayloadJSON string     `gorm:"type:longtext" json:"-"`
	CreatedBy   ID         `gorm:"index;not null" json:"-"`
	OrgID       *ID        `gorm:"index" json:"-"`
	CommittedAt *time.Time `json:"committedAt"`
	Version     int        `gorm:"not null;default:1" json:"-"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"-"`
}

func (ImportBatch) TableName() string { return "equipment_import_batches" }

type AuditLog struct {
	ID         ID        `gorm:"primaryKey;autoIncrement" json:"id"`
	ActorID    ID        `gorm:"index;not null" json:"actorId"`
	ActorName  string    `gorm:"size:128;not null" json:"actorName"`
	Action     string    `gorm:"size:64;index;not null" json:"action"`
	TargetType string    `gorm:"size:32;index;not null" json:"targetType"`
	TargetID   string    `gorm:"size:64;index;not null" json:"targetId"`
	BeforeJSON string    `gorm:"type:longtext" json:"-"`
	AfterJSON  string    `gorm:"type:longtext" json:"-"`
	IP         string    `gorm:"size:64" json:"ip"`
	RequestID  string    `gorm:"size:64;index" json:"requestId"`
	UserAgent  string    `gorm:"size:255" json:"userAgent,omitempty"`
	OrgID      *ID       `gorm:"index" json:"-"`
	CreatedAt  time.Time `gorm:"index" json:"createdAt"`
	Before     any       `gorm:"-" json:"before"`
	After      any       `gorm:"-" json:"after"`
}

type SchemaMigration struct {
	Version   string    `gorm:"primaryKey;size:64" json:"version"`
	AppliedAt time.Time `gorm:"not null" json:"appliedAt"`
}
