package client_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

// TestLabelsList verifies that List sends GET to /api/v1/labels with pagination headers.
func TestLabelsList(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-pagination-total-pages", "1")
		w.Header().Set("x-pagination-result-count", "5")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":1,"title":"bug"},{"id":2,"title":"feature"}]`)
	})
	defer srv.Close()

	raw, pagination, err := c.Labels().List(1, 20)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/labels" {
		t.Errorf("path = %q, want /api/v1/labels", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
	if pagination == nil {
		t.Fatal("pagination = nil, want non-nil")
	}
	if pagination.ResultCount != 5 {
		t.Errorf("ResultCount = %d, want 5", pagination.ResultCount)
	}
}

// TestLabelsCreate verifies that Create sends POST to /api/v1/labels with the body.
func TestLabelsCreate(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":7,"title":"urgent"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"title": "urgent", "hex_color": "#ff0000"}
	raw, err := c.Labels().Create(payload)
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/labels" {
		t.Errorf("path = %q, want /api/v1/labels", gotPath)
	}
	if gotBody["title"] != "urgent" {
		t.Errorf("body title = %v, want %q", gotBody["title"], "urgent")
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestLabelsDelete verifies that Delete sends DELETE to /api/v1/labels/{id}.
func TestLabelsDelete(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"label deleted"}`)
	})
	defer srv.Close()

	raw, err := c.Labels().Delete(7)
	if err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}

	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/labels/7" {
		t.Errorf("path = %q, want /api/v1/labels/7", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}
