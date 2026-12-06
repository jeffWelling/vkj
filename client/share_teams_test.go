package client_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

// TestShareTeamsList verifies that List sends GET to /api/v1/projects/{projectID}/teams.
func TestShareTeamsList(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"team_id":5,"right":0},{"team_id":9,"right":2}]`)
	})
	defer srv.Close()

	raw, err := c.ShareTeams().List(10)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/projects/10/teams" {
		t.Errorf("path = %q, want /api/v1/projects/10/teams", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestShareTeamsAdd verifies that Add sends POST to /api/v1/projects/{projectID}/teams
// with the correct request body.
func TestShareTeamsAdd(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"team_id":5,"right":1}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"team_id": float64(5), "right": float64(1)}
	raw, err := c.ShareTeams().Add(10, payload)
	if err != nil {
		t.Fatalf("Add: unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/projects/10/teams" {
		t.Errorf("path = %q, want /api/v1/projects/10/teams", gotPath)
	}
	if gotBody["team_id"] != float64(5) {
		t.Errorf("body team_id = %v, want 5", gotBody["team_id"])
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestShareTeamsRemove verifies that Remove sends DELETE to /api/v1/projects/{projectID}/teams/{teamID}.
func TestShareTeamsRemove(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"team removed"}`)
	})
	defer srv.Close()

	raw, err := c.ShareTeams().Remove(10, 5)
	if err != nil {
		t.Fatalf("Remove: unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/projects/10/teams/5" {
		t.Errorf("path = %q, want /api/v1/projects/10/teams/5", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}
