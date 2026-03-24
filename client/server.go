package client

import "encoding/json"

// ServerClient provides methods for interacting with Vikunja server info endpoints.
type ServerClient struct {
	c *Client
}

// Server returns a ServerClient bound to this Client.
func (c *Client) Server() *ServerClient {
	return &ServerClient{c: c}
}

// Info retrieves server information.
// Corresponds to GET /api/v1/info.
func (sc *ServerClient) Info() (json.RawMessage, error) {
	return sc.c.Get("/api/v1/info")
}

// Routes retrieves all available API routes.
// Corresponds to GET /api/v1/routes.
func (sc *ServerClient) Routes() (json.RawMessage, error) {
	return sc.c.Get("/api/v1/routes")
}
