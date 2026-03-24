// Package cmd — filter subcommands for vkj.
// Implements: vkj filter {list,get,create,update,delete}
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

var filterCmd = &cobra.Command{
	Use:   "filter",
	Short: "Manage saved filters",
	Long:  "Create, read, update, and delete saved filters in Vikunja.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(filterCmd)
	filterCmd.AddCommand(filterListCmd)
	filterCmd.AddCommand(filterGetCmd)
	filterCmd.AddCommand(filterCreateCmd)
	filterCmd.AddCommand(filterUpdateCmd)
	filterCmd.AddCommand(filterDeleteCmd)

	// filter list flags
	filterListCmd.Flags().Int("page", 1, "Page number (1-based)")
	filterListCmd.Flags().Int("per-page", 20, "Number of results per page")

	// filter get flags
	filterGetCmd.Flags().Int64("id", 0, "Filter ID (required)")

	// filter create flags
	filterCreateCmd.Flags().String("title", "", "Filter title")
	filterCreateCmd.Flags().String("description", "", "Filter description")
	filterCreateCmd.Flags().String("filters", "", "Filter expression (JSON)")

	// filter update flags
	filterUpdateCmd.Flags().Int64("id", 0, "Filter ID (required)")
	filterUpdateCmd.Flags().String("title", "", "New title")
	filterUpdateCmd.Flags().String("description", "", "New description")
	filterUpdateCmd.Flags().String("filters", "", "New filter expression (JSON)")

	// filter delete flags
	filterDeleteCmd.Flags().Int64("id", 0, "Filter ID (required)")
}

// ---------------------------------------------------------------------------
// filter list
// ---------------------------------------------------------------------------

var filterListCmd = &cobra.Command{
	Use:   "list",
	Short: "List saved filters",
	Long: `Retrieve all saved filters accessible to the authenticated user.

Examples:
  vkj filter list
  vkj filter list --page 2 --per-page 50`,
	RunE: func(cmd *cobra.Command, args []string) error {
		page, _ := cmd.Flags().GetInt("page")
		perPage, _ := cmd.Flags().GetInt("per-page")

		raw, pagination, err := apiClient.Filters().List(page, perPage)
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
// filter get
// ---------------------------------------------------------------------------

var filterGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get a saved filter by ID",
	Long: `Retrieve a single saved filter by its numeric ID.

Examples:
  vkj filter get --id 3
  vkj filter get --id 3 --output table`,
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		raw, err := apiClient.Filters().Get(id)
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
// filter create
// ---------------------------------------------------------------------------

var filterCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new saved filter",
	Long: `Create a new saved filter in Vikunja.

Create from flags:
  vkj filter create --title "Open Tasks" --filters '{"field":"done","comparator":"equals","value":"false"}'

Create from JSON:
  vkj filter create --json '{"title":"Open Tasks","filters":{"field":"done","comparator":"equals","value":"false"}}'

Read JSON from stdin:
  echo '{"title":"Open Tasks"}' | vkj filter create --json -`,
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
			if v, _ := cmd.Flags().GetString("filters"); v != "" {
				body["filters"] = v
			}
		}

		if flagDryRun {
			return renderError(output.NewAPIError("not_implemented", "dry-run is not yet implemented for create", nil))
		}

		filterRaw, err := apiClient.Filters().Create(body)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(filterRaw)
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
				Operation:  "filter.create",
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
// filter update
// ---------------------------------------------------------------------------

var filterUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update an existing saved filter",
	Long: `Modify one or more fields of an existing saved filter.

Update via flags:
  vkj filter update --id 3 --title "All Open Tasks"

Update via JSON:
  vkj filter update --id 3 --json '{"title":"All Open Tasks","filters":{"field":"done","comparator":"equals","value":"false"}}'`,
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
			if cmd.Flags().Changed("filters") {
				v, _ := cmd.Flags().GetString("filters")
				body["filters"] = v
			}
		}

		if len(body) == 0 {
			return renderError(output.NewAPIError("validation_error", "no fields to update — provide at least one flag or --json", nil))
		}

		// Capture before-state for audit log (best-effort).
		var before interface{}
		if cfg.AuditLog && !flagSkipAuditLog {
			if beforeRaw, beforeErr := apiClient.Filters().Get(id); beforeErr == nil {
				_ = json.Unmarshal(beforeRaw, &before)
			}
		}

		raw, err := apiClient.Filters().Update(id, body)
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
				Operation:  "filter.update",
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
// filter delete
// ---------------------------------------------------------------------------

var filterDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a saved filter",
	Long: `Permanently remove a saved filter by ID.

Dry run (shows what would be deleted without acting):
  vkj filter delete --id 3 --dry-run

Delete with confirmation bypassed:
  vkj filter delete --id 3 --confirm`,
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		if flagDryRun {
			raw, err := apiClient.Filters().Get(id)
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
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to delete this filter", nil))
		}

		beforeRaw, err := apiClient.Filters().Get(id)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		_, err = apiClient.Filters().Delete(id)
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
				Operation:  "filter.delete",
				ResourceID: id,
				Command:    strings.Join(os.Args, " "),
				Before:     before,
				After:      nil,
			})
		}
		return render(cmd, before, &output.Meta{Action: "deleted"})
	},
}
