package client_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/jeffWelling/vkj/client"
	"github.com/jeffWelling/vkj/config"
	"github.com/jeffWelling/vkj/logging"
	"github.com/jeffWelling/vkj/output"
)

// newTestClient creates a Client pointed at the given test server URL with a 1-second timeout.
func newTestClient(t *testing.T, serverURL string) *client.Client {
	t.Helper()
	cfg := &config.Config{
		ServerURL: serverURL,
		Token:     "test-token-abc123",
		Timeout:   1,
	}
	logger := logging.Nop()
	return client.New(cfg, logger, false)
}

// TestAuthHeader verifies that every request sends "Authorization: Bearer <token>".
func TestAuthHeader(t *testing.T) {
	var gotAuth string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"id":1}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)

	if _, err := c.Get("/api/v1/tasks/1"); err != nil {
		t.Fatalf("Get: unexpected error: %v", err)
	}

	want := "Bearer test-token-abc123"
	if gotAuth != want {
		t.Errorf("Authorization header = %q, want %q", gotAuth, want)
	}
}

// TestContentTypeHeader verifies that requests with bodies include the correct Content-Type.
func TestContentTypeHeader(t *testing.T) {
	var gotContentType string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"id":1}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)

	payload := map[string]string{"title": "New Task"}
	if _, err := c.Create("/api/v1/tasks", payload); err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	if gotContentType != "application/json" {
		t.Errorf("Content-Type = %q, want %q", gotContentType, "application/json")
	}
}

// TestErrorMapping verifies that HTTP error status codes map to the correct APIError codes and exit codes.
func TestErrorMapping(t *testing.T) {
	cases := []struct {
		status       int
		wantCode     string
		wantExitCode int
	}{
		{http.StatusUnauthorized, "auth_failed", output.ExitAuthFailure},
		{http.StatusForbidden, "permission_denied", output.ExitAuthFailure},
		{http.StatusNotFound, "not_found", output.ExitNotFound},
		{http.StatusConflict, "conflict", output.ExitConflict},
		{http.StatusUnprocessableEntity, "validation_error", output.ExitUsageError},
		{http.StatusTooManyRequests, "rate_limited", output.ExitTransient},
		{http.StatusInternalServerError, "server_error", output.ExitServerError},
		{http.StatusBadGateway, "server_error", output.ExitServerError},
		{http.StatusServiceUnavailable, "server_error", output.ExitServerError},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(fmt.Sprintf("HTTP_%d", tc.status), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				fmt.Fprintf(w, `{"message":"test error for %d"}`, tc.status)
			}))
			defer srv.Close()

			c := newTestClient(t, srv.URL)
			_, err := c.Get("/api/v1/tasks/1")
			if err == nil {
				t.Fatal("expected error, got nil")
			}

			apiErr, ok := err.(*output.APIError)
			if !ok {
				t.Fatalf("error type = %T, want *output.APIError", err)
			}

			if apiErr.Code != tc.wantCode {
				t.Errorf("error code = %q, want %q", apiErr.Code, tc.wantCode)
			}

			if got := apiErr.ExitCode(); got != tc.wantExitCode {
				t.Errorf("exit code = %d, want %d", got, tc.wantExitCode)
			}
		})
	}
}

// TestVikunjaErrorMessageExtraction verifies that the Vikunja "message" field is used
// when present in the error response body.
func TestVikunjaErrorMessageExtraction(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"message":"task with id 42 not found","code":3001}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	_, err := c.Get("/api/v1/tasks/42")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	apiErr, ok := err.(*output.APIError)
	if !ok {
		t.Fatalf("error type = %T, want *output.APIError", err)
	}

	if !strings.Contains(apiErr.Message, "task with id 42 not found") {
		t.Errorf("message = %q, want it to contain Vikunja's message", apiErr.Message)
	}
}

// TestTimeout verifies that a request to a hanging server returns a timeout APIError.
func TestTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Block until the request context is cancelled (client timeout fires or
		// the test server is shut down), so srv.Close() does not deadlock.
		<-r.Context().Done()
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL) // 1-second timeout from newTestClient

	_, err := c.Get("/api/v1/tasks/1")
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}

	apiErr, ok := err.(*output.APIError)
	if !ok {
		t.Fatalf("error type = %T, want *output.APIError", err)
	}

	if apiErr.Code != "timeout" {
		t.Errorf("error code = %q, want %q", apiErr.Code, "timeout")
	}

	if apiErr.ExitCode() != output.ExitTransient {
		t.Errorf("exit code = %d, want %d", apiErr.ExitCode(), output.ExitTransient)
	}
}

// TestConnectionRefused verifies that a request to a non-listening port returns
// a connection_failed APIError.
func TestConnectionRefused(t *testing.T) {
	// Port 1 is reliably not listening.
	c := newTestClient(t, "http://127.0.0.1:1")

	_, err := c.Get("/api/v1/tasks/1")
	if err == nil {
		t.Fatal("expected connection error, got nil")
	}

	apiErr, ok := err.(*output.APIError)
	if !ok {
		t.Fatalf("error type = %T, want *output.APIError", err)
	}

	if apiErr.Code != "connection_failed" {
		t.Errorf("error code = %q, want %q", apiErr.Code, "connection_failed")
	}
}

// TestPaginationHeaders verifies that pagination metadata is extracted from response headers.
func TestPaginationHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-pagination-total-pages", "5")
		w.Header().Set("x-pagination-result-count", "47")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":1},{"id":2}]`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)

	params := url.Values{"page": {"2"}, "per_page": {"10"}}
	_, pagination, err := c.GetWithPagination("/api/v1/tasks", params)
	if err != nil {
		t.Fatalf("GetWithPagination: unexpected error: %v", err)
	}

	if pagination == nil {
		t.Fatal("pagination = nil, want non-nil")
	}

	if pagination.TotalPages != 5 {
		t.Errorf("TotalPages = %d, want 5", pagination.TotalPages)
	}

	if pagination.ResultCount != 47 {
		t.Errorf("ResultCount = %d, want 47", pagination.ResultCount)
	}
}

// TestPaginationAbsent verifies that when no pagination headers are present,
// GetWithPagination returns a nil PaginationInfo.
func TestPaginationAbsent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":1}]`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)

	_, pagination, err := c.GetWithPagination("/api/v1/tasks", nil)
	if err != nil {
		t.Fatalf("GetWithPagination: unexpected error: %v", err)
	}

	if pagination != nil {
		t.Errorf("pagination = %+v, want nil when headers are absent", pagination)
	}
}

// TestGetWithParams verifies that query parameters are appended to the request URL.
func TestGetWithParams(t *testing.T) {
	var gotQuery url.Values

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[]`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)

	params := url.Values{
		"page":     {"3"},
		"per_page": {"25"},
	}
	if _, err := c.GetWithParams("/api/v1/tasks", params); err != nil {
		t.Fatalf("GetWithParams: unexpected error: %v", err)
	}

	if gotQuery.Get("page") != "3" {
		t.Errorf("query param page = %q, want %q", gotQuery.Get("page"), "3")
	}
	if gotQuery.Get("per_page") != "25" {
		t.Errorf("query param per_page = %q, want %q", gotQuery.Get("per_page"), "25")
	}
}

// TestCreateSendsPUT verifies that Create uses the v1 PUT HTTP method.
func TestCreateSendsPUT(t *testing.T) {
	var gotMethod string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":1}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)

	payload := map[string]string{"title": "New Task"}
	if _, err := c.Create("/api/v1/tasks", payload); err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPut {
		t.Errorf("HTTP method = %q, want PUT", gotMethod)
	}
}

// TestUpdateSendsPOST verifies that Update uses the v1 POST HTTP method.
func TestUpdateSendsPOST(t *testing.T) {
	var gotMethod string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"id":1}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)

	payload := map[string]string{"title": "Updated Task"}
	if _, err := c.Update("/api/v1/tasks/1", payload); err != nil {
		t.Fatalf("Update: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("HTTP method = %q, want POST", gotMethod)
	}
}

// TestDeleteSendsDELETE verifies that Delete uses the DELETE HTTP method.
func TestDeleteSendsDELETE(t *testing.T) {
	var gotMethod string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"task deleted"}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)

	if _, err := c.Delete("/api/v1/tasks/1"); err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}

	if gotMethod != http.MethodDelete {
		t.Errorf("HTTP method = %q, want DELETE", gotMethod)
	}
}

// TestResponseBodyReturned verifies that the raw JSON response body is returned unchanged.
func TestResponseBodyReturned(t *testing.T) {
	want := `{"id":42,"title":"my task"}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, want)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)

	raw, err := c.Get("/api/v1/tasks/42")
	if err != nil {
		t.Fatalf("Get: unexpected error: %v", err)
	}

	// Unmarshal both to compare structurally (whitespace-insensitive).
	var gotMap, wantMap map[string]interface{}
	if err := json.Unmarshal(raw, &gotMap); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if err := json.Unmarshal([]byte(want), &wantMap); err != nil {
		t.Fatalf("unmarshal want: %v", err)
	}

	if fmt.Sprint(gotMap) != fmt.Sprint(wantMap) {
		t.Errorf("response body = %s, want %s", raw, want)
	}
}

func TestServerURLAcceptsRootAndLegacyAPISuffixWithoutDoubling(t *testing.T) {
	for _, suffix := range []string{"", "/api/v1", "/api/v1/"} {
		t.Run(suffix, func(t *testing.T) {
			var gotPath string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				fmt.Fprint(w, `{}`)
			}))
			defer srv.Close()

			c := newTestClient(t, srv.URL+suffix)
			if _, err := c.Get("/api/v1/tasks/1"); err != nil {
				t.Fatal(err)
			}
			if gotPath != "/api/v1/tasks/1" {
				t.Fatalf("path = %q, want one /api/v1 prefix", gotPath)
			}
		})
	}
}
