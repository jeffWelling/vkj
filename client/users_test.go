package client_test

import (
	"fmt"
	"net/http"
	"testing"
)

// TestUsersGetCurrent verifies that GetCurrent sends GET to /api/v1/user.
func TestUsersGetCurrent(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"id":1,"username":"alice","email":"alice@example.com"}`)
	})
	defer srv.Close()

	raw, err := c.Users().GetCurrent()
	if err != nil {
		t.Fatalf("GetCurrent: unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/user" {
		t.Errorf("path = %q, want /api/v1/user", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestUsersSearch verifies that Search sends GET to /api/v1/users with s query param.
func TestUsersSearch(t *testing.T) {
	var gotMethod, gotPath, gotQuery string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":1,"username":"alice"}]`)
	})
	defer srv.Close()

	raw, err := c.Users().Search("alice")
	if err != nil {
		t.Fatalf("Search: unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/users" {
		t.Errorf("path = %q, want /api/v1/users", gotPath)
	}
	if !containsString(gotQuery, "s=alice") {
		t.Errorf("query %q missing s=alice", gotQuery)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestUsersUpdateSettings verifies that UpdateSettings sends POST to /api/v1/user/settings/general.
func TestUsersUpdateSettings(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"language":"en"}`)
	})
	defer srv.Close()

	raw, err := c.Users().UpdateSettings(map[string]interface{}{"language": "en"})
	if err != nil {
		t.Fatalf("UpdateSettings: unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/user/settings/general" {
		t.Errorf("path = %q, want /api/v1/user/settings/general", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}
