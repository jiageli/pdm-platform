package model

import "time"

// P2 integration constants. They are the wire/DB vocabulary shared by the
// adapter, service and HTTP layers; no external platform enum is invented.
const (
	SsoModeMock = "mock"
	SsoModeOIDC = "oidc"

	PlatformModeMock = "mock"
	PlatformModeReal = "real"

	ModelModeStub   = "stub"
	ModelModeRemote = "remote"

	CircuitClosed   = "CLOSED"
	CircuitOpen     = "OPEN"
	CircuitHalfOpen = "HALF_OPEN"

	SyncModeFull  = "FULL"
	SyncModeDelta = "DELTA"

	SyncStatusProcessing = "PROCESSING"
	SyncStatusApplied    = "APPLIED"
	SyncStatusFailed     = "FAILED"

	OutboxPending = "PENDING"
	OutboxSending = "SENDING"
	OutboxSent    = "SENT"
	OutboxFailed  = "FAILED"

	CompensationPending = "PENDING"
	CompensationSent    = "SENT"
	CompensationFailed  = "FAILED"

	UserStatusActive   = "ACTIVE"
	UserStatusDisabled = "DISABLED"
)

// External identity columns. They are nullable because local/seed accounts
// predate the platform mapping, but a non-NULL value is globally unique.
type IntegrationSyncBatch struct {
	BatchID       string     `gorm:"column:batch_id;primaryKey;size:64" json:"batchId"`
	Mode          string     `gorm:"size:8;not null" json:"mode"`
	PayloadSHA256 string     `gorm:"column:payload_sha256;size:64;not null" json:"-"`
	OrgCount      int        `gorm:"column:org_count;not null;default:0" json:"orgsUpserted"`
	UserCount     int        `gorm:"column:user_count;not null;default:0" json:"usersUpserted"`
	Status        string     `gorm:"size:16;not null" json:"status"`
	ResultJSON    string     `gorm:"column:result_json;type:longtext" json:"-"`
	CreatedAt     time.Time  `json:"createdAt"`
	AppliedAt     *time.Time `gorm:"column:applied_at" json:"appliedAt"`
}

func (IntegrationSyncBatch) TableName() string { return "integration_sync_batches" }

type IntegrationMenuMapping struct {
	MenuCode     string    `gorm:"column:menu_code;primaryKey;size:64" json:"code"`
	PlatformCode string    `gorm:"column:platform_code;size:128;uniqueIndex:uk_menu_platform" json:"platformCode"`
	ParentCode   string    `gorm:"column:parent_code;size:64;index:idx_menu_parent_sort,priority:1" json:"parentCode"`
	Sort         int       `gorm:"not null;default:0;index:idx_menu_parent_sort,priority:2" json:"sort"`
	Permission   string    `gorm:"size:64;not null" json:"permission"`
	Visible      bool      `gorm:"not null;default:true" json:"visible"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

func (IntegrationMenuMapping) TableName() string { return "integration_menu_mappings" }

type AlarmOutbox struct {
	ID          ID         `gorm:"primaryKey;autoIncrement" json:"id"`
	BatchKey    string     `gorm:"column:batch_key;size:64;not null;uniqueIndex:uk_outbox_batch_alarm,priority:1" json:"batchKey"`
	AlarmID     ID         `gorm:"column:alarm_id;not null;uniqueIndex:uk_outbox_batch_alarm,priority:2;index" json:"alarmId"`
	EventID     string     `gorm:"column:event_id;size:96;not null;uniqueIndex:uk_outbox_event" json:"eventId"`
	PayloadJSON string     `gorm:"column:payload_json;type:longtext;not null" json:"-"`
	Status      string     `gorm:"size:16;not null;default:PENDING;index:idx_outbox_scan,priority:1" json:"status"`
	Attempts    int        `gorm:"not null;default:0" json:"attempts"`
	NextRetryAt *time.Time `gorm:"column:next_retry_at;index:idx_outbox_scan,priority:2" json:"nextRetryAt"`
	LastError   string     `gorm:"column:last_error;size:512" json:"lastError"`
	ReceiptJSON string     `gorm:"column:receipt_json;type:longtext" json:"-"`
	CreatedAt   time.Time  `json:"createdAt"`
	SentAt      *time.Time `gorm:"column:sent_at" json:"sentAt"`
}

func (AlarmOutbox) TableName() string { return "alarm_outbox" }

type AdviceCompensation struct {
	ID        ID        `gorm:"primaryKey;autoIncrement" json:"id"`
	AdviceID  ID        `gorm:"column:advice_id;not null;uniqueIndex:uk_comp_advice" json:"adviceId"`
	RequestID string    `gorm:"column:request_id;size:80;not null;uniqueIndex:uk_comp_request" json:"requestId"`
	Status    string    `gorm:"size:16;not null;default:PENDING" json:"status"`
	Attempts  int       `gorm:"not null;default:0" json:"attempts"`
	LastError string    `gorm:"column:last_error;size:512" json:"lastError"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (AdviceCompensation) TableName() string { return "advice_compensations" }

// ---- API DTOs -------------------------------------------------------------

type SsoAuthorizeResponse struct {
	Mode         string `json:"mode"`
	AuthorizeURL string `json:"authorizeUrl"`
	State        string `json:"state"`
	Nonce        string `json:"nonce"`
	ExpiresAt    string `json:"expiresAt"`
	Mock         bool   `json:"mock"`
	MockVersion  string `json:"mockVersion,omitempty"`
}

type SsoExchangeRequest struct {
	Ticket string `json:"ticket"`
}

type BreakGlassRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Reason   string `json:"reason"`
}

type SyncOrgItem struct {
	ExternalID       string `json:"externalId"`
	ParentExternalID string `json:"parentExternalId,omitempty"`
	Name             string `json:"name"`
	Code             string `json:"code,omitempty"`
	Sort             int    `json:"sort,omitempty"`
	Status           string `json:"status,omitempty"`
}

type SyncUserItem struct {
	ExternalID      string   `json:"externalId"`
	Username        string   `json:"username"`
	DisplayName     string   `json:"displayName"`
	OrgExternalID   string   `json:"orgExternalId"`
	Roles           []string `json:"roles"`
	Status          string   `json:"status,omitempty"`
	Email           string   `json:"email,omitempty"`
	PasswordHash    string   `json:"-"`
	KeepLocalSecret bool     `json:"-"`
}

type SyncOrgUsersRequest struct {
	BatchID string         `json:"batchId"`
	Mode    string         `json:"mode"`
	Orgs    []SyncOrgItem  `json:"orgs"`
	Users   []SyncUserItem `json:"users"`
	Source  string         `json:"source,omitempty"`
}

type SyncOrgUsersResponse struct {
	BatchID       string `json:"batchId"`
	Status        string `json:"status"`
	Duplicate     bool   `json:"duplicate"`
	Mock          bool   `json:"mock"`
	MockVersion   string `json:"mockVersion,omitempty"`
	OrgsUpserted  int    `json:"orgsUpserted,omitempty"`
	UsersUpserted int    `json:"usersUpserted,omitempty"`
	UsersDisabled int    `json:"usersDisabled,omitempty"`
	ClosureRows   int    `json:"closureRows,omitempty"`
	AppliedAt     string `json:"appliedAt,omitempty"`
	RequestID     string `json:"requestId,omitempty"`
}

type MenuSyncResponse struct {
	Synced      int    `json:"synced"`
	Created     int    `json:"created"`
	Updated     int    `json:"updated"`
	Source      string `json:"source"`
	Mock        bool   `json:"mock"`
	MockVersion string `json:"mockVersion,omitempty"`
	SyncedAt    string `json:"syncedAt"`
}

type IntegrationSsoStatus struct {
	Mode        string  `json:"mode"`
	Mock        bool    `json:"mock"`
	LastLoginAt *string `json:"lastLoginAt"`
}

type IntegrationPlatformStatus struct {
	Mode          string  `json:"mode"`
	Mock          bool    `json:"mock"`
	LastSyncBatch string  `json:"lastSyncBatchId,omitempty"`
	LastSyncAt    *string `json:"lastSyncAt"`
	OutboxPending int64   `json:"outboxPending"`
	OutboxFailed  int64   `json:"outboxFailed"`
	StreamClients int     `json:"streamClients"`
}

type IntegrationStatus struct {
	Env      string                    `json:"env"`
	SSO      IntegrationSsoStatus      `json:"sso"`
	Platform IntegrationPlatformStatus `json:"platform"`
	Model    ModelStatus               `json:"model"`
	Build    VersionResponse           `json:"build"`
}

type AlarmPushRequest struct {
	BatchKey string   `json:"batchKey"`
	AlarmIDs []string `json:"alarmIds"`
}

type AlarmPushResponse struct {
	BatchKey    string `json:"batchKey"`
	Accepted    int    `json:"accepted"`
	Duplicate   bool   `json:"duplicate"`
	Pending     int    `json:"pending"`
	Sent        int    `json:"sent,omitempty"`
	Failed      int    `json:"failed,omitempty"`
	Mock        bool   `json:"mock"`
	MockVersion string `json:"mockVersion,omitempty"`
}

type OutboxItem struct {
	AlarmID     string         `json:"alarmId"`
	EventID     string         `json:"eventId"`
	Status      string         `json:"status"`
	Attempts    int            `json:"attempts"`
	LastError   *string        `json:"lastError"`
	NextRetryAt *string        `json:"nextRetryAt"`
	Receipt     map[string]any `json:"receipt"`
}

type OutboxStatus struct {
	BatchKey string       `json:"batchKey"`
	Items    []OutboxItem `json:"items"`
	Total    int          `json:"total"`
	Sent     int          `json:"sent"`
	Failed   int          `json:"failed"`
	Pending  int          `json:"pending"`
	Mock     bool         `json:"mock"`
}

type ModelStatus struct {
	Mode                string  `json:"mode"`
	Circuit             string  `json:"circuit"`
	ConsecutiveFailures int     `json:"consecutiveFailures"`
	LastProbeAt         *string `json:"lastProbeAt"`
	LastSuccessAt       *string `json:"lastSuccessAt"`
	ModelVersion        string  `json:"modelVersion,omitempty"`
	Mock                bool    `json:"mock"`
	MockVersion         string  `json:"mockVersion,omitempty"`
	CooldownUntil       *string `json:"cooldownUntil"`
}

type CompensateResponse struct {
	AdviceID  string `json:"adviceId"`
	RequestID string `json:"requestId"`
	Status    string `json:"status"`
	Attempts  int    `json:"attempts"`
	Mock      bool   `json:"mock"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

type MockAlarmItem struct {
	BatchKey       string `json:"batchKey"`
	EventID        string `json:"eventId"`
	AlarmID        string `json:"alarmId"`
	IdempotencyKey string `json:"idempotencyKey,omitempty"`
	ReceivedAt     string `json:"receivedAt,omitempty"`
}

type MockAlarmsResponse struct {
	Items       []MockAlarmItem `json:"items"`
	Total       int             `json:"total"`
	Mock        bool            `json:"mock"`
	MockVersion string          `json:"mockVersion,omitempty"`
}

type MockModelFailureRequest struct {
	Count int `json:"count"`
}

type VersionResponse struct {
	Service     string              `json:"service"`
	Version     string              `json:"version"`
	Commit      string              `json:"commit"`
	BuiltAt     string              `json:"builtAt"`
	ImageDigest string              `json:"imageDigest"`
	Phase       string              `json:"phase"`
	Integration *VersionIntegration `json:"integration,omitempty"`
	MockVersion string              `json:"mockVersion,omitempty"`
}

type VersionIntegration struct {
	SSOMode      string `json:"ssoMode"`
	PlatformMode string `json:"platformMode"`
	ModelMode    string `json:"modelMode"`
	Mock         bool   `json:"mock"`
}
