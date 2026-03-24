package client

import (
	"encoding/json"
	"fmt"
)

// RelationsClient provides methods for interacting with Vikunja task relation endpoints.
type RelationsClient struct {
	c *Client
}

// Relations returns a RelationsClient bound to this Client.
func (c *Client) Relations() *RelationsClient {
	return &RelationsClient{c: c}
}

// Create creates a new relation between tasks.
// Vikunja uses PUT for creation: PUT /api/v1/tasks/{taskID}/relations.
func (rc *RelationsClient) Create(taskID int64, body interface{}) (json.RawMessage, error) {
	return rc.c.Create(fmt.Sprintf("/api/v1/tasks/%d/relations", taskID), body)
}

// Delete removes a task relation.
// Vikunja uses DELETE with a body: DELETE /api/v1/tasks/{taskID}/relations.
// The body must contain other_task_id and relation_kind.
func (rc *RelationsClient) Delete(taskID int64, body interface{}) (json.RawMessage, error) {
	return rc.c.DeleteWithBody(fmt.Sprintf("/api/v1/tasks/%d/relations", taskID), body)
}
