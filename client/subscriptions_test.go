package client_test

import (
	"fmt"
	"net/http"
	"testing"
)

// TestSubscriptionsSubscribe verifies that Subscribe sends POST to /api/v1/subscriptions/{entity}/{entityID}.
func TestSubscriptionsSubscribe(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":1,"entity":"project","entity_id":7}`)
	})
	defer srv.Close()

	raw, err := c.Subscriptions().Subscribe("project", 7)
	if err != nil {
		t.Fatalf("Subscribe: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/subscriptions/project/7" {
		t.Errorf("path = %q, want /api/v1/subscriptions/project/7", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestSubscriptionsUnsubscribe verifies that Unsubscribe sends DELETE to /api/v1/subscriptions/{entity}/{entityID}.
func TestSubscriptionsUnsubscribe(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"unsubscribed"}`)
	})
	defer srv.Close()

	raw, err := c.Subscriptions().Unsubscribe("task", 42)
	if err != nil {
		t.Fatalf("Unsubscribe: unexpected error: %v", err)
	}

	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/subscriptions/task/42" {
		t.Errorf("path = %q, want /api/v1/subscriptions/task/42", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestSubscriptionsSubscribeTask verifies that Subscribe works for "task" entity type.
func TestSubscriptionsSubscribeTask(t *testing.T) {
	var gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":2,"entity":"task","entity_id":99}`)
	})
	defer srv.Close()

	_, err := c.Subscriptions().Subscribe("task", 99)
	if err != nil {
		t.Fatalf("Subscribe task: unexpected error: %v", err)
	}

	if gotPath != "/api/v1/subscriptions/task/99" {
		t.Errorf("path = %q, want /api/v1/subscriptions/task/99", gotPath)
	}
}
