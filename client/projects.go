package client

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// ProjectsClient provides methods for interacting with Vikunja project endpoints.
type ProjectsClient struct {
	c *Client
}

// Projects returns a ProjectsClient bound to this Client.
func (c *Client) Projects() *ProjectsClient {
	return &ProjectsClient{c: c}
}

// List retrieves all projects with optional pagination.
// Corresponds to GET /api/v1/projects.
func (pc *ProjectsClient) List(page, perPage int) (json.RawMessage, *PaginationInfo, error) {
	params := url.Values{}
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}
	if perPage > 0 {
		params.Set("per_page", strconv.Itoa(perPage))
	}
	return pc.c.GetWithPagination("/api/v1/projects", params)
}

// Get retrieves a single project by ID.
// Corresponds to GET /api/v1/projects/{id}.
func (pc *ProjectsClient) Get(id int64) (json.RawMessage, error) {
	return pc.c.Get(fmt.Sprintf("/api/v1/projects/%d", id))
}

// Create creates a new project.
// Vikunja uses PUT for creation: PUT /api/v1/projects.
func (pc *ProjectsClient) Create(body interface{}) (json.RawMessage, error) {
	return pc.c.Create("/api/v1/projects", body)
}

// Update modifies an existing project.
// Vikunja uses POST for updates: POST /api/v1/projects/{id}.
func (pc *ProjectsClient) Update(id int64, body interface{}) (json.RawMessage, error) {
	return pc.c.Update(fmt.Sprintf("/api/v1/projects/%d", id), body)
}

// Delete removes a project by ID.
// Corresponds to DELETE /api/v1/projects/{id}.
func (pc *ProjectsClient) Delete(id int64) (json.RawMessage, error) {
	return pc.c.Delete(fmt.Sprintf("/api/v1/projects/%d", id))
}

// Duplicate creates a copy of an existing project.
// Corresponds to PUT /api/v1/projects/{id}/duplicate.
func (pc *ProjectsClient) Duplicate(id int64) (json.RawMessage, error) {
	return pc.c.Create(fmt.Sprintf("/api/v1/projects/%d/duplicate", id), nil)
}
