package client_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/jeffWelling/vkj/output"
)

// TestAuthLogin verifies that Login sends POST to /api/v1/login with correct credentials.
func TestAuthLogin(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.test"}`)
	})
	defer srv.Close()

	raw, err := c.Auth().Login("alice", "secret")
	if err != nil {
		t.Fatalf("Login: unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/login" {
		t.Errorf("path = %q, want /api/v1/login", gotPath)
	}
	if gotBody["username"] != "alice" {
		t.Errorf("body username = %v, want %q", gotBody["username"], "alice")
	}
	if gotBody["password"] != "secret" {
		t.Errorf("body password = %v, want %q", gotBody["password"], "secret")
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestAuthLoginUnauthorized verifies that a 401 response maps to auth_failed.
func TestAuthLoginUnauthorized(t *testing.T) {
	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"message":"invalid credentials"}`)
	})
	defer srv.Close()

	_, err := c.Auth().Login("alice", "wrong")
	if err == nil {
		t.Fatal("expected error for 401, got nil")
	}

	apiErr, ok := err.(*output.APIError)
	if !ok {
		t.Fatalf("error type = %T, want *output.APIError", err)
	}
	if apiErr.Code != "auth_failed" {
		t.Errorf("error code = %q, want %q", apiErr.Code, "auth_failed")
	}
}

// TestAuthLoginReturnsToken verifies the token field is present in the response.
func TestAuthLoginReturnsToken(t *testing.T) {
	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"token":"my.jwt.token"}`)
	})
	defer srv.Close()

	raw, err := c.Auth().Login("bob", "pass")
	if err != nil {
		t.Fatalf("Login: unexpected error: %v", err)
	}

	var resp map[string]interface{}
	if jsonErr := json.Unmarshal(raw, &resp); jsonErr != nil {
		t.Fatalf("unmarshal response: %v", jsonErr)
	}
	if resp["token"] != "my.jwt.token" {
		t.Errorf("token = %v, want %q", resp["token"], "my.jwt.token")
	}
}
