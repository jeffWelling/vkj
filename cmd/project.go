// Package cmd — project subcommands for vkj.
// Implements: vkj project {list,get,create,update,delete,duplicate}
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

var projectCmd = &cobra.Command{
	Use:   "project",
	Short: "Manage projects",
	Long: `Projects are containers for tasks in Vikunja. They support multiple views
(list, kanban, table, gantt), team/user sharing, and webhooks.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	projectCmd.GroupID = "core"
	rootCmd.AddCommand(projectCmd)
	projectCmd.AddCommand(projectListCmd)
	projectCmd.AddCommand(projectGetCmd)
	projectCmd.AddCommand(projectCreateCmd)
	projectCmd.AddCommand(projectUpdateCmd)
	projectCmd.AddCommand(projectDeleteCmd)
	projectCmd.AddCommand(projectDuplicateCmd)
	projectCmd.AddCommand(projectEnsureCmd)

	// project list flags
	projectListCmd.Flags().Int("page", 1, "Page number (1-based)")
	projectListCmd.Flags().Int("per-page", 20, "Number of results per page")

	// project get flags
	projectGetCmd.Flags().Int64("id", 0, "Project ID (required)")

	// project create flags
	projectCreateCmd.Flags().String("title", "", "Project title (required)")
	projectCreateCmd.Flags().String("description", "", "Project description")
	projectCreateCmd.Flags().String("identifier", "", "Short project identifier (e.g. PROJ)")
	projectCreateCmd.Flags().String("hex-color", "", "Project color in hex (e.g. #ff0000)")
	projectCreateCmd.Flags().Int64("parent-project-id", 0, "ID of the parent project")
	projectCreateCmd.Flags().Bool("is-archived", false, "Mark project as archived")

	// project update flags
	projectUpdateCmd.Flags().Int64("id", 0, "Project ID (required)")
	projectUpdateCmd.Flags().String("title", "", "New title")
	projectUpdateCmd.Flags().String("description", "", "New description")
	projectUpdateCmd.Flags().String("identifier", "", "New short identifier")
	projectUpdateCmd.Flags().String("hex-color", "", "New hex color")
	projectUpdateCmd.Flags().Int64("parent-project-id", 0, "New parent project ID")
	projectUpdateCmd.Flags().Bool("is-archived", false, "Set archived status")

	// project delete flags
	projectDeleteCmd.Flags().Int64("id", 0, "Project ID (required)")

	// project duplicate flags
	projectDuplicateCmd.Flags().Int64("id", 0, "Project ID to duplicate (required)")

	// project ensure flags
	projectEnsureCmd.Flags().String("title", "", "Project title (required, used as identity key)")
	projectEnsureCmd.Flags().String("description", "", "Project description")
	projectEnsureCmd.Flags().String("identifier", "", "Short project identifier (e.g. PROJ)")
	projectEnsureCmd.Flags().String("hex-color", "", "Project color in hex (e.g. #ff0000)")
	projectEnsureCmd.Flags().Int64("parent-project-id", 0, "ID of the parent project")
	projectEnsureCmd.Flags().Bool("is-archived", false, "Mark project as archived")
}

// ---------------------------------------------------------------------------
// project list
// ---------------------------------------------------------------------------

var projectListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all projects",
	Long: `Retrieve all projects accessible to the authenticated user.

Examples:
  vkj project list
  vkj project list --page 2 --per-page 50`,
	RunE: func(cmd *cobra.Command, args []string) error {
		page, _ := cmd.Flags().GetInt("page")
		perPage, _ := cmd.Flags().GetInt("per-page")

		raw, pagination, err := apiClient.Projects().List(page, perPage)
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
// project get
// ---------------------------------------------------------------------------

var projectGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get a project by ID",
	Long: `Retrieve a single project by its numeric ID.

Examples:
  vkj project get --id 3
  vkj project get --id 3 --output table`,
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		raw, err := apiClient.Projects().Get(id)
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
// project create
// ---------------------------------------------------------------------------

var projectCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new project",
	Long: `Create a new project in Vikunja.

Create from flags:
  vkj project create --title "Q1 Planning" --hex-color "#3498db"

Create from JSON:
  vkj project create --json '{"title":"Q1 Planning","hex_color":"#3498db"}'

Read JSON from stdin:
  echo '{"title":"Q1 Planning"}' | vkj project create --json -

See also:
  vkj project ensure      Create-or-update with idempotent matching
  vkj project duplicate   Copy an existing project with its tasks`,
	RunE: func(cmd *cobra.Command, args []string) error {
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
			if v, _ := cmd.Flags().GetString("description"); v != "" {
				body["description"] = v
			}
			if v, _ := cmd.Flags().GetString("identifier"); v != "" {
				body["identifier"] = v
			}
			if v, _ := cmd.Flags().GetString("hex-color"); v != "" {
				body["hex_color"] = v
			}
			if v, _ := cmd.Flags().GetInt64("parent-project-id"); v != 0 {
				body["parent_project_id"] = v
			}
			if cmd.Flags().Changed("is-archived") {
				v, _ := cmd.Flags().GetBool("is-archived")
				body["is_archived"] = v
			}
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_create"})
		}

		projectRaw, err := apiClient.Projects().Create(body)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(projectRaw)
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
				Operation:  "project.create",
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
// project update
// ---------------------------------------------------------------------------

var projectUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update an existing project",
	Long: `Modify one or more fields of an existing project.

Update via flags:
  vkj project update --id 3 --title "Revised Title" --hex-color "#e74c3c"

Update via JSON:
  vkj project update --id 3 --json '{"title":"Revised Title","is_archived":true}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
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
			if cmd.Flags().Changed("description") {
				v, _ := cmd.Flags().GetString("description")
				body["description"] = v
			}
			if cmd.Flags().Changed("identifier") {
				v, _ := cmd.Flags().GetString("identifier")
				body["identifier"] = v
			}
			if cmd.Flags().Changed("hex-color") {
				v, _ := cmd.Flags().GetString("hex-color")
				body["hex_color"] = v
			}
			if cmd.Flags().Changed("parent-project-id") {
				v, _ := cmd.Flags().GetInt64("parent-project-id")
				body["parent_project_id"] = v
			}
			if cmd.Flags().Changed("is-archived") {
				v, _ := cmd.Flags().GetBool("is-archived")
				body["is_archived"] = v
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
			if beforeRaw, beforeErr := apiClient.Projects().Get(id); beforeErr == nil {
				_ = json.Unmarshal(beforeRaw, &before)
			}
		}

		raw, err := apiClient.Projects().Update(id, body)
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
				Operation:  "project.update",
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
// project delete
// ---------------------------------------------------------------------------

var projectDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Move a project to trash",
	Long: `Move a project to Vikunja's trash by ID. Use project trash restore to undo,
or project trash permanent to delete it irreversibly.

Dry run (shows what would be deleted without acting):
  vkj project delete --id 3 --dry-run

Delete with confirmation bypassed:
  vkj project delete --id 3 --confirm`,
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		if flagDryRun {
			raw, err := apiClient.Projects().Get(id)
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
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to delete this project", nil))
		}

		beforeRaw, err := apiClient.Projects().Get(id)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		_, err = apiClient.Projects().Delete(id)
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
				Operation:  "project.delete",
				ResourceID: id,
				Command:    strings.Join(os.Args, " "),
				Before:     before,
				After:      nil,
			})
		}
		return render(cmd, before, &output.Meta{Action: "deleted"})
	},
}

// ---------------------------------------------------------------------------
// project duplicate
// ---------------------------------------------------------------------------

var projectDuplicateCmd = &cobra.Command{
	Use:   "duplicate",
	Short: "Duplicate a project",
	Long: `Create a full copy of an existing project including its tasks.

Examples:
  vkj project duplicate --id 3`,
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		raw, err := apiClient.Projects().Duplicate(id)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		result, convErr := responseToMap(raw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}

		return render(cmd, result, &output.Meta{Action: "duplicated"})
	},
}

// ---------------------------------------------------------------------------
// project ensure
// ---------------------------------------------------------------------------

var projectEnsureCmd = &cobra.Command{
	Use:   "ensure",
	Short: "Idempotent create-or-update a project",
	Long: `Ensure a project exists with the desired state. Matches on --title.

If no matching project is found, one is created. If a match is found and the
desired fields differ, it is updated. If the match already has the desired
state, no action is taken.

Examples:
  # Ensure via flags
  vkj project ensure --title "Q1 Planning" --hex-color "#3498db"

  # Ensure via JSON
  vkj project ensure --json '{"title":"Q1 Planning","hex_color":"#3498db"}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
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
			if v, _ := cmd.Flags().GetString("description"); v != "" {
				body["description"] = v
			}
			if v, _ := cmd.Flags().GetString("identifier"); v != "" {
				body["identifier"] = v
			}
			if v, _ := cmd.Flags().GetString("hex-color"); v != "" {
				body["hex_color"] = v
			}
			if v, _ := cmd.Flags().GetInt64("parent-project-id"); v != 0 {
				body["parent_project_id"] = v
			}
			if cmd.Flags().Changed("is-archived") {
				v, _ := cmd.Flags().GetBool("is-archived")
				body["is_archived"] = v
			}
		}

		title, _ := body["title"].(string)
		if title == "" {
			return renderError(output.NewAPIError("validation_error", "title is required in body or via --title", nil))
		}

		opts := EnsureOpts{
			QueryFn: func() (json.RawMessage, error) {
				raw, _, err := apiClient.Projects().List(1, 50)
				return raw, err
			},
			CreateFn: func() (json.RawMessage, error) {
				return apiClient.Projects().Create(body)
			},
			UpdateFn: func(id int64) (json.RawMessage, error) {
				return apiClient.Projects().Update(id, body)
			},
			MatchFn: func(raw json.RawMessage) []map[string]interface{} {
				return matchByTitle(raw, title)
			},
			Body: body,
		}

		result, err := runEnsure(opts)
		if err != nil {
			if apiErr, ok := err.(*output.APIError); ok {
				return renderError(apiErr)
			}
			return renderError(output.NewAPIError("ensure_error", err.Error(), nil))
		}

		if cfg.AuditLog && !flagSkipAuditLog {
			var resourceID interface{}
			if m, ok := result.Data.(map[string]interface{}); ok {
				resourceID = m["id"]
			}
			_ = audit.Record(audit.BasePath(), audit.Entry{
				Timestamp:  time.Now().UTC().Format(time.RFC3339),
				Operation:  "project.ensure",
				ResourceID: resourceID,
				Command:    strings.Join(os.Args, " "),
				Before:     nil,
				After:      result.Data,
			})
		}

		return render(cmd, result.Data, &output.Meta{Action: result.Action})
	},
}
