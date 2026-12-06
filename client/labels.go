package client

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// LabelsClient provides methods for interacting with Vikunja label endpoints.
type LabelsClient struct {
	c *Client
}

// Labels returns a LabelsClient bound to this Client.
func (c *Client) Labels() *LabelsClient {
	return &LabelsClient{c: c}
}

// List retrieves all labels with optional pagination.
// Corresponds to GET /api/v1/labels.
func (lc *LabelsClient) List(page, perPage int) (json.RawMessage, *PaginationInfo, error) {
	params := url.Values{}
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}
	if perPage > 0 {
		params.Set("per_page", strconv.Itoa(perPage))
	}
	return lc.c.GetWithPagination("/api/v1/labels", params)
}

// Get retrieves a single label by ID.
// Corresponds to GET /api/v1/labels/{id}.
func (lc *LabelsClient) Get(id int64) (json.RawMessage, error) {
	return lc.c.Get(fmt.Sprintf("/api/v1/labels/%d", id))
}

// Create creates a new label.
// Corresponds to PUT /api/v1/labels.
func (lc *LabelsClient) Create(body interface{}) (json.RawMessage, error) {
	return lc.c.Create("/api/v1/labels", body)
}

// Update modifies an existing label. Unlike ordinary v1 resource updates,
// Vikunja's label endpoint uses PUT for both create and update.
// Corresponds to PUT /api/v1/labels/{id}.
func (lc *LabelsClient) Update(id int64, body interface{}) (json.RawMessage, error) {
	return lc.c.Put(fmt.Sprintf("/api/v1/labels/%d", id), body)
}

// Delete removes a label by ID.
// Corresponds to DELETE /api/v1/labels/{id}.
func (lc *LabelsClient) Delete(id int64) (json.RawMessage, error) {
	return lc.c.Delete(fmt.Sprintf("/api/v1/labels/%d", id))
}
