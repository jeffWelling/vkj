// Package cmd — webhook subcommands for vkj.
// Implements: vkj webhook {list,create,update,delete,ensure}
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

var webhookCmd = &cobra.Command{
	Use:   "webhook",
	Short: "Manage project webhooks",
	Long: `Webhooks send HTTP notifications to external URLs when events occur
in a project (task created, updated, etc.).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	webhookCmd.GroupID = "collab"
	rootCmd.AddCommand(webhookCmd)
	webhookCmd.AddCommand(webhookListCmd)
	webhookCmd.AddCommand(webhookCreateCmd)
	webhookCmd.AddCommand(webhookUpdateCmd)
	webhookCmd.AddCommand(webhookDeleteCmd)
	webhookCmd.AddCommand(webhookEnsureCmd)

	// webhook list flags
	webhookListCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	webhookListCmd.Flags().Int("page", 1, "Page number (1-based)")
	webhookListCmd.Flags().Int("per-page", 20, "Number of results per page")

	// webhook create flags
	webhookCreateCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	webhookCreateCmd.Flags().String("target-url", "", "Webhook target URL (required)")
	webhookCreateCmd.Flags().String("events", "", "Comma-separated list of events (e.g. task.created,task.updated)")
	webhookCreateCmd.Flags().String("secret", "", "Webhook secret for payload signing")

	// webhook update flags
	webhookUpdateCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	webhookUpdateCmd.Flags().Int64("id", 0, "Webhook ID (required)")
	webhookUpdateCmd.Flags().String("target-url", "", "New target URL")
	webhookUpdateCmd.Flags().String("events", "", "New comma-separated list of events")
	webhookUpdateCmd.Flags().String("secret", "", "New webhook secret")

	// webhook delete flags
	webhookDeleteCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	webhookDeleteCmd.Flags().Int64("id", 0, "Webhook ID (required)")

	// webhook ensure flags
	webhookEnsureCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	webhookEnsureCmd.Flags().String("target-url", "", "Webhook target URL (required, used as identity key)")
	webhookEnsureCmd.Flags().String("events", "", "Comma-separated list of events (e.g. task.created,task.updated)")
	webhookEnsureCmd.Flags().String("secret", "", "Webhook secret for payload signing")
}

// ---------------------------------------------------------------------------
// webhook list
// ---------------------------------------------------------------------------

var webhookListCmd = &cobra.Command{
	Use:   "list",
	Short: "List webhooks for a project",
	Long: `Retrieve all webhooks configured for a project.

Examples:
  vkj webhook list --project-id 3
  vkj webhook list --project-id 3 --page 2 --per-page 50`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
		}
		page, _ := cmd.Flags().GetInt("page")
		perPage, _ := cmd.Flags().GetInt("per-page")

		raw, pagination, err := apiClient.Webhooks().List(projectID, page, perPage)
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
// webhook create
// ---------------------------------------------------------------------------

var webhookCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new webhook for a project",
	Long: `Create a new webhook for a Vikunja project.

Create from flags:
  vkj webhook create --project-id 3 --target-url "https://example.com/hook" --events "task.created,task.updated"

Create from JSON:
  vkj webhook create --project-id 3 --json '{"target_url":"https://example.com/hook","events":["task.created"]}'

Read JSON from stdin:
  echo '{"target_url":"https://example.com/hook"}' | vkj webhook create --project-id 3 --json -`,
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
			targetURL, _ := cmd.Flags().GetString("target-url")
			if targetURL == "" {
				return renderError(output.NewAPIError("validation_error", "--target-url is required", nil))
			}
			body = map[string]interface{}{"target_url": targetURL}
			if v, _ := cmd.Flags().GetString("events"); v != "" {
				parts := strings.Split(v, ",")
				events := make([]string, 0, len(parts))
				for _, p := range parts {
					p = strings.TrimSpace(p)
					if p != "" {
						events = append(events, p)
					}
				}
				body["events"] = events
			}
			if v, _ := cmd.Flags().GetString("secret"); v != "" {
				body["secret"] = v
			}
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_create"})
		}

		webhookRaw, err := apiClient.Webhooks().Create(projectID, body)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(webhookRaw)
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
				Operation:  "webhook.create",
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
// webhook update
// ---------------------------------------------------------------------------

var webhookUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update an existing webhook",
	Long: `Modify one or more fields of an existing webhook.

Update via flags:
  vkj webhook update --project-id 3 --id 10 --target-url "https://new.example.com/hook"

Update via JSON:
  vkj webhook update --project-id 3 --id 10 --json '{"target_url":"https://new.example.com/hook"}'`,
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
			if cmd.Flags().Changed("target-url") {
				v, _ := cmd.Flags().GetString("target-url")
				body["target_url"] = v
			}
			if cmd.Flags().Changed("events") {
				v, _ := cmd.Flags().GetString("events")
				parts := strings.Split(v, ",")
				events := make([]string, 0, len(parts))
				for _, p := range parts {
					p = strings.TrimSpace(p)
					if p != "" {
						events = append(events, p)
					}
				}
				body["events"] = events
			}
			if cmd.Flags().Changed("secret") {
				v, _ := cmd.Flags().GetString("secret")
				body["secret"] = v
			}
		}

		if len(body) == 0 {
			return renderError(output.NewAPIError("validation_error", "no fields to update — provide at least one flag or --json", nil))
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_update"})
		}

		raw, err := apiClient.Webhooks().Update(projectID, id, body)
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
				Operation:  "webhook.update",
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
// webhook delete
// ---------------------------------------------------------------------------

var webhookDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a webhook",
	Long: `Permanently remove a webhook from a project.

Dry run (shows what would be deleted without acting):
  vkj webhook delete --project-id 3 --id 10 --dry-run

Delete with confirmation bypassed:
  vkj webhook delete --project-id 3 --id 10 --confirm`,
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
			return render(cmd, map[string]interface{}{"project_id": projectID, "webhook_id": id}, &output.Meta{Action: "would_delete"})
		}

		if !flagConfirm {
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to delete this webhook", nil))
		}

		_, err := apiClient.Webhooks().Delete(projectID, id)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		if cfg.AuditLog && !flagSkipAuditLog {
			_ = audit.Record(audit.BasePath(), audit.Entry{
				Timestamp:  time.Now().UTC().Format(time.RFC3339),
				Operation:  "webhook.delete",
				ResourceID: id,
				Command:    strings.Join(os.Args, " "),
				Before:     map[string]interface{}{"project_id": projectID, "webhook_id": id},
				After:      nil,
			})
		}
		return render(cmd, map[string]interface{}{"project_id": projectID, "webhook_id": id}, &output.Meta{Action: "deleted"})
	},
}

// ---------------------------------------------------------------------------
// webhook ensure
// ---------------------------------------------------------------------------

var webhookEnsureCmd = &cobra.Command{
	Use:   "ensure",
	Short: "Idempotent create-or-update a webhook",
	Long: `Ensure a webhook exists with the desired state. Matches on --project-id + --target-url.

If no matching webhook is found, one is created. If a match is found and the
desired fields differ, it is updated. If the match already has the desired
state, no action is taken.

Examples:
  # Ensure via flags
  vkj webhook ensure --project-id 3 --target-url "https://example.com/hook" --events "task.created"

  # Ensure via JSON
  vkj webhook ensure --project-id 3 --json '{"target_url":"https://example.com/hook","events":["task.created"]}'`,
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
			targetURL, _ := cmd.Flags().GetString("target-url")
			if targetURL == "" {
				return renderError(output.NewAPIError("validation_error", "--target-url is required", nil))
			}
			body = map[string]interface{}{"target_url": targetURL}
			if v, _ := cmd.Flags().GetString("events"); v != "" {
				parts := strings.Split(v, ",")
				events := make([]string, 0, len(parts))
				for _, p := range parts {
					p = strings.TrimSpace(p)
					if p != "" {
						events = append(events, p)
					}
				}
				body["events"] = events
			}
			if v, _ := cmd.Flags().GetString("secret"); v != "" {
				body["secret"] = v
			}
		}

		targetURL, _ := body["target_url"].(string)
		if targetURL == "" {
			return renderError(output.NewAPIError("validation_error", "target_url is required in body or via --target-url", nil))
		}

		opts := EnsureOpts{
			QueryFn: func() (json.RawMessage, error) {
				raw, _, err := apiClient.Webhooks().List(projectID, 1, 50)
				return raw, err
			},
			CreateFn: func() (json.RawMessage, error) {
				return apiClient.Webhooks().Create(projectID, body)
			},
			UpdateFn: func(id int64) (json.RawMessage, error) {
				return apiClient.Webhooks().Update(projectID, id, body)
			},
			MatchFn: func(raw json.RawMessage) []map[string]interface{} {
				// List is already scoped to the project, so match on target_url only.
				var items []map[string]interface{}
				if err := json.Unmarshal(raw, &items); err != nil {
					return nil
				}
				var matches []map[string]interface{}
				for _, item := range items {
					if u, ok := item["target_url"].(string); ok && u == targetURL {
						matches = append(matches, item)
					}
				}
				return matches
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
				Operation:  "webhook.ensure",
				ResourceID: resourceID,
				Command:    strings.Join(os.Args, " "),
				Before:     nil,
				After:      result.Data,
			})
		}

		return render(cmd, result.Data, &output.Meta{Action: result.Action})
	},
}
