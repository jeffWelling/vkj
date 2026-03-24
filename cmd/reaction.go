// Package cmd — reaction subcommands for vkj.
// Implements: vkj reaction {list,add,remove}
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

var reactionCmd = &cobra.Command{
	Use:   "reaction",
	Short: "Manage emoji reactions on tasks and comments",
	Long:  "List, add, and remove emoji reactions on tasks and task comments in Vikunja.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(reactionCmd)
	reactionCmd.AddCommand(reactionListCmd)
	reactionCmd.AddCommand(reactionAddCmd)
	reactionCmd.AddCommand(reactionRemoveCmd)

	// reaction list flags
	reactionListCmd.Flags().Int64("task-id", 0, "Task ID (required)")
	reactionListCmd.Flags().Int64("comment-id", 0, "Comment ID (if set, lists reactions on the comment instead of the task)")

	// reaction add flags
	reactionAddCmd.Flags().Int64("task-id", 0, "Task ID (required)")
	reactionAddCmd.Flags().Int64("comment-id", 0, "Comment ID (if set, adds reaction to the comment instead of the task)")
	reactionAddCmd.Flags().String("value", "", "Emoji reaction value (required)")

	// reaction remove flags
	reactionRemoveCmd.Flags().Int64("task-id", 0, "Task ID (required)")
	reactionRemoveCmd.Flags().Int64("comment-id", 0, "Comment ID (if set, removes reaction from the comment instead of the task)")
	reactionRemoveCmd.Flags().String("value", "", "Emoji reaction value to remove (required)")
}

// ---------------------------------------------------------------------------
// reaction list
// ---------------------------------------------------------------------------

var reactionListCmd = &cobra.Command{
	Use:   "list",
	Short: "List reactions on a task or comment",
	Long: `Retrieve all reactions on a task, or on a specific comment if --comment-id is given.

List reactions on a task:
  vkj reaction list --task-id 42

List reactions on a comment:
  vkj reaction list --task-id 42 --comment-id 7`,
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required and must be non-zero", nil))
		}
		commentID, _ := cmd.Flags().GetInt64("comment-id")

		var raw []byte
		var err error

		if commentID != 0 {
			raw, err = apiClient.Reactions().ListComment(taskID, commentID)
		} else {
			raw, err = apiClient.Reactions().ListTask(taskID)
		}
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
// reaction add
// ---------------------------------------------------------------------------

var reactionAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add an emoji reaction to a task or comment",
	Long: `Add a reaction to a task, or to a specific comment if --comment-id is given.

Add reaction to task:
  vkj reaction add --task-id 42 --value "👍"

Add reaction to comment:
  vkj reaction add --task-id 42 --comment-id 7 --value "🎉"

Add from JSON:
  vkj reaction add --task-id 42 --json '{"value":"👍"}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required and must be non-zero", nil))
		}
		commentID, _ := cmd.Flags().GetInt64("comment-id")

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
			value, _ := cmd.Flags().GetString("value")
			if value == "" {
				return renderError(output.NewAPIError("validation_error", "--value is required", nil))
			}
			body = map[string]interface{}{"value": value}
		}

		if flagDryRun {
			return renderError(output.NewAPIError("not_implemented", "dry-run is not yet implemented for add", nil))
		}

		var reactionRaw json.RawMessage
		var err error

		if commentID != 0 {
			reactionRaw, err = apiClient.Reactions().AddComment(taskID, commentID, body)
		} else {
			reactionRaw, err = apiClient.Reactions().AddTask(taskID, body)
		}
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		result, convErr := responseToMap(reactionRaw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}
		if cfg.AuditLog && !flagSkipAuditLog {
			op := "reaction.add"
			resourceID := taskID
			if commentID != 0 {
				op = "reaction.add-comment"
			}
			_ = audit.Record(audit.BasePath(), audit.Entry{
				Timestamp:  time.Now().UTC().Format(time.RFC3339),
				Operation:  op,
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
// reaction remove
// ---------------------------------------------------------------------------

var reactionRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove an emoji reaction from a task or comment",
	Long: `Remove a reaction from a task, or from a specific comment if --comment-id is given.

Remove reaction from task:
  vkj reaction remove --task-id 42 --value "👍" --confirm

Remove reaction from comment:
  vkj reaction remove --task-id 42 --comment-id 7 --value "🎉" --confirm

Remove from JSON:
  vkj reaction remove --task-id 42 --json '{"value":"👍"}' --confirm`,
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required and must be non-zero", nil))
		}
		commentID, _ := cmd.Flags().GetInt64("comment-id")

		if !flagConfirm {
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to remove this reaction", nil))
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
			value, _ := cmd.Flags().GetString("value")
			if value == "" {
				return renderError(output.NewAPIError("validation_error", "--value is required", nil))
			}
			body = map[string]interface{}{"value": value}
		}

		var raw json.RawMessage
		var err error

		if commentID != 0 {
			raw, err = apiClient.Reactions().RemoveComment(taskID, commentID, body)
		} else {
			raw, err = apiClient.Reactions().RemoveTask(taskID, body)
		}
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		result, convErr := responseToMap(raw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}
		if cfg.AuditLog && !flagSkipAuditLog {
			op := "reaction.remove"
			resourceID := taskID
			if commentID != 0 {
				op = "reaction.remove-comment"
			}
			_ = audit.Record(audit.BasePath(), audit.Entry{
				Timestamp:  time.Now().UTC().Format(time.RFC3339),
				Operation:  op,
				ResourceID: resourceID,
				Command:    strings.Join(os.Args, " "),
				Before:     body,
				After:      nil,
			})
		}
		return render(cmd, result, &output.Meta{Action: "removed"})
	},
}
