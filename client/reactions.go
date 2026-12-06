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
// Corresponds to POST /api/v1/tasks/{taskID}/reactions.
func (rc *ReactionsClient) AddTask(taskID int64, body interface{}) (json.RawMessage, error) {
	return rc.c.Create(fmt.Sprintf("/api/v1/tasks/%d/reactions", taskID), body)
}

// RemoveTask removes a reaction from a task.
// Corresponds to POST /api/v1/tasks/{taskID}/reactions/delete.
func (rc *ReactionsClient) RemoveTask(taskID int64, body interface{}) (json.RawMessage, error) {
	return rc.c.Post(fmt.Sprintf("/api/v1/tasks/%d/reactions/delete", taskID), body)
}

// ListComment retrieves all reactions on a task comment.
// Corresponds to GET /api/v1/comments/{commentID}/reactions.
func (rc *ReactionsClient) ListComment(taskID, commentID int64) (json.RawMessage, error) {
	return rc.c.Get(fmt.Sprintf("/api/v1/comments/%d/reactions", commentID))
}

// AddComment adds a reaction to a task comment.
// Corresponds to POST /api/v1/comments/{commentID}/reactions.
func (rc *ReactionsClient) AddComment(taskID, commentID int64, body interface{}) (json.RawMessage, error) {
	return rc.c.Post(fmt.Sprintf("/api/v1/comments/%d/reactions", commentID), body)
}

// RemoveComment removes a reaction from a task comment.
// Corresponds to POST /api/v1/comments/{commentID}/reactions/delete.
func (rc *ReactionsClient) RemoveComment(taskID, commentID int64, body interface{}) (json.RawMessage, error) {
	return rc.c.Post(fmt.Sprintf("/api/v1/comments/%d/reactions/delete", commentID), body)
}
