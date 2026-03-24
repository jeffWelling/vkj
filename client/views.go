package client

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// ViewsClient provides methods for interacting with Vikunja project view endpoints.
type ViewsClient struct {
	c *Client
}

// Views returns a ViewsClient bound to this Client.
func (c *Client) Views() *ViewsClient {
	return &ViewsClient{c: c}
}

// List retrieves all views for a project with optional pagination.
// Corresponds to GET /api/v1/projects/{projectID}/views.
func (vc *ViewsClient) List(projectID int64, page, perPage int) (json.RawMessage, *PaginationInfo, error) {
	params := url.Values{}
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}
	if perPage > 0 {
		params.Set("per_page", strconv.Itoa(perPage))
	}
	return vc.c.GetWithPagination(fmt.Sprintf("/api/v1/projects/%d/views", projectID), params)
}

// Get retrieves a single view by project ID and view ID.
// Corresponds to GET /api/v1/projects/{projectID}/views/{viewID}.
func (vc *ViewsClient) Get(projectID, viewID int64) (json.RawMessage, error) {
	return vc.c.Get(fmt.Sprintf("/api/v1/projects/%d/views/%d", projectID, viewID))
}

// Create creates a new view in the given project.
// Vikunja uses PUT for creation: PUT /api/v1/projects/{projectID}/views.
func (vc *ViewsClient) Create(projectID int64, body interface{}) (json.RawMessage, error) {
	return vc.c.Create(fmt.Sprintf("/api/v1/projects/%d/views", projectID), body)
}

// Update modifies an existing view.
// Vikunja uses POST for updates: POST /api/v1/projects/{projectID}/views/{viewID}.
func (vc *ViewsClient) Update(projectID, viewID int64, body interface{}) (json.RawMessage, error) {
	return vc.c.Update(fmt.Sprintf("/api/v1/projects/%d/views/%d", projectID, viewID), body)
}

// Delete removes a view by project ID and view ID.
// Corresponds to DELETE /api/v1/projects/{projectID}/views/{viewID}.
func (vc *ViewsClient) Delete(projectID, viewID int64) (json.RawMessage, error) {
	return vc.c.Delete(fmt.Sprintf("/api/v1/projects/%d/views/%d", projectID, viewID))
}
