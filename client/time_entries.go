package client

import (
	"encoding/json"
	"fmt"
)

// TimeEntriesClient provides global, project, and task time-entry operations.
type TimeEntriesClient struct{ c *Client }

func (c *Client) TimeEntries() *TimeEntriesClient { return &TimeEntriesClient{c: c} }

func (tc *TimeEntriesClient) List(page, perPage int) (json.RawMessage, *PaginationInfo, error) {
	return tc.c.GetWithPagination("/api/v1/time-entries", paginationParams(page, perPage))
}

func (tc *TimeEntriesClient) ListProject(projectID int64, page, perPage int) (json.RawMessage, *PaginationInfo, error) {
	return tc.c.GetWithPagination(fmt.Sprintf("/api/v1/projects/%d/time-entries", projectID), paginationParams(page, perPage))
}

func (tc *TimeEntriesClient) ListTask(taskID int64, page, perPage int) (json.RawMessage, *PaginationInfo, error) {
	return tc.c.GetWithPagination(fmt.Sprintf("/api/v1/tasks/%d/time-entries", taskID), paginationParams(page, perPage))
}

func (tc *TimeEntriesClient) Get(id int64) (json.RawMessage, error) {
	return tc.c.Get(fmt.Sprintf("/api/v1/time-entries/%d", id))
}

func (tc *TimeEntriesClient) Create(body interface{}) (json.RawMessage, error) {
	return tc.c.Post("/api/v1/time-entries", body)
}

func (tc *TimeEntriesClient) Update(id int64, body interface{}) (json.RawMessage, error) {
	return tc.c.Put(fmt.Sprintf("/api/v1/time-entries/%d", id), body)
}

func (tc *TimeEntriesClient) Delete(id int64) (json.RawMessage, error) {
	return tc.c.Delete(fmt.Sprintf("/api/v1/time-entries/%d", id))
}
