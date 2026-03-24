package client

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// FiltersClient provides methods for interacting with Vikunja saved filter endpoints.
type FiltersClient struct {
	c *Client
}

// Filters returns a FiltersClient bound to this Client.
func (c *Client) Filters() *FiltersClient {
	return &FiltersClient{c: c}
}

// List retrieves all saved filters with optional pagination.
// Corresponds to GET /api/v1/filters.
func (fc *FiltersClient) List(page, perPage int) (json.RawMessage, *PaginationInfo, error) {
	params := url.Values{}
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}
	if perPage > 0 {
		params.Set("per_page", strconv.Itoa(perPage))
	}
	return fc.c.GetWithPagination("/api/v1/filters", params)
}

// Get retrieves a single saved filter by ID.
// Corresponds to GET /api/v1/filters/{id}.
func (fc *FiltersClient) Get(id int64) (json.RawMessage, error) {
	return fc.c.Get(fmt.Sprintf("/api/v1/filters/%d", id))
}

// Create creates a new saved filter.
// Vikunja uses PUT for creation: PUT /api/v1/filters.
func (fc *FiltersClient) Create(body interface{}) (json.RawMessage, error) {
	return fc.c.Create("/api/v1/filters", body)
}

// Update modifies an existing saved filter.
// Vikunja uses POST for updates: POST /api/v1/filters/{id}.
func (fc *FiltersClient) Update(id int64, body interface{}) (json.RawMessage, error) {
	return fc.c.Update(fmt.Sprintf("/api/v1/filters/%d", id), body)
}

// Delete removes a saved filter by ID.
// Corresponds to DELETE /api/v1/filters/{id}.
func (fc *FiltersClient) Delete(id int64) (json.RawMessage, error) {
	return fc.c.Delete(fmt.Sprintf("/api/v1/filters/%d", id))
}
