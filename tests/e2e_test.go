//go:build e2e

package tests

import (
	"bytes"
	"encoding/json"
	"net/url"
	"os"
	"testing"

	"github.com/jeffWelling/vkj/client"
	"github.com/jeffWelling/vkj/config"
	"github.com/jeffWelling/vkj/logging"
	"github.com/jeffWelling/vkj/output"
)

// setupTestClient returns a client configured to talk to the local Vikunja instance.
func setupTestClient() *client.Client {
	testServerURL := os.Getenv("VIKUNJA_TEST_URL")
	testToken := os.Getenv("VIKUNJA_TEST_TOKEN")
	if testServerURL == "" || testToken == "" {
		panic("VIKUNJA_TEST_URL and VIKUNJA_TEST_TOKEN are required; run make test-integration")
	}
	cfg := &config.Config{
		ServerURL:        testServerURL,
		Token:            testToken,
		Timeout:          30,
		SkipVersionCheck: true,
	}
	return client.New(cfg, logging.Nop(), false)
}

// TestE2E_OutputEnvelope verifies that formatting an API response through
// JSONFormatter produces the standard success envelope with "success" and "data" fields.
func TestE2E_OutputEnvelope(t *testing.T) {
	c := setupTestClient()

	// Fetch the Inbox project (ID 1) — known to exist.
	raw, err := c.Projects().Get(1)
	if err != nil {
		t.Fatalf("failed to get project 1: %v", err)
	}

	// Unmarshal into a generic map so we can pass it through the formatter.
	var data interface{}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatalf("failed to unmarshal project response: %v", err)
	}

	var buf bytes.Buffer
	f := &output.JSONFormatter{}
	if err := f.Format(&buf, data, nil, nil); err != nil {
		t.Fatalf("JSONFormatter.Format failed: %v", err)
	}

	// Parse the formatted output back to verify envelope structure.
	var envelope map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("failed to parse formatted output as JSON: %v", err)
	}

	success, ok := envelope["success"]
	if !ok {
		t.Fatal("envelope missing 'success' field")
	}
	if success != true {
		t.Errorf("expected success=true, got %v", success)
	}

	if _, ok := envelope["data"]; !ok {
		t.Fatal("envelope missing 'data' field")
	}

	// Verify data contains expected project fields.
	dataMap, ok := envelope["data"].(map[string]interface{})
	if !ok {
		t.Fatal("expected data to be a JSON object")
	}
	if _, ok := dataMap["id"]; !ok {
		t.Error("data missing 'id' field")
	}
	if _, ok := dataMap["title"]; !ok {
		t.Error("data missing 'title' field")
	}
}

// TestE2E_ErrorEnvelope verifies that requesting a non-existent resource produces
// a properly structured error envelope with "success": false and an "error" block.
func TestE2E_ErrorEnvelope(t *testing.T) {
	c := setupTestClient()

	// Request a task ID that should not exist.
	_, err := c.Tasks().Get(999999)
	if err == nil {
		t.Fatal("expected an error for non-existent task, got nil")
	}

	apiErr, ok := err.(*output.APIError)
	if !ok {
		t.Fatalf("expected *output.APIError, got %T: %v", err, err)
	}

	// Format it through WriteError and verify the envelope.
	var buf bytes.Buffer
	output.WriteError(&buf, apiErr)

	var envelope map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("failed to parse error output as JSON: %v", err)
	}

	success, ok := envelope["success"]
	if !ok {
		t.Fatal("error envelope missing 'success' field")
	}
	if success != false {
		t.Errorf("expected success=false, got %v", success)
	}

	errBlock, ok := envelope["error"]
	if !ok {
		t.Fatal("error envelope missing 'error' field")
	}

	errMap, ok := errBlock.(map[string]interface{})
	if !ok {
		t.Fatal("expected error to be a JSON object")
	}

	if _, ok := errMap["code"]; !ok {
		t.Error("error block missing 'code' field")
	}
	if _, ok := errMap["message"]; !ok {
		t.Error("error block missing 'message' field")
	}
}

// TestE2E_FieldSelection verifies that applying field selection to a project
// response filters the output to only the requested fields.
func TestE2E_FieldSelection(t *testing.T) {
	c := setupTestClient()

	raw, err := c.Projects().Get(1)
	if err != nil {
		t.Fatalf("failed to get project 1: %v", err)
	}

	var data interface{}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	var buf bytes.Buffer
	f := &output.JSONFormatter{}
	if err := f.Format(&buf, data, nil, []string{"id", "title"}); err != nil {
		t.Fatalf("JSONFormatter.Format with field selection failed: %v", err)
	}

	var envelope map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("failed to parse formatted output: %v", err)
	}

	dataMap, ok := envelope["data"].(map[string]interface{})
	if !ok {
		t.Fatal("expected data to be a JSON object")
	}

	// Should have exactly "id" and "title".
	if _, ok := dataMap["id"]; !ok {
		t.Error("field-selected data missing 'id'")
	}
	if _, ok := dataMap["title"]; !ok {
		t.Error("field-selected data missing 'title'")
	}

	// Should NOT have other fields like "description", "owner", etc.
	for key := range dataMap {
		if key != "id" && key != "title" {
			t.Errorf("unexpected field in field-selected output: %q", key)
		}
	}
}

// TestE2E_QuietOutput verifies that QuietFormatter produces only the numeric ID.
func TestE2E_QuietOutput(t *testing.T) {
	c := setupTestClient()

	// Create a task, then format with QuietFormatter.
	taskRaw, err := c.Tasks().Create(1, map[string]interface{}{
		"title": "e2e-quiet-test",
	})
	if err != nil {
		t.Fatalf("failed to create task: %v", err)
	}

	var taskData map[string]interface{}
	if err := json.Unmarshal(taskRaw, &taskData); err != nil {
		t.Fatalf("failed to unmarshal task: %v", err)
	}
	taskID := int64(taskData["id"].(float64))

	// Clean up the task when done.
	t.Cleanup(func() {
		_, _ = c.Tasks().Delete(taskID)
	})

	var buf bytes.Buffer
	f := &output.QuietFormatter{}
	if err := f.Format(&buf, taskData, nil, nil); err != nil {
		t.Fatalf("QuietFormatter.Format failed: %v", err)
	}

	got := bytes.TrimSpace(buf.Bytes())
	// The output should be just the numeric ID, e.g. "42".
	if len(got) == 0 {
		t.Fatal("quiet output was empty")
	}

	// Verify it parses as a number.
	var id float64
	if err := json.Unmarshal(got, &id); err != nil {
		t.Errorf("quiet output %q is not a valid number", string(got))
	}
	if int64(id) != taskID {
		t.Errorf("quiet output ID=%v, want %d", string(got), taskID)
	}
}

// TestE2E_PaginationMeta verifies that listing tasks with pagination returns
// a meta block with total, page, per_page, and total_pages fields.
func TestE2E_PaginationMeta(t *testing.T) {
	c := setupTestClient()

	// Create a few tasks to ensure there is data.
	var taskIDs []int64
	for i := 0; i < 3; i++ {
		raw, err := c.Tasks().Create(1, map[string]interface{}{
			"title": "e2e-pagination-" + string(rune('A'+i)),
		})
		if err != nil {
			t.Fatalf("failed to create task %d: %v", i, err)
		}
		var m map[string]interface{}
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("failed to unmarshal task: %v", err)
		}
		taskIDs = append(taskIDs, int64(m["id"].(float64)))
	}
	t.Cleanup(func() {
		for _, id := range taskIDs {
			_, _ = c.Tasks().Delete(id)
		}
	})

	// List with pagination parameters.
	params := url.Values{}
	params.Set("page", "1")
	params.Set("per_page", "2")
	raw, pagination, err := c.Tasks().List(client.TaskListOptions{
		Page:    1,
		PerPage: 2,
	})
	if err != nil {
		t.Fatalf("failed to list tasks: %v", err)
	}

	// Verify the raw response is valid JSON.
	if !json.Valid(raw) {
		t.Fatal("task list response is not valid JSON")
	}

	// Build meta from pagination info, as the cmd layer does.
	meta := &output.Meta{
		Page:    1,
		PerPage: 2,
	}
	if pagination != nil {
		meta.TotalPages = pagination.TotalPages
		meta.Total = pagination.ResultCount
	}

	// Format through JSONFormatter with meta.
	var data interface{}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	var buf bytes.Buffer
	f := &output.JSONFormatter{}
	if err := f.Format(&buf, data, meta, nil); err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	var envelope map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("failed to parse formatted output: %v", err)
	}

	metaBlock, ok := envelope["meta"]
	if !ok {
		t.Fatal("envelope missing 'meta' field")
	}

	metaMap, ok := metaBlock.(map[string]interface{})
	if !ok {
		t.Fatal("expected meta to be a JSON object")
	}

	// Check the required pagination fields.
	for _, field := range []string{"page", "per_page"} {
		if _, ok := metaMap[field]; !ok {
			t.Errorf("meta missing %q field", field)
		}
	}

	// Verify page and per_page values.
	if page, ok := metaMap["page"].(float64); ok {
		if int(page) != 1 {
			t.Errorf("meta.page=%v, want 1", page)
		}
	}
	if perPage, ok := metaMap["per_page"].(float64); ok {
		if int(perPage) != 2 {
			t.Errorf("meta.per_page=%v, want 2", perPage)
		}
	}

	// total_pages and total should be present if pagination info was returned.
	if pagination != nil {
		if _, ok := metaMap["total_pages"]; !ok {
			t.Error("meta missing 'total_pages' field when pagination info is available")
		}
		if _, ok := metaMap["total"]; !ok {
			t.Error("meta missing 'total' field when pagination info is available")
		}
	}
}
