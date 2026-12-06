package client_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

// TestBucketsList verifies that List sends GET to the correct project/view/buckets path
// and returns pagination metadata from response headers.
func TestBucketsList(t *testing.T) {
	var gotMethod, gotPath, gotQuery string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-pagination-total-pages", "1")
		w.Header().Set("x-pagination-result-count", "3")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":1,"title":"To Do"},{"id":2,"title":"In Progress"},{"id":3,"title":"Done"}]`)
	})
	defer srv.Close()

	raw, pagination, err := c.Buckets().List(3, 7, 1, 20)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/projects/3/views/7/buckets" {
		t.Errorf("path = %q, want /api/v1/projects/3/views/7/buckets", gotPath)
	}
	if !containsParam(gotQuery, "page=1") {
		t.Errorf("query %q missing page=1", gotQuery)
	}
	if !containsParam(gotQuery, "per_page=20") {
		t.Errorf("query %q missing per_page=20", gotQuery)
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

// TestBucketsCreate verifies that Create sends POST to the correct project/view/buckets path
// with the supplied request body.
func TestBucketsCreate(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":4,"title":"Blocked"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"title": "Blocked"}
	raw, err := c.Buckets().Create(3, 7, payload)
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/projects/3/views/7/buckets" {
		t.Errorf("path = %q, want /api/v1/projects/3/views/7/buckets", gotPath)
	}
	if gotBody["title"] != "Blocked" {
		t.Errorf("body title = %v, want %q", gotBody["title"], "Blocked")
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestBucketsUpdate verifies that Update sends PUT to the correct bucket path.
func TestBucketsUpdate(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"id":2,"title":"In Review"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"title": "In Review"}
	raw, err := c.Buckets().Update(3, 7, 2, payload)
	if err != nil {
		t.Fatalf("Update: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/api/v1/projects/3/views/7/buckets/2" {
		t.Errorf("path = %q, want /api/v1/projects/3/views/7/buckets/2", gotPath)
	}
	if gotBody["title"] != "In Review" {
		t.Errorf("body title = %v, want %q", gotBody["title"], "In Review")
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestBucketsDelete verifies that Delete sends DELETE to the correct bucket path.
func TestBucketsDelete(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"bucket deleted"}`)
	})
	defer srv.Close()

	raw, err := c.Buckets().Delete(3, 7, 2)
	if err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}

	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/projects/3/views/7/buckets/2" {
		t.Errorf("path = %q, want /api/v1/projects/3/views/7/buckets/2", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}
