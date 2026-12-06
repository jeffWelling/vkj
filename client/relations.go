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
// Corresponds to POST /api/v1/tasks/{taskID}/relations.
func (rc *RelationsClient) Create(taskID int64, body interface{}) (json.RawMessage, error) {
	return rc.c.Create(fmt.Sprintf("/api/v1/tasks/%d/relations", taskID), body)
}

// Delete removes a task relation.
// Corresponds to DELETE /api/v1/tasks/{taskID}/relations/{kind}/{otherTaskID}.
func (rc *RelationsClient) Delete(taskID int64, relationKind string, otherTaskID int64) (json.RawMessage, error) {
	return rc.c.Delete(fmt.Sprintf("/api/v1/tasks/%d/relations/%s/%d", taskID, relationKind, otherTaskID))
}
