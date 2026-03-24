// Package cmd — assignee subcommands for vkj.
// Implements: vkj assignee {list,add,remove}
package cmd

import (
	"os"
	"strings"
	"time"

	"github.com/jeffWelling/vkj/audit"
	"github.com/jeffWelling/vkj/output"
	"github.com/spf13/cobra"
)

// ---------------------------------------------------------------------------
// Parent command
// ---------------------------------------------------------------------------

var assigneeCmd = &cobra.Command{
	Use:   "assignee",
	Short: "Manage task assignees",
	Long:  "List, add, and remove user assignees on tasks in Vikunja.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(assigneeCmd)
	assigneeCmd.AddCommand(assigneeListCmd)
	assigneeCmd.AddCommand(assigneeAddCmd)
	assigneeCmd.AddCommand(assigneeRemoveCmd)

	// assignee list flags
	assigneeListCmd.Flags().Int64("task-id", 0, "Task ID (required)")

	// assignee add flags
	assigneeAddCmd.Flags().Int64("task-id", 0, "Task ID (required)")
	assigneeAddCmd.Flags().Int64("user-id", 0, "User ID to assign (required)")

	// assignee remove flags
	assigneeRemoveCmd.Flags().Int64("task-id", 0, "Task ID (required)")
	assigneeRemoveCmd.Flags().Int64("user-id", 0, "User ID to unassign (required)")
}

// ---------------------------------------------------------------------------
// assignee list
// ---------------------------------------------------------------------------

var assigneeListCmd = &cobra.Command{
	Use:   "list",
	Short: "List assignees on a task",
	Long: `Retrieve all users assigned to a given task.

Examples:
  vkj assignee list --task-id 42`,
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required and must be non-zero", nil))
		}

		raw, err := apiClient.Assignees().List(taskID)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		result, convErr := responseToMap(raw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}

		return render(cmd, result, nil)
	},
}

// ---------------------------------------------------------------------------
// assignee add
// ---------------------------------------------------------------------------

var assigneeAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Assign a user to a task",
	Long: `Add a user as an assignee on a task.

Assign from flag:
  vkj assignee add --task-id 42 --user-id 3

Assign from JSON:
  vkj assignee add --task-id 42 --json '{"user_id":3}'`,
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
			userID, _ := cmd.Flags().GetInt64("user-id")
			if userID == 0 {
				return renderError(output.NewAPIError("validation_error", "--user-id is required and must be non-zero", nil))
			}
			body = map[string]interface{}{"user_id": userID}
		}

		if flagDryRun {
			return renderError(output.NewAPIError("not_implemented", "dry-run is not yet implemented for add", nil))
		}

		assigneeRaw, err := apiClient.Assignees().Add(taskID, body)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(assigneeRaw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}
		if cfg.AuditLog && !flagSkipAuditLog {
			var resourceID interface{}
			if m, ok := result.(map[string]interface{}); ok {
				resourceID = m["id"]
			}
			_ = audit.Record(audit.BasePath(), audit.Entry{
				Timestamp:  time.Now().UTC().Format(time.RFC3339),
				Operation:  "assignee.add",
				ResourceID: resourceID,
				Command:    strings.Join(os.Args, " "),
				Before:     nil,
				After:      result,
			})
		}
		return render(cmd, result, &output.Meta{Action: "added"})
	},
}

// ---------------------------------------------------------------------------
// assignee remove
// ---------------------------------------------------------------------------

var assigneeRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove an assignee from a task",
	Long: `Unassign a user from a task.

Examples:
  vkj assignee remove --task-id 42 --user-id 3 --confirm`,
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required and must be non-zero", nil))
		}
		userID, _ := cmd.Flags().GetInt64("user-id")
		if userID == 0 {
			return renderError(output.NewAPIError("validation_error", "--user-id is required and must be non-zero", nil))
		}

		if !flagConfirm {
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to remove this assignee", nil))
		}

		raw, err := apiClient.Assignees().Remove(taskID, userID)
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
				Operation:  "assignee.remove",
				ResourceID: userID,
				Command:    strings.Join(os.Args, " "),
				Before:     map[string]interface{}{"task_id": taskID, "user_id": userID},
				After:      nil,
			})
		}
		return render(cmd, result, &output.Meta{Action: "removed"})
	},
}
