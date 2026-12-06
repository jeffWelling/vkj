package client_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

// TestWebhooksList verifies that List sends GET to /api/v1/projects/{id}/webhooks with pagination.
func TestWebhooksList(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-pagination-total-pages", "1")
		w.Header().Set("x-pagination-result-count", "2")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":1,"target_url":"https://example.com/hook"},{"id":2,"target_url":"https://other.com/hook"}]`)
	})
	defer srv.Close()

	raw, pagination, err := c.Webhooks().List(3, 1, 20)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/projects/3/webhooks" {
		t.Errorf("path = %q, want /api/v1/projects/3/webhooks", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
	if pagination == nil {
		t.Fatal("pagination = nil, want non-nil")
	}
	if pagination.ResultCount != 2 {
		t.Errorf("ResultCount = %d, want 2", pagination.ResultCount)
	}
}

// TestWebhooksCreate verifies that Create sends POST to /api/v1/projects/{id}/webhooks with the body.
func TestWebhooksCreate(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":10,"target_url":"https://example.com/hook"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{
		"target_url": "https://example.com/hook",
		"events":     []string{"task.created", "task.updated"},
	}
	raw, err := c.Webhooks().Create(3, payload)
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/projects/3/webhooks" {
		t.Errorf("path = %q, want /api/v1/projects/3/webhooks", gotPath)
	}
	if gotBody["target_url"] != "https://example.com/hook" {
		t.Errorf("body target_url = %v, want %q", gotBody["target_url"], "https://example.com/hook")
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestWebhooksDelete verifies that Delete sends DELETE to /api/v1/projects/{id}/webhooks/{webhookID}.
func TestWebhooksDelete(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"webhook deleted"}`)
	})
	defer srv.Close()

	raw, err := c.Webhooks().Delete(3, 10)
	if err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}

	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/projects/3/webhooks/10" {
		t.Errorf("path = %q, want /api/v1/projects/3/webhooks/10", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}
