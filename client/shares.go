package client

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// SharesClient provides methods for interacting with Vikunja project link share endpoints.
type SharesClient struct {
	c *Client
}

// Shares returns a SharesClient bound to this Client.
func (c *Client) Shares() *SharesClient {
	return &SharesClient{c: c}
}

// List retrieves all link shares for a project with optional pagination.
// Corresponds to GET /api/v1/projects/{projectID}/shares.
func (sc *SharesClient) List(projectID int64, page, perPage int) (json.RawMessage, *PaginationInfo, error) {
	params := url.Values{}
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}
	if perPage > 0 {
		params.Set("per_page", strconv.Itoa(perPage))
	}
	return sc.c.GetWithPagination(fmt.Sprintf("/api/v1/projects/%d/shares", projectID), params)
}

// Get retrieves a single link share by ID.
// Corresponds to GET /api/v1/projects/{projectID}/shares/{shareID}.
func (sc *SharesClient) Get(projectID, shareID int64) (json.RawMessage, error) {
	return sc.c.Get(fmt.Sprintf("/api/v1/projects/%d/shares/%d", projectID, shareID))
}

// Create creates a new link share for a project.
// Vikunja uses PUT for creation: PUT /api/v1/projects/{projectID}/shares.
func (sc *SharesClient) Create(projectID int64, body interface{}) (json.RawMessage, error) {
	return sc.c.Create(fmt.Sprintf("/api/v1/projects/%d/shares", projectID), body)
}

// Update modifies an existing link share.
// Vikunja uses POST for updates: POST /api/v1/projects/{projectID}/shares/{shareID}.
func (sc *SharesClient) Update(projectID, shareID int64, body interface{}) (json.RawMessage, error) {
	return sc.c.Update(fmt.Sprintf("/api/v1/projects/%d/shares/%d", projectID, shareID), body)
}

// Delete removes a link share by ID.
// Corresponds to DELETE /api/v1/projects/{projectID}/shares/{shareID}.
func (sc *SharesClient) Delete(projectID, shareID int64) (json.RawMessage, error) {
	return sc.c.Delete(fmt.Sprintf("/api/v1/projects/%d/shares/%d", projectID, shareID))
}
