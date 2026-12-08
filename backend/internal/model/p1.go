package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// P1 business constants. They are the single source of truth shared by the
// service state machines and the HTTP validation.
const (
	FaultSourceAlarm     = "ALARM"
	FaultSourceMechanism = "MECHANISM"
	FaultSourceManual    = "MANUAL"

	FaultStatusRecorded  = "RECORDED"
	FaultStatusObserving = "OBSERVING"
	FaultStatusConfirmed = "CONFIRMED"
	FaultStatusHandling  = "HANDLING"
	FaultStatusClosed    = "CLOSED"
	FaultStatusIgnored   = "IGNORED"

	ConfidenceConfirmed = "CONFIRMED"
	ConfidenceSuspected = "SUSPECTED"
	ConfidenceRecorded  = "RECORDED"

	HazardSourceFault      = "FAULT"
	HazardSourceInspection = "INSPECTION"
	HazardSourceManual     = "MANUAL"

	HazardStatusOpen     = "OPEN"
	HazardStatusHandling = "HANDLING"
	HazardStatusClosed   = "CLOSED"
	HazardStatusIgnored  = "IGNORED"

	WorkOrderStatusPending    = "PENDING"
	WorkOrderStatusAssigned   = "ASSIGNED"
	WorkOrderStatusInProgress = "IN_PROGRESS"
	WorkOrderStatusDone       = "DONE"
	WorkOrderStatusClosed     = "CLOSED"
	WorkOrderStatusCancelled  = "CANCELLED"

	WorkOrderActionAssign   = "ASSIGN"
	WorkOrderActionStart    = "START"
	WorkOrderActionComplete = "COMPLETE"
	WorkOrderActionClose    = "CLOSE"
	WorkOrderActionCancel   = "CANCEL"

	WorkOrderTypeRepair     = "REPAIR"
	WorkOrderTypeInspection = "INSPECTION"
	WorkOrderTypePreventive = "PREVENTIVE"

	PriorityUrgent = "URGENT"
	PriorityHigh   = "HIGH"
	PriorityNormal = "NORMAL"
	PriorityLow    = "LOW"

	SeverityCritical = "CRITICAL"
	SeverityHigh     = "HIGH"
	SeverityMedium   = "MEDIUM"
	SeverityLow      = "LOW"

	MechanismModeModel        = "MODEL"
	MechanismModeStub         = "STUB"
	MechanismModeStubFallback = "STUB_FALLBACK"
	MechanismModeMock         = "mock"
	MechanismModeManual       = "MANUAL"
	MechanismModeRemote       = "remote"

	AiStatusOK             = "OK"
	AiStatusDegraded       = "DEGRADED"
	AiStatusFailed         = "FAILED"
	AiStatusBlocked        = "BLOCKED"
	AiStatusNoHit          = "NO_HIT"
	AiStatusNoMechanism    = "NO_MECHANISM"
	AiSourceModel          = "MODEL"
	AiSourceRules          = "RULES"
	AiSourceRAG            = "RAG"
	AiSourceGeneral        = "GENERAL"
	CitationModeKB         = "KB"
	CitationModeGeneral    = "GENERAL"
	FeedbackHelpful        = "HELPFUL"
	FeedbackNotHelpful     = "NOT_HELPFUL"
	QaRoleUser             = "USER"
	QaRoleAssistant        = "ASSISTANT"
	KnowledgeStatusActive  = "ACTIVE"
	KnowledgeStatusDeleted = "DELETED"
	ArchiveAlarm           = "ALARM"
	ArchiveFault           = "FAULT"
	ArchiveHazard          = "HAZARD"
	ArchiveWorkOrder       = "WORKORDER"
	ArchiveHealth          = "HEALTH"
	ArchiveAdvice          = "ADVICE"
	AdviceTaskPending      = "PENDING"
	AdviceTaskProcessing   = "PROCESSING"
	AdviceTaskSuccess      = "SUCCESS"
	AdviceTaskRetry        = "RETRY"
	AdviceTaskFailed       = "FAILED"
)

// ---- JSON column types ----------------------------------------------------

type ActionList []SuggestionAction

func (a ActionList) Value() (driver.Value, error) {
	if a == nil {
		return "[]", nil
	}
	b, err := json.Marshal(a)
	return string(b), err
}

func (a *ActionList) Scan(v any) error {
	raw, err := jsonBytes(v)
	if err != nil {
		return err
	}
	if len(raw) == 0 || string(raw) == "null" {
		*a = ActionList{}
		return nil
	}
	return json.Unmarshal(raw, a)
}

type CitationList []Citation

func (c CitationList) Value() (driver.Value, error) {
	if c == nil {
		return "[]", nil
	}
	b, err := json.Marshal(c)
	return string(b), err
}

func (c *CitationList) Scan(v any) error {
	raw, err := jsonBytes(v)
	if err != nil {
		return err
	}
	if len(raw) == 0 || string(raw) == "null" {
		*c = CitationList{}
		return nil
	}
	return json.Unmarshal(raw, c)
}

func jsonBytes(v any) ([]byte, error) {
	switch x := v.(type) {
	case nil:
		return nil, nil
	case []byte:
		return x, nil
	case string:
		return []byte(x), nil
	default:
		return nil, fmt.Errorf("cannot scan %T into JSON column", v)
	}
}

// ---- persistence models ---------------------------------------------------

type FaultEvent struct {
	ID              ID         `gorm:"primaryKey;autoIncrement" json:"id"`
	FaultNo         string     `gorm:"column:fault_no;size:48;uniqueIndex;not null" json:"faultNo"`
	OrgID           ID         `gorm:"column:org_id;index;not null" json:"orgId"`
	EquipmentID     ID         `gorm:"column:equipment_id;index;not null" json:"equipmentId"`
	Source          string     `gorm:"size:16;not null" json:"source"`
	SourceID        string     `gorm:"column:source_id;size:64;not null" json:"sourceId"`
	AlarmID         *ID        `gorm:"column:alarm_id;index" json:"alarmId"`
	FaultCode       string     `gorm:"column:fault_code;size:64;not null" json:"faultCode"`
	FaultName       string     `gorm:"column:fault_name;size:128" json:"faultName"`
	Confidence      float64    `gorm:"type:decimal(4,3);not null;default:0" json:"confidence"`
	ConfidenceLabel string     `gorm:"column:confidence_label;size:16;not null" json:"confidenceLabel"`
	Severity        string     `gorm:"size:16;not null;default:MEDIUM" json:"severity"`
	Status          string     `gorm:"size:16;not null;default:RECORDED" json:"status"`
	Description     string     `gorm:"size:1024" json:"description"`
	Evidence        StringList `gorm:"column:evidence_json;type:text" json:"evidence"`
	MechanismMode   string     `gorm:"column:mechanism_mode;size:16" json:"mechanismMode"`
	ModelVersion    string     `gorm:"column:model_version;size:64" json:"modelVersion"`
	OccurredAt      time.Time  `gorm:"column:occurred_at;index;not null" json:"occurredAt"`
	ClosedAt        *time.Time `gorm:"column:closed_at" json:"closedAt"`
	Version         int        `gorm:"not null;default:1" json:"version"`
	CreatedBy       ID         `gorm:"column:created_by" json:"createdBy"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
	EquipmentCode   string     `gorm:"-" json:"equipmentCode,omitempty"`
}

func (FaultEvent) TableName() string { return "fault_events" }

type Hazard struct {
	ID           ID         `gorm:"primaryKey;autoIncrement" json:"id"`
	HazardNo     string     `gorm:"column:hazard_no;size:48;uniqueIndex;not null" json:"hazardNo"`
	OrgID        ID         `gorm:"column:org_id;index;not null" json:"orgId"`
	EquipmentID  ID         `gorm:"column:equipment_id;index;not null" json:"equipmentId"`
	SourceType   string     `gorm:"column:source_type;size:16;not null" json:"sourceType"`
	SourceID     string     `gorm:"column:source_id;size:64;not null" json:"sourceId"`
	Title        string     `gorm:"size:128;not null" json:"title"`
	Description  string     `gorm:"size:1024" json:"description"`
	Severity     string     `gorm:"size:16;not null;default:MEDIUM" json:"severity"`
	Status       string     `gorm:"size:16;not null;default:OPEN" json:"status"`
	DiscoveredAt time.Time  `gorm:"column:discovered_at;index;not null" json:"discoveredAt"`
	DueAt        *time.Time `gorm:"column:due_at" json:"dueAt"`
	ClosedAt     *time.Time `gorm:"column:closed_at" json:"closedAt"`
	CloseNote    string     `gorm:"column:close_note;size:512" json:"closeNote"`
	Version      int        `gorm:"not null;default:1" json:"version"`
	CreatedBy    ID         `gorm:"column:created_by" json:"createdBy"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

func (Hazard) TableName() string { return "hazards" }

type WorkOrder struct {
	ID           ID         `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderNo      string     `gorm:"column:order_no;size:48;uniqueIndex;not null" json:"orderNo"`
	OrgID        ID         `gorm:"column:org_id;index;not null" json:"orgId"`
	EquipmentID  ID         `gorm:"column:equipment_id;index;not null" json:"equipmentId"`
	FaultID      *ID        `gorm:"column:fault_id;index" json:"faultId"`
	HazardID     *ID        `gorm:"column:hazard_id;index" json:"hazardId"`
	Type         string     `gorm:"size:16;not null;default:REPAIR" json:"type"`
	Priority     string     `gorm:"size:16;not null;default:NORMAL" json:"priority"`
	Status       string     `gorm:"size:16;not null;default:PENDING" json:"status"`
	Title        string     `gorm:"size:128;not null" json:"title"`
	Description  string     `gorm:"size:2048" json:"description"`
	AssigneeID   *ID        `gorm:"column:assignee_id;index" json:"assigneeId"`
	DueAt        *time.Time `gorm:"column:due_at" json:"dueAt"`
	StartedAt    *time.Time `gorm:"column:started_at" json:"startedAt"`
	DoneAt       *time.Time `gorm:"column:done_at" json:"doneAt"`
	ClosedAt     *time.Time `gorm:"column:closed_at" json:"closedAt"`
	CloseNote    string     `gorm:"column:close_note;size:512" json:"closeNote"`
	Version      int        `gorm:"not null;default:1" json:"version"`
	CreatedBy    ID         `gorm:"column:created_by" json:"createdBy"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	AssigneeName string     `gorm:"-" json:"assigneeName,omitempty"`
}

func (WorkOrder) TableName() string { return "workorders" }

type WorkOrderEvent struct {
	Seq         uint64    `gorm:"primaryKey;autoIncrement;column:seq" json:"seq"`
	WorkOrderID ID        `gorm:"column:workorder_id;index;not null" json:"workOrderId"`
	Action      string    `gorm:"size:16;not null" json:"action"`
	FromStatus  string    `gorm:"column:from_status;size:16" json:"fromStatus"`
	ToStatus    string    `gorm:"column:to_status;size:16" json:"toStatus"`
	ActorID     ID        `gorm:"column:actor_id" json:"actorId"`
	Note        string    `gorm:"size:512" json:"note"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (WorkOrderEvent) TableName() string { return "workorder_events" }

type HealthChange struct {
	ID          ID        `gorm:"primaryKey;autoIncrement" json:"id"`
	EquipmentID ID        `gorm:"column:equipment_id;index;not null" json:"equipmentId"`
	OrgID       ID        `gorm:"column:org_id;index;not null" json:"orgId"`
	Delta       int       `gorm:"not null" json:"delta"`
	ScoreBefore int       `gorm:"column:score_before;not null" json:"scoreBefore"`
	ScoreAfter  int       `gorm:"column:score_after;not null" json:"scoreAfter"`
	ReasonType  string    `gorm:"column:reason_type;size:32;not null" json:"reasonType"`
	ReasonID    string    `gorm:"column:reason_id;size:64;not null" json:"reasonId"`
	DedupKey    string    `gorm:"column:dedup_key;size:96;uniqueIndex;not null" json:"-"`
	Note        string    `gorm:"size:255" json:"note"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (HealthChange) TableName() string { return "health_changes" }

type EquipmentEvent struct {
	Seq         uint64    `gorm:"primaryKey;autoIncrement;column:seq" json:"seq"`
	OrgID       ID        `gorm:"column:org_id;index;not null" json:"orgId"`
	EquipmentID ID        `gorm:"column:equipment_id;index;not null" json:"equipmentId"`
	EventType   string    `gorm:"column:event_type;size:16;index;not null" json:"eventType"`
	RefType     string    `gorm:"column:ref_type;size:16;not null" json:"refType"`
	RefID       string    `gorm:"column:ref_id;size:64;not null" json:"refId"`
	Title       string    `gorm:"size:128;not null" json:"title"`
	Summary     string    `gorm:"size:512" json:"summary"`
	OccurredAt  time.Time `gorm:"column:occurred_at;index;not null" json:"occurredAt"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (EquipmentEvent) TableName() string { return "equipment_events" }

type AIDiagnosis struct {
	ID                ID         `gorm:"primaryKey;autoIncrement" json:"id"`
	DiagnosisNo       string     `gorm:"column:diagnosis_no;size:48;uniqueIndex;not null" json:"diagnosisNo"`
	OrgID             ID         `gorm:"column:org_id;index;not null" json:"-"`
	EquipmentID       ID         `gorm:"column:equipment_id;index;not null" json:"equipmentId"`
	AlarmID           *ID        `gorm:"column:alarm_id;index" json:"alarmId"`
	MechanismMode     string     `gorm:"column:mechanism_mode;size:16" json:"-"`
	ModelVersion      string     `gorm:"column:model_version;size:64" json:"-"`
	Condition         string     `gorm:"column:operating_condition;size:32" json:"-"`
	DiagnosisEligible bool       `gorm:"column:diagnosis_eligible;not null;default:false" json:"-"`
	Confidence        float64    `gorm:"type:decimal(4,3);not null;default:0" json:"confidence"`
	ConfidenceLabel   string     `gorm:"column:confidence_label;size:16" json:"confidenceLabel"`
	Status            string     `gorm:"size:16;not null" json:"status"`
	FaultIDs          StringList `gorm:"column:fault_ids_json;type:text" json:"faultIds"`
	MechanismJSON     string     `gorm:"column:mechanism_json;type:longtext" json:"-"`
	Degraded          bool       `gorm:"not null;default:false" json:"degraded"`
	DegradedReason    string     `gorm:"column:degraded_reason;size:255" json:"degradedReason"`
	LLMCalled         bool       `gorm:"column:llm_called;not null;default:false" json:"llmCalled"`
	CreatedBy         ID         `gorm:"column:created_by" json:"-"`
	CreatedAt         time.Time  `json:"createdAt"`
}

func (AIDiagnosis) TableName() string { return "ai_diagnoses" }

type AIAdvice struct {
	ID             ID           `gorm:"primaryKey;autoIncrement" json:"id"`
	AdviceNo       string       `gorm:"column:advice_no;size:48;uniqueIndex;not null" json:"adviceNo"`
	OrgID          ID           `gorm:"column:org_id;index;not null" json:"-"`
	EquipmentID    ID           `gorm:"column:equipment_id;index;not null" json:"equipmentId"`
	DiagnosisID    *ID          `gorm:"column:diagnosis_id;index" json:"diagnosisId"`
	FaultID        *ID          `gorm:"column:fault_id;index" json:"faultId"`
	AlarmID        *ID          `gorm:"column:alarm_id;index" json:"alarmId"`
	Status         string       `gorm:"size:16;not null" json:"status"`
	Source         string       `gorm:"size:16;not null" json:"source"`
	ModelVersion   string       `gorm:"column:model_version;size:96" json:"modelVersion"`
	Analysis       string       `gorm:"type:text" json:"analysis"`
	Suggestions    StringList   `gorm:"column:suggestions_json;type:text" json:"suggestions"`
	Actions        ActionList   `gorm:"column:actions_json;type:text" json:"actions"`
	SafetyNotice   string       `gorm:"column:safety_notice;size:1024" json:"safetyNotice"`
	Citations      CitationList `gorm:"column:citation_ids_json;type:text" json:"citations"`
	CitationMode   string       `gorm:"column:citation_mode;size:16" json:"citationMode"`
	DegradedReason string       `gorm:"column:degraded_reason;size:255" json:"degradedReason"`
	Retryable      bool         `gorm:"not null;default:false" json:"retryable"`
	SafetyRetries  int          `gorm:"column:safety_retries;not null;default:0" json:"safetyRetries"`
	LatencyMs      int          `gorm:"column:latency_ms;not null;default:0" json:"latencyMs"`
	OutputHash     string       `gorm:"column:output_hash;size:64" json:"-"`
	Attempt        int          `gorm:"not null;default:1" json:"-"`
	CreatedBy      ID           `gorm:"column:created_by" json:"-"`
	CreatedAt      time.Time    `json:"createdAt"`
	UpdatedAt      time.Time    `json:"updatedAt"`
}

func (AIAdvice) TableName() string { return "ai_advices" }

type AIAdviceTask struct {
	ID            ID         `gorm:"primaryKey;autoIncrement" json:"id"`
	AlarmID       ID         `gorm:"column:alarm_id;uniqueIndex;not null" json:"alarmId"`
	EquipmentID   ID         `gorm:"column:equipment_id;index;not null" json:"equipmentId"`
	Status        string     `gorm:"size:16;not null" json:"status"`
	Attempts      int        `gorm:"not null;default:0" json:"attempts"`
	NextRunAt     time.Time  `gorm:"column:next_run_at;index;not null" json:"nextRunAt"`
	LastErrorCode string     `gorm:"column:last_error_code;size:64" json:"lastErrorCode"`
	AdviceID      *ID        `gorm:"column:advice_id" json:"adviceId"`
	LockedUntil   *time.Time `gorm:"column:locked_until;index" json:"-"`
	LockedBy      string     `gorm:"column:locked_by;size:96" json:"-"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

func (AIAdviceTask) TableName() string { return "ai_advice_tasks" }

type QaSession struct {
	ID            ID         `gorm:"primaryKey;autoIncrement" json:"id"`
	OrgID         ID         `gorm:"column:org_id;index;not null" json:"-"`
	UserID        ID         `gorm:"column:user_id;index;not null" json:"-"`
	Title         string     `gorm:"size:128;not null" json:"title"`
	Status        string     `gorm:"size:16;not null;default:ACTIVE" json:"-"`
	MessageCount  int        `gorm:"column:message_count;not null;default:0" json:"messageCount"`
	LastMessageAt *time.Time `gorm:"column:last_message_at" json:"lastMessageAt"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
	DeletedAt     *time.Time `gorm:"column:deleted_at;index" json:"-"`
}

func (QaSession) TableName() string { return "qa_sessions" }

type QaMessage struct {
	ID             ID           `gorm:"primaryKey;autoIncrement" json:"id"`
	SessionID      ID           `gorm:"column:session_id;index;not null" json:"sessionId"`
	OrgID          ID           `gorm:"column:org_id;index;not null" json:"-"`
	UserID         ID           `gorm:"column:user_id;index;not null" json:"-"`
	Role           string       `gorm:"size:16;not null" json:"role"`
	Content        string       `gorm:"type:text" json:"content"`
	Citations      CitationList `gorm:"column:citations_json;type:text" json:"citations"`
	Status         string       `gorm:"size:16" json:"status"`
	Source         string       `gorm:"size:16" json:"source"`
	ModelVersion   string       `gorm:"column:model_version;size:96" json:"modelVersion"`
	Degraded       bool         `gorm:"not null;default:false" json:"degraded"`
	DegradedReason string       `gorm:"column:degraded_reason;size:255" json:"degradedReason"`
	FeedbackRating string       `gorm:"column:feedback_rating;size:16" json:"feedbackRating"`
	FeedbackReason string       `gorm:"column:feedback_reason;size:500" json:"feedbackReason"`
	// KnowledgeBaseIDs preserves the original multi-KB selection so a
	// regenerate never silently widens to every visible KB.
	KnowledgeBaseIDs StringList `gorm:"column:knowledge_base_ids_json;type:text" json:"-"`
	RegeneratedFrom  *ID        `gorm:"column:regenerated_from" json:"regeneratedFrom"`
	CreatedAt        time.Time  `json:"createdAt"`
}

func (QaMessage) TableName() string { return "qa_messages" }

type KnowledgeBase struct {
	ID            ID         `gorm:"primaryKey;autoIncrement" json:"id"`
	Code          string     `gorm:"size:64;uniqueIndex;not null" json:"code"`
	Name          string     `gorm:"size:128;not null" json:"name"`
	Description   string     `gorm:"size:512" json:"description"`
	Status        string     `gorm:"size:16;not null;default:ACTIVE" json:"status"`
	Version       int        `gorm:"not null;default:1" json:"version"`
	CreatedBy     ID         `gorm:"column:created_by" json:"-"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
	DeletedAt     *time.Time `gorm:"column:deleted_at;index" json:"-"`
	DocumentCount int        `gorm:"-" json:"documentCount"`
	ChunkCount    int        `gorm:"-" json:"chunkCount"`
}

func (KnowledgeBase) TableName() string { return "knowledge_bases" }

type KnowledgeDocument struct {
	ID            ID         `gorm:"primaryKey;autoIncrement" json:"id"`
	KbID          ID         `gorm:"column:kb_id;index;not null" json:"kbId"`
	SourceID      string     `gorm:"column:source_id;size:96;not null" json:"sourceId"`
	Title         string     `gorm:"size:128;not null" json:"title"`
	Content       string     `gorm:"type:mediumtext;not null" json:"content"`
	ContentLength int        `gorm:"column:content_length;not null;default:0" json:"contentLength"`
	Status        string     `gorm:"size:16;not null;default:ACTIVE" json:"status"`
	Version       int        `gorm:"not null;default:1" json:"version"`
	CreatedBy     ID         `gorm:"column:created_by" json:"-"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
	DeletedAt     *time.Time `gorm:"column:deleted_at;index" json:"-"`
	ChunkCount    int        `gorm:"-" json:"chunkCount"`
}

func (KnowledgeDocument) TableName() string { return "knowledge_documents" }

type KnowledgeChunk struct {
	ID        ID         `gorm:"primaryKey;autoIncrement" json:"-"`
	KbID      ID         `gorm:"column:kb_id;index;not null" json:"-"`
	DocID     ID         `gorm:"column:doc_id;index;not null" json:"-"`
	ChunkNo   int        `gorm:"column:chunk_no;not null" json:"-"`
	ChunkID   string     `gorm:"column:chunk_id;size:128;uniqueIndex;not null" json:"chunkId"`
	Content   string     `gorm:"column:content;size:400;not null" json:"-"`
	NgramText string     `gorm:"column:ngram_text;type:text" json:"-"`
	DeletedAt *time.Time `gorm:"column:deleted_at;index" json:"-"`
	CreatedAt time.Time  `json:"-"`
}

func (KnowledgeChunk) TableName() string { return "knowledge_chunks" }

// ---- API DTOs -------------------------------------------------------------

type FaultCreateRequest struct {
	EquipmentID     string   `json:"equipmentId"`
	FaultCode       string   `json:"faultCode"`
	FaultName       string   `json:"faultName"`
	Severity        string   `json:"severity"`
	Description     string   `json:"description"`
	Evidence        []string `json:"evidence"`
	ClientRequestID string   `json:"clientRequestId"`
}

type FaultUpdateRequest struct {
	Status      string  `json:"status"`
	Severity    string  `json:"severity"`
	Description *string `json:"description"`
	HandlerID   string  `json:"handlerId"`
	Note        string  `json:"note"`
	Version     int     `json:"version"`
}

type FaultCloseRequest struct {
	Version   int    `json:"version"`
	CloseNote string `json:"closeNote"`
}

type AlarmToFaultRequest struct {
	FaultCode   string `json:"faultCode"`
	FaultName   string `json:"faultName"`
	Severity    string `json:"severity"`
	Description string `json:"description"`
}

type HazardCreateRequest struct {
	EquipmentID     string `json:"equipmentId"`
	Title           string `json:"title"`
	Description     string `json:"description"`
	Severity        string `json:"severity"`
	SourceType      string `json:"sourceType"`
	SourceID        string `json:"sourceId"`
	DueAt           string `json:"dueAt"`
	ClientRequestID string `json:"clientRequestId"`
}

type HazardUpdateRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Severity    *string `json:"severity"`
	Status      string  `json:"status"`
	DueAt       *string `json:"dueAt"`
	Version     int     `json:"version"`
}

type HazardCloseRequest struct {
	Version   int    `json:"version"`
	CloseNote string `json:"closeNote"`
}

type WorkOrderCreateRequest struct {
	EquipmentID string `json:"equipmentId"`
	FaultID     string `json:"faultId"`
	HazardID    string `json:"hazardId"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Priority    string `json:"priority"`
	AssigneeID  string `json:"assigneeId"`
	DueAt       string `json:"dueAt"`
}

type WorkOrderUpdateRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Priority    string  `json:"priority"`
	AssigneeID  *string `json:"assigneeId"`
	DueAt       *string `json:"dueAt"`
	Version     int     `json:"version"`
}

type WorkOrderTransitionRequest struct {
	Action     string `json:"action"`
	Version    int    `json:"version"`
	AssigneeID string `json:"assigneeId"`
	Note       string `json:"note"`
	CloseNote  string `json:"closeNote"`
}

type ArchiveEventOut struct {
	Seq        uint64 `json:"seq"`
	EventType  string `json:"eventType"`
	RefType    string `json:"refType"`
	RefID      string `json:"refId"`
	Title      string `json:"title"`
	Summary    string `json:"summary"`
	OccurredAt string `json:"occurredAt"`
}

const (
	HealthSourceAlarm  = "ALARM"
	HealthSourceFault  = "FAULT"
	HealthSourceHazard = "HAZARD"
	HealthKindDeduct   = "DEDUCT"
	HealthKindRestore  = "RESTORE"
)

type HealthDeductionOut struct {
	SourceType string `json:"sourceType"`
	SourceID   string `json:"sourceId"`
	Kind       string `json:"kind"`
	Restored   bool   `json:"restored"`
	RuleCode   string `json:"ruleCode"`
	Delta      int    `json:"delta"`
	Reason     string `json:"reason"`
	ReasonID   string `json:"reasonId"`
	OccurredAt string `json:"occurredAt"`
}

type HealthSnapshot struct {
	EquipmentID      string               `json:"equipmentId"`
	Score            int                  `json:"score"`
	Level            string               `json:"level"`
	Deductions       []HealthDeductionOut `json:"deductions"`
	DeductionTotal   int                  `json:"deductionTotal"`
	ScoreReconciled  bool                 `json:"scoreReconciled"`
	SameDayDedup     bool                 `json:"sameDayDedup"`
	LastCalculatedAt string               `json:"lastCalculatedAt"`
}

type HealthChangeOut struct {
	ID          string `json:"id"`
	ScoreBefore int    `json:"scoreBefore"`
	ScoreAfter  int    `json:"scoreAfter"`
	Delta       int    `json:"delta"`
	ReasonType  string `json:"reasonType"`
	ReasonID    string `json:"reasonId"`
	Note        string `json:"note"`
	CreatedAt   string `json:"createdAt"`
}

type HealthReport struct {
	EquipmentID     string               `json:"equipmentId"`
	GeneratedAt     string               `json:"generatedAt"`
	Score           int                  `json:"score"`
	Level           string               `json:"level"`
	WindowDays      int                  `json:"windowDays"`
	Deductions      []HealthDeductionOut `json:"deductions"`
	DeductionTotal  int                  `json:"deductionTotal"`
	ScoreReconciled bool                 `json:"scoreReconciled"`
	TopFaults       []FaultEvent         `json:"topFaults"`
	Recommendations []string             `json:"recommendations"`
	Disclaimer      string               `json:"disclaimer"`
}

type MechanismCandidate struct {
	FaultCode       string   `json:"faultCode"`
	Name            string   `json:"name"`
	Probability     float64  `json:"probability"`
	ConfidenceLabel string   `json:"confidenceLabel"`
	Evidence        []string `json:"evidence"`
	Severity        string   `json:"severity"`
}

type MechanismResult struct {
	Mode              string               `json:"mode"`
	Mock              bool                 `json:"mock"`
	ModelVersion      string               `json:"modelVersion"`
	Condition         string               `json:"condition"`
	DiagnosisEligible bool                 `json:"diagnosisEligible"`
	Faults            []MechanismCandidate `json:"faults"`
	Notes             []string             `json:"notes,omitempty"`
	Source            string               `json:"source"`
	FallbackReason    string               `json:"fallbackReason,omitempty"`
}

type DiagnosisRequest struct {
	EquipmentID      string   `json:"equipmentId"`
	AlarmID          string   `json:"alarmId"`
	IncludeAdvice    *bool    `json:"includeAdvice"`
	MockScenario     string   `json:"mockScenario"`
	KnowledgeBaseIDs []string `json:"knowledgeBaseIds"`
}

type DiagnosisDetail struct {
	DiagnosisID     string          `json:"diagnosisId"`
	DiagnosisNo     string          `json:"diagnosisNo"`
	EquipmentID     string          `json:"equipmentId"`
	AlarmID         *string         `json:"alarmId"`
	Status          string          `json:"status"`
	Confidence      float64         `json:"confidence"`
	ConfidenceLabel string          `json:"confidenceLabel"`
	Disposition     string          `json:"disposition"`
	Mechanism       MechanismResult `json:"mechanism"`
	FaultIDs        []string        `json:"faultIds"`
	AdviceID        *string         `json:"adviceId"`
	Degraded        bool            `json:"degraded"`
	DegradedReason  string          `json:"degradedReason,omitempty"`
	LLMCalled       bool            `json:"llmCalled"`
	CreatedAt       string          `json:"createdAt"`
}

type SuggestionAction struct {
	Index     int    `json:"index"`
	Action    string `json:"action"`
	Object    string `json:"object"`
	Frequency string `json:"frequency"`
	Deadline  string `json:"deadline"`
	Text      string `json:"text"`
}

type Citation struct {
	SourceID        string  `json:"sourceId"`
	Title           string  `json:"title,omitempty"`
	Snippet         string  `json:"snippet,omitempty"`
	Score           float64 `json:"score,omitempty"`
	KnowledgeBaseID string  `json:"knowledgeBaseId,omitempty"`
	ChunkID         string  `json:"chunkId"`
	DocumentID      string  `json:"documentId,omitempty"`
	DocumentURL     string  `json:"documentUrl,omitempty"`
}

type AdviceGenerateRequest struct {
	DiagnosisID      string   `json:"diagnosisId"`
	FaultID          string   `json:"faultId"`
	AlarmID          string   `json:"alarmId"`
	KnowledgeBaseIDs []string `json:"knowledgeBaseIds"`
}

type AdviceOut struct {
	ID             string             `json:"id"`
	AdviceNo       string             `json:"adviceNo"`
	EquipmentID    string             `json:"equipmentId"`
	DiagnosisID    *string            `json:"diagnosisId"`
	FaultID        *string            `json:"faultId"`
	AlarmID        *string            `json:"alarmId"`
	Status         string             `json:"status"`
	Source         string             `json:"source"`
	ModelVersion   string             `json:"modelVersion"`
	Analysis       string             `json:"analysis"`
	Suggestions    []string           `json:"suggestions"`
	Actions        []SuggestionAction `json:"actions"`
	SafetyNotice   string             `json:"safetyNotice"`
	Citations      []Citation         `json:"citations"`
	CitationMode   string             `json:"citationMode"`
	Degraded       bool               `json:"degraded"`
	DegradedReason string             `json:"degradedReason,omitempty"`
	Retryable      bool               `json:"retryable"`
	SafetyRetries  int                `json:"safetyRetries"`
	LatencyMs      int                `json:"latencyMs"`
	GeneratedAt    string             `json:"generatedAt"`
	CreatedAt      string             `json:"createdAt"`
}

type QaAskRequest struct {
	SessionID        string   `json:"sessionId"`
	Question         string   `json:"question"`
	KnowledgeBaseIDs []string `json:"knowledgeBaseIds"`
	WebEnabled       bool     `json:"webEnabled"`
	TopK             int      `json:"topK"`
}

type QaAnswer struct {
	MessageID      string     `json:"messageId"`
	SessionID      string     `json:"sessionId"`
	Status         string     `json:"status"`
	Answer         string     `json:"answer"`
	Citations      []Citation `json:"citations"`
	CitationMode   string     `json:"citationMode"`
	NoHit          bool       `json:"noHit"`
	Blocked        bool       `json:"blocked"`
	Source         string     `json:"source"`
	SafetyNotice   string     `json:"safetyNotice"`
	Degraded       bool       `json:"degraded"`
	DegradedReason string     `json:"degradedReason,omitempty"`
	Retryable      bool       `json:"retryable"`
	ModelVersion   string     `json:"modelVersion"`
	WebEnabled     bool       `json:"webEnabled"`
	WebStatus      string     `json:"webStatus"`
	GeneratedAt    string     `json:"generatedAt"`
}

type QaSessionCreateRequest struct {
	Title string `json:"title"`
}

type QaSessionOut struct {
	ID            string  `json:"id"`
	Title         string  `json:"title"`
	MessageCount  int     `json:"messageCount"`
	LastMessageAt *string `json:"lastMessageAt"`
	CreatedAt     string  `json:"createdAt"`
	UpdatedAt     string  `json:"updatedAt"`
}

type QaMessageOut struct {
	ID              string     `json:"id"`
	SessionID       string     `json:"sessionId"`
	Role            string     `json:"role"`
	Content         string     `json:"content"`
	Citations       []Citation `json:"citations"`
	Status          string     `json:"status"`
	Source          string     `json:"source"`
	ModelVersion    string     `json:"modelVersion"`
	Degraded        bool       `json:"degraded"`
	DegradedReason  string     `json:"degradedReason,omitempty"`
	FeedbackRating  string     `json:"feedbackRating,omitempty"`
	FeedbackReason  string     `json:"feedbackReason,omitempty"`
	RegeneratedFrom *string    `json:"regeneratedFrom"`
	CreatedAt       string     `json:"createdAt"`
}

type FeedbackRequest struct {
	Rating string `json:"rating"`
	Reason string `json:"reason"`
}

type KnowledgeBaseCreateRequest struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type KnowledgeBaseUpdateRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Version     int     `json:"version"`
}

type KnowledgeDocumentCreateRequest struct {
	SourceID string `json:"sourceId"`
	Title    string `json:"title"`
	Content  string `json:"content"`
}

type KnowledgeDocumentUpdateRequest struct {
	Title   *string `json:"title"`
	Content *string `json:"content"`
	Version int     `json:"version"`
}

type KnowledgeDocumentSummary struct {
	ID            string `json:"id"`
	KbID          string `json:"kbId"`
	SourceID      string `json:"sourceId"`
	Title         string `json:"title"`
	ContentLength int    `json:"contentLength"`
	ChunkCount    int    `json:"chunkCount"`
	Status        string `json:"status"`
	Version       int    `json:"version"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
}

type KnowledgeDocumentOut struct {
	KnowledgeDocumentSummary
	Content string `json:"content"`
}

type KnowledgeSearchRequest struct {
	Query            string   `json:"query"`
	KnowledgeBaseIDs []string `json:"knowledgeBaseIds"`
	WebEnabled       bool     `json:"webEnabled"`
	TopK             int      `json:"topK"`
}

type KnowledgeSearchResponse struct {
	Query                    string     `json:"query"`
	Items                    []Citation `json:"items"`
	Total                    int        `json:"total"`
	SearchedKnowledgeBaseIDs []string   `json:"searchedKnowledgeBaseIds"`
	WebEnabled               bool       `json:"webEnabled"`
	WebStatus                string     `json:"webStatus"`
}

type SearchCriteria struct {
	Query            string
	KnowledgeBaseIDs []string
	TopK             int
}

type KnowledgeHit struct {
	Citation Citation
	Content  string
}

func ConfidenceFor(p float64) string {
	switch {
	case p >= 0.75:
		return ConfidenceConfirmed
	case p >= 0.60:
		return ConfidenceSuspected
	default:
		return ConfidenceRecorded
	}
}

func SeverityForAlarm(level string) string {
	switch level {
	case LevelStop:
		return SeverityCritical
	case LevelCritical:
		return SeverityHigh
	case LevelAlarm:
		return SeverityMedium
	default:
		return SeverityLow
	}
}
