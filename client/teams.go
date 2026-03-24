package client

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// TeamsClient provides methods for interacting with Vikunja team endpoints.
type TeamsClient struct {
	c *Client
}

// Teams returns a TeamsClient bound to this Client.
func (c *Client) Teams() *TeamsClient {
	return &TeamsClient{c: c}
}

// List retrieves all teams with optional pagination.
// Corresponds to GET /api/v1/teams.
func (tc *TeamsClient) List(page, perPage int) (json.RawMessage, *PaginationInfo, error) {
	params := url.Values{}
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}
	if perPage > 0 {
		params.Set("per_page", strconv.Itoa(perPage))
	}
	return tc.c.GetWithPagination("/api/v1/teams", params)
}

// Get retrieves a single team by ID.
// Corresponds to GET /api/v1/teams/{id}.
func (tc *TeamsClient) Get(id int64) (json.RawMessage, error) {
	return tc.c.Get(fmt.Sprintf("/api/v1/teams/%d", id))
}

// Create creates a new team.
// Vikunja uses PUT for creation: PUT /api/v1/teams.
func (tc *TeamsClient) Create(body interface{}) (json.RawMessage, error) {
	return tc.c.Create("/api/v1/teams", body)
}

// Update modifies an existing team.
// Vikunja uses POST for updates: POST /api/v1/teams/{id}.
func (tc *TeamsClient) Update(id int64, body interface{}) (json.RawMessage, error) {
	return tc.c.Update(fmt.Sprintf("/api/v1/teams/%d", id), body)
}

// Delete removes a team by ID.
// Corresponds to DELETE /api/v1/teams/{id}.
func (tc *TeamsClient) Delete(id int64) (json.RawMessage, error) {
	return tc.c.Delete(fmt.Sprintf("/api/v1/teams/%d", id))
}

// AddMember adds a user to a team.
// Corresponds to PUT /api/v1/teams/{id}/members.
func (tc *TeamsClient) AddMember(teamID int64, body interface{}) (json.RawMessage, error) {
	return tc.c.Create(fmt.Sprintf("/api/v1/teams/%d/members", teamID), body)
}

// RemoveMember removes a user from a team.
// Corresponds to DELETE /api/v1/teams/{id}/members/{userId}.
func (tc *TeamsClient) RemoveMember(teamID, userID int64) (json.RawMessage, error) {
	return tc.c.Delete(fmt.Sprintf("/api/v1/teams/%d/members/%d", teamID, userID))
}
