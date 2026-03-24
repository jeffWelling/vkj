package client_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

// TestRelationsCreate verifies that Create sends PUT to /api/v1/tasks/{taskID}/relations
// with the correct request body.
func TestRelationsCreate(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":1,"other_task_id":10,"relation_kind":"subtask"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{
		"other_task_id": float64(10),
		"relation_kind": "subtask",
	}
	raw, err := c.Relations().Create(5, payload)
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/api/v1/tasks/5/relations" {
		t.Errorf("path = %q, want /api/v1/tasks/5/relations", gotPath)
	}
	if gotBody["relation_kind"] != "subtask" {
		t.Errorf("body relation_kind = %v, want %q", gotBody["relation_kind"], "subtask")
	}
	if gotBody["other_task_id"] != float64(10) {
		t.Errorf("body other_task_id = %v, want 10", gotBody["other_task_id"])
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestRelationsDelete verifies that Delete sends DELETE with body to /api/v1/tasks/{taskID}/relations.
func TestRelationsDelete(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"relation deleted"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{
		"other_task_id": float64(10),
		"relation_kind": "subtask",
	}
	raw, err := c.Relations().Delete(5, payload)
	if err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/tasks/5/relations" {
		t.Errorf("path = %q, want /api/v1/tasks/5/relations", gotPath)
	}
	if gotBody["relation_kind"] != "subtask" {
		t.Errorf("body relation_kind = %v, want %q", gotBody["relation_kind"], "subtask")
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestRelationsCreateTaskIDInPath verifies that the taskID is correctly embedded in the path.
func TestRelationsCreateTaskIDInPath(t *testing.T) {
	var gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":1}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{
		"other_task_id": float64(99),
		"relation_kind": "related",
	}
	_, err := c.Relations().Create(42, payload)
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}
	if gotPath != "/api/v1/tasks/42/relations" {
		t.Errorf("path = %q, want /api/v1/tasks/42/relations", gotPath)
	}
}
