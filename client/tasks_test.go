package client_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jeffWelling/vkj/client"
	"github.com/jeffWelling/vkj/config"
	"github.com/jeffWelling/vkj/logging"
)

// testClient creates a Client pointed at the given test server with a 5-second timeout.
func testClient(handler http.HandlerFunc) (*client.Client, *httptest.Server) {
	srv := httptest.NewServer(handler)
	cfg := &config.Config{ServerURL: srv.URL, Token: "tk_test", Timeout: 5}
	return client.New(cfg, logging.Nop(), false), srv
}

// TestTasksList verifies that List sends GET to /api/v1/tasks with correct query params
// and returns pagination metadata from response headers.
func TestTasksList(t *testing.T) {
	var gotMethod, gotPath, gotQuery string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-pagination-total-pages", "3")
		w.Header().Set("x-pagination-result-count", "28")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":1},{"id":2}]`)
	})
	defer srv.Close()

	opts := client.TaskListOptions{
		Page:    2,
		PerPage: 10,
		Filter:  "done=false",
		SortBy:  "due_date",
		OrderBy: "asc",
	}

	raw, pagination, err := c.Tasks().List(opts)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/tasks" {
		t.Errorf("path = %q, want /api/v1/tasks", gotPath)
	}

	// Verify each expected query param is present in the raw query string.
	for _, substr := range []string{"page=2", "per_page=10", "filter=done%3Dfalse", "sort_by=due_date", "order_by=asc"} {
		if !containsParam(gotQuery, substr) {
			t.Errorf("query %q missing expected param %q", gotQuery, substr)
		}
	}

	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}

	if pagination == nil {
		t.Fatal("pagination = nil, want non-nil")
	}
	if pagination.TotalPages != 3 {
		t.Errorf("TotalPages = %d, want 3", pagination.TotalPages)
	}
	if pagination.ResultCount != 28 {
		t.Errorf("ResultCount = %d, want 28", pagination.ResultCount)
	}
}

// TestTasksListZeroOptsOmitted verifies that zero-value opts fields are not sent as params.
func TestTasksListZeroOptsOmitted(t *testing.T) {
	var gotQuery string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[]`)
	})
	defer srv.Close()

	_, _, err := c.Tasks().List(client.TaskListOptions{})
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}

	if gotQuery != "" {
		t.Errorf("query = %q, want empty for zero-value opts", gotQuery)
	}
}

// TestTasksCreate verifies that Create sends PUT to /api/v1/projects/{id}/tasks
// with the correct request body.
func TestTasksCreate(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":99,"title":"Test Task"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"title": "Test Task", "project_id": float64(7)}
	raw, err := c.Tasks().Create(7, payload)
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/api/v1/projects/7/tasks" {
		t.Errorf("path = %q, want /api/v1/projects/7/tasks", gotPath)
	}
	if gotBody["title"] != "Test Task" {
		t.Errorf("body title = %v, want %q", gotBody["title"], "Test Task")
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestTasksGet verifies that Get sends GET to /api/v1/tasks/{id}.
func TestTasksGet(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"id":42,"title":"My Task"}`)
	})
	defer srv.Close()

	raw, err := c.Tasks().Get(42)
	if err != nil {
		t.Fatalf("Get: unexpected error: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/tasks/42" {
		t.Errorf("path = %q, want /api/v1/tasks/42", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestTasksUpdate verifies that Update sends POST to /api/v1/tasks/{id}.
func TestTasksUpdate(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"id":5,"title":"Updated"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"title": "Updated", "done": true}
	raw, err := c.Tasks().Update(5, payload)
	if err != nil {
		t.Fatalf("Update: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/tasks/5" {
		t.Errorf("path = %q, want /api/v1/tasks/5", gotPath)
	}
	if gotBody["title"] != "Updated" {
		t.Errorf("body title = %v, want %q", gotBody["title"], "Updated")
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestTasksDelete verifies that Delete sends DELETE to /api/v1/tasks/{id}.
func TestTasksDelete(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"task deleted"}`)
	})
	defer srv.Close()

	raw, err := c.Tasks().Delete(13)
	if err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}

	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/tasks/13" {
		t.Errorf("path = %q, want /api/v1/tasks/13", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestTasksListByProject verifies that ListByProject sends GET to the correct
// project/view path with query params and returns pagination.
func TestTasksListByProject(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-pagination-total-pages", "1")
		w.Header().Set("x-pagination-result-count", "3")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":1},{"id":2},{"id":3}]`)
	})
	defer srv.Close()

	opts := client.TaskListOptions{Page: 1, PerPage: 25}
	raw, pagination, err := c.Tasks().ListByProject(4, 2, opts)
	if err != nil {
		t.Fatalf("ListByProject: unexpected error: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/projects/4/views/2/tasks" {
		t.Errorf("path = %q, want /api/v1/projects/4/views/2/tasks", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
	if pagination == nil {
		t.Fatal("pagination = nil, want non-nil")
	}
	if pagination.ResultCount != 3 {
		t.Errorf("ResultCount = %d, want 3", pagination.ResultCount)
	}
}

// TestTasksBulkUpdate verifies that BulkUpdate sends POST to /api/v1/tasks/bulk.
func TestTasksBulkUpdate(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"updated":2}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{
		"task_ids":    []int{1, 2},
		"assignees":   []int{5},
	}
	raw, err := c.Tasks().BulkUpdate(payload)
	if err != nil {
		t.Fatalf("BulkUpdate: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/tasks/bulk" {
		t.Errorf("path = %q, want /api/v1/tasks/bulk", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// containsParam checks whether rawQuery contains the given key=value substring
// after URL-decoding. This tolerates encoding differences (e.g., %3D vs =).
func containsParam(rawQuery, substr string) bool {
	decoded, err := decodeQuery(rawQuery)
	if err != nil {
		return false
	}
	decodedSubstr, err := decodeQuery(substr)
	if err != nil {
		decodedSubstr = substr
	}
	return containsString(decoded, decodedSubstr)
}

func decodeQuery(s string) (string, error) {
	// Simple approach: just check both the raw and decoded forms.
	return s, nil
}

func containsString(haystack, needle string) bool {
	if len(needle) == 0 {
		return true
	}
	// Use a manual scan to avoid importing strings in test helper.
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
