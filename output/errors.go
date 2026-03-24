package output

import "fmt"

// Exit codes per spec Section 4.4
const (
	ExitSuccess      = 0
	ExitGeneralError = 1
	ExitUsageError   = 2
	ExitNotFound     = 3
	ExitAuthFailure  = 4
	ExitConflict     = 5
	ExitTransient    = 10
	ExitServerError  = 11
)

// APIError represents a structured error from the Vikunja API or CLI.
type APIError struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *APIError) ExitCode() int {
	switch e.Code {
	case "not_found":
		return ExitNotFound
	case "auth_failed", "permission_denied", "token_expired":
		return ExitAuthFailure
	case "conflict", "already_exists":
		return ExitConflict
	case "validation_error", "confirmation_required":
		return ExitUsageError
	case "rate_limited", "timeout", "connection_failed":
		return ExitTransient
	case "server_error", "upstream_error":
		return ExitServerError
	default:
		return ExitGeneralError
	}
}

func (e *APIError) IsRetryable() bool {
	switch e.Code {
	case "rate_limited", "timeout", "connection_failed", "server_error":
		return true
	default:
		return false
	}
}

// NewAPIError creates a new APIError.
func NewAPIError(code, message string, details interface{}) *APIError {
	return &APIError{Code: code, Message: message, Details: details}
}
