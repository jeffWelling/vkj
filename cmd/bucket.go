// Package cmd — bucket subcommands for vkj.
// Implements: vkj bucket {list,create,update,delete,ensure}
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

var bucketCmd = &cobra.Command{
	Use:   "bucket",
	Short: "Manage kanban buckets",
	Long: `Buckets are columns in kanban views. Tasks are organized into buckets
which can have task limits (WIP limits).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	bucketCmd.GroupID = "core"
	rootCmd.AddCommand(bucketCmd)
	bucketCmd.AddCommand(bucketListCmd)
	bucketCmd.AddCommand(bucketCreateCmd)
	bucketCmd.AddCommand(bucketUpdateCmd)
	bucketCmd.AddCommand(bucketDeleteCmd)
	bucketCmd.AddCommand(bucketEnsureCmd)

	// bucket list flags
	bucketListCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	bucketListCmd.Flags().Int64("view-id", 0, "View ID (required)")
	bucketListCmd.Flags().Int("page", 1, "Page number (1-based)")
	bucketListCmd.Flags().Int("per-page", 20, "Number of results per page")

	// bucket create flags
	bucketCreateCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	bucketCreateCmd.Flags().Int64("view-id", 0, "View ID (required)")
	bucketCreateCmd.Flags().String("title", "", "Bucket title (required)")
	bucketCreateCmd.Flags().Int("limit", 0, "Task limit for this bucket (0 = unlimited)")

	// bucket update flags
	bucketUpdateCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	bucketUpdateCmd.Flags().Int64("view-id", 0, "View ID (required)")
	bucketUpdateCmd.Flags().Int64("id", 0, "Bucket ID (required)")
	bucketUpdateCmd.Flags().String("title", "", "New title")
	bucketUpdateCmd.Flags().Int("limit", 0, "New task limit (0 = unlimited)")

	// bucket delete flags
	bucketDeleteCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	bucketDeleteCmd.Flags().Int64("view-id", 0, "View ID (required)")
	bucketDeleteCmd.Flags().Int64("id", 0, "Bucket ID (required)")

	// bucket ensure flags
	bucketEnsureCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	bucketEnsureCmd.Flags().Int64("view-id", 0, "View ID (required, used as identity key)")
	bucketEnsureCmd.Flags().String("title", "", "Bucket title (required, used as identity key)")
	bucketEnsureCmd.Flags().Int("limit", 0, "Task limit for this bucket (0 = unlimited)")
}

// ---------------------------------------------------------------------------
// bucket list
// ---------------------------------------------------------------------------

var bucketListCmd = &cobra.Command{
	Use:   "list",
	Short: "List buckets in a project view",
	Long: `Retrieve all kanban buckets for a project view with optional pagination.

Examples:
  vkj bucket list --project-id 3 --view-id 7
  vkj bucket list --project-id 3 --view-id 7 --page 2 --per-page 50`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
		}
		viewID, _ := cmd.Flags().GetInt64("view-id")
		if viewID == 0 {
			return renderError(output.NewAPIError("validation_error", "--view-id is required and must be non-zero", nil))
		}
		page, _ := cmd.Flags().GetInt("page")
		perPage, _ := cmd.Flags().GetInt("per-page")

		raw, pagination, err := apiClient.Buckets().List(projectID, viewID, page, perPage)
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
// bucket create
// ---------------------------------------------------------------------------

var bucketCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new bucket",
	Long: `Create a new kanban bucket in a project view.

Create from flags:
  vkj bucket create --project-id 3 --view-id 7 --title "In Review" --limit 5

Create from JSON:
  vkj bucket create --project-id 3 --view-id 7 --json '{"title":"In Review","limit":5}'

Read JSON from stdin:
  echo '{"title":"In Review"}' | vkj bucket create --project-id 3 --view-id 7 --json -`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
		}
		viewID, _ := cmd.Flags().GetInt64("view-id")
		if viewID == 0 {
			return renderError(output.NewAPIError("validation_error", "--view-id is required and must be non-zero", nil))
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
			if limit, _ := cmd.Flags().GetInt("limit"); limit != 0 {
				body["limit"] = limit
			}
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_create"})
		}

		bucketRaw, err := apiClient.Buckets().Create(projectID, viewID, body)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(bucketRaw)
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
				Operation:  "bucket.create",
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
// bucket update
// ---------------------------------------------------------------------------

var bucketUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update an existing bucket",
	Long: `Modify one or more fields of an existing kanban bucket.

Update via flags:
  vkj bucket update --project-id 3 --view-id 7 --id 2 --title "In Review"

Update via JSON:
  vkj bucket update --project-id 3 --view-id 7 --id 2 --json '{"title":"In Review","limit":10}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
		}
		viewID, _ := cmd.Flags().GetInt64("view-id")
		if viewID == 0 {
			return renderError(output.NewAPIError("validation_error", "--view-id is required and must be non-zero", nil))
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
			if cmd.Flags().Changed("limit") {
				v, _ := cmd.Flags().GetInt("limit")
				body["limit"] = v
			}
		}

		if len(body) == 0 {
			return renderError(output.NewAPIError("validation_error", "no fields to update — provide at least one flag or --json", nil))
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_update"})
		}

		raw, err := apiClient.Buckets().Update(projectID, viewID, id, body)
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
				Operation:  "bucket.update",
				ResourceID: id,
				Command:    strings.Join(os.Args, " "),
				Before:     nil,
				After:      result,
			})
		}
		return render(cmd, result, &output.Meta{Action: "updated"})
	},
}

// ---------------------------------------------------------------------------
// bucket delete
// ---------------------------------------------------------------------------

var bucketDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a bucket",
	Long: `Permanently remove a kanban bucket by ID.

Dry run (shows what would be deleted without acting):
  vkj bucket delete --project-id 3 --view-id 7 --id 2 --dry-run

Delete with confirmation bypassed:
  vkj bucket delete --project-id 3 --view-id 7 --id 2 --confirm`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
		}
		viewID, _ := cmd.Flags().GetInt64("view-id")
		if viewID == 0 {
			return renderError(output.NewAPIError("validation_error", "--view-id is required and must be non-zero", nil))
		}
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		if flagDryRun {
			return render(cmd, map[string]interface{}{
				"project_id": projectID,
				"view_id":    viewID,
				"id":         id,
			}, &output.Meta{Action: "would_delete"})
		}

		if !flagConfirm {
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to delete this bucket", nil))
		}

		_, err := apiClient.Buckets().Delete(projectID, viewID, id)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		deleted := map[string]interface{}{
			"project_id": projectID,
			"view_id":    viewID,
			"id":         id,
		}
		if cfg.AuditLog && !flagSkipAuditLog {
			_ = audit.Record(audit.BasePath(), audit.Entry{
				Timestamp:  time.Now().UTC().Format(time.RFC3339),
				Operation:  "bucket.delete",
				ResourceID: id,
				Command:    strings.Join(os.Args, " "),
				Before:     deleted,
				After:      nil,
			})
		}
		return render(cmd, deleted, &output.Meta{Action: "deleted"})
	},
}

// ---------------------------------------------------------------------------
// bucket ensure
// ---------------------------------------------------------------------------

var bucketEnsureCmd = &cobra.Command{
	Use:   "ensure",
	Short: "Idempotent create-or-update a bucket",
	Long: `Ensure a kanban bucket exists with the desired state. Matches on --view-id + --title.

If no matching bucket is found, one is created. If a match is found and the
desired fields differ, it is updated. If the match already has the desired
state, no action is taken.

Examples:
  # Ensure via flags
  vkj bucket ensure --project-id 3 --view-id 7 --title "In Review" --limit 5

  # Ensure via JSON
  vkj bucket ensure --project-id 3 --view-id 7 --json '{"title":"In Review","limit":5}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
		}
		viewID, _ := cmd.Flags().GetInt64("view-id")
		if viewID == 0 {
			return renderError(output.NewAPIError("validation_error", "--view-id is required and must be non-zero", nil))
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
			if limit, _ := cmd.Flags().GetInt("limit"); limit != 0 {
				body["limit"] = limit
			}
		}

		title, _ := body["title"].(string)
		if title == "" {
			return renderError(output.NewAPIError("validation_error", "title is required in body or via --title", nil))
		}

		opts := EnsureOpts{
			QueryFn: func() (json.RawMessage, error) {
				raw, _, err := apiClient.Buckets().List(projectID, viewID, 1, 50)
				return raw, err
			},
			CreateFn: func() (json.RawMessage, error) {
				return apiClient.Buckets().Create(projectID, viewID, body)
			},
			UpdateFn: func(id int64) (json.RawMessage, error) {
				return apiClient.Buckets().Update(projectID, viewID, id, body)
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
				Operation:  "bucket.ensure",
				ResourceID: resourceID,
				Command:    strings.Join(os.Args, " "),
				Before:     nil,
				After:      result.Data,
			})
		}

		return render(cmd, result.Data, &output.Meta{Action: result.Action})
	},
}
