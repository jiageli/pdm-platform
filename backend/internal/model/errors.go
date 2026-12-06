package model

import (
	"errors"
	"fmt"
)

const (
	CodeUnauthorized          = "UNAUTHORIZED"
	CodeInvalidCredentials    = "INVALID_CREDENTIALS"
	CodeForbidden             = "FORBIDDEN"
	CodeNotFound              = "NOT_FOUND"
	CodeValidationFailed      = "VALIDATION_FAILED"
	CodeReadOnlyField         = "READ_ONLY_FIELD"
	CodeCodeImmutable         = "CODE_IMMUTABLE"
	CodeBatchTooLarge         = "BATCH_TOO_LARGE"
	CodeBatchConflict         = "BATCH_CONFLICT"
	CodeDeviceScope           = "DEVICE_SCOPE"
	CodePayloadTooLarge       = "PAYLOAD_TOO_LARGE"
	CodeImportHeaderMissing   = "IMPORT_HEADER_MISSING"
	CodeImportHasErrors       = "IMPORT_HAS_ERRORS"
	CodeImportLimitExceeded   = "IMPORT_LIMIT_EXCEEDED"
	CodeExportLimitExceeded   = "EXPORT_LIMIT_EXCEEDED"
	CodeDuplicated            = "DUPLICATED"
	CodeVersionConflict       = "VERSION_CONFLICT"
	CodeReferenced            = "REFERENCED"
	CodeTooManyRequests       = "TOO_MANY_REQUESTS"
	CodeDependencyUnavailable = "DEPENDENCY_UNAVAILABLE"
	CodeInternal              = "INTERNAL"
	CodeInvalidTransition     = "INVALID_TRANSITION"
	CodeMechanismRequired     = "MECHANISM_REQUIRED"
	CodeWebDisabled           = "WEB_DISABLED"
	CodeMockForbidden         = "MOCK_SCENARIO_FORBIDDEN"

	// P2 integration error vocabulary. These are wire codes, not messages.
	CodeAuditUnavailable     = "AUDIT_UNAVAILABLE"
	CodeSSOStateInvalid      = "SSO_STATE_INVALID"
	CodeSSOCodeInvalid       = "SSO_CODE_INVALID"
	CodeSSOTicketInvalid     = "SSO_TICKET_INVALID"
	CodeSSOUserUnmapped      = "SSO_USER_UNMAPPED"
	CodeSSORoleFallback      = "SSO_ROLE_FALLBACK"
	CodeSSOUnavailable       = "SSO_UNAVAILABLE"
	CodeBreakGlassDisabled   = "BREAK_GLASS_DISABLED"
	CodeOrgCycle             = "ORG_CYCLE"
	CodeUnknownRole          = "UNKNOWN_ROLE"
	CodePlatformAuthFail     = "PLATFORM_AUTH_FAILED"
	CodeModelCircuitOpen     = "MODEL_CIRCUIT_OPEN"
	CodeModelUnavailable     = "MODEL_UNAVAILABLE"
	CodeCompensationConflict = "COMPENSATION_CONFLICT"
	CodeMockDisabled         = "MOCK_DISABLED"
	CodeUnsupported          = "UNSUPPORTED"
)

// ErrDependencyUnavailable marks an infrastructure dependency (Redis/DB)
// failure so the HTTP layer can return 503 instead of masquerading as 401.
var ErrDependencyUnavailable = errors.New("dependency unavailable")

// AppError is the single error shape rendered by the HTTP layer.
type AppError struct {
	Code    string         `json:"code"`
	Status  int            `json:"-"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

func (e *AppError) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

func NewError(status int, code, message string) *AppError {
	return &AppError{Status: status, Code: code, Message: message}
}

func BadRequest(message string, details map[string]any) *AppError {
	return &AppError{Status: 400, Code: CodeValidationFailed, Message: message, Details: details}
}

func FieldError(field, rule, message string) *AppError {
	return &AppError{Status: 400, Code: CodeValidationFailed, Message: message, Details: map[string]any{"field": field, "rule": rule}}
}

func BatchConflict(message string) *AppError {
	return NewError(409, CodeBatchConflict, message)
}

func DeviceScope(message string) *AppError {
	return NewError(403, CodeDeviceScope, message)
}

func PayloadTooLarge(message string, details map[string]any) *AppError {
	return &AppError{Status: 413, Code: CodePayloadTooLarge, Message: message, Details: details}
}

func DependencyUnavailable(message string) *AppError {
	return NewError(503, CodeDependencyUnavailable, message)
}

func NotFound(message string) *AppError {
	return NewError(404, CodeNotFound, message)
}

func Forbidden(message string) *AppError {
	return NewError(403, CodeForbidden, message)
}

func Duplicated(field, message string) *AppError {
	return &AppError{Status: 409, Code: CodeDuplicated, Message: message, Details: map[string]any{"field": field}}
}

func VersionConflict(current, submitted int) *AppError {
	return &AppError{Status: 409, Code: CodeVersionConflict, Message: "数据已被他人修改，请刷新后重试",
		Details: map[string]any{"currentVersion": current, "submittedVersion": submitted}}
}

func Referenced(message string, refs []Reference) *AppError {
	list := make([]map[string]any, 0, len(refs))
	for _, r := range refs {
		list = append(list, map[string]any{"type": r.Type, "id": r.ID, "code": r.Code})
	}
	return &AppError{Status: 409, Code: CodeReferenced, Message: message, Details: map[string]any{"references": list}}
}

type Reference struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Code string `json:"code"`
}

func InvalidTransition(message string) *AppError {
	return NewError(409, CodeInvalidTransition, message)
}

func MechanismRequired(message string) *AppError {
	return NewError(409, CodeMechanismRequired, message)
}

func WebDisabled(message string) *AppError {
	return NewError(400, CodeWebDisabled, message)
}
