// Package cmd — share subcommands for vkj.
// Implements: vkj share {list,get,create,update,delete}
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

var shareCmd = &cobra.Command{
	Use:   "share",
	Short: "Manage project link shares",
	Long: `Link shares create public URLs for accessing projects with configurable
permission levels (read, read+write, admin).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	shareCmd.GroupID = "collab"
	rootCmd.AddCommand(shareCmd)
	shareCmd.AddCommand(shareListCmd)
	shareCmd.AddCommand(shareGetCmd)
	shareCmd.AddCommand(shareCreateCmd)
	shareCmd.AddCommand(shareUpdateCmd)
	shareCmd.AddCommand(shareDeleteCmd)

	// share list flags
	shareListCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	shareListCmd.Flags().Int("page", 1, "Page number (1-based)")
	shareListCmd.Flags().Int("per-page", 20, "Number of results per page")

	// share get flags
	shareGetCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	shareGetCmd.Flags().Int64("id", 0, "Share ID (required)")

	// share create flags
	shareCreateCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	shareCreateCmd.Flags().Int("right", 0, "Access right: 0=read, 1=read+write, 2=admin")
	shareCreateCmd.Flags().String("password", "", "Optional password to protect the share")

	// share update flags
	shareUpdateCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	shareUpdateCmd.Flags().Int64("id", 0, "Share ID (required)")
	shareUpdateCmd.Flags().Int("right", 0, "Access right: 0=read, 1=read+write, 2=admin")
	shareUpdateCmd.Flags().String("password", "", "Password to protect the share")

	// share delete flags
	shareDeleteCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	shareDeleteCmd.Flags().Int64("id", 0, "Share ID (required)")
}

// ---------------------------------------------------------------------------
// share list
// ---------------------------------------------------------------------------

var shareListCmd = &cobra.Command{
	Use:   "list",
	Short: "List link shares for a project",
	Long: `Retrieve all link shares for a given project.

Examples:
  vkj share list --project-id 5
  vkj share list --project-id 5 --page 2 --per-page 10`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
		}
		page, _ := cmd.Flags().GetInt("page")
		perPage, _ := cmd.Flags().GetInt("per-page")

		raw, pagination, err := apiClient.Shares().List(projectID, page, perPage)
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
// share get
// ---------------------------------------------------------------------------

var shareGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get a link share by ID",
	Long: `Retrieve a single link share for a project by its numeric ID.

Examples:
  vkj share get --project-id 5 --id 3`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
		}
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		raw, err := apiClient.Shares().Get(projectID, id)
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
// share create
// ---------------------------------------------------------------------------

var shareCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a link share for a project",
	Long: `Create a new link share that grants access to a project.

Create from flags:
  vkj share create --project-id 5 --right 0
  vkj share create --project-id 5 --right 1 --password secret

Create from JSON:
  vkj share create --project-id 5 --json '{"right":1,"password":"secret"}'

Read JSON from stdin:
  echo '{"right":2}' | vkj share create --project-id 5 --json -`,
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
			body = make(map[string]interface{})
			if cmd.Flags().Changed("right") {
				v, _ := cmd.Flags().GetInt("right")
				body["right"] = v
			}
			if cmd.Flags().Changed("password") {
				v, _ := cmd.Flags().GetString("password")
				body["password"] = v
			}
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_create"})
		}

		shareRaw, err := apiClient.Shares().Create(projectID, body)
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
				Operation:  "share.create",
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
// share update
// ---------------------------------------------------------------------------

var shareUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a link share",
	Long: `Modify an existing link share's access rights or password.

Update via flags:
  vkj share update --project-id 5 --id 3 --right 2

Update via JSON:
  vkj share update --project-id 5 --id 3 --json '{"right":2}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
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
			if cmd.Flags().Changed("right") {
				v, _ := cmd.Flags().GetInt("right")
				body["right"] = v
			}
			if cmd.Flags().Changed("password") {
				v, _ := cmd.Flags().GetString("password")
				body["password"] = v
			}
		}

		if len(body) == 0 {
			return renderError(output.NewAPIError("validation_error", "no fields to update — provide --right, --password, or --json", nil))
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_update"})
		}

		// Capture before-state for audit log (best-effort).
		var before interface{}
		if cfg.AuditLog && !flagSkipAuditLog {
			if beforeRaw, beforeErr := apiClient.Shares().Get(projectID, id); beforeErr == nil {
				_ = json.Unmarshal(beforeRaw, &before)
			}
		}

		raw, err := apiClient.Shares().Update(projectID, id, body)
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
				Operation:  "share.update",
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
// share delete
// ---------------------------------------------------------------------------

var shareDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a link share",
	Long: `Permanently remove a link share from a project.

Dry run (shows what would be deleted without acting):
  vkj share delete --project-id 5 --id 3 --dry-run

Delete with confirmation bypassed:
  vkj share delete --project-id 5 --id 3 --confirm`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
		}
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		if flagDryRun {
			raw, err := apiClient.Shares().Get(projectID, id)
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
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to delete this share", nil))
		}

		beforeRaw, err := apiClient.Shares().Get(projectID, id)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		_, err = apiClient.Shares().Delete(projectID, id)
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
				Operation:  "share.delete",
				ResourceID: id,
				Command:    strings.Join(os.Args, " "),
				Before:     before,
				After:      nil,
			})
		}
		return render(cmd, before, &output.Meta{Action: "deleted"})
	},
}
