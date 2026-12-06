package client

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

func paginationParams(page, perPage int) url.Values {
	params := url.Values{}
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}
	if perPage > 0 {
		params.Set("per_page", strconv.Itoa(perPage))
	}
	return params
}

func (tc *TasksClient) ListDeleted(page, perPage int) (json.RawMessage, *PaginationInfo, error) {
	return tc.c.GetWithPagination("/api/v1/tasks/deleted", paginationParams(page, perPage))
}

func (tc *TasksClient) DeletedCount() (json.RawMessage, error) {
	return tc.c.Get("/api/v1/tasks/deleted/count")
}

func (tc *TasksClient) EmptyTrash() (json.RawMessage, error) {
	return tc.c.Delete("/api/v1/tasks/deleted")
}

func (tc *TasksClient) Restore(id int64) (json.RawMessage, error) {
	return tc.c.Post(fmt.Sprintf("/api/v1/tasks/%d/restore", id), nil)
}

func (tc *TasksClient) PermanentDelete(id int64) (json.RawMessage, error) {
	return tc.c.Delete(fmt.Sprintf("/api/v1/tasks/%d/permanent", id))
}

func (tc *TasksClient) Duplicate(id int64) (json.RawMessage, error) {
	return tc.c.Post(fmt.Sprintf("/api/v1/tasks/%d/duplicate", id), nil)
}

func (tc *TasksClient) SetPosition(id int64, body interface{}) (json.RawMessage, error) {
	return tc.c.Put(fmt.Sprintf("/api/v1/tasks/%d/position", id), body)
}

func (tc *TasksClient) MarkRead(id int64) (json.RawMessage, error) {
	return tc.c.Put(fmt.Sprintf("/api/v1/tasks/%d/read", id), nil)
}

// TaskLabelsClient provides methods for labels attached to a task.
type TaskLabelsClient struct{ c *Client }

func (c *Client) TaskLabels() *TaskLabelsClient { return &TaskLabelsClient{c: c} }

func (lc *TaskLabelsClient) List(taskID int64) (json.RawMessage, error) {
	return lc.c.Get(fmt.Sprintf("/api/v1/tasks/%d/labels", taskID))
}

func (lc *TaskLabelsClient) Add(taskID, labelID int64) (json.RawMessage, error) {
	return lc.c.Post(fmt.Sprintf("/api/v1/tasks/%d/labels", taskID), map[string]int64{"label_id": labelID})
}

func (lc *TaskLabelsClient) Remove(taskID, labelID int64) (json.RawMessage, error) {
	return lc.c.Delete(fmt.Sprintf("/api/v1/tasks/%d/labels/%d", taskID, labelID))
}

func (lc *TaskLabelsClient) Replace(taskID int64, body interface{}) (json.RawMessage, error) {
	return lc.c.Put(fmt.Sprintf("/api/v1/tasks/%d/labels/bulk", taskID), body)
}
