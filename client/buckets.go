package client

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// BucketsClient provides methods for interacting with Vikunja kanban bucket endpoints.
type BucketsClient struct {
	c *Client
}

// Buckets returns a BucketsClient bound to this Client.
func (c *Client) Buckets() *BucketsClient {
	return &BucketsClient{c: c}
}

// List retrieves all buckets for a project view with optional pagination.
// Corresponds to GET /api/v1/projects/{projectID}/views/{viewID}/buckets.
func (bc *BucketsClient) List(projectID, viewID int64, page, perPage int) (json.RawMessage, *PaginationInfo, error) {
	params := url.Values{}
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}
	if perPage > 0 {
		params.Set("per_page", strconv.Itoa(perPage))
	}
	return bc.c.GetWithPagination(fmt.Sprintf("/api/v1/projects/%d/views/%d/buckets", projectID, viewID), params)
}

// Create creates a new bucket in the given project view.
// Corresponds to PUT /api/v1/projects/{projectID}/views/{viewID}/buckets.
func (bc *BucketsClient) Create(projectID, viewID int64, body interface{}) (json.RawMessage, error) {
	return bc.c.Create(fmt.Sprintf("/api/v1/projects/%d/views/%d/buckets", projectID, viewID), body)
}

// Update modifies an existing bucket.
// Corresponds to POST /api/v1/projects/{projectID}/views/{viewID}/buckets/{bucketID}.
func (bc *BucketsClient) Update(projectID, viewID, bucketID int64, body interface{}) (json.RawMessage, error) {
	return bc.c.Update(fmt.Sprintf("/api/v1/projects/%d/views/%d/buckets/%d", projectID, viewID, bucketID), body)
}

// Delete removes a bucket by project ID, view ID, and bucket ID.
// Corresponds to DELETE /api/v1/projects/{projectID}/views/{viewID}/buckets/{bucketID}.
func (bc *BucketsClient) Delete(projectID, viewID, bucketID int64) (json.RawMessage, error) {
	return bc.c.Delete(fmt.Sprintf("/api/v1/projects/%d/views/%d/buckets/%d", projectID, viewID, bucketID))
}

// MoveTask places a task into a bucket in a project view.
// Corresponds to POST /api/v1/projects/{project}/views/{view}/buckets/{bucket}/tasks.
func (bc *BucketsClient) MoveTask(projectID, viewID, bucketID, taskID int64) (json.RawMessage, error) {
	return bc.c.Post(
		fmt.Sprintf("/api/v1/projects/%d/views/%d/buckets/%d/tasks", projectID, viewID, bucketID),
		map[string]int64{"task_id": taskID},
	)
}
