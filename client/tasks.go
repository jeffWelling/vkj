package client

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// TasksClient provides methods for interacting with Vikunja task endpoints.
type TasksClient struct {
	c *Client
}

// Tasks returns a TasksClient bound to this Client.
func (c *Client) Tasks() *TasksClient {
	return &TasksClient{c: c}
}

// TaskListOptions controls filtering, sorting, and pagination for task list requests.
type TaskListOptions struct {
	Page      int
	PerPage   int
	Filter    string
	SortBy    string
	OrderBy   string
	ProjectID int64
}

// buildParams converts a TaskListOptions into url.Values, omitting zero/empty fields.
func buildTaskParams(opts TaskListOptions) url.Values {
	params := url.Values{}
	if opts.Page > 0 {
		params.Set("page", strconv.Itoa(opts.Page))
	}
	if opts.PerPage > 0 {
		params.Set("per_page", strconv.Itoa(opts.PerPage))
	}
	if opts.Filter != "" {
		params.Set("filter", opts.Filter)
	}
	if opts.SortBy != "" {
		params.Set("sort_by", opts.SortBy)
	}
	if opts.OrderBy != "" {
		params.Set("order_by", opts.OrderBy)
	}
	return params
}

// List retrieves all tasks with optional filtering, sorting, and pagination.
// Corresponds to GET /api/v1/tasks.
func (tc *TasksClient) List(opts TaskListOptions) (json.RawMessage, *PaginationInfo, error) {
	return tc.c.GetWithPagination("/api/v1/tasks", buildTaskParams(opts))
}

// Get retrieves a single task by ID.
// Corresponds to GET /api/v1/tasks/{id}.
func (tc *TasksClient) Get(id int64) (json.RawMessage, error) {
	return tc.c.Get(fmt.Sprintf("/api/v1/tasks/%d", id))
}

// Create creates a new task in the given project.
// Vikunja uses PUT for creation: PUT /api/v1/projects/{projectID}/tasks.
func (tc *TasksClient) Create(projectID int64, body interface{}) (json.RawMessage, error) {
	return tc.c.Create(fmt.Sprintf("/api/v1/projects/%d/tasks", projectID), body)
}

// Update modifies an existing task.
// Vikunja uses POST for updates: POST /api/v1/tasks/{id}.
func (tc *TasksClient) Update(id int64, body interface{}) (json.RawMessage, error) {
	return tc.c.Update(fmt.Sprintf("/api/v1/tasks/%d", id), body)
}

// Delete removes a task by ID.
// Corresponds to DELETE /api/v1/tasks/{id}.
func (tc *TasksClient) Delete(id int64) (json.RawMessage, error) {
	return tc.c.Delete(fmt.Sprintf("/api/v1/tasks/%d", id))
}

// ListByProject retrieves tasks for a specific project view with optional filtering and pagination.
// Corresponds to GET /api/v1/projects/{projectID}/views/{viewID}/tasks.
func (tc *TasksClient) ListByProject(projectID, viewID int64, opts TaskListOptions) (json.RawMessage, *PaginationInfo, error) {
	path := fmt.Sprintf("/api/v1/projects/%d/views/%d/tasks", projectID, viewID)
	return tc.c.GetWithPagination(path, buildTaskParams(opts))
}

// BulkUpdate applies a bulk update to multiple tasks.
// Corresponds to POST /api/v1/tasks/bulk.
func (tc *TasksClient) BulkUpdate(body interface{}) (json.RawMessage, error) {
	return tc.c.Update("/api/v1/tasks/bulk", body)
}
