package client_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

// TestProjectsList verifies that List sends GET to /api/v1/projects with pagination headers.
func TestProjectsList(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-pagination-total-pages", "2")
		w.Header().Set("x-pagination-result-count", "15")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":1,"title":"Inbox"},{"id":2,"title":"Work"}]`)
	})
	defer srv.Close()

	raw, pagination, err := c.Projects().List(1, 10)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/projects" {
		t.Errorf("path = %q, want /api/v1/projects", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
	if pagination == nil {
		t.Fatal("pagination = nil, want non-nil")
	}
	if pagination.TotalPages != 2 {
		t.Errorf("TotalPages = %d, want 2", pagination.TotalPages)
	}
	if pagination.ResultCount != 15 {
		t.Errorf("ResultCount = %d, want 15", pagination.ResultCount)
	}
}

// TestProjectsCreate verifies that Create sends POST to /api/v1/projects with the body.
func TestProjectsCreate(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":10,"title":"My Project"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"title": "My Project"}
	raw, err := c.Projects().Create(payload)
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/projects" {
		t.Errorf("path = %q, want /api/v1/projects", gotPath)
	}
	if gotBody["title"] != "My Project" {
		t.Errorf("body title = %v, want %q", gotBody["title"], "My Project")
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestProjectsDuplicate verifies that Duplicate sends POST to /api/v1/projects/{id}/duplicate.
func TestProjectsDuplicate(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":11,"title":"My Project (copy)"}`)
	})
	defer srv.Close()

	raw, err := c.Projects().Duplicate(10)
	if err != nil {
		t.Fatalf("Duplicate: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/projects/10/duplicate" {
		t.Errorf("path = %q, want /api/v1/projects/10/duplicate", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}
