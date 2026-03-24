package output

import "testing"

func TestExitCodeMapping(t *testing.T) {
	tests := []struct {
		code     string
		expected int
	}{
		{"not_found", ExitNotFound},
		{"auth_failed", ExitAuthFailure},
		{"permission_denied", ExitAuthFailure},
		{"conflict", ExitConflict},
		{"validation_error", ExitUsageError},
		{"rate_limited", ExitTransient},
		{"timeout", ExitTransient},
		{"connection_failed", ExitTransient},
		{"server_error", ExitServerError},
		{"confirmation_required", ExitUsageError},
		{"unknown_code", ExitGeneralError},
	}
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			err := &APIError{Code: tt.code, Message: "test"}
			if got := err.ExitCode(); got != tt.expected {
				t.Errorf("ExitCode() for %q = %d, want %d", tt.code, got, tt.expected)
			}
		})
	}
}

func TestAPIErrorRetryable(t *testing.T) {
	retryable := &APIError{Code: "rate_limited"}
	if !retryable.IsRetryable() {
		t.Error("rate_limited should be retryable")
	}
	notRetryable := &APIError{Code: "not_found"}
	if notRetryable.IsRetryable() {
		t.Error("not_found should not be retryable")
	}
}
