package client_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/jeffWelling/vkj/client"
)

func TestV28CoreOperationRoutes(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		call   func(*client.Client) error
	}{
		{"task labels list", http.MethodGet, "/api/v1/tasks/7/labels", func(c *client.Client) error { _, err := c.TaskLabels().List(7); return err }},
		{"task label add", http.MethodPut, "/api/v1/tasks/7/labels", func(c *client.Client) error { _, err := c.TaskLabels().Add(7, 3); return err }},
		{"task labels bulk", http.MethodPost, "/api/v1/tasks/7/labels/bulk", func(c *client.Client) error {
			_, err := c.TaskLabels().Replace(7, map[string]interface{}{"labels": []interface{}{}})
			return err
		}},
		{"task restore", http.MethodPost, "/api/v1/tasks/7/restore", func(c *client.Client) error { _, err := c.Tasks().Restore(7); return err }},
		{"task permanent", http.MethodDelete, "/api/v1/tasks/7/permanent", func(c *client.Client) error { _, err := c.Tasks().PermanentDelete(7); return err }},
		{"task duplicate", http.MethodPost, "/api/v1/tasks/7/duplicate", func(c *client.Client) error { _, err := c.Tasks().Duplicate(7); return err }},
		{"task position", http.MethodPut, "/api/v1/tasks/7/position", func(c *client.Client) error {
			_, err := c.Tasks().SetPosition(7, map[string]interface{}{"project_view_id": 2, "position": 1.5})
			return err
		}},
		{"task read", http.MethodPut, "/api/v1/tasks/7/read", func(c *client.Client) error { _, err := c.Tasks().MarkRead(7); return err }},
		{"assignees bulk", http.MethodPut, "/api/v1/tasks/7/assignees/bulk", func(c *client.Client) error {
			_, err := c.Assignees().Replace(7, map[string]interface{}{"assignees": []interface{}{}})
			return err
		}},
		{"project users search", http.MethodGet, "/api/v1/projects/4/users/search", func(c *client.Client) error { _, err := c.Projects().SearchUsers(4, "alice"); return err }},
		{"project restore", http.MethodPost, "/api/v1/projects/4/restore", func(c *client.Client) error { _, err := c.Projects().Restore(4); return err }},
		{"bucket task move", http.MethodPost, "/api/v1/projects/4/views/2/buckets/9/tasks", func(c *client.Client) error { _, err := c.Buckets().MoveTask(4, 2, 9, 7); return err }},
		{"time entry create", http.MethodPost, "/api/v1/time-entries", func(c *client.Client) error {
			_, err := c.TimeEntries().Create(map[string]string{"start_time": "2026-12-06T12:00:00Z"})
			return err
		}},
		{"time entry update", http.MethodPut, "/api/v1/time-entries/8", func(c *client.Client) error {
			_, err := c.TimeEntries().Update(8, map[string]string{"comment": "done"})
			return err
		}},
		{"task time entries", http.MethodGet, "/api/v1/tasks/7/time-entries", func(c *client.Client) error { _, _, err := c.TimeEntries().ListTask(7, 1, 20); return err }},
		{"project time entries", http.MethodGet, "/api/v1/projects/4/time-entries", func(c *client.Client) error { _, _, err := c.TimeEntries().ListProject(4, 1, 20); return err }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotMethod, gotPath string
			c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				fmt.Fprint(w, `{}`)
			})
			defer srv.Close()
			if err := tc.call(c); err != nil {
				t.Fatal(err)
			}
			if gotMethod != tc.method || gotPath != tc.path {
				t.Fatalf("request = %s %s, want %s %s", gotMethod, gotPath, tc.method, tc.path)
			}
		})
	}
}
