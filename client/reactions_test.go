package client_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

// TestReactionsListTask verifies that ListTask sends GET to /api/v1/tasks/{taskID}/reactions.
func TestReactionsListTask(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"👍":[{"id":3}],"❤️":[{"id":7}]}`)
	})
	defer srv.Close()

	raw, err := c.Reactions().ListTask(42)
	if err != nil {
		t.Fatalf("ListTask: unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/tasks/42/reactions" {
		t.Errorf("path = %q, want /api/v1/tasks/42/reactions", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestReactionsAddTask verifies that AddTask sends PUT to /api/v1/tasks/{taskID}/reactions
// with the correct request body.
func TestReactionsAddTask(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"value":"👍"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"value": "👍"}
	raw, err := c.Reactions().AddTask(42, payload)
	if err != nil {
		t.Fatalf("AddTask: unexpected error: %v", err)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/api/v1/tasks/42/reactions" {
		t.Errorf("path = %q, want /api/v1/tasks/42/reactions", gotPath)
	}
	if gotBody["value"] != "👍" {
		t.Errorf("body value = %v, want 👍", gotBody["value"])
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestReactionsRemoveTask verifies that RemoveTask sends DELETE to /api/v1/tasks/{taskID}/reactions
// with a JSON body.
func TestReactionsRemoveTask(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"reaction removed"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"value": "👍"}
	raw, err := c.Reactions().RemoveTask(42, payload)
	if err != nil {
		t.Fatalf("RemoveTask: unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/tasks/42/reactions" {
		t.Errorf("path = %q, want /api/v1/tasks/42/reactions", gotPath)
	}
	if gotBody["value"] != "👍" {
		t.Errorf("body value = %v, want 👍", gotBody["value"])
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestReactionsListComment verifies that ListComment sends GET to the comment reactions path.
func TestReactionsListComment(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"🎉":[{"id":1}]}`)
	})
	defer srv.Close()

	raw, err := c.Reactions().ListComment(42, 7)
	if err != nil {
		t.Fatalf("ListComment: unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/tasks/42/comments/7/reactions" {
		t.Errorf("path = %q, want /api/v1/tasks/42/comments/7/reactions", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestReactionsAddComment verifies that AddComment sends PUT to the comment reactions path.
func TestReactionsAddComment(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"value":"🎉"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"value": "🎉"}
	raw, err := c.Reactions().AddComment(42, 7, payload)
	if err != nil {
		t.Fatalf("AddComment: unexpected error: %v", err)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/api/v1/tasks/42/comments/7/reactions" {
		t.Errorf("path = %q, want /api/v1/tasks/42/comments/7/reactions", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestReactionsRemoveComment verifies that RemoveComment sends DELETE with body to the comment reactions path.
func TestReactionsRemoveComment(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"reaction removed"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"value": "🎉"}
	raw, err := c.Reactions().RemoveComment(42, 7, payload)
	if err != nil {
		t.Fatalf("RemoveComment: unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/tasks/42/comments/7/reactions" {
		t.Errorf("path = %q, want /api/v1/tasks/42/comments/7/reactions", gotPath)
	}
	if gotBody["value"] != "🎉" {
		t.Errorf("body value = %v, want 🎉", gotBody["value"])
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}
