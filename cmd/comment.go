// Package cmd — comment subcommands for vkj.
// Implements: vkj comment {list,get,create,update,delete}
package cmd

import (
	"encoding/json"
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

var commentCmd = &cobra.Command{
	Use:   "comment",
	Short: "Manage task comments",
	Long:  "Comments are threaded discussions attached to tasks.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	commentCmd.GroupID = "core"
	rootCmd.AddCommand(commentCmd)
	commentCmd.AddCommand(commentListCmd)
	commentCmd.AddCommand(commentGetCmd)
	commentCmd.AddCommand(commentCreateCmd)
	commentCmd.AddCommand(commentUpdateCmd)
	commentCmd.AddCommand(commentDeleteCmd)

	// comment list flags
	commentListCmd.Flags().Int64("task-id", 0, "Task ID (required)")
	commentListCmd.Flags().Int("page", 1, "Page number (1-based)")
	commentListCmd.Flags().Int("per-page", 20, "Number of results per page")

	// comment get flags
	commentGetCmd.Flags().Int64("task-id", 0, "Task ID (required)")
	commentGetCmd.Flags().Int64("id", 0, "Comment ID (required)")

	// comment create flags
	commentCreateCmd.Flags().Int64("task-id", 0, "Task ID (required)")
	commentCreateCmd.Flags().String("comment", "", "Comment text (required)")

	// comment update flags
	commentUpdateCmd.Flags().Int64("task-id", 0, "Task ID (required)")
	commentUpdateCmd.Flags().Int64("id", 0, "Comment ID (required)")
	commentUpdateCmd.Flags().String("comment", "", "New comment text")

	// comment delete flags
	commentDeleteCmd.Flags().Int64("task-id", 0, "Task ID (required)")
	commentDeleteCmd.Flags().Int64("id", 0, "Comment ID (required)")
}

// ---------------------------------------------------------------------------
// comment list
// ---------------------------------------------------------------------------

var commentListCmd = &cobra.Command{
	Use:   "list",
	Short: "List comments on a task",
	Long: `Retrieve all comments for a given task.

Examples:
  vkj comment list --task-id 42
  vkj comment list --task-id 42 --page 2 --per-page 10`,
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required and must be non-zero", nil))
		}
		page, _ := cmd.Flags().GetInt("page")
		perPage, _ := cmd.Flags().GetInt("per-page")

		raw, pagination, err := apiClient.Comments().List(taskID, page, perPage)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		result, convErr := responseToMap(raw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}

		meta := &output.Meta{
			Page:    page,
			PerPage: perPage,
		}
		if pagination != nil {
			meta.TotalPages = pagination.TotalPages
			meta.Total = pagination.ResultCount
		}

		return render(cmd, result, meta)
	},
}

// ---------------------------------------------------------------------------
// comment get
// ---------------------------------------------------------------------------

var commentGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get a comment by ID",
	Long: `Retrieve a single comment on a task by its numeric ID.

Examples:
  vkj comment get --task-id 42 --id 7`,
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required and must be non-zero", nil))
		}
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		raw, err := apiClient.Comments().Get(taskID, id)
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
// comment create
// ---------------------------------------------------------------------------

var commentCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a comment on a task",
	Long: `Add a new comment to a task.

Create from flag:
  vkj comment create --task-id 42 --comment "Looks good to me"

Create from JSON:
  vkj comment create --task-id 42 --json '{"comment":"Looks good to me"}'

Read JSON from stdin:
  echo '{"comment":"Looks good"}' | vkj comment create --task-id 42 --json -`,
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
			comment, _ := cmd.Flags().GetString("comment")
			if comment == "" {
				return renderError(output.NewAPIError("validation_error", "--comment is required", nil))
			}
			body = map[string]interface{}{"comment": comment}
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_create"})
		}

		commentRaw, err := apiClient.Comments().Create(taskID, body)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(commentRaw)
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
				Operation:  "comment.create",
				ResourceID: resourceID,
				Command:    strings.Join(os.Args, " "),
				Before:     nil,
				After:      result,
			})
		}
		return render(cmd, result, &output.Meta{Action: "created"})
	},
}

// ---------------------------------------------------------------------------
// comment update
// ---------------------------------------------------------------------------

var commentUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a comment",
	Long: `Modify an existing comment on a task.

Update via flag:
  vkj comment update --task-id 42 --id 7 --comment "Revised text"

Update via JSON:
  vkj comment update --task-id 42 --id 7 --json '{"comment":"Revised text"}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required and must be non-zero", nil))
		}
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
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
			body = make(map[string]interface{})
			if cmd.Flags().Changed("comment") {
				v, _ := cmd.Flags().GetString("comment")
				body["comment"] = v
			}
		}

		if len(body) == 0 {
			return renderError(output.NewAPIError("validation_error", "no fields to update — provide --comment or --json", nil))
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_update"})
		}

		// Capture before-state for audit log (best-effort).
		var before interface{}
		if cfg.AuditLog && !flagSkipAuditLog {
			if beforeRaw, beforeErr := apiClient.Comments().Get(taskID, id); beforeErr == nil {
				_ = json.Unmarshal(beforeRaw, &before)
			}
		}

		raw, err := apiClient.Comments().Update(taskID, id, body)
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
				Operation:  "comment.update",
				ResourceID: id,
				Command:    strings.Join(os.Args, " "),
				Before:     before,
				After:      result,
			})
		}
		return render(cmd, result, &output.Meta{Action: "updated"})
	},
}

// ---------------------------------------------------------------------------
// comment delete
// ---------------------------------------------------------------------------

var commentDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a comment",
	Long: `Permanently remove a comment from a task.

Dry run (shows what would be deleted without acting):
  vkj comment delete --task-id 42 --id 7 --dry-run

Delete with confirmation bypassed:
  vkj comment delete --task-id 42 --id 7 --confirm`,
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required and must be non-zero", nil))
		}
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		if flagDryRun {
			raw, err := apiClient.Comments().Get(taskID, id)
			if err != nil {
				return renderError(err.(*output.APIError))
			}
			result, convErr := responseToMap(raw)
			if convErr != nil {
				return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
			}
			return render(cmd, result, &output.Meta{Action: "would_delete"})
		}

		if !flagConfirm {
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to delete this comment", nil))
		}

		beforeRaw, err := apiClient.Comments().Get(taskID, id)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		_, err = apiClient.Comments().Delete(taskID, id)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		before, convErr := responseToMap(beforeRaw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}
		if cfg.AuditLog && !flagSkipAuditLog {
			_ = audit.Record(audit.BasePath(), audit.Entry{
				Timestamp:  time.Now().UTC().Format(time.RFC3339),
				Operation:  "comment.delete",
				ResourceID: id,
				Command:    strings.Join(os.Args, " "),
				Before:     before,
				After:      nil,
			})
		}
		return render(cmd, before, &output.Meta{Action: "deleted"})
	},
}
