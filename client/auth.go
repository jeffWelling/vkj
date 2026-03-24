package client

import (
	"encoding/json"
)

// AuthClient provides authentication methods for the Vikunja API.
type AuthClient struct {
	c *Client
}

// Auth returns an AuthClient bound to this Client.
func (c *Client) Auth() *AuthClient {
	return &AuthClient{c: c}
}

// Login authenticates a user with username and password.
// Corresponds to POST /api/v1/login.
func (ac *AuthClient) Login(username, password string) (json.RawMessage, error) {
	body := map[string]string{
		"username": username,
		"password": password,
	}
	return ac.c.Update("/api/v1/login", body)
}
