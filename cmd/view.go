// Package cmd — view subcommands for vkj.
// Implements: vkj view {list,get,create,update,delete}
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

var viewCmd = &cobra.Command{
	Use:   "view",
	Short: "Manage project views",
	Long: `Views control how tasks are displayed within a project. Vikunja supports
list, kanban, table, and gantt views, each with their own filter and sort settings.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	viewCmd.GroupID = "core"
	rootCmd.AddCommand(viewCmd)
	viewCmd.AddCommand(viewListCmd)
	viewCmd.AddCommand(viewGetCmd)
	viewCmd.AddCommand(viewCreateCmd)
	viewCmd.AddCommand(viewUpdateCmd)
	viewCmd.AddCommand(viewDeleteCmd)

	// view list flags
	viewListCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	viewListCmd.Flags().Int("page", 1, "Page number (1-based)")
	viewListCmd.Flags().Int("per-page", 20, "Number of results per page")

	// view get flags
	viewGetCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	viewGetCmd.Flags().Int64("id", 0, "View ID (required)")

	// view create flags
	viewCreateCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	viewCreateCmd.Flags().String("title", "", "View title (required)")
	viewCreateCmd.Flags().String("view-kind", "", "View kind: list, kanban, table, gantt")
	viewCreateCmd.Flags().String("filter", "", "Filter expression for the view")

	// view update flags
	viewUpdateCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	viewUpdateCmd.Flags().Int64("id", 0, "View ID (required)")
	viewUpdateCmd.Flags().String("title", "", "New title")
	viewUpdateCmd.Flags().String("view-kind", "", "New view kind: list, kanban, table, gantt")
	viewUpdateCmd.Flags().String("filter", "", "New filter expression")

	// view delete flags
	viewDeleteCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	viewDeleteCmd.Flags().Int64("id", 0, "View ID (required)")
}

// ---------------------------------------------------------------------------
// view list
// ---------------------------------------------------------------------------

var viewListCmd = &cobra.Command{
	Use:   "list",
	Short: "List views in a project",
	Long: `Retrieve all views for a project with optional pagination.

Examples:
  vkj view list --project-id 3
  vkj view list --project-id 3 --page 2 --per-page 50`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
		}
		page, _ := cmd.Flags().GetInt("page")
		perPage, _ := cmd.Flags().GetInt("per-page")

		raw, pagination, err := apiClient.Views().List(projectID, page, perPage)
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
// view get
// ---------------------------------------------------------------------------

var viewGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get a view by ID",
	Long: `Retrieve a single project view by its numeric ID.

Examples:
  vkj view get --project-id 3 --id 7
  vkj view get --project-id 3 --id 7 --output table`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
		}
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		raw, err := apiClient.Views().Get(projectID, id)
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
// view create
// ---------------------------------------------------------------------------

var viewCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new view",
	Long: `Create a new view in a Vikunja project.

Create from flags:
  vkj view create --project-id 3 --title "Sprint Board" --view-kind kanban

Create from JSON:
  vkj view create --project-id 3 --json '{"title":"Sprint Board","view_kind":"kanban"}'

Read JSON from stdin:
  echo '{"title":"Sprint Board","view_kind":"kanban"}' | vkj view create --project-id 3 --json -`,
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
			title, _ := cmd.Flags().GetString("title")
			if title == "" {
				return renderError(output.NewAPIError("validation_error", "--title is required", nil))
			}
			body = map[string]interface{}{"title": title}
			if v, _ := cmd.Flags().GetString("view-kind"); v != "" {
				body["view_kind"] = v
			}
			if v, _ := cmd.Flags().GetString("filter"); v != "" {
				body["filter"] = v
			}
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_create"})
		}

		viewRaw, err := apiClient.Views().Create(projectID, body)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(viewRaw)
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
				Operation:  "view.create",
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
// view update
// ---------------------------------------------------------------------------

var viewUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update an existing view",
	Long: `Modify one or more fields of an existing project view.

Update via flags:
  vkj view update --project-id 3 --id 7 --title "Revised Board"

Update via JSON:
  vkj view update --project-id 3 --id 7 --json '{"title":"Revised Board","view_kind":"list"}'`,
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
			if cmd.Flags().Changed("title") {
				v, _ := cmd.Flags().GetString("title")
				body["title"] = v
			}
			if cmd.Flags().Changed("view-kind") {
				v, _ := cmd.Flags().GetString("view-kind")
				body["view_kind"] = v
			}
			if cmd.Flags().Changed("filter") {
				v, _ := cmd.Flags().GetString("filter")
				body["filter"] = v
			}
		}

		if len(body) == 0 {
			return renderError(output.NewAPIError("validation_error", "no fields to update — provide at least one flag or --json", nil))
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_update"})
		}

		// Capture before-state for audit log (best-effort).
		var before interface{}
		if cfg.AuditLog && !flagSkipAuditLog {
			if beforeRaw, beforeErr := apiClient.Views().Get(projectID, id); beforeErr == nil {
				_ = json.Unmarshal(beforeRaw, &before)
			}
		}

		raw, err := apiClient.Views().Update(projectID, id, body)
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
				Operation:  "view.update",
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
// view delete
// ---------------------------------------------------------------------------

var viewDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a view",
	Long: `Permanently remove a project view by ID.

Dry run (shows what would be deleted without acting):
  vkj view delete --project-id 3 --id 7 --dry-run

Delete with confirmation bypassed:
  vkj view delete --project-id 3 --id 7 --confirm`,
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
			raw, err := apiClient.Views().Get(projectID, id)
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
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to delete this view", nil))
		}

		beforeRaw, err := apiClient.Views().Get(projectID, id)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		_, err = apiClient.Views().Delete(projectID, id)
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
				Operation:  "view.delete",
				ResourceID: id,
				Command:    strings.Join(os.Args, " "),
				Before:     before,
				After:      nil,
			})
		}
		return render(cmd, before, &output.Meta{Action: "deleted"})
	},
}
