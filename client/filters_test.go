package client_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

// TestFiltersList verifies that List sends GET to /api/v1/filters with pagination headers.
func TestFiltersList(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-pagination-total-pages", "2")
		w.Header().Set("x-pagination-result-count", "12")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":1,"title":"My Filter"},{"id":2,"title":"Open Tasks"}]`)
	})
	defer srv.Close()

	raw, pagination, err := c.Filters().List(1, 10)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/filters" {
		t.Errorf("path = %q, want /api/v1/filters", gotPath)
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
	if pagination.ResultCount != 12 {
		t.Errorf("ResultCount = %d, want 12", pagination.ResultCount)
	}
}

// TestFiltersCreate verifies that Create sends POST to /api/v1/filters with the body.
func TestFiltersCreate(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":5,"title":"My Filter"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"title": "My Filter", "filters": `{"field":"done","comparator":"equals","value":"false"}`}
	raw, err := c.Filters().Create(payload)
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/filters" {
		t.Errorf("path = %q, want /api/v1/filters", gotPath)
	}
	if gotBody["title"] != "My Filter" {
		t.Errorf("body title = %v, want %q", gotBody["title"], "My Filter")
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestFiltersDelete verifies that Delete sends DELETE to /api/v1/filters/{id}.
func TestFiltersDelete(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"filter deleted"}`)
	})
	defer srv.Close()

	raw, err := c.Filters().Delete(5)
	if err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}

	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/filters/5" {
		t.Errorf("path = %q, want /api/v1/filters/5", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}
