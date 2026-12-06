package client

import (
	"encoding/json"
	"fmt"
)

// AssigneesClient provides methods for interacting with Vikunja task assignee endpoints.
type AssigneesClient struct {
	c *Client
}

// Assignees returns an AssigneesClient bound to this Client.
func (c *Client) Assignees() *AssigneesClient {
	return &AssigneesClient{c: c}
}

// List retrieves all assignees for a task.
// Corresponds to GET /api/v1/tasks/{taskID}/assignees.
func (ac *AssigneesClient) List(taskID int64) (json.RawMessage, error) {
	return ac.c.Get(fmt.Sprintf("/api/v1/tasks/%d/assignees", taskID))
}

// Add assigns a user to a task.
// Corresponds to POST /api/v1/tasks/{taskID}/assignees.
func (ac *AssigneesClient) Add(taskID int64, body interface{}) (json.RawMessage, error) {
	return ac.c.Create(fmt.Sprintf("/api/v1/tasks/%d/assignees", taskID), body)
}

// Remove unassigns a user from a task.
// Corresponds to DELETE /api/v1/tasks/{taskID}/assignees/{userID}.
func (ac *AssigneesClient) Remove(taskID, userID int64) (json.RawMessage, error) {
	return ac.c.Delete(fmt.Sprintf("/api/v1/tasks/%d/assignees/%d", taskID, userID))
}

// Replace replaces the complete assignee set for a task.
// Corresponds to PUT /api/v1/tasks/{taskID}/assignees/bulk.
func (ac *AssigneesClient) Replace(taskID int64, body interface{}) (json.RawMessage, error) {
	return ac.c.Put(fmt.Sprintf("/api/v1/tasks/%d/assignees/bulk", taskID), body)
}
