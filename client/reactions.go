package client

import (
	"encoding/json"
	"fmt"
)

// ReactionsClient provides methods for interacting with Vikunja reaction endpoints.
type ReactionsClient struct {
	c *Client
}

// Reactions returns a ReactionsClient bound to this Client.
func (c *Client) Reactions() *ReactionsClient {
	return &ReactionsClient{c: c}
}

// ListTask retrieves all reactions on a task.
// Corresponds to GET /api/v1/tasks/{taskID}/reactions.
func (rc *ReactionsClient) ListTask(taskID int64) (json.RawMessage, error) {
	return rc.c.Get(fmt.Sprintf("/api/v1/tasks/%d/reactions", taskID))
}

// AddTask adds a reaction to a task.
// Vikunja uses PUT for addition: PUT /api/v1/tasks/{taskID}/reactions.
func (rc *ReactionsClient) AddTask(taskID int64, body interface{}) (json.RawMessage, error) {
	return rc.c.Create(fmt.Sprintf("/api/v1/tasks/%d/reactions", taskID), body)
}

// RemoveTask removes a reaction from a task.
// Corresponds to DELETE /api/v1/tasks/{taskID}/reactions with a JSON body
// containing the reaction value.
func (rc *ReactionsClient) RemoveTask(taskID int64, body interface{}) (json.RawMessage, error) {
	return rc.c.DeleteWithBody(fmt.Sprintf("/api/v1/tasks/%d/reactions", taskID), body)
}

// ListComment retrieves all reactions on a task comment.
// Corresponds to GET /api/v1/tasks/{taskID}/comments/{commentID}/reactions.
func (rc *ReactionsClient) ListComment(taskID, commentID int64) (json.RawMessage, error) {
	return rc.c.Get(fmt.Sprintf("/api/v1/tasks/%d/comments/%d/reactions", taskID, commentID))
}

// AddComment adds a reaction to a task comment.
// Vikunja uses PUT for addition: PUT /api/v1/tasks/{taskID}/comments/{commentID}/reactions.
func (rc *ReactionsClient) AddComment(taskID, commentID int64, body interface{}) (json.RawMessage, error) {
	return rc.c.Create(fmt.Sprintf("/api/v1/tasks/%d/comments/%d/reactions", taskID, commentID), body)
}

// RemoveComment removes a reaction from a task comment.
// Corresponds to DELETE /api/v1/tasks/{taskID}/comments/{commentID}/reactions with a JSON body.
func (rc *ReactionsClient) RemoveComment(taskID, commentID int64, body interface{}) (json.RawMessage, error) {
	return rc.c.DeleteWithBody(fmt.Sprintf("/api/v1/tasks/%d/comments/%d/reactions", taskID, commentID), body)
}
