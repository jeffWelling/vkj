package client

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// CommentsClient provides methods for interacting with Vikunja task comment endpoints.
type CommentsClient struct {
	c *Client
}

// Comments returns a CommentsClient bound to this Client.
func (c *Client) Comments() *CommentsClient {
	return &CommentsClient{c: c}
}

// List retrieves all comments for a task with optional pagination.
// Corresponds to GET /api/v1/tasks/{taskID}/comments.
func (cc *CommentsClient) List(taskID int64, page, perPage int) (json.RawMessage, *PaginationInfo, error) {
	params := url.Values{}
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}
	if perPage > 0 {
		params.Set("per_page", strconv.Itoa(perPage))
	}
	return cc.c.GetWithPagination(fmt.Sprintf("/api/v1/tasks/%d/comments", taskID), params)
}

// Get retrieves a single comment by ID.
// Corresponds to GET /api/v1/tasks/{taskID}/comments/{commentID}.
func (cc *CommentsClient) Get(taskID, commentID int64) (json.RawMessage, error) {
	return cc.c.Get(fmt.Sprintf("/api/v1/tasks/%d/comments/%d", taskID, commentID))
}

// Create creates a new comment on a task.
// Vikunja uses PUT for creation: PUT /api/v1/tasks/{taskID}/comments.
func (cc *CommentsClient) Create(taskID int64, body interface{}) (json.RawMessage, error) {
	return cc.c.Create(fmt.Sprintf("/api/v1/tasks/%d/comments", taskID), body)
}

// Update modifies an existing comment.
// Vikunja uses POST for updates: POST /api/v1/tasks/{taskID}/comments/{commentID}.
func (cc *CommentsClient) Update(taskID, commentID int64, body interface{}) (json.RawMessage, error) {
	return cc.c.Update(fmt.Sprintf("/api/v1/tasks/%d/comments/%d", taskID, commentID), body)
}

// Delete removes a comment by ID.
// Corresponds to DELETE /api/v1/tasks/{taskID}/comments/{commentID}.
func (cc *CommentsClient) Delete(taskID, commentID int64) (json.RawMessage, error) {
	return cc.c.Delete(fmt.Sprintf("/api/v1/tasks/%d/comments/%d", taskID, commentID))
}
