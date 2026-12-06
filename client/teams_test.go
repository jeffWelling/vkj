package client_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

// TestTeamsList verifies that List sends GET to /api/v1/teams with pagination headers.
func TestTeamsList(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-pagination-total-pages", "1")
		w.Header().Set("x-pagination-result-count", "3")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":1,"name":"Engineering"},{"id":2,"name":"Design"}]`)
	})
	defer srv.Close()

	raw, pagination, err := c.Teams().List(1, 20)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/teams" {
		t.Errorf("path = %q, want /api/v1/teams", gotPath)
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

// TestTeamsCreate verifies that Create sends POST to /api/v1/teams with the body.
func TestTeamsCreate(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":5,"name":"Engineering"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"name": "Engineering"}
	raw, err := c.Teams().Create(payload)
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/teams" {
		t.Errorf("path = %q, want /api/v1/teams", gotPath)
	}
	if gotBody["name"] != "Engineering" {
		t.Errorf("body name = %v, want %q", gotBody["name"], "Engineering")
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestTeamsAddMember verifies that AddMember sends POST to /api/v1/teams/{id}/members.
func TestTeamsAddMember(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":99,"username":"alice"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"username": "alice"}
	raw, err := c.Teams().AddMember(5, payload)
	if err != nil {
		t.Fatalf("AddMember: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/teams/5/members" {
		t.Errorf("path = %q, want /api/v1/teams/5/members", gotPath)
	}
	if gotBody["username"] != "alice" {
		t.Errorf("body username = %v, want %q", gotBody["username"], "alice")
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestTeamsRemoveMember verifies that RemoveMember sends DELETE to /api/v1/teams/{id}/members/{userId}.
func TestTeamsRemoveMember(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"member removed"}`)
	})
	defer srv.Close()

	raw, err := c.Teams().RemoveMember(5, 42)
	if err != nil {
		t.Fatalf("RemoveMember: unexpected error: %v", err)
	}

	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/teams/5/members/42" {
		t.Errorf("path = %q, want /api/v1/teams/5/members/42", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}
