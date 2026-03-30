//go:build e2e

package tests

import (
	"encoding/json"
	"fmt"
	"testing"
)

// extractID extracts the numeric "id" field from a Vikunja JSON response.
func extractID(t *testing.T, raw json.RawMessage) int64 {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	id, ok := m["id"].(float64)
	if !ok {
		t.Fatalf("response missing 'id' field or not a number: %v", m)
	}
	return int64(id)
}

// extractField extracts a field value from a Vikunja JSON response.
func extractField(t *testing.T, raw json.RawMessage, field string) interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	return m[field]
}

// TestWorkflow_ProjectLifecycle exercises the full lifecycle:
// create project -> create 3 tasks -> create label -> assign label to task ->
// list tasks -> verify label -> mark done -> verify done -> cleanup.
func TestWorkflow_ProjectLifecycle(t *testing.T) {
	c := setupTestClient()

	// Step 1: Create a project.
	t.Run("create_project", func(t *testing.T) {})
	projRaw, err := c.Projects().Create(map[string]interface{}{
		"title":       "workflow-lifecycle-test",
		"description": "E2E workflow test project",
	})
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}
	projectID := extractID(t, projRaw)
	t.Logf("created project ID=%d", projectID)

	// Register cleanup to delete the project at the end (this cascades tasks).
	t.Cleanup(func() {
		_, _ = c.Projects().Delete(projectID)
	})

	// Step 2: Create 3 tasks in the project.
	var taskIDs []int64
	for i := 1; i <= 3; i++ {
		t.Run(fmt.Sprintf("create_task_%d", i), func(t *testing.T) {
			raw, err := c.Tasks().Create(projectID, map[string]interface{}{
				"title": fmt.Sprintf("lifecycle-task-%d", i),
			})
			if err != nil {
				t.Fatalf("failed to create task %d: %v", i, err)
			}
			id := extractID(t, raw)
			taskIDs = append(taskIDs, id)
			t.Logf("created task ID=%d", id)
		})
	}

	if len(taskIDs) < 3 {
		t.Fatalf("expected 3 tasks created, got %d", len(taskIDs))
	}

	// Step 3: Create a label.
	var labelID int64
	t.Run("create_label", func(t *testing.T) {
		raw, err := c.Labels().Create(map[string]interface{}{
			"title":     "lifecycle-label",
			"hex_color": "#3498db",
		})
		if err != nil {
			t.Fatalf("failed to create label: %v", err)
		}
		labelID = extractID(t, raw)
		t.Logf("created label ID=%d", labelID)
	})

	t.Cleanup(func() {
		if labelID != 0 {
			_, _ = c.Labels().Delete(labelID)
		}
	})

	// Step 4: Assign label to the first task.
	// Vikunja assigns labels via PUT /api/v1/tasks/{taskID}/labels with a label_id body.
	t.Run("assign_label_to_task", func(t *testing.T) {
		_, err := c.Create(fmt.Sprintf("/api/v1/tasks/%d/labels", taskIDs[0]), map[string]interface{}{
			"label_id": labelID,
		})
		if err != nil {
			t.Fatalf("failed to assign label to task: %v", err)
		}
		t.Logf("assigned label %d to task %d", labelID, taskIDs[0])
	})

	// Step 5: Get the task and verify label is attached.
	t.Run("verify_label_attached", func(t *testing.T) {
		raw, err := c.Tasks().Get(taskIDs[0])
		if err != nil {
			t.Fatalf("failed to get task: %v", err)
		}

		var taskData map[string]interface{}
		if err := json.Unmarshal(raw, &taskData); err != nil {
			t.Fatalf("failed to unmarshal task: %v", err)
		}

		labels, ok := taskData["labels"]
		if !ok || labels == nil {
			t.Fatal("task response missing 'labels' field or labels is nil")
		}

		labelSlice, ok := labels.([]interface{})
		if !ok {
			t.Fatalf("expected labels to be an array, got %T", labels)
		}

		found := false
		for _, l := range labelSlice {
			lm, ok := l.(map[string]interface{})
			if !ok {
				continue
			}
			if id, ok := lm["id"].(float64); ok && int64(id) == labelID {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("label %d not found in task labels: %v", labelID, labelSlice)
		}
	})

	// Step 6: Mark the second task as done.
	t.Run("mark_task_done", func(t *testing.T) {
		_, err := c.Tasks().Update(taskIDs[1], map[string]interface{}{
			"done": true,
		})
		if err != nil {
			t.Fatalf("failed to mark task done: %v", err)
		}
	})

	// Step 7: Verify done=true.
	t.Run("verify_task_done", func(t *testing.T) {
		raw, err := c.Tasks().Get(taskIDs[1])
		if err != nil {
			t.Fatalf("failed to get task: %v", err)
		}

		done := extractField(t, raw, "done")
		if done != true {
			t.Errorf("expected done=true, got %v", done)
		}
	})

	// Step 8: Delete tasks individually (project delete in cleanup also handles this,
	// but we verify delete works explicitly).
	t.Run("delete_tasks", func(t *testing.T) {
		for _, id := range taskIDs {
			_, err := c.Tasks().Delete(id)
			if err != nil {
				t.Errorf("failed to delete task %d: %v", id, err)
			}
		}
	})
}

// TestWorkflow_TaskRelations exercises task relation management:
// create project -> create 3 tasks -> add subtask relation -> add blocking relation ->
// verify relations on parent -> delete relations -> cleanup.
func TestWorkflow_TaskRelations(t *testing.T) {
	c := setupTestClient()

	// Step 1: Create a project.
	projRaw, err := c.Projects().Create(map[string]interface{}{
		"title": "workflow-relations-test",
	})
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}
	projectID := extractID(t, projRaw)
	t.Logf("created project ID=%d", projectID)

	t.Cleanup(func() {
		_, _ = c.Projects().Delete(projectID)
	})

	// Step 2: Create 3 tasks: parent, child, blocker.
	var parentID, childID, blockerID int64

	t.Run("create_parent_task", func(t *testing.T) {
		raw, err := c.Tasks().Create(projectID, map[string]interface{}{
			"title": "parent-task",
		})
		if err != nil {
			t.Fatalf("failed to create parent task: %v", err)
		}
		parentID = extractID(t, raw)
		t.Logf("created parent task ID=%d", parentID)
	})

	t.Run("create_child_task", func(t *testing.T) {
		raw, err := c.Tasks().Create(projectID, map[string]interface{}{
			"title": "child-task",
		})
		if err != nil {
			t.Fatalf("failed to create child task: %v", err)
		}
		childID = extractID(t, raw)
		t.Logf("created child task ID=%d", childID)
	})

	t.Run("create_blocker_task", func(t *testing.T) {
		raw, err := c.Tasks().Create(projectID, map[string]interface{}{
			"title": "blocker-task",
		})
		if err != nil {
			t.Fatalf("failed to create blocker task: %v", err)
		}
		blockerID = extractID(t, raw)
		t.Logf("created blocker task ID=%d", blockerID)
	})

	if parentID == 0 || childID == 0 || blockerID == 0 {
		t.Fatal("failed to create all three tasks")
	}

	// Step 3: Add subtask relation — child is subtask of parent.
	t.Run("add_subtask_relation", func(t *testing.T) {
		_, err := c.Relations().Create(parentID, map[string]interface{}{
			"other_task_id": childID,
			"relation_kind": "subtask",
		})
		if err != nil {
			t.Fatalf("failed to add subtask relation: %v", err)
		}
		t.Logf("added subtask relation: task %d -> subtask %d", parentID, childID)
	})

	// Step 4: Add "related" relation — associate blocker with parent.
	t.Run("add_related_relation", func(t *testing.T) {
		_, err := c.Relations().Create(parentID, map[string]interface{}{
			"other_task_id": blockerID,
			"relation_kind": "related",
		})
		if err != nil {
			t.Fatalf("failed to add related relation: %v", err)
		}
		t.Logf("added related relation: task %d related to %d", parentID, blockerID)
	})

	// Step 5: Get parent task and verify related_tasks contains both relations.
	t.Run("verify_relations", func(t *testing.T) {
		raw, err := c.Tasks().Get(parentID)
		if err != nil {
			t.Fatalf("failed to get parent task: %v", err)
		}

		var taskData map[string]interface{}
		if err := json.Unmarshal(raw, &taskData); err != nil {
			t.Fatalf("failed to unmarshal task: %v", err)
		}

		relatedTasks, ok := taskData["related_tasks"]
		if !ok {
			t.Fatal("task response missing 'related_tasks' field")
		}

		if relatedTasks == nil {
			t.Fatal("related_tasks is nil, expected relation data")
		}

		relMap, ok := relatedTasks.(map[string]interface{})
		if !ok {
			t.Fatalf("expected related_tasks to be a map, got %T", relatedTasks)
		}

		// Verify subtask relation exists.
		subtasks, ok := relMap["subtask"]
		if !ok {
			t.Error("related_tasks missing 'subtask' relation kind")
		} else {
			subtaskArr, ok := subtasks.([]interface{})
			if !ok {
				t.Errorf("expected subtask relations to be an array, got %T", subtasks)
			} else if len(subtaskArr) == 0 {
				t.Error("subtask relations array is empty")
			}
		}

		// Verify related relation exists.
		related, ok := relMap["related"]
		if !ok {
			t.Error("related_tasks missing 'related' relation kind")
		} else {
			relatedArr, ok := related.([]interface{})
			if !ok {
				t.Errorf("expected related relations to be an array, got %T", related)
			} else if len(relatedArr) == 0 {
				t.Error("related relations array is empty")
			}
		}
	})

	// Step 6: Delete relations via direct DELETE with URL path.
	// Vikunja v2 expects DELETE /api/v1/tasks/{taskID}/relations/{relationKind}/{otherTaskID}.
	t.Run("delete_subtask_relation", func(t *testing.T) {
		path := fmt.Sprintf("/api/v1/tasks/%d/relations/subtask/%d", parentID, childID)
		_, err := c.Delete(path)
		if err != nil {
			t.Errorf("failed to delete subtask relation: %v", err)
		}
	})

	t.Run("delete_related_relation", func(t *testing.T) {
		path := fmt.Sprintf("/api/v1/tasks/%d/relations/related/%d", parentID, blockerID)
		_, err := c.Delete(path)
		if err != nil {
			t.Errorf("failed to delete related relation: %v", err)
		}
	})

	// Step 7: Verify relations are gone.
	t.Run("verify_relations_removed", func(t *testing.T) {
		raw, err := c.Tasks().Get(parentID)
		if err != nil {
			t.Fatalf("failed to get parent task: %v", err)
		}

		var taskData map[string]interface{}
		if err := json.Unmarshal(raw, &taskData); err != nil {
			t.Fatalf("failed to unmarshal task: %v", err)
		}

		relatedTasks := taskData["related_tasks"]
		if relatedTasks == nil {
			// nil means no relations — that's correct
			return
		}

		relMap, ok := relatedTasks.(map[string]interface{})
		if !ok {
			return
		}

		if subtasks, ok := relMap["subtask"]; ok {
			if arr, ok := subtasks.([]interface{}); ok && len(arr) > 0 {
				t.Error("subtask relation still present after deletion")
			}
		}
		if related, ok := relMap["related"]; ok {
			if arr, ok := related.([]interface{}); ok && len(arr) > 0 {
				t.Error("related relation still present after deletion")
			}
		}
	})
}

// TestWorkflow_CommentFlow exercises comment management:
// create project -> create task -> add 3 comments -> list comments -> verify count ->
// update first comment -> verify update -> delete all comments -> verify empty -> cleanup.
func TestWorkflow_CommentFlow(t *testing.T) {
	c := setupTestClient()

	// Step 1: Create a project.
	projRaw, err := c.Projects().Create(map[string]interface{}{
		"title": "workflow-comments-test",
	})
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}
	projectID := extractID(t, projRaw)
	t.Logf("created project ID=%d", projectID)

	t.Cleanup(func() {
		_, _ = c.Projects().Delete(projectID)
	})

	// Step 2: Create a task.
	taskRaw, err := c.Tasks().Create(projectID, map[string]interface{}{
		"title": "comment-test-task",
	})
	if err != nil {
		t.Fatalf("failed to create task: %v", err)
	}
	taskID := extractID(t, taskRaw)
	t.Logf("created task ID=%d", taskID)

	// Step 3: Add 3 comments.
	var commentIDs []int64
	for i := 1; i <= 3; i++ {
		t.Run(fmt.Sprintf("create_comment_%d", i), func(t *testing.T) {
			raw, err := c.Comments().Create(taskID, map[string]interface{}{
				"comment": fmt.Sprintf("Test comment #%d for workflow", i),
			})
			if err != nil {
				t.Fatalf("failed to create comment %d: %v", i, err)
			}
			id := extractID(t, raw)
			commentIDs = append(commentIDs, id)
			t.Logf("created comment ID=%d", id)
		})
	}

	if len(commentIDs) < 3 {
		t.Fatalf("expected 3 comments created, got %d", len(commentIDs))
	}

	// Step 4: List comments and verify count.
	t.Run("list_comments", func(t *testing.T) {
		raw, _, err := c.Comments().List(taskID, 1, 50)
		if err != nil {
			t.Fatalf("failed to list comments: %v", err)
		}

		var comments []interface{}
		if err := json.Unmarshal(raw, &comments); err != nil {
			t.Fatalf("failed to unmarshal comments list: %v", err)
		}

		if len(comments) < 3 {
			t.Errorf("expected at least 3 comments, got %d", len(comments))
		}
	})

	// Step 5: Update the first comment.
	t.Run("update_comment", func(t *testing.T) {
		_, err := c.Comments().Update(taskID, commentIDs[0], map[string]interface{}{
			"comment": "Updated comment #1 for workflow",
		})
		if err != nil {
			t.Fatalf("failed to update comment: %v", err)
		}
	})

	// Step 6: Verify the update took effect.
	t.Run("verify_comment_updated", func(t *testing.T) {
		raw, err := c.Comments().Get(taskID, commentIDs[0])
		if err != nil {
			t.Fatalf("failed to get comment: %v", err)
		}

		var commentData map[string]interface{}
		if err := json.Unmarshal(raw, &commentData); err != nil {
			t.Fatalf("failed to unmarshal comment: %v", err)
		}

		comment, ok := commentData["comment"].(string)
		if !ok {
			t.Fatal("comment response missing 'comment' field")
		}

		expected := "Updated comment #1 for workflow"
		if comment != expected {
			t.Errorf("comment text = %q, want %q", comment, expected)
		}
	})

	// Step 7: Delete all comments.
	t.Run("delete_comments", func(t *testing.T) {
		for _, id := range commentIDs {
			_, err := c.Comments().Delete(taskID, id)
			if err != nil {
				t.Errorf("failed to delete comment %d: %v", id, err)
			}
		}
	})

	// Step 8: Verify comments are gone.
	t.Run("verify_comments_empty", func(t *testing.T) {
		raw, _, err := c.Comments().List(taskID, 1, 50)
		if err != nil {
			t.Fatalf("failed to list comments after deletion: %v", err)
		}

		var comments []interface{}
		if err := json.Unmarshal(raw, &comments); err != nil {
			// An empty array or null is fine.
			return
		}

		if len(comments) != 0 {
			t.Errorf("expected 0 comments after deletion, got %d", len(comments))
		}
	})
}
