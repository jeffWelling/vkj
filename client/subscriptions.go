package client

import (
	"encoding/json"
	"fmt"
)

// SubscriptionsClient provides methods for interacting with Vikunja subscription endpoints.
type SubscriptionsClient struct {
	c *Client
}

// Subscriptions returns a SubscriptionsClient bound to this Client.
func (c *Client) Subscriptions() *SubscriptionsClient {
	return &SubscriptionsClient{c: c}
}

// Subscribe subscribes the authenticated user to an entity (e.g. "project" or "task").
// Vikunja uses PUT for creation: PUT /api/v1/subscriptions/{entity}/{entityID}.
func (sc *SubscriptionsClient) Subscribe(entity string, entityID int64) (json.RawMessage, error) {
	return sc.c.Create(fmt.Sprintf("/api/v1/subscriptions/%s/%d", entity, entityID), nil)
}

// Unsubscribe removes the authenticated user's subscription from an entity.
// Corresponds to DELETE /api/v1/subscriptions/{entity}/{entityID}.
func (sc *SubscriptionsClient) Unsubscribe(entity string, entityID int64) (json.RawMessage, error) {
	return sc.c.Delete(fmt.Sprintf("/api/v1/subscriptions/%s/%d", entity, entityID))
}
