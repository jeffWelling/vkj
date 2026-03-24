package client_test

import (
	"fmt"
	"net/http"
	"testing"
)

// TestNotificationsList verifies that List sends GET to /api/v1/notifications with pagination.
func TestNotificationsList(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-pagination-total-pages", "1")
		w.Header().Set("x-pagination-result-count", "3")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":1,"read":false},{"id":2,"read":false},{"id":3,"read":true}]`)
	})
	defer srv.Close()

	raw, pagination, err := c.Notifications().List(1, 20)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/notifications" {
		t.Errorf("path = %q, want /api/v1/notifications", gotPath)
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

// TestNotificationsMarkRead verifies that MarkRead sends POST to /api/v1/notifications/{id}.
func TestNotificationsMarkRead(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"id":1,"read":true}`)
	})
	defer srv.Close()

	raw, err := c.Notifications().MarkRead(1)
	if err != nil {
		t.Fatalf("MarkRead: unexpected error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/notifications/1" {
		t.Errorf("path = %q, want /api/v1/notifications/1", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestNotificationsListPaginationParams verifies that page/per_page params are sent.
func TestNotificationsListPaginationParams(t *testing.T) {
	var gotQuery string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[]`)
	})
	defer srv.Close()

	_, _, err := c.Notifications().List(2, 5)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}

	if !containsString(gotQuery, "page=2") {
		t.Errorf("query %q missing page=2", gotQuery)
	}
	if !containsString(gotQuery, "per_page=5") {
		t.Errorf("query %q missing per_page=5", gotQuery)
	}
}
