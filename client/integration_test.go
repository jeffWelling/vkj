//go:build integration

package client

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/jeffWelling/vkj/config"
	"github.com/jeffWelling/vkj/logging"
)

func integrationClient() *Client {
	serverURL := os.Getenv("VIKUNJA_TEST_URL")
	token := os.Getenv("VIKUNJA_TEST_TOKEN")
	if serverURL == "" || token == "" {
		panic("VIKUNJA_TEST_URL and VIKUNJA_TEST_TOKEN are required; run make test-integration")
	}
	cfg := &config.Config{
		ServerURL: serverURL,
		Token:     token,
		Timeout:   30,
	}
	return New(cfg, logging.Nop(), false)
}

// extractID unmarshals a JSON object and returns the "id" field as int64.
func extractID(t *testing.T, raw json.RawMessage) int64 {
	t.Helper()
	var obj map[string]interface{}
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	idVal, ok := obj["id"]
	if !ok {
		t.Fatalf("response missing 'id' field: %s", string(raw))
	}
	// JSON numbers unmarshal as float64
	return int64(idVal.(float64))
}

// extractString unmarshals a JSON object and returns the named field as string.
func extractString(t *testing.T, raw json.RawMessage, field string) string {
	t.Helper()
	var obj map[string]interface{}
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	val, ok := obj[field]
	if !ok {
		t.Fatalf("response missing '%s' field: %s", field, string(raw))
	}
	s, ok := val.(string)
	if !ok {
		t.Fatalf("field '%s' is not a string: %v", field, val)
	}
	return s
}

func TestIntegration_ServerInfo(t *testing.T) {
	c := integrationClient()

	raw, err := c.Server().Info()
	if err != nil {
		t.Fatalf("Server().Info() failed: %v", err)
	}

	var info map[string]interface{}
	if err := json.Unmarshal(raw, &info); err != nil {
		t.Fatalf("failed to unmarshal info response: %v", err)
	}

	version, ok := info["version"]
	if !ok {
		t.Fatal("info response missing 'version' field")
	}

	vStr, ok := version.(string)
	if !ok || vStr == "" {
		t.Fatalf("version field is empty or not a string: %v", version)
	}

	t.Logf("Server version: %s", vStr)
}

func TestIntegration_ProjectCRUD(t *testing.T) {
	c := integrationClient()
	pc := c.Projects()

	var projectID int64

	t.Cleanup(func() {
		if projectID != 0 {
			_, _ = pc.Delete(projectID)
		}
	})

	t.Run("Create", func(t *testing.T) {
		body := map[string]interface{}{
			"title": "integration-test-project",
		}
		raw, err := pc.Create(body)
		if err != nil {
			t.Fatalf("Create failed: %v", err)
		}
		projectID = extractID(t, raw)
		if projectID == 0 {
			t.Fatal("created project has ID 0")
		}
		t.Logf("Created project ID: %d", projectID)
	})

	t.Run("Get", func(t *testing.T) {
		if projectID == 0 {
			t.Skip("no project created")
		}
		raw, err := pc.Get(projectID)
		if err != nil {
			t.Fatalf("Get failed: %v", err)
		}
		title := extractString(t, raw, "title")
		if title != "integration-test-project" {
			t.Fatalf("expected title 'integration-test-project', got '%s'", title)
		}
	})

	t.Run("Update", func(t *testing.T) {
		if projectID == 0 {
			t.Skip("no project created")
		}
		body := map[string]interface{}{
			"title": "integration-test-project-updated",
		}
		raw, err := pc.Update(projectID, body)
		if err != nil {
			t.Fatalf("Update failed: %v", err)
		}
		title := extractString(t, raw, "title")
		if title != "integration-test-project-updated" {
			t.Fatalf("expected title 'integration-test-project-updated', got '%s'", title)
		}
	})

	t.Run("List", func(t *testing.T) {
		if projectID == 0 {
			t.Skip("no project created")
		}
		raw, _, err := pc.List(0, 0)
		if err != nil {
			t.Fatalf("List failed: %v", err)
		}
		var projects []map[string]interface{}
		if err := json.Unmarshal(raw, &projects); err != nil {
			t.Fatalf("failed to unmarshal project list: %v", err)
		}
		found := false
		for _, p := range projects {
			if id, ok := p["id"].(float64); ok && int64(id) == projectID {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("project %d not found in list", projectID)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		if projectID == 0 {
			t.Skip("no project created")
		}
		_, err := pc.Delete(projectID)
		if err != nil {
			t.Fatalf("Delete failed: %v", err)
		}

		// Verify the project is gone.
		_, err = pc.Get(projectID)
		if err == nil {
			t.Fatal("expected error getting deleted project, got nil")
		}
		// Mark as cleaned up so t.Cleanup doesn't try again.
		projectID = 0
	})
}

func TestIntegration_TaskCRUD(t *testing.T) {
	c := integrationClient()
	pc := c.Projects()
	tc := c.Tasks()

	var projectID, taskID int64

	t.Cleanup(func() {
		if taskID != 0 {
			_, _ = tc.Delete(taskID)
		}
		if projectID != 0 {
			_, _ = pc.Delete(projectID)
		}
	})

	// Create a project to hold the task.
	raw, err := pc.Create(map[string]interface{}{
		"title": "integration-test-task-project",
	})
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}
	projectID = extractID(t, raw)

	t.Run("Create", func(t *testing.T) {
		body := map[string]interface{}{
			"title": "integration-test-task",
		}
		raw, err := tc.Create(projectID, body)
		if err != nil {
			t.Fatalf("Create failed: %v", err)
		}
		taskID = extractID(t, raw)
		if taskID == 0 {
			t.Fatal("created task has ID 0")
		}
		t.Logf("Created task ID: %d", taskID)
	})

	t.Run("Get", func(t *testing.T) {
		if taskID == 0 {
			t.Skip("no task created")
		}
		raw, err := tc.Get(taskID)
		if err != nil {
			t.Fatalf("Get failed: %v", err)
		}
		title := extractString(t, raw, "title")
		if title != "integration-test-task" {
			t.Fatalf("expected title 'integration-test-task', got '%s'", title)
		}
	})

	t.Run("Update", func(t *testing.T) {
		if taskID == 0 {
			t.Skip("no task created")
		}
		body := map[string]interface{}{
			"title": "integration-test-task-updated",
		}
		raw, err := tc.Update(taskID, body)
		if err != nil {
			t.Fatalf("Update failed: %v", err)
		}
		title := extractString(t, raw, "title")
		if title != "integration-test-task-updated" {
			t.Fatalf("expected title 'integration-test-task-updated', got '%s'", title)
		}
	})

	t.Run("List", func(t *testing.T) {
		if taskID == 0 {
			t.Skip("no task created")
		}
		raw, _, err := tc.List(TaskListOptions{})
		if err != nil {
			t.Fatalf("List failed: %v", err)
		}
		var tasks []map[string]interface{}
		if err := json.Unmarshal(raw, &tasks); err != nil {
			t.Fatalf("failed to unmarshal task list: %v", err)
		}
		found := false
		for _, task := range tasks {
			if id, ok := task["id"].(float64); ok && int64(id) == taskID {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("task %d not found in list", taskID)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		if taskID == 0 {
			t.Skip("no task created")
		}
		_, err := tc.Delete(taskID)
		if err != nil {
			t.Fatalf("Delete failed: %v", err)
		}

		// Verify it's gone.
		_, err = tc.Get(taskID)
		if err == nil {
			t.Fatal("expected error getting deleted task, got nil")
		}
		taskID = 0
	})
}

func TestIntegration_LabelCRUD(t *testing.T) {
	c := integrationClient()
	lc := c.Labels()

	var labelID int64

	t.Cleanup(func() {
		if labelID != 0 {
			_, _ = lc.Delete(labelID)
		}
	})

	t.Run("Create", func(t *testing.T) {
		body := map[string]interface{}{
			"title": "integration-test-label",
		}
		raw, err := lc.Create(body)
		if err != nil {
			t.Fatalf("Create failed: %v", err)
		}
		labelID = extractID(t, raw)
		if labelID == 0 {
			t.Fatal("created label has ID 0")
		}
		t.Logf("Created label ID: %d", labelID)
	})

	t.Run("Get", func(t *testing.T) {
		if labelID == 0 {
			t.Skip("no label created")
		}
		raw, err := lc.Get(labelID)
		if err != nil {
			t.Fatalf("Get failed: %v", err)
		}
		title := extractString(t, raw, "title")
		if title != "integration-test-label" {
			t.Fatalf("expected title 'integration-test-label', got '%s'", title)
		}
	})

	t.Run("Update", func(t *testing.T) {
		if labelID == 0 {
			t.Skip("no label created")
		}
		body := map[string]interface{}{
			"title": "integration-test-label-updated",
		}
		raw, err := lc.Update(labelID, body)
		if err != nil {
			t.Fatalf("Update failed: %v", err)
		}
		title := extractString(t, raw, "title")
		if title != "integration-test-label-updated" {
			t.Fatalf("expected title 'integration-test-label-updated', got '%s'", title)
		}
	})

	t.Run("List", func(t *testing.T) {
		if labelID == 0 {
			t.Skip("no label created")
		}
		raw, _, err := lc.List(0, 0)
		if err != nil {
			t.Fatalf("List failed: %v", err)
		}
		var labels []map[string]interface{}
		if err := json.Unmarshal(raw, &labels); err != nil {
			t.Fatalf("failed to unmarshal label list: %v", err)
		}
		found := false
		for _, l := range labels {
			if id, ok := l["id"].(float64); ok && int64(id) == labelID {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("label %d not found in list", labelID)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		if labelID == 0 {
			t.Skip("no label created")
		}
		_, err := lc.Delete(labelID)
		if err != nil {
			t.Fatalf("Delete failed: %v", err)
		}

		// Verify it's gone.
		_, err = lc.Get(labelID)
		if err == nil {
			t.Fatal("expected error getting deleted label, got nil")
		}
		labelID = 0
	})
}

func TestIntegration_Pagination(t *testing.T) {
	c := integrationClient()
	pc := c.Projects()
	tc := c.Tasks()

	var projectID int64
	var taskIDs []int64

	t.Cleanup(func() {
		for _, id := range taskIDs {
			_, _ = tc.Delete(id)
		}
		if projectID != 0 {
			_, _ = pc.Delete(projectID)
		}
	})

	// Create a project.
	raw, err := pc.Create(map[string]interface{}{
		"title": "integration-test-pagination-project",
	})
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}
	projectID = extractID(t, raw)

	// Create 25 tasks.
	for i := 0; i < 25; i++ {
		raw, err := tc.Create(projectID, map[string]interface{}{
			"title": fmt.Sprintf("pagination-task-%02d", i),
		})
		if err != nil {
			t.Fatalf("failed to create task %d: %v", i, err)
		}
		taskIDs = append(taskIDs, extractID(t, raw))
	}

	t.Logf("Created %d tasks in project %d", len(taskIDs), projectID)

	// Fetch the project's list view. The project should have a default list view.
	// We need a view ID. Get the project to find its views.
	projectRaw, err := pc.Get(projectID)
	if err != nil {
		t.Fatalf("failed to get project: %v", err)
	}
	var proj map[string]interface{}
	if err := json.Unmarshal(projectRaw, &proj); err != nil {
		t.Fatalf("failed to unmarshal project: %v", err)
	}

	// Extract first view ID from the project's views array.
	views, ok := proj["views"].([]interface{})
	if !ok || len(views) == 0 {
		t.Fatal("project has no views")
	}
	firstView, ok := views[0].(map[string]interface{})
	if !ok {
		t.Fatal("first view is not an object")
	}
	viewID := int64(firstView["id"].(float64))

	// List tasks with per_page=10.
	_, pagination, err := tc.ListByProject(projectID, viewID, TaskListOptions{
		Page:    1,
		PerPage: 10,
	})
	if err != nil {
		t.Fatalf("ListByProject failed: %v", err)
	}
	if pagination == nil {
		t.Fatal("pagination info is nil")
	}
	if pagination.TotalPages < 3 {
		t.Fatalf("expected at least 3 total pages with 25 tasks at per_page=10, got %d", pagination.TotalPages)
	}
	t.Logf("Pagination: total_pages=%d, result_count=%d", pagination.TotalPages, pagination.ResultCount)
}

func TestIntegration_TaskFiltering(t *testing.T) {
	c := integrationClient()
	pc := c.Projects()
	tc := c.Tasks()

	var projectID int64
	var taskIDs []int64

	t.Cleanup(func() {
		for _, id := range taskIDs {
			_, _ = tc.Delete(id)
		}
		if projectID != 0 {
			_, _ = pc.Delete(projectID)
		}
	})

	// Create a project.
	raw, err := pc.Create(map[string]interface{}{
		"title": "integration-test-filter-project",
	})
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}
	projectID = extractID(t, raw)

	// Create 3 tasks: one done, two not done.
	for i, done := range []bool{true, false, false} {
		body := map[string]interface{}{
			"title": fmt.Sprintf("filter-task-%d", i),
			"done":  done,
		}
		raw, err := tc.Create(projectID, body)
		if err != nil {
			t.Fatalf("failed to create task %d: %v", i, err)
		}
		taskIDs = append(taskIDs, extractID(t, raw))
	}

	// Get the project's first view ID.
	projectRaw, err := pc.Get(projectID)
	if err != nil {
		t.Fatalf("failed to get project: %v", err)
	}
	var proj map[string]interface{}
	if err := json.Unmarshal(projectRaw, &proj); err != nil {
		t.Fatalf("failed to unmarshal project: %v", err)
	}
	views, ok := proj["views"].([]interface{})
	if !ok || len(views) == 0 {
		t.Fatal("project has no views")
	}
	firstView := views[0].(map[string]interface{})
	viewID := int64(firstView["id"].(float64))

	// List tasks with filter "done = false".
	raw, _, err = tc.ListByProject(projectID, viewID, TaskListOptions{
		Filter: "done = false",
	})
	if err != nil {
		t.Fatalf("ListByProject with filter failed: %v", err)
	}

	var tasks []map[string]interface{}
	if err := json.Unmarshal(raw, &tasks); err != nil {
		t.Fatalf("failed to unmarshal filtered tasks: %v", err)
	}

	if len(tasks) != 2 {
		t.Fatalf("expected 2 undone tasks, got %d", len(tasks))
	}

	// Verify all returned tasks are not done.
	for _, task := range tasks {
		if done, ok := task["done"].(bool); ok && done {
			t.Fatalf("expected undone task, got done=true for task %v", task["title"])
		}
	}
}

func TestIntegration_CommentCRUD(t *testing.T) {
	c := integrationClient()
	pc := c.Projects()
	tc := c.Tasks()
	cc := c.Comments()

	var projectID, taskID, commentID int64

	t.Cleanup(func() {
		if commentID != 0 {
			_, _ = cc.Delete(taskID, commentID)
		}
		if taskID != 0 {
			_, _ = tc.Delete(taskID)
		}
		if projectID != 0 {
			_, _ = pc.Delete(projectID)
		}
	})

	// Create project and task.
	raw, err := pc.Create(map[string]interface{}{
		"title": "integration-test-comment-project",
	})
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}
	projectID = extractID(t, raw)

	raw, err = tc.Create(projectID, map[string]interface{}{
		"title": "integration-test-comment-task",
	})
	if err != nil {
		t.Fatalf("failed to create task: %v", err)
	}
	taskID = extractID(t, raw)

	t.Run("Create", func(t *testing.T) {
		body := map[string]interface{}{
			"comment": "integration test comment body",
		}
		raw, err := cc.Create(taskID, body)
		if err != nil {
			t.Fatalf("Create failed: %v", err)
		}
		commentID = extractID(t, raw)
		if commentID == 0 {
			t.Fatal("created comment has ID 0")
		}
		t.Logf("Created comment ID: %d", commentID)
	})

	t.Run("List", func(t *testing.T) {
		if commentID == 0 {
			t.Skip("no comment created")
		}
		raw, _, err := cc.List(taskID, 0, 0)
		if err != nil {
			t.Fatalf("List failed: %v", err)
		}
		var comments []map[string]interface{}
		if err := json.Unmarshal(raw, &comments); err != nil {
			t.Fatalf("failed to unmarshal comment list: %v", err)
		}
		found := false
		for _, c := range comments {
			if id, ok := c["id"].(float64); ok && int64(id) == commentID {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("comment %d not found in list", commentID)
		}
	})

	t.Run("Update", func(t *testing.T) {
		if commentID == 0 {
			t.Skip("no comment created")
		}
		body := map[string]interface{}{
			"comment": "integration test comment updated",
		}
		raw, err := cc.Update(taskID, commentID, body)
		if err != nil {
			t.Fatalf("Update failed: %v", err)
		}
		comment := extractString(t, raw, "comment")
		if comment != "integration test comment updated" {
			t.Fatalf("expected updated comment text, got '%s'", comment)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		if commentID == 0 {
			t.Skip("no comment created")
		}
		_, err := cc.Delete(taskID, commentID)
		if err != nil {
			t.Fatalf("Delete failed: %v", err)
		}
		commentID = 0
	})
}
