package client

import (
	"encoding/json"
	"fmt"
)

// ShareUsersClient provides methods for interacting with Vikunja project user-share endpoints.
type ShareUsersClient struct {
	c *Client
}

// ShareUsers returns a ShareUsersClient bound to this Client.
func (c *Client) ShareUsers() *ShareUsersClient {
	return &ShareUsersClient{c: c}
}

// List retrieves all users with access to a project.
// Corresponds to GET /api/v1/projects/{projectID}/users.
func (su *ShareUsersClient) List(projectID int64) (json.RawMessage, error) {
	return su.c.Get(fmt.Sprintf("/api/v1/projects/%d/users", projectID))
}

// Add grants a user access to a project.
// Vikunja uses PUT for addition: PUT /api/v1/projects/{projectID}/users.
func (su *ShareUsersClient) Add(projectID int64, body interface{}) (json.RawMessage, error) {
	return su.c.Create(fmt.Sprintf("/api/v1/projects/%d/users", projectID), body)
}

// Update modifies a user's access rights on a project.
// Vikunja uses POST for updates: POST /api/v1/projects/{projectID}/users/{userID}.
func (su *ShareUsersClient) Update(projectID, userID int64, body interface{}) (json.RawMessage, error) {
	return su.c.Update(fmt.Sprintf("/api/v1/projects/%d/users/%d", projectID, userID), body)
}

// Remove revokes a user's access to a project.
// Corresponds to DELETE /api/v1/projects/{projectID}/users/{userID}.
func (su *ShareUsersClient) Remove(projectID, userID int64) (json.RawMessage, error) {
	return su.c.Delete(fmt.Sprintf("/api/v1/projects/%d/users/%d", projectID, userID))
}
