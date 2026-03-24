package client

import (
	"encoding/json"
	"fmt"
)

// TokensClient provides methods for interacting with Vikunja API token endpoints.
type TokensClient struct {
	c *Client
}

// Tokens returns a TokensClient bound to this Client.
func (c *Client) Tokens() *TokensClient {
	return &TokensClient{c: c}
}

// List retrieves all API tokens for the current user.
// Corresponds to GET /api/v1/tokens.
func (tc *TokensClient) List() (json.RawMessage, error) {
	return tc.c.Get("/api/v1/tokens")
}

// Create creates a new API token.
// Vikunja uses PUT for creation: PUT /api/v1/tokens.
func (tc *TokensClient) Create(body interface{}) (json.RawMessage, error) {
	return tc.c.Create("/api/v1/tokens", body)
}

// Delete removes an API token by ID.
// Corresponds to DELETE /api/v1/tokens/{id}.
func (tc *TokensClient) Delete(id int64) (json.RawMessage, error) {
	return tc.c.Delete(fmt.Sprintf("/api/v1/tokens/%d", id))
}
