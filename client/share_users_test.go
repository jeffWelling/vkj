package client_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

// TestShareUsersList verifies that List sends GET to /api/v1/projects/{projectID}/users.
func TestShareUsersList(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"user_id":3,"right":0},{"user_id":7,"right":1}]`)
	})
	defer srv.Close()

	raw, err := c.ShareUsers().List(10)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/projects/10/users" {
		t.Errorf("path = %q, want /api/v1/projects/10/users", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestShareUsersAdd verifies that Add sends POST to /api/v1/projects/{projectID}/users
// with the correct request body.
func TestShareUsersAdd(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"user_id":3,"right":1}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"user_id": float64(3), "right": float64(1)}
	raw, err := c.ShareUsers().Add(10, payload)
	if err != nil {
		t.Fatalf("Add: unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/projects/10/users" {
		t.Errorf("path = %q, want /api/v1/projects/10/users", gotPath)
	}
	if gotBody["user_id"] != float64(3) {
		t.Errorf("body user_id = %v, want 3", gotBody["user_id"])
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestShareUsersRemove verifies that Remove sends DELETE to /api/v1/projects/{projectID}/users/{userID}.
func TestShareUsersRemove(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"user removed"}`)
	})
	defer srv.Close()

	raw, err := c.ShareUsers().Remove(10, 3)
	if err != nil {
		t.Fatalf("Remove: unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/projects/10/users/3" {
		t.Errorf("path = %q, want /api/v1/projects/10/users/3", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}
