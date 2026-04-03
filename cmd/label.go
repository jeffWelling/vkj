// Package cmd — label subcommands for vkj.
// Implements: vkj label {list,get,create,update,delete}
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

var labelCmd = &cobra.Command{
	Use:   "label",
	Short: "Manage labels",
	Long: `Labels are colored tags that can be attached to tasks for categorization.
They are global — a label created by a user can be applied to tasks across any project.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	labelCmd.GroupID = "core"
	rootCmd.AddCommand(labelCmd)
	labelCmd.AddCommand(labelListCmd)
	labelCmd.AddCommand(labelGetCmd)
	labelCmd.AddCommand(labelCreateCmd)
	labelCmd.AddCommand(labelUpdateCmd)
	labelCmd.AddCommand(labelDeleteCmd)
	labelCmd.AddCommand(labelEnsureCmd)

	// label list flags
	labelListCmd.Flags().Int("page", 1, "Page number (1-based)")
	labelListCmd.Flags().Int("per-page", 20, "Number of results per page")

	// label get flags
	labelGetCmd.Flags().Int64("id", 0, "Label ID (required)")

	// label create flags
	labelCreateCmd.Flags().String("title", "", "Label title (required)")
	labelCreateCmd.Flags().String("description", "", "Label description")
	labelCreateCmd.Flags().String("hex-color", "", "Label color in hex (e.g. #ff0000)")

	// label update flags
	labelUpdateCmd.Flags().Int64("id", 0, "Label ID (required)")
	labelUpdateCmd.Flags().String("title", "", "New title")
	labelUpdateCmd.Flags().String("description", "", "New description")
	labelUpdateCmd.Flags().String("hex-color", "", "New hex color")

	// label delete flags
	labelDeleteCmd.Flags().Int64("id", 0, "Label ID (required)")

	// label ensure flags
	labelEnsureCmd.Flags().String("title", "", "Label title (required, used as identity key)")
	labelEnsureCmd.Flags().String("description", "", "Label description")
	labelEnsureCmd.Flags().String("hex-color", "", "Label color in hex (e.g. #ff0000)")
}

// ---------------------------------------------------------------------------
// label list
// ---------------------------------------------------------------------------

var labelListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all labels",
	Long: `Retrieve all labels accessible to the authenticated user.

Examples:
  vkj label list
  vkj label list --page 2 --per-page 50`,
	RunE: func(cmd *cobra.Command, args []string) error {
		page, _ := cmd.Flags().GetInt("page")
		perPage, _ := cmd.Flags().GetInt("per-page")

		raw, pagination, err := apiClient.Labels().List(page, perPage)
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
// label get
// ---------------------------------------------------------------------------

var labelGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get a label by ID",
	Long: `Retrieve a single label by its numeric ID.

Examples:
  vkj label get --id 5
  vkj label get --id 5 --output table`,
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		raw, err := apiClient.Labels().Get(id)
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
// label create
// ---------------------------------------------------------------------------

var labelCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new label",
	Long: `Create a new label in Vikunja.

Create from flags:
  vkj label create --title "urgent" --hex-color "#e74c3c"

Create from JSON:
  vkj label create --json '{"title":"urgent","hex_color":"#e74c3c"}'

Read JSON from stdin:
  echo '{"title":"urgent"}' | vkj label create --json -`,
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
			if v, _ := cmd.Flags().GetString("hex-color"); v != "" {
				body["hex_color"] = v
			}
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_create"})
		}

		labelRaw, err := apiClient.Labels().Create(body)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(labelRaw)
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
				Operation:  "label.create",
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
// label update
// ---------------------------------------------------------------------------

var labelUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update an existing label",
	Long: `Modify one or more fields of an existing label.

Update via flags:
  vkj label update --id 5 --title "critical" --hex-color "#c0392b"

Update via JSON:
  vkj label update --id 5 --json '{"title":"critical","hex_color":"#c0392b"}'`,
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
			if cmd.Flags().Changed("hex-color") {
				v, _ := cmd.Flags().GetString("hex-color")
				body["hex_color"] = v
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
			if beforeRaw, beforeErr := apiClient.Labels().Get(id); beforeErr == nil {
				_ = json.Unmarshal(beforeRaw, &before)
			}
		}

		raw, err := apiClient.Labels().Update(id, body)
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
				Operation:  "label.update",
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
// label delete
// ---------------------------------------------------------------------------

var labelDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a label",
	Long: `Permanently remove a label by ID.

Dry run (shows what would be deleted without acting):
  vkj label delete --id 5 --dry-run

Delete with confirmation bypassed:
  vkj label delete --id 5 --confirm`,
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		if flagDryRun {
			raw, err := apiClient.Labels().Get(id)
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
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to delete this label", nil))
		}

		beforeRaw, err := apiClient.Labels().Get(id)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		_, err = apiClient.Labels().Delete(id)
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
				Operation:  "label.delete",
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
// label ensure
// ---------------------------------------------------------------------------

var labelEnsureCmd = &cobra.Command{
	Use:   "ensure",
	Short: "Idempotent create-or-update a label",
	Long: `Ensure a label exists with the desired state. Matches on --title.

If no matching label is found, one is created. If a match is found and the
desired fields differ, it is updated. If the match already has the desired
state, no action is taken.

Examples:
  # Ensure via flags
  vkj label ensure --title "urgent" --hex-color "#e74c3c"

  # Ensure via JSON
  vkj label ensure --json '{"title":"urgent","hex_color":"#e74c3c"}'`,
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
			if v, _ := cmd.Flags().GetString("hex-color"); v != "" {
				body["hex_color"] = v
			}
		}

		title, _ := body["title"].(string)
		if title == "" {
			return renderError(output.NewAPIError("validation_error", "title is required in body or via --title", nil))
		}

		opts := EnsureOpts{
			QueryFn: func() (json.RawMessage, error) {
				raw, _, err := apiClient.Labels().List(1, 50)
				return raw, err
			},
			CreateFn: func() (json.RawMessage, error) {
				return apiClient.Labels().Create(body)
			},
			UpdateFn: func(id int64) (json.RawMessage, error) {
				return apiClient.Labels().Update(id, body)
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
				Operation:  "label.ensure",
				ResourceID: resourceID,
				Command:    strings.Join(os.Args, " "),
				Before:     nil,
				After:      result.Data,
			})
		}

		return render(cmd, result.Data, &output.Meta{Action: result.Action})
	},
}
