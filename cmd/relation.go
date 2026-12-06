// Package cmd — relation subcommands for vkj.
// Implements: vkj relation {create,delete}
package cmd

import (
	"os"
	"strings"
	"time"

	"github.com/jeffWelling/vkj/audit"
	"github.com/jeffWelling/vkj/output"
	"github.com/spf13/cobra"
)

// validRelationKinds is the exhaustive set of relation kinds Vikunja accepts.
var validRelationKinds = map[string]bool{
	"subtask":     true,
	"parenttask":  true,
	"related":     true,
	"duplicateof": true,
	"duplicates":  true,
	"blocking":    true,
	"blockedby":   true,
	"precedes":    true,
	"follows":     true,
	"copiedfrom":  true,
	"copiedto":    true,
}

// ---------------------------------------------------------------------------
// Parent command
// ---------------------------------------------------------------------------

var relationCmd = &cobra.Command{
	Use:   "relation",
	Short: "Manage task relations",
	Long: `Relations define connections between tasks: subtask/parent, blocking/blocked-by,
related, duplicate, precedes/follows, copied-from/to.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	relationCmd.GroupID = "core"
	rootCmd.AddCommand(relationCmd)
	relationCmd.AddCommand(relationCreateCmd)
	relationCmd.AddCommand(relationDeleteCmd)

	// relation create flags
	relationCreateCmd.Flags().Int64("task-id", 0, "Task ID (required)")
	relationCreateCmd.Flags().Int64("other-task-id", 0, "ID of the related task (required)")
	relationCreateCmd.Flags().String("relation-kind", "", "Kind of relation (required): subtask, parenttask, related, duplicateof, duplicates, blocking, blockedby, precedes, follows, copiedfrom, copiedto")

	// relation delete flags
	relationDeleteCmd.Flags().Int64("task-id", 0, "Task ID (required)")
	relationDeleteCmd.Flags().Int64("other-task-id", 0, "ID of the related task (required)")
	relationDeleteCmd.Flags().String("relation-kind", "", "Kind of relation (required): subtask, parenttask, related, duplicateof, duplicates, blocking, blockedby, precedes, follows, copiedfrom, copiedto")
}

// ---------------------------------------------------------------------------
// relation create
// ---------------------------------------------------------------------------

var relationCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a relation between tasks",
	Long: `Link two tasks with a directional relation.

Examples:
  vkj relation create --task-id 10 --other-task-id 20 --relation-kind subtask
  vkj relation create --task-id 10 --other-task-id 20 --relation-kind blocking

Valid relation kinds:
  subtask, parenttask, related, duplicateof, duplicates, blocking, blockedby,
  precedes, follows, copiedfrom, copiedto

Create from JSON:
  vkj relation create --task-id 10 --json '{"other_task_id":20,"relation_kind":"related"}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required and must be non-zero", nil))
		}

		var body map[string]interface{}

		if flagJSON != "" {
			raw, err := readJSONInput(flagJSON)
			if err != nil {
				return renderError(output.NewAPIError("validation_error", err.Error(), nil))
			}
			m, convErr := jsonToMap(raw)
			if convErr != nil {
				return renderError(output.NewAPIError("validation_error", convErr.Error(), nil))
			}
			body = m
		} else {
			otherTaskID, _ := cmd.Flags().GetInt64("other-task-id")
			if otherTaskID == 0 {
				return renderError(output.NewAPIError("validation_error", "--other-task-id is required and must be non-zero", nil))
			}
			kind, _ := cmd.Flags().GetString("relation-kind")
			if kind == "" {
				return renderError(output.NewAPIError("validation_error", "--relation-kind is required", nil))
			}
			if !validRelationKinds[kind] {
				return renderError(output.NewAPIError("validation_error",
					"invalid --relation-kind; valid values: subtask, parenttask, related, duplicateof, duplicates, blocking, blockedby, precedes, follows, copiedfrom, copiedto",
					nil))
			}
			body = map[string]interface{}{
				"other_task_id": otherTaskID,
				"relation_kind": kind,
			}
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_create"})
		}

		relationRaw, err := apiClient.Relations().Create(taskID, body)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(relationRaw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}
		if cfg.AuditLog && !flagSkipAuditLog {
			_ = audit.Record(audit.BasePath(), audit.Entry{
				Timestamp:  time.Now().UTC().Format(time.RFC3339),
				Operation:  "relation.create",
				ResourceID: taskID,
				Command:    strings.Join(os.Args, " "),
				Before:     nil,
				After:      result,
			})
		}
		return render(cmd, result, &output.Meta{Action: "created"})
	},
}

// ---------------------------------------------------------------------------
// relation delete
// ---------------------------------------------------------------------------

var relationDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a relation between tasks",
	Long: `Remove an existing relation between two tasks.

Examples:
  vkj relation delete --task-id 10 --other-task-id 20 --relation-kind subtask --confirm

Delete from JSON:
  vkj relation delete --task-id 10 --json '{"other_task_id":20,"relation_kind":"subtask"}' --confirm`,
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required and must be non-zero", nil))
		}

		if !flagConfirm {
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to delete this relation", nil))
		}

		var body map[string]interface{}

		if flagJSON != "" {
			raw, err := readJSONInput(flagJSON)
			if err != nil {
				return renderError(output.NewAPIError("validation_error", err.Error(), nil))
			}
			m, convErr := jsonToMap(raw)
			if convErr != nil {
				return renderError(output.NewAPIError("validation_error", convErr.Error(), nil))
			}
			body = m
		} else {
			otherTaskID, _ := cmd.Flags().GetInt64("other-task-id")
			if otherTaskID == 0 {
				return renderError(output.NewAPIError("validation_error", "--other-task-id is required and must be non-zero", nil))
			}
			kind, _ := cmd.Flags().GetString("relation-kind")
			if kind == "" {
				return renderError(output.NewAPIError("validation_error", "--relation-kind is required", nil))
			}
			if !validRelationKinds[kind] {
				return renderError(output.NewAPIError("validation_error",
					"invalid --relation-kind; valid values: subtask, parenttask, related, duplicateof, duplicates, blocking, blockedby, precedes, follows, copiedfrom, copiedto",
					nil))
			}
			body = map[string]interface{}{
				"other_task_id": otherTaskID,
				"relation_kind": kind,
			}
		}

		kind, _ := body["relation_kind"].(string)
		if !validRelationKinds[kind] {
			return renderError(output.NewAPIError("validation_error", "relation_kind is missing or invalid", nil))
		}
		var otherTaskID int64
		switch value := body["other_task_id"].(type) {
		case float64:
			otherTaskID = int64(value)
		case int64:
			otherTaskID = value
		case int:
			otherTaskID = int64(value)
		}
		if otherTaskID == 0 {
			return renderError(output.NewAPIError("validation_error", "other_task_id is required and must be non-zero", nil))
		}

		raw, err := apiClient.Relations().Delete(taskID, kind, otherTaskID)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		result, convErr := responseToMap(raw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}
		if cfg.AuditLog && !flagSkipAuditLog {
			_ = audit.Record(audit.BasePath(), audit.Entry{
				Timestamp:  time.Now().UTC().Format(time.RFC3339),
				Operation:  "relation.delete",
				ResourceID: taskID,
				Command:    strings.Join(os.Args, " "),
				Before:     body,
				After:      nil,
			})
		}
		return render(cmd, result, &output.Meta{Action: "deleted"})
	},
}
