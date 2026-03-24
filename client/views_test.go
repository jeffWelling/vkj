package client_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

// TestViewsList verifies that List sends GET to the correct project views path
// and returns pagination metadata from response headers.
func TestViewsList(t *testing.T) {
	var gotMethod, gotPath, gotQuery string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-pagination-total-pages", "2")
		w.Header().Set("x-pagination-result-count", "5")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":1,"title":"Default"},{"id":2,"title":"Kanban"}]`)
	})
	defer srv.Close()

	raw, pagination, err := c.Views().List(3, 1, 10)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/projects/3/views" {
		t.Errorf("path = %q, want /api/v1/projects/3/views", gotPath)
	}
	if !containsParam(gotQuery, "page=1") {
		t.Errorf("query %q missing page=1", gotQuery)
	}
	if !containsParam(gotQuery, "per_page=10") {
		t.Errorf("query %q missing per_page=10", gotQuery)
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
	if pagination.ResultCount != 5 {
		t.Errorf("ResultCount = %d, want 5", pagination.ResultCount)
	}
}

// TestViewsGet verifies that Get sends GET to the correct project/view path.
func TestViewsGet(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"id":7,"title":"Sprint Board","view_kind":"kanban"}`)
	})
	defer srv.Close()

	raw, err := c.Views().Get(3, 7)
	if err != nil {
		t.Fatalf("Get: unexpected error: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/projects/3/views/7" {
		t.Errorf("path = %q, want /api/v1/projects/3/views/7", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestViewsCreate verifies that Create sends PUT to the correct project views path
// with the supplied request body.
func TestViewsCreate(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":8,"title":"My Kanban","view_kind":"kanban"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"title": "My Kanban", "view_kind": "kanban"}
	raw, err := c.Views().Create(3, payload)
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/api/v1/projects/3/views" {
		t.Errorf("path = %q, want /api/v1/projects/3/views", gotPath)
	}
	if gotBody["title"] != "My Kanban" {
		t.Errorf("body title = %v, want %q", gotBody["title"], "My Kanban")
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestViewsUpdate verifies that Update sends POST to the correct project/view path.
func TestViewsUpdate(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"id":7,"title":"Renamed Board"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"title": "Renamed Board"}
	raw, err := c.Views().Update(3, 7, payload)
	if err != nil {
		t.Fatalf("Update: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/projects/3/views/7" {
		t.Errorf("path = %q, want /api/v1/projects/3/views/7", gotPath)
	}
	if gotBody["title"] != "Renamed Board" {
		t.Errorf("body title = %v, want %q", gotBody["title"], "Renamed Board")
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestViewsDelete verifies that Delete sends DELETE to the correct project/view path.
func TestViewsDelete(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"view deleted"}`)
	})
	defer srv.Close()

	raw, err := c.Views().Delete(3, 7)
	if err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}

	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/projects/3/views/7" {
		t.Errorf("path = %q, want /api/v1/projects/3/views/7", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}
