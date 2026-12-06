package client_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

// TestAssigneesList verifies that List sends GET to /api/v1/tasks/{taskID}/assignees.
func TestAssigneesList(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":3,"username":"alice"},{"id":7,"username":"bob"}]`)
	})
	defer srv.Close()

	raw, err := c.Assignees().List(5)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/tasks/5/assignees" {
		t.Errorf("path = %q, want /api/v1/tasks/5/assignees", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestAssigneesAdd verifies that Add sends POST to /api/v1/tasks/{taskID}/assignees
// with the correct request body.
func TestAssigneesAdd(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":3,"username":"alice"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"user_id": float64(3)}
	raw, err := c.Assignees().Add(5, payload)
	if err != nil {
		t.Fatalf("Add: unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/tasks/5/assignees" {
		t.Errorf("path = %q, want /api/v1/tasks/5/assignees", gotPath)
	}
	if gotBody["user_id"] != float64(3) {
		t.Errorf("body user_id = %v, want 3", gotBody["user_id"])
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestAssigneesRemove verifies that Remove sends DELETE to /api/v1/tasks/{taskID}/assignees/{userID}.
func TestAssigneesRemove(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"assignee removed"}`)
	})
	defer srv.Close()

	raw, err := c.Assignees().Remove(5, 3)
	if err != nil {
		t.Fatalf("Remove: unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/tasks/5/assignees/3" {
		t.Errorf("path = %q, want /api/v1/tasks/5/assignees/3", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}
