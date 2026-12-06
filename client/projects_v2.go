package client

import (
	"encoding/json"
	"fmt"
	"net/url"
)

func (pc *ProjectsClient) ListDeleted(page, perPage int) (json.RawMessage, *PaginationInfo, error) {
	return pc.c.GetWithPagination("/api/v1/projects/deleted", paginationParams(page, perPage))
}

func (pc *ProjectsClient) DeletedCount() (json.RawMessage, error) {
	return pc.c.Get("/api/v1/projects/deleted/count")
}

func (pc *ProjectsClient) EmptyTrash() (json.RawMessage, error) {
	return pc.c.Delete("/api/v1/projects/deleted")
}

func (pc *ProjectsClient) Restore(id int64) (json.RawMessage, error) {
	return pc.c.Post(fmt.Sprintf("/api/v1/projects/%d/restore", id), nil)
}

func (pc *ProjectsClient) PermanentDelete(id int64) (json.RawMessage, error) {
	return pc.c.Delete(fmt.Sprintf("/api/v1/projects/%d/permanent", id))
}

func (pc *ProjectsClient) SearchUsers(projectID int64, query string) (json.RawMessage, error) {
	params := url.Values{}
	if query != "" {
		params.Set("q", query)
	}
	return pc.c.GetWithParams(fmt.Sprintf("/api/v1/projects/%d/users/search", projectID), params)
}
