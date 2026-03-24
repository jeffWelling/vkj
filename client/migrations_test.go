package client_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

// TestMigrationsStatusRoutes verifies that all status methods hit the correct paths.
func TestMigrationsStatusRoutes(t *testing.T) {
	// Use separate subtests per source to keep tests independent.

	t.Run("TodoistStatus", func(t *testing.T) {
		var gotPath string
		c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, `{"status":"idle"}`)
		})
		defer srv.Close()

		raw, err := c.Migrations().TodoistStatus()
		if err != nil {
			t.Fatalf("TodoistStatus: unexpected error: %v", err)
		}
		if gotPath != "/api/v1/migration/todoist/status" {
			t.Errorf("path = %q, want /api/v1/migration/todoist/status", gotPath)
		}
		if raw == nil {
			t.Fatal("raw = nil, want non-nil")
		}
	})

	t.Run("TrelloStatus", func(t *testing.T) {
		var gotPath string
		c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, `{"status":"idle"}`)
		})
		defer srv.Close()

		raw, err := c.Migrations().TrelloStatus()
		if err != nil {
			t.Fatalf("TrelloStatus: unexpected error: %v", err)
		}
		if gotPath != "/api/v1/migration/trello/status" {
			t.Errorf("path = %q, want /api/v1/migration/trello/status", gotPath)
		}
		if raw == nil {
			t.Fatal("raw = nil, want non-nil")
		}
	})

	t.Run("MicrosoftTodoStatus", func(t *testing.T) {
		var gotPath string
		c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, `{"status":"idle"}`)
		})
		defer srv.Close()

		raw, err := c.Migrations().MicrosoftTodoStatus()
		if err != nil {
			t.Fatalf("MicrosoftTodoStatus: unexpected error: %v", err)
		}
		if gotPath != "/api/v1/migration/microsoft-todo/status" {
			t.Errorf("path = %q, want /api/v1/migration/microsoft-todo/status", gotPath)
		}
		if raw == nil {
			t.Fatal("raw = nil, want non-nil")
		}
	})
}

// TestMigrationsTodoistMigrate verifies POST to the correct migrate path with body.
func TestMigrationsTodoistMigrate(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"migration started"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"code": "oauth_code_here"}
	raw, err := c.Migrations().TodoistMigrate(payload)
	if err != nil {
		t.Fatalf("TodoistMigrate: unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/migration/todoist/migrate" {
		t.Errorf("path = %q, want /api/v1/migration/todoist/migrate", gotPath)
	}
	if gotBody["code"] != "oauth_code_here" {
		t.Errorf("body code = %v, want %q", gotBody["code"], "oauth_code_here")
	}
	if raw == nil {
		t.Fatal("raw = nil, want non-nil")
	}
}

// TestMigrationsTrelloMigrate verifies POST to the Trello migrate path.
func TestMigrationsTrelloMigrate(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"migration started"}`)
	})
	defer srv.Close()

	raw, err := c.Migrations().TrelloMigrate(map[string]interface{}{"code": "trello_code"})
	if err != nil {
		t.Fatalf("TrelloMigrate: unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/migration/trello/migrate" {
		t.Errorf("path = %q, want /api/v1/migration/trello/migrate", gotPath)
	}
	if raw == nil {
		t.Fatal("raw = nil, want non-nil")
	}
}
