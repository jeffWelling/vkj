package client

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// WebhooksClient provides methods for interacting with Vikunja project webhook endpoints.
type WebhooksClient struct {
	c *Client
}

// Webhooks returns a WebhooksClient bound to this Client.
func (c *Client) Webhooks() *WebhooksClient {
	return &WebhooksClient{c: c}
}

// List retrieves all webhooks for a project with optional pagination.
// Corresponds to GET /api/v1/projects/{projectID}/webhooks.
func (wc *WebhooksClient) List(projectID int64, page, perPage int) (json.RawMessage, *PaginationInfo, error) {
	params := url.Values{}
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}
	if perPage > 0 {
		params.Set("per_page", strconv.Itoa(perPage))
	}
	return wc.c.GetWithPagination(fmt.Sprintf("/api/v1/projects/%d/webhooks", projectID), params)
}

// Create creates a new webhook for a project.
// Vikunja uses PUT for creation: PUT /api/v1/projects/{projectID}/webhooks.
func (wc *WebhooksClient) Create(projectID int64, body interface{}) (json.RawMessage, error) {
	return wc.c.Create(fmt.Sprintf("/api/v1/projects/%d/webhooks", projectID), body)
}

// Update modifies an existing webhook.
// Vikunja uses POST for updates: POST /api/v1/projects/{projectID}/webhooks/{webhookID}.
func (wc *WebhooksClient) Update(projectID, webhookID int64, body interface{}) (json.RawMessage, error) {
	return wc.c.Update(fmt.Sprintf("/api/v1/projects/%d/webhooks/%d", projectID, webhookID), body)
}

// Delete removes a webhook by ID.
// Corresponds to DELETE /api/v1/projects/{projectID}/webhooks/{webhookID}.
func (wc *WebhooksClient) Delete(projectID, webhookID int64) (json.RawMessage, error) {
	return wc.c.Delete(fmt.Sprintf("/api/v1/projects/%d/webhooks/%d", projectID, webhookID))
}
