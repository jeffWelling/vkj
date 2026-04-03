// Package cmd — share-user subcommands for vkj.
// Implements: vkj share-user {list,add,update,remove}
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

var shareUserCmd = &cobra.Command{
	Use:   "share-user",
	Short: "Manage project user sharing",
	Long:  "User shares grant individual users direct access to a project.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	shareUserCmd.GroupID = "collab"
	rootCmd.AddCommand(shareUserCmd)
	shareUserCmd.AddCommand(shareUserListCmd)
	shareUserCmd.AddCommand(shareUserAddCmd)
	shareUserCmd.AddCommand(shareUserUpdateCmd)
	shareUserCmd.AddCommand(shareUserRemoveCmd)

	// share-user list flags
	shareUserListCmd.Flags().Int64("project-id", 0, "Project ID (required)")

	// share-user add flags
	shareUserAddCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	shareUserAddCmd.Flags().Int64("user-id", 0, "User ID to grant access (required)")
	shareUserAddCmd.Flags().Int("right", 0, "Access right: 0=read, 1=read+write, 2=admin")

	// share-user update flags
	shareUserUpdateCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	shareUserUpdateCmd.Flags().Int64("user-id", 0, "User ID (required)")
	shareUserUpdateCmd.Flags().Int("right", 0, "New access right: 0=read, 1=read+write, 2=admin")

	// share-user remove flags
	shareUserRemoveCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	shareUserRemoveCmd.Flags().Int64("user-id", 0, "User ID to remove (required)")
}

// ---------------------------------------------------------------------------
// share-user list
// ---------------------------------------------------------------------------

var shareUserListCmd = &cobra.Command{
	Use:   "list",
	Short: "List users with access to a project",
	Long: `Retrieve all users who have been granted access to a project.

Examples:
  vkj share-user list --project-id 5`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
		}

		raw, err := apiClient.ShareUsers().List(projectID)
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
// share-user add
// ---------------------------------------------------------------------------

var shareUserAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Grant a user access to a project",
	Long: `Add a user to a project with a specified access right.

Add from flags:
  vkj share-user add --project-id 5 --user-id 3 --right 1

Add from JSON:
  vkj share-user add --project-id 5 --json '{"user_id":3,"right":1}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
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
			body = make(map[string]interface{})
			body["user_id"] = userID
			if cmd.Flags().Changed("right") {
				v, _ := cmd.Flags().GetInt("right")
				body["right"] = v
			}
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_add"})
		}

		shareRaw, err := apiClient.ShareUsers().Add(projectID, body)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(shareRaw)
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
				Operation:  "share-user.add",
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
// share-user update
// ---------------------------------------------------------------------------

var shareUserUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a user's access rights on a project",
	Long: `Modify the access right for a user who already has access to a project.

Update via flags:
  vkj share-user update --project-id 5 --user-id 3 --right 2

Update via JSON:
  vkj share-user update --project-id 5 --user-id 3 --json '{"right":2}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
		}
		userID, _ := cmd.Flags().GetInt64("user-id")
		if userID == 0 {
			return renderError(output.NewAPIError("validation_error", "--user-id is required and must be non-zero", nil))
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
			if cmd.Flags().Changed("right") {
				v, _ := cmd.Flags().GetInt("right")
				body["right"] = v
			}
		}

		if len(body) == 0 {
			return renderError(output.NewAPIError("validation_error", "no fields to update — provide --right or --json", nil))
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_update"})
		}

		// Capture before-state for audit log (best-effort).
		var before interface{}
		if cfg.AuditLog && !flagSkipAuditLog {
			if listRaw, listErr := apiClient.ShareUsers().List(projectID); listErr == nil {
				_ = json.Unmarshal(listRaw, &before)
			}
		}

		raw, err := apiClient.ShareUsers().Update(projectID, userID, body)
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
				Operation:  "share-user.update",
				ResourceID: userID,
				Command:    strings.Join(os.Args, " "),
				Before:     before,
				After:      result,
			})
		}
		return render(cmd, result, &output.Meta{Action: "updated"})
	},
}

// ---------------------------------------------------------------------------
// share-user remove
// ---------------------------------------------------------------------------

var shareUserRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a user's access to a project",
	Long: `Revoke a user's access to a project.

Examples:
  vkj share-user remove --project-id 5 --user-id 3 --confirm`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
		}
		userID, _ := cmd.Flags().GetInt64("user-id")
		if userID == 0 {
			return renderError(output.NewAPIError("validation_error", "--user-id is required and must be non-zero", nil))
		}

		if !flagConfirm {
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to remove this user's access", nil))
		}

		raw, err := apiClient.ShareUsers().Remove(projectID, userID)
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
				Operation:  "share-user.remove",
				ResourceID: userID,
				Command:    strings.Join(os.Args, " "),
				Before:     map[string]interface{}{"project_id": projectID, "user_id": userID},
				After:      nil,
			})
		}
		return render(cmd, result, &output.Meta{Action: "removed"})
	},
}
