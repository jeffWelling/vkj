package client_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

// TestCommentsList verifies that List sends GET to /api/v1/tasks/{taskID}/comments
// and returns pagination metadata from response headers.
func TestCommentsList(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-pagination-total-pages", "2")
		w.Header().Set("x-pagination-result-count", "12")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":1,"comment":"hello"},{"id":2,"comment":"world"}]`)
	})
	defer srv.Close()

	raw, pagination, err := c.Comments().List(7, 1, 10)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/tasks/7/comments" {
		t.Errorf("path = %q, want /api/v1/tasks/7/comments", gotPath)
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
	if pagination.ResultCount != 12 {
		t.Errorf("ResultCount = %d, want 12", pagination.ResultCount)
	}
}

// TestCommentsGet verifies that Get sends GET to /api/v1/tasks/{taskID}/comments/{commentID}.
func TestCommentsGet(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"id":5,"comment":"test comment"}`)
	})
	defer srv.Close()

	raw, err := c.Comments().Get(7, 5)
	if err != nil {
		t.Fatalf("Get: unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/tasks/7/comments/5" {
		t.Errorf("path = %q, want /api/v1/tasks/7/comments/5", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestCommentsCreate verifies that Create sends PUT to /api/v1/tasks/{taskID}/comments
// with the correct request body.
func TestCommentsCreate(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":9,"comment":"new comment"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"comment": "new comment"}
	raw, err := c.Comments().Create(7, payload)
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/api/v1/tasks/7/comments" {
		t.Errorf("path = %q, want /api/v1/tasks/7/comments", gotPath)
	}
	if gotBody["comment"] != "new comment" {
		t.Errorf("body comment = %v, want %q", gotBody["comment"], "new comment")
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestCommentsDelete verifies that Delete sends DELETE to /api/v1/tasks/{taskID}/comments/{commentID}.
func TestCommentsDelete(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"comment deleted"}`)
	})
	defer srv.Close()

	raw, err := c.Comments().Delete(7, 5)
	if err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/tasks/7/comments/5" {
		t.Errorf("path = %q, want /api/v1/tasks/7/comments/5", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestCommentsUpdate verifies that Update sends POST to /api/v1/tasks/{taskID}/comments/{commentID}.
func TestCommentsUpdate(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"id":5,"comment":"updated"}`)
	})
	defer srv.Close()

	payload := map[string]interface{}{"comment": "updated"}
	raw, err := c.Comments().Update(7, 5, payload)
	if err != nil {
		t.Fatalf("Update: unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/tasks/7/comments/5" {
		t.Errorf("path = %q, want /api/v1/tasks/7/comments/5", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestCommentsListPaginationParams verifies that page/per_page params are sent.
func TestCommentsListPaginationParams(t *testing.T) {
	var gotQuery string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[]`)
	})
	defer srv.Close()

	_, _, err := c.Comments().List(7, 2, 5)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}
	for _, substr := range []string{"page=2", "per_page=5"} {
		if !containsParam(gotQuery, substr) {
			t.Errorf("query %q missing expected param %q", gotQuery, substr)
		}
	}
}

// TestCommentsListZeroPageOmitted verifies that zero-value page/perPage are not sent.
func TestCommentsListZeroPageOmitted(t *testing.T) {
	var gotQuery string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[]`)
	})
	defer srv.Close()

	_, _, err := c.Comments().List(7, 0, 0)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}
	if gotQuery != "" {
		t.Errorf("query = %q, want empty for zero-value page/perPage", gotQuery)
	}
}

// TestCommentsListTaskIDInPath verifies that the taskID is correctly embedded in the path.
func TestCommentsListTaskIDInPath(t *testing.T) {
	var gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[]`)
	})
	defer srv.Close()

	_, _, err := c.Comments().List(42, 0, 0)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}
	if gotPath != "/api/v1/tasks/42/comments" {
		t.Errorf("path = %q, want /api/v1/tasks/42/comments", gotPath)
	}
}
