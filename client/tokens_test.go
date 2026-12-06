package client_test

import (
	"fmt"
	"io"
	"net/http"
	"testing"

	"encoding/json"
)

// TestTokensList verifies that List sends GET to /api/v1/tokens.
func TestTokensList(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":1,"title":"my-token"},{"id":2,"title":"ci-token"}]`)
	})
	defer srv.Close()

	raw, err := c.Tokens().List()
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/tokens" {
		t.Errorf("path = %q, want /api/v1/tokens", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestTokensCreate verifies that Create sends POST to /api/v1/tokens with the correct body.
func TestTokensCreate(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":3,"title":"new-token","token":"abc123"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"title": "new-token"}
	raw, err := c.Tokens().Create(payload)
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/tokens" {
		t.Errorf("path = %q, want /api/v1/tokens", gotPath)
	}
	if gotBody["title"] != "new-token" {
		t.Errorf("body title = %v, want %q", gotBody["title"], "new-token")
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestTokensDelete verifies that Delete sends DELETE to /api/v1/tokens/{id}.
func TestTokensDelete(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"token deleted"}`)
	})
	defer srv.Close()

	raw, err := c.Tokens().Delete(3)
	if err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/tokens/3" {
		t.Errorf("path = %q, want /api/v1/tokens/3", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}
