package client_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

// TestSharesList verifies that List sends GET to /api/v1/projects/{projectID}/shares
// and returns pagination metadata from response headers.
func TestSharesList(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-pagination-total-pages", "3")
		w.Header().Set("x-pagination-result-count", "7")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":1,"hash":"abc"},{"id":2,"hash":"def"}]`)
	})
	defer srv.Close()

	raw, pagination, err := c.Shares().List(10, 1, 20)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/projects/10/shares" {
		t.Errorf("path = %q, want /api/v1/projects/10/shares", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
	if pagination == nil {
		t.Fatal("pagination = nil, want non-nil")
	}
	if pagination.TotalPages != 3 {
		t.Errorf("TotalPages = %d, want 3", pagination.TotalPages)
	}
	if pagination.ResultCount != 7 {
		t.Errorf("ResultCount = %d, want 7", pagination.ResultCount)
	}
}

// TestSharesGet verifies that Get sends GET to /api/v1/projects/{projectID}/shares/{shareID}.
func TestSharesGet(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"id":5,"hash":"xyz","right":0}`)
	})
	defer srv.Close()

	raw, err := c.Shares().Get(10, 5)
	if err != nil {
		t.Fatalf("Get: unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/projects/10/shares/5" {
		t.Errorf("path = %q, want /api/v1/projects/10/shares/5", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestSharesCreate verifies that Create sends PUT to /api/v1/projects/{projectID}/shares
// with the correct request body.
func TestSharesCreate(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":9,"hash":"newshare","right":1}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"right": float64(1)}
	raw, err := c.Shares().Create(10, payload)
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/api/v1/projects/10/shares" {
		t.Errorf("path = %q, want /api/v1/projects/10/shares", gotPath)
	}
	if gotBody["right"] != float64(1) {
		t.Errorf("body right = %v, want 1", gotBody["right"])
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestSharesDelete verifies that Delete sends DELETE to /api/v1/projects/{projectID}/shares/{shareID}.
func TestSharesDelete(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"share deleted"}`)
	})
	defer srv.Close()

	raw, err := c.Shares().Delete(10, 5)
	if err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/projects/10/shares/5" {
		t.Errorf("path = %q, want /api/v1/projects/10/shares/5", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestSharesUpdate verifies that Update sends POST to /api/v1/projects/{projectID}/shares/{shareID}.
func TestSharesUpdate(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"id":5,"right":2}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"right": float64(2)}
	raw, err := c.Shares().Update(10, 5, payload)
	if err != nil {
		t.Fatalf("Update: unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/projects/10/shares/5" {
		t.Errorf("path = %q, want /api/v1/projects/10/shares/5", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}
