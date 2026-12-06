package client_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/jeffWelling/vkj/client"
)

type pilotOperation struct {
	Method string `json:"method"`
	Path   string `json:"path"`
}

type pilotContract struct {
	Source         string                    `json:"source"`
	DocumentSHA256 string                    `json:"document_sha256"`
	APIVersion     string                    `json:"api_version"`
	BasePath       string                    `json:"base_path"`
	Operations     map[string]pilotOperation `json:"operations"`
}

func loadPilotContract(t *testing.T) pilotContract {
	t.Helper()
	raw, err := os.ReadFile("testdata/vikunja-v2.8.0-pilot-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var contract pilotContract
	if err := json.Unmarshal(raw, &contract); err != nil {
		t.Fatal(err)
	}
	if contract.APIVersion != "v2.8.0" || contract.BasePath != "/api/v1" || contract.DocumentSHA256 == "" {
		t.Fatalf("invalid pilot contract provenance: %+v", contract)
	}
	return contract
}

func TestPilotOperationsMatchLiveV28OpenAPIContract(t *testing.T) {
	contract := loadPilotContract(t)
	tests := []struct {
		name string
		call func(*client.Client) error
	}{
		{"project_create", func(c *client.Client) error {
			_, err := c.Projects().Create(map[string]string{"title": "pilot"})
			return err
		}},
		{"project_update", func(c *client.Client) error {
			_, err := c.Projects().Update(4, map[string]string{"title": "pilot"})
			return err
		}},
		{"view_create", func(c *client.Client) error {
			_, err := c.Views().Create(4, map[string]string{"title": "kanban"})
			return err
		}},
		{"view_update", func(c *client.Client) error {
			_, err := c.Views().Update(4, 2, map[string]string{"title": "kanban"})
			return err
		}},
		{"bucket_create", func(c *client.Client) error {
			_, err := c.Buckets().Create(4, 2, map[string]string{"title": "ready"})
			return err
		}},
		{"bucket_update", func(c *client.Client) error {
			_, err := c.Buckets().Update(4, 2, 9, map[string]string{"title": "ready"})
			return err
		}},
		{"bucket_move_task", func(c *client.Client) error { _, err := c.Buckets().MoveTask(4, 2, 9, 7); return err }},
		{"label_create", func(c *client.Client) error {
			_, err := c.Labels().Create(map[string]string{"title": "blocked"})
			return err
		}},
		{"label_update", func(c *client.Client) error {
			_, err := c.Labels().Update(3, map[string]string{"title": "blocked"})
			return err
		}},
		{"task_list_view", func(c *client.Client) error {
			_, _, err := c.Tasks().ListByProject(4, 2, client.TaskListOptions{})
			return err
		}},
		{"task_create", func(c *client.Client) error {
			_, err := c.Tasks().Create(4, map[string]string{"title": "pilot"})
			return err
		}},
		{"task_update", func(c *client.Client) error { _, err := c.Tasks().Update(7, map[string]bool{"done": true}); return err }},
		{"task_label_add", func(c *client.Client) error { _, err := c.TaskLabels().Add(7, 3); return err }},
		{"task_label_remove", func(c *client.Client) error { _, err := c.TaskLabels().Remove(7, 3); return err }},
		{"comment_create", func(c *client.Client) error {
			_, err := c.Comments().Create(7, map[string]string{"comment": "pilot"})
			return err
		}},
		{"comment_update", func(c *client.Client) error {
			_, err := c.Comments().Update(7, 5, map[string]string{"comment": "pilot"})
			return err
		}},
		{"relation_create", func(c *client.Client) error {
			_, err := c.Relations().Create(7, map[string]interface{}{"other_task_id": 8, "relation_kind": "blocking"})
			return err
		}},
		{"relation_delete", func(c *client.Client) error { _, err := c.Relations().Delete(7, "blocking", 8); return err }},
		{"token_create", func(c *client.Client) error {
			_, err := c.Tokens().Create(map[string]string{"title": "pilot"})
			return err
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			expected, ok := contract.Operations[tc.name]
			if !ok {
				t.Fatalf("%s is absent from verified contract %s", tc.name, contract.Source)
			}
			var got pilotOperation
			c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
				got = pilotOperation{Method: r.Method, Path: r.URL.Path}
				fmt.Fprint(w, `{}`)
			})
			defer srv.Close()
			if err := tc.call(c); err != nil {
				t.Fatal(err)
			}
			if got != expected {
				t.Fatalf("request = %s %s, live OpenAPI contract requires %s %s", got.Method, got.Path, expected.Method, expected.Path)
			}
		})
	}
}
