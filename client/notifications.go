package client

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// NotificationsClient provides methods for interacting with Vikunja notification endpoints.
type NotificationsClient struct {
	c *Client
}

// Notifications returns a NotificationsClient bound to this Client.
func (c *Client) Notifications() *NotificationsClient {
	return &NotificationsClient{c: c}
}

// List retrieves all notifications for the authenticated user with optional pagination.
// Corresponds to GET /api/v1/notifications.
func (nc *NotificationsClient) List(page, perPage int) (json.RawMessage, *PaginationInfo, error) {
	params := url.Values{}
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}
	if perPage > 0 {
		params.Set("per_page", strconv.Itoa(perPage))
	}
	return nc.c.GetWithPagination("/api/v1/notifications", params)
}

// MarkRead marks a notification as read.
// Vikunja uses POST for this action: POST /api/v1/notifications/{id}.
func (nc *NotificationsClient) MarkRead(id int64) (json.RawMessage, error) {
	return nc.c.Update(fmt.Sprintf("/api/v1/notifications/%d", id), nil)
}
