package model

import "time"

// P0-B persistence models. Column names follow design §3 and the append-only
// migrations 000010..000013. JSON tags follow openapi.yaml exactly; fields
// that are storage-only are excluded from the API representation.
const (
	TelemetryModeRealtime = "REALTIME"
	TelemetryModeBackfill = "BACKFILL"

	TelemetryQualityGood = "GOOD"
	TelemetryQualityBad  = "BAD"

	QualityFlagOK         = "OK"
	QualityFlagOutOfOrder = "OUT_OF_ORDER"

	QualityTypeOutOfOrder    = "OUT_OF_ORDER"
	QualityTypeOutOfRange    = "OUT_OF_RANGE"
	QualityTypeBadQuality    = "BAD_QUALITY"
	QualityTypeFlatValues    = "FLAT_VALUES"
	QualityTypeWindowSkipped = "WINDOW_SKIPPED_MISSING"
	QualityTypeOffline       = "OFFLINE"
	AlarmTypeThreshold       = "THRESHOLD"
	AlarmTypeOffline         = "OFFLINE"
	AlarmTypeFlatValues      = "FLAT_VALUES"
	AlarmStatusOpen          = "OPEN"
	AlarmStatusHandled       = "HANDLED"
	ChangeCreated            = "CREATED"
	ChangeEscalated          = "ESCALATED"
	ChangeHandled            = "HANDLED"
	DeviceCredentialActive   = "ACTIVE"
	DeviceCredentialRevoked  = "REVOKED"
	RejectDuplicate          = "DUPLICATE"
	RejectBadQuality         = "BAD_QUALITY"
	RejectOutOfRange         = "OUT_OF_RANGE"
	RejectUnknownPoint       = "UNKNOWN_POINT"
	RejectDeviceScope        = "DEVICE_SCOPE"
	RejectTSInvalid          = "TS_INVALID"
	RejectParamMissing       = "PARAM_MISSING"
	RejectValueInvalid       = "VALUE_INVALID"
)

type TelemetryRaw struct {
	EquipmentID ID        `gorm:"primaryKey;column:equipment_id" json:"deviceId"`
	PointID     ID        `gorm:"primaryKey;column:point_id" json:"pointId"`
	TS          time.Time `gorm:"primaryKey;column:ts" json:"ts"`
	Value       float64   `gorm:"column:value" json:"value"`
	Quality     string    `gorm:"size:8;not null;default:GOOD" json:"quality"`
	QualityFlag string    `gorm:"size:16;not null;default:OK" json:"qualityFlag"`
	Mode        string    `gorm:"size:16;not null;default:REALTIME" json:"mode"`
	BatchID     string    `gorm:"size:64;index;column:batch_id" json:"batchId"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (TelemetryRaw) TableName() string { return "telemetry_raw" }

type TelemetryLatest struct {
	EquipmentID ID        `gorm:"primaryKey;column:equipment_id" json:"deviceId"`
	PointID     ID        `gorm:"primaryKey;column:point_id" json:"pointId"`
	TS          time.Time `gorm:"column:ts;index" json:"ts"`
	Value       float64   `gorm:"column:value" json:"value"`
	Quality     string    `gorm:"size:8;not null" json:"quality"`
	LastSeenAt  time.Time `gorm:"column:last_seen_at;index" json:"lastSeenAt"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

func (TelemetryLatest) TableName() string { return "telemetry_latest" }

type TelemetryIngestBatch struct {
	BatchID       string    `gorm:"primaryKey;column:batch_id;size:64" json:"batchId"`
	RequestSHA256 string    `gorm:"column:request_sha256;size:64;not null" json:"-"`
	DeviceID      ID        `gorm:"column:device_id;index" json:"deviceId"`
	Mode          string    `gorm:"size:16;not null" json:"mode"`
	Accepted      int       `gorm:"not null;default:0" json:"accepted"`
	Rejected      int       `gorm:"not null;default:0" json:"rejected"`
	Duplicates    int       `gorm:"not null;default:0" json:"duplicates"`
	OutOfOrder    int       `gorm:"column:out_of_order;not null;default:0" json:"outOfOrder"`
	ResultJSON    string    `gorm:"column:result_json;type:longtext" json:"-"`
	CreatedAt     time.Time `json:"createdAt"`
}

func (TelemetryIngestBatch) TableName() string { return "telemetry_ingest_batches" }

type TelemetryRollup1m struct {
	EquipmentID ID        `gorm:"primaryKey;column:equipment_id" json:"deviceId"`
	PointID     ID        `gorm:"primaryKey;column:point_id" json:"pointId"`
	BucketTS    time.Time `gorm:"primaryKey;column:bucket_ts" json:"bucketTs"`
	Avg         float64   `gorm:"column:avg" json:"avg"`
	Min         float64   `gorm:"column:min" json:"min"`
	Max         float64   `gorm:"column:max" json:"max"`
	Count       int       `gorm:"column:count" json:"count"`
}

func (TelemetryRollup1m) TableName() string { return "telemetry_rollup_1m" }

type Alarm struct {
	ID               ID         `gorm:"primaryKey;autoIncrement" json:"id"`
	DedupKey         string     `gorm:"column:dedup_key;size:64;uniqueIndex" json:"dedupKey"`
	EquipmentID      ID         `gorm:"column:equipment_id;index" json:"deviceId"`
	PointID          *ID        `gorm:"column:point_id;index" json:"pointId"`
	ParamCode        string     `gorm:"column:param_code;size:64" json:"paramCode"`
	AlarmType        string     `gorm:"column:alarm_type;size:16;not null" json:"type"`
	Level            string     `gorm:"size:16;not null" json:"level"`
	Status           string     `gorm:"size:16;not null;default:OPEN" json:"status"`
	Value            float64    `gorm:"column:value" json:"value"`
	ThresholdValue   *float64   `gorm:"column:threshold_value" json:"thresholdValue"`
	FirstTS          time.Time  `gorm:"column:first_ts" json:"firstTs"`
	LastTS           time.Time  `gorm:"column:last_ts" json:"lastTs"`
	OccurrenceCount  int        `gorm:"column:occurrence_count;not null;default:1" json:"occurrenceCount"`
	ScoreDelta       int        `gorm:"column:score_delta;not null;default:0" json:"scoreDelta"`
	DeductionApplied bool       `gorm:"column:deduction_applied;not null;default:false" json:"-"`
	Restored         bool       `gorm:"not null;default:false" json:"restored"`
	HandledBy        *ID        `gorm:"column:handled_by" json:"handledBy"`
	HandledAt        *time.Time `gorm:"column:handled_at" json:"handledAt"`
	HandleNote       string     `gorm:"column:handle_note;size:512" json:"handleNote"`
	Version          int        `gorm:"not null;default:1" json:"-"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
}

func (Alarm) TableName() string { return "alarms" }

type AlarmChange struct {
	Seq        uint64    `gorm:"primaryKey;autoIncrement;column:seq" json:"seq"`
	AlarmID    ID        `gorm:"column:alarm_id;index" json:"alarmId"`
	ChangeType string    `gorm:"column:change_type;size:16;not null" json:"changeType"`
	CreatedAt  time.Time `json:"createdAt"`
}

func (AlarmChange) TableName() string { return "alarm_changes" }

type HealthScore struct {
	EquipmentID ID        `gorm:"primaryKey;column:equipment_id" json:"deviceId"`
	Score       int       `gorm:"not null;default:100" json:"score"`
	Level       string    `gorm:"size:32;not null;default:HEALTHY" json:"level"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updatedAt"`
	Version     int       `gorm:"not null;default:1" json:"version"`
}

func (HealthScore) TableName() string { return "health_scores" }

type HealthDeduction struct {
	ID          ID        `gorm:"primaryKey;autoIncrement" json:"id"`
	EquipmentID ID        `gorm:"column:equipment_id;uniqueIndex:uk_health_deduction" json:"deviceId"`
	DedupKey    string    `gorm:"column:dedup_key;size:64;uniqueIndex:uk_health_deduction" json:"dedupKey"`
	StatDate    Date      `gorm:"column:stat_date;type:date;uniqueIndex:uk_health_deduction" json:"statDate"`
	RuleCode    string    `gorm:"column:rule_code;size:32" json:"ruleCode"`
	Delta       int       `gorm:"column:delta" json:"delta"`
	AlarmID     ID        `gorm:"column:alarm_id;index" json:"alarmId"`
	Restored    bool      `gorm:"not null;default:false" json:"restored"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (HealthDeduction) TableName() string { return "health_deductions" }

type HealthRule struct {
	Code        string `gorm:"primaryKey;size:32" json:"code"`
	Delta       int    `gorm:"not null" json:"delta"`
	Description string `gorm:"size:255" json:"description"`
}

func (HealthRule) TableName() string { return "health_rules" }

type QualityEvent struct {
	ID          ID             `gorm:"primaryKey;autoIncrement" json:"id"`
	EquipmentID ID             `gorm:"column:equipment_id;index:idx_quality_eq_type_ts,priority:1" json:"deviceId"`
	PointID     *ID            `gorm:"column:point_id;index" json:"pointId"`
	Type        string         `gorm:"size:32;not null;index:idx_quality_eq_type_ts,priority:2" json:"type"`
	TS          time.Time      `gorm:"column:ts;index:idx_quality_eq_type_ts,priority:3" json:"ts"`
	DetailJSON  string         `gorm:"column:detail_json;type:longtext" json:"-"`
	RequestID   string         `gorm:"column:request_id;size:64" json:"requestId"`
	CreatedAt   time.Time      `json:"createdAt"`
	Detail      map[string]any `gorm:"-" json:"detail,omitempty"`
}

func (QualityEvent) TableName() string { return "quality_events" }

type CollectorHeartbeat struct {
	ID           ID         `gorm:"primaryKey;autoIncrement" json:"id"`
	DeviceID     ID         `gorm:"column:device_id;index:idx_heartbeat_device_time,priority:1" json:"deviceId"`
	AgentVersion string     `gorm:"column:agent_version;size:64" json:"agentVersion"`
	Buffered     int        `gorm:"not null;default:0" json:"buffered"`
	LastTS       *time.Time `gorm:"column:last_ts" json:"lastTs"`
	SentAt       time.Time  `gorm:"column:sent_at" json:"sentAt"`
	RequestID    string     `gorm:"column:request_id;size:64" json:"requestId"`
	CreatedAt    time.Time  `gorm:"index:idx_heartbeat_device_time,priority:2" json:"createdAt"`
}

func (CollectorHeartbeat) TableName() string { return "collector_heartbeats" }

type DeviceCredential struct {
	ID          ID         `gorm:"primaryKey;autoIncrement" json:"id"`
	EquipmentID ID         `gorm:"column:equipment_id;index" json:"deviceId"`
	Name        string     `gorm:"size:64;not null" json:"name"`
	TokenPrefix string     `gorm:"column:token_prefix;size:32" json:"tokenPrefix"`
	TokenSHA256 string     `gorm:"column:token_sha256;size:64;uniqueIndex" json:"-"`
	Status      string     `gorm:"size:16;not null;default:ACTIVE" json:"status"`
	ExpiresAt   time.Time  `gorm:"column:expires_at;index" json:"expiresAt"`
	LastUsedAt  *time.Time `gorm:"column:last_used_at" json:"lastUsedAt"`
	CreatedAt   time.Time  `json:"createdAt"`
	RevokedAt   *time.Time `gorm:"column:revoked_at" json:"revokedAt"`
}

func (DeviceCredential) TableName() string { return "device_credentials" }

// ---- API DTOs -------------------------------------------------------------

type TelemetryPointIn struct {
	PointID string   `json:"pointId"`
	TS      string   `json:"ts"`
	Value   *float64 `json:"value"`
	Quality string   `json:"quality,omitempty"`
}

type TelemetryBatchRequest struct {
	BatchID  string             `json:"batchId"`
	Mode     string             `json:"mode"`
	DeviceID string             `json:"deviceId"`
	Points   []TelemetryPointIn `json:"points"`
}

type TelemetryRejection struct {
	Index   int    `json:"index"`
	PointID string `json:"pointId,omitempty"`
	TS      string `json:"ts,omitempty"`
	Reason  string `json:"reason"`
	Message string `json:"message,omitempty"`
}

type TelemetryIngestResult struct {
	BatchID    string               `json:"batchId"`
	Accepted   int                  `json:"accepted"`
	Rejected   int                  `json:"rejected"`
	Duplicates int                  `json:"duplicates"`
	OutOfOrder int                  `json:"outOfOrder"`
	Idempotent bool                 `json:"idempotent"`
	TraceID    string               `json:"traceId"`
	Rejections []TelemetryRejection `json:"rejections,omitempty"`
}

type CollectorHeartbeatRequest struct {
	DeviceID     string  `json:"deviceId"`
	AgentVersion string  `json:"agentVersion"`
	Buffered     int     `json:"buffered"`
	LastTS       *string `json:"lastTs,omitempty"`
	SentAt       string  `json:"sentAt"`
}

type CollectorHeartbeatResponse struct {
	DeviceID   string  `json:"deviceId"`
	Accepted   bool    `json:"accepted"`
	ServerTime string  `json:"serverTime"`
	Offline    bool    `json:"offline"`
	TraceID    string  `json:"traceId"`
	LastSeenAt *string `json:"lastSeenAt"`
}

type TelemetryLatestItem struct {
	DeviceID   string  `json:"deviceId"`
	PointID    string  `json:"pointId"`
	ParamCode  string  `json:"paramCode"`
	Unit       string  `json:"unit"`
	Value      float64 `json:"value"`
	TS         string  `json:"ts"`
	Quality    string  `json:"quality"`
	Online     bool    `json:"online"`
	LastSeenAt *string `json:"lastSeenAt"`
	UpdatedAt  string  `json:"updatedAt"`
}

type TelemetryLatestResponse struct {
	Items []TelemetryLatestItem `json:"items"`
}

type QualityEventOut struct {
	ID        string         `json:"id"`
	DeviceID  string         `json:"deviceId"`
	PointID   *string        `json:"pointId"`
	Type      string         `json:"type"`
	TS        string         `json:"ts"`
	Detail    map[string]any `json:"detail,omitempty"`
	RequestID string         `json:"requestId,omitempty"`
	CreatedAt string         `json:"createdAt"`
}

type QualityEventPage struct {
	Items []QualityEventOut `json:"items"`
	Total int64             `json:"total"`
	Page  int               `json:"page"`
	Size  int               `json:"size"`
}

type SeriesSampleOut struct {
	TS    string  `json:"ts"`
	Value float64 `json:"value"`
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Count int     `json:"count"`
}

type SeriesResponse struct {
	DeviceID          string            `json:"deviceId"`
	PointID           string            `json:"pointId"`
	ParamCode         string            `json:"paramCode,omitempty"`
	Unit              string            `json:"unit,omitempty"`
	From              string            `json:"from"`
	To                string            `json:"to"`
	Interval          string            `json:"interval"`
	Samples           []SeriesSampleOut `json:"samples"`
	Truncated         bool              `json:"truncated"`
	Condition         string            `json:"condition"`
	DiagnosisEligible bool              `json:"diagnosisEligible"`
}

type AlarmHandleRequest struct {
	Status string `json:"status,omitempty"`
	Note   string `json:"note"`
}

type AlarmHandleResult struct {
	ID            string `json:"id"`
	Status        string `json:"status"`
	HealthScore   int    `json:"healthScore"`
	ScoreRestored int    `json:"scoreRestored"`
	Idempotent    bool   `json:"idempotent"`
	HandledAt     string `json:"handledAt"`
}

type AlarmChangePage struct {
	Items      []Alarm `json:"items"`
	NextCursor string  `json:"nextCursor"`
	ServerTime string  `json:"serverTime"`
	HasMore    bool    `json:"hasMore"`
}

type MonitorOverview struct {
	GeneratedAt        string  `json:"generatedAt"`
	DeviceTotal        int64   `json:"deviceTotal"`
	OnlineCount        int64   `json:"onlineCount"`
	OfflineCount       int64   `json:"offlineCount"`
	OpenAlarmCount     int64   `json:"openAlarmCount"`
	CriticalAlarmCount int64   `json:"criticalAlarmCount"`
	HealthAvg          float64 `json:"healthAvg"`
	PointsTotal        int64   `json:"pointsTotal"`
}

type MonitorPoint struct {
	PointID    string   `json:"pointId"`
	PointCode  string   `json:"pointCode"`
	ParamCode  string   `json:"paramCode"`
	Unit       string   `json:"unit"`
	Value      *float64 `json:"value"`
	TS         *string  `json:"ts"`
	Online     bool     `json:"online"`
	AlarmFlag  bool     `json:"alarmFlag"`
	LastSeenAt *string  `json:"lastSeenAt"`
}

type MonitorDevice struct {
	ID                string         `json:"id"`
	Code              string         `json:"code"`
	Name              string         `json:"name"`
	OrgID             string         `json:"orgId"`
	Status            string         `json:"status"`
	HealthScore       int            `json:"healthScore"`
	HealthStatus      string         `json:"healthStatus"`
	Online            bool           `json:"online"`
	LastSeenAt        *string        `json:"lastSeenAt"`
	AlarmFlag         bool           `json:"alarmFlag"`
	HighestAlarmLevel *string        `json:"highestAlarmLevel"`
	OpenAlarmCount    int            `json:"openAlarmCount"`
	Condition         string         `json:"condition"`
	SpeedHz           *float64       `json:"speedHz"`
	DiagnosisEligible bool           `json:"diagnosisEligible"`
	UpdatedAt         string         `json:"updatedAt"`
	Points            []MonitorPoint `json:"points,omitempty"`
}

type MonitorDevicePage struct {
	Items []MonitorDevice `json:"items"`
	Total int64           `json:"total"`
	Page  int             `json:"page"`
	Size  int             `json:"size"`
}

type DeviceTokenCreateRequest struct {
	Name    string `json:"name"`
	TTLDays *int   `json:"ttlDays,omitempty"`
}

type DeviceTokenCreated struct {
	ID        string `json:"id"`
	DeviceID  string `json:"deviceId"`
	Token     string `json:"token"`
	Name      string `json:"name"`
	ExpiresAt string `json:"expiresAt"`
	CreatedAt string `json:"createdAt"`
}
