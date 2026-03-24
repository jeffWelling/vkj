package client

import (
	"encoding/json"
	"net/url"
)

// UsersClient provides methods for interacting with Vikunja user endpoints.
type UsersClient struct {
	c *Client
}

// Users returns a UsersClient bound to this Client.
func (c *Client) Users() *UsersClient {
	return &UsersClient{c: c}
}

// GetCurrent retrieves the currently authenticated user.
// Corresponds to GET /api/v1/user (JWT only).
func (uc *UsersClient) GetCurrent() (json.RawMessage, error) {
	return uc.c.Get("/api/v1/user")
}

// Search searches for users by query string.
// Corresponds to GET /api/v1/users?s={query}.
func (uc *UsersClient) Search(query string) (json.RawMessage, error) {
	params := url.Values{}
	params.Set("s", query)
	return uc.c.GetWithParams("/api/v1/users", params)
}

// UpdateSettings updates general settings for the current user.
// Corresponds to POST /api/v1/user/settings/general (JWT only).
func (uc *UsersClient) UpdateSettings(body interface{}) (json.RawMessage, error) {
	return uc.c.Update("/api/v1/user/settings/general", body)
}
