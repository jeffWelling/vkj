// Package cmd — task subcommands for vkj.
// Implements: vkj task {list,get,create,update,delete}
package cmd

import (
	"encoding/json"
	"os"
	"strings"
	"time"

	"github.com/jeffWelling/vkj/audit"
	"github.com/jeffWelling/vkj/client"
	"github.com/jeffWelling/vkj/output"
	"github.com/spf13/cobra"
)

// ---------------------------------------------------------------------------
// Parent command
// ---------------------------------------------------------------------------

var taskCmd = &cobra.Command{
	Use:   "task",
	Short: "Manage tasks",
	Long: `Tasks are the primary work items in Vikunja, belonging to projects.
They support priorities (0-5), due dates, assignees, labels, relations,
comments, and attachments.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	taskCmd.GroupID = "core"
	rootCmd.AddCommand(taskCmd)
	taskCmd.AddCommand(taskListCmd)
	taskCmd.AddCommand(taskGetCmd)
	taskCmd.AddCommand(taskCreateCmd)
	taskCmd.AddCommand(taskUpdateCmd)
	taskCmd.AddCommand(taskDeleteCmd)
	taskCmd.AddCommand(taskEnsureCmd)

	// task list flags
	taskListCmd.Flags().Int64("project-id", 0, "Filter tasks by project ID")
	taskListCmd.Flags().Int64("view-id", 0, "Filter tasks by view ID (requires --project-id)")
	taskListCmd.Flags().String("filter", "", "Filter expression (Vikunja filter syntax)")
	taskListCmd.Flags().String("sort-by", "id", "Field to sort by")
	taskListCmd.Flags().String("order", "asc", "Sort order: asc or desc")
	taskListCmd.Flags().Int("page", 1, "Page number (1-based)")
	taskListCmd.Flags().Int("per-page", 20, "Number of results per page")

	// task get flags
	taskGetCmd.Flags().Int64("id", 0, "Task ID (required)")

	// task create flags
	taskCreateCmd.Flags().Int64("project-id", 0, "Project to create the task in (required)")
	taskCreateCmd.Flags().String("title", "", "Task title (required)")
	taskCreateCmd.Flags().String("description", "", "Task description")
	taskCreateCmd.Flags().Int("priority", 0, "Task priority (0–5)")
	taskCreateCmd.Flags().String("due-date", "", "Due date in RFC3339 format")

	// task update flags
	taskUpdateCmd.Flags().Int64("id", 0, "Task ID (required)")
	taskUpdateCmd.Flags().String("title", "", "New title")
	taskUpdateCmd.Flags().String("description", "", "New description")
	taskUpdateCmd.Flags().Int("priority", 0, "New priority (0–5)")
	taskUpdateCmd.Flags().Bool("done", false, "Mark task as done")
	taskUpdateCmd.Flags().String("due-date", "", "New due date in RFC3339 format")

	// task delete flags
	taskDeleteCmd.Flags().Int64("id", 0, "Task ID (required)")

	// task ensure flags
	taskEnsureCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	taskEnsureCmd.Flags().String("title", "", "Task title (required, used as identity key)")
	taskEnsureCmd.Flags().String("description", "", "Task description")
	taskEnsureCmd.Flags().Int("priority", 0, "Task priority (0–5)")
	taskEnsureCmd.Flags().String("due-date", "", "Due date in RFC3339 format")
}

// ---------------------------------------------------------------------------
// task list
// ---------------------------------------------------------------------------

var taskListCmd = &cobra.Command{
	Use:   "list",
	Short: "List tasks",
	Long: `List tasks with optional filtering, sorting, and pagination.

Examples:
  # List all tasks (global)
  vkj task list

  # List tasks in a specific project view
  vkj task list --project-id 3 --view-id 1

  # Filter and sort
  vkj task list --filter "done = false" --sort-by due_date --order asc --per-page 50

  # Page through results
  vkj task list --page 2 --per-page 10`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		viewID, _ := cmd.Flags().GetInt64("view-id")
		filter, _ := cmd.Flags().GetString("filter")
		sortBy, _ := cmd.Flags().GetString("sort-by")
		order, _ := cmd.Flags().GetString("order")
		page, _ := cmd.Flags().GetInt("page")
		perPage, _ := cmd.Flags().GetInt("per-page")

		opts := client.TaskListOptions{
			Page:    page,
			PerPage: perPage,
			Filter:  filter,
			SortBy:  sortBy,
			OrderBy: order,
		}

		var (
			raw        json.RawMessage
			pagination *client.PaginationInfo
			err        error
		)

		if projectID != 0 && viewID != 0 {
			raw, pagination, err = apiClient.Tasks().ListByProject(projectID, viewID, opts)
		} else {
			raw, pagination, err = apiClient.Tasks().List(opts)
		}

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
// task get
// ---------------------------------------------------------------------------

var taskGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get a task by ID",
	Long: `Retrieve a single task by its numeric ID.

Examples:
  vkj task get --id 42
  vkj task get --id 42 --output table`,
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		raw, err := apiClient.Tasks().Get(id)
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
// task create
// ---------------------------------------------------------------------------

var taskCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new task",
	Long: `Create a new task in a Vikunja project.

Single task from flags:
  vkj task create --project-id 3 --title "Write tests" --priority 2

Single task from JSON:
  vkj task create --json '{"title":"Write tests","project_id":3}'

Bulk create from JSON array:
  vkj task create --json '[{"title":"Task A","project_id":3},{"title":"Task B","project_id":3}]'

Read JSON from stdin:
  echo '{"title":"Stdin task","project_id":3}' | vkj task create --json -

See also:
  vkj task ensure    Create-or-update with idempotent matching
  vkj task update    Modify an existing task`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")

		if flagJSON != "" {
			raw, err := readJSONInput(flagJSON)
			if err != nil {
				return renderError(output.NewAPIError("validation_error", err.Error(), nil))
			}

			// Detect array vs object.
			var arr []json.RawMessage
			if json.Unmarshal(raw, &arr) == nil {
				// Bulk create: loop through the array.
				var results []interface{}
				for _, item := range arr {
					body, convErr := jsonToMap(item)
					if convErr != nil {
						return renderError(output.NewAPIError("validation_error", convErr.Error(), nil))
					}

					// Extract project_id from item if present.
					pid := projectID
					if v, ok := body["project_id"]; ok {
						switch n := v.(type) {
						case float64:
							pid = int64(n)
						}
					}
					if pid == 0 {
						return renderError(output.NewAPIError("validation_error", "project_id is required for each task in a bulk create", nil))
					}

					if flagDryRun {
						return render(cmd, body, &output.Meta{Action: "would_create"})
					}

					taskRaw, createErr := apiClient.Tasks().Create(pid, body)
					if createErr != nil {
						return renderError(createErr.(*output.APIError))
					}
					result, convErr2 := responseToMap(taskRaw)
					if convErr2 != nil {
						return renderError(output.NewAPIError("parse_error", convErr2.Error(), nil))
					}
					if cfg.AuditLog && !flagSkipAuditLog {
						var resourceID interface{}
						if m, ok := result.(map[string]interface{}); ok {
							resourceID = m["id"]
						}
						_ = audit.Record(audit.BasePath(), audit.Entry{
							Timestamp:  time.Now().UTC().Format(time.RFC3339),
							Operation:  "task.create",
							ResourceID: resourceID,
							Command:    strings.Join(os.Args, " "),
							Before:     nil,
							After:      result,
						})
					}
					results = append(results, result)
				}

				meta := &output.Meta{Action: "created"}
				return render(cmd, results, meta)
			}

			// Single JSON object.
			body, convErr := jsonToMap(raw)
			if convErr != nil {
				return renderError(output.NewAPIError("validation_error", convErr.Error(), nil))
			}

			// project_id from JSON overrides flag.
			if v, ok := body["project_id"]; ok {
				switch n := v.(type) {
				case float64:
					projectID = int64(n)
				}
			}
			if projectID == 0 {
				return renderError(output.NewAPIError("validation_error", "--project-id (or project_id in JSON) is required", nil))
			}

			if flagDryRun {
				return render(cmd, body, &output.Meta{Action: "would_create"})
			}

			taskRaw, createErr := apiClient.Tasks().Create(projectID, body)
			if createErr != nil {
				return renderError(createErr.(*output.APIError))
			}
			result, convErr2 := responseToMap(taskRaw)
			if convErr2 != nil {
				return renderError(output.NewAPIError("parse_error", convErr2.Error(), nil))
			}
			if cfg.AuditLog && !flagSkipAuditLog {
				var resourceID interface{}
				if m, ok := result.(map[string]interface{}); ok {
					resourceID = m["id"]
				}
				_ = audit.Record(audit.BasePath(), audit.Entry{
					Timestamp:  time.Now().UTC().Format(time.RFC3339),
					Operation:  "task.create",
					ResourceID: resourceID,
					Command:    strings.Join(os.Args, " "),
					Before:     nil,
					After:      result,
				})
			}
			return render(cmd, result, &output.Meta{Action: "created"})
		}

		// Build body from individual flags.
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required", nil))
		}
		title, _ := cmd.Flags().GetString("title")
		if title == "" {
			return renderError(output.NewAPIError("validation_error", "--title is required", nil))
		}

		body := map[string]interface{}{
			"title": title,
		}
		if desc, _ := cmd.Flags().GetString("description"); desc != "" {
			body["description"] = desc
		}
		if prio, _ := cmd.Flags().GetInt("priority"); prio != 0 {
			body["priority"] = prio
		}
		if due, _ := cmd.Flags().GetString("due-date"); due != "" {
			body["due_date"] = due
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_create"})
		}

		taskRaw, err := apiClient.Tasks().Create(projectID, body)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(taskRaw)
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
				Operation:  "task.create",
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
// task update
// ---------------------------------------------------------------------------

var taskUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update an existing task",
	Long: `Modify one or more fields of an existing task.

Update via flags (only changed flags are sent):
  vkj task update --id 42 --title "Revised title" --done true

Update via JSON (full or partial body):
  vkj task update --id 42 --json '{"title":"Revised","priority":3}'`,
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
			// Only include flags that were explicitly set by the user.
			body = make(map[string]interface{})
			if cmd.Flags().Changed("title") {
				v, _ := cmd.Flags().GetString("title")
				body["title"] = v
			}
			if cmd.Flags().Changed("description") {
				v, _ := cmd.Flags().GetString("description")
				body["description"] = v
			}
			if cmd.Flags().Changed("priority") {
				v, _ := cmd.Flags().GetInt("priority")
				body["priority"] = v
			}
			if cmd.Flags().Changed("done") {
				v, _ := cmd.Flags().GetBool("done")
				body["done"] = v
			}
			if cmd.Flags().Changed("due-date") {
				v, _ := cmd.Flags().GetString("due-date")
				body["due_date"] = v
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
			if beforeRaw, beforeErr := apiClient.Tasks().Get(id); beforeErr == nil {
				_ = json.Unmarshal(beforeRaw, &before)
			}
		}

		raw, err := apiClient.Tasks().Update(id, body)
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
				Operation:  "task.update",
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
// task delete
// ---------------------------------------------------------------------------

var taskDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Move a task to trash",
	Long: `Move a task to Vikunja's trash by ID. Use task trash restore to undo,
or task trash permanent to delete it irreversibly.

Dry run (shows what would be deleted without acting):
  vkj task delete --id 42 --dry-run

Delete with confirmation bypassed:
  vkj task delete --id 42 --confirm

See also:
  vkj task update    Mark done with --done true instead of deleting`,
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		if flagDryRun {
			// GET the task to show what would be deleted.
			raw, err := apiClient.Tasks().Get(id)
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
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to delete this task", nil))
		}

		// GET the before-state so we can return it in the response.
		beforeRaw, err := apiClient.Tasks().Get(id)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		_, err = apiClient.Tasks().Delete(id)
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
				Operation:  "task.delete",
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
// task ensure
// ---------------------------------------------------------------------------

var taskEnsureCmd = &cobra.Command{
	Use:   "ensure",
	Short: "Idempotent create-or-update a task",
	Long: `Ensure a task exists with the desired state. Matches on --project-id + --title.

If no matching task is found, one is created. If a match is found and the
desired fields differ, it is updated. If the match already has the desired
state, no action is taken.

Examples:
  # Ensure via flags
  vkj task ensure --project-id 3 --title "Write tests" --priority 2

  # Ensure via JSON
  vkj task ensure --project-id 3 --json '{"title":"Write tests","priority":2}'

See also:
  vkj task create    Create a new task (non-idempotent)
  vkj task update    Modify an existing task by ID`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")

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
			// Extract project_id from JSON if present.
			if v, ok := body["project_id"]; ok {
				if n, ok := v.(float64); ok {
					projectID = int64(n)
				}
			}
		} else {
			title, _ := cmd.Flags().GetString("title")
			if title == "" {
				return renderError(output.NewAPIError("validation_error", "--title is required", nil))
			}
			body = map[string]interface{}{"title": title}
			if desc, _ := cmd.Flags().GetString("description"); desc != "" {
				body["description"] = desc
			}
			if prio, _ := cmd.Flags().GetInt("priority"); prio != 0 {
				body["priority"] = prio
			}
			if due, _ := cmd.Flags().GetString("due-date"); due != "" {
				body["due_date"] = due
			}
		}

		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required", nil))
		}

		title, _ := body["title"].(string)
		if title == "" {
			return renderError(output.NewAPIError("validation_error", "title is required in body or via --title", nil))
		}

		opts := EnsureOpts{
			QueryFn: func() (json.RawMessage, error) {
				filterExpr := "title = \"" + title + "\""
				listOpts := client.TaskListOptions{
					Page:    1,
					PerPage: 50,
					Filter:  filterExpr,
				}
				raw, _, err := apiClient.Tasks().List(listOpts)
				return raw, err
			},
			CreateFn: func() (json.RawMessage, error) {
				return apiClient.Tasks().Create(projectID, body)
			},
			UpdateFn: func(id int64) (json.RawMessage, error) {
				return apiClient.Tasks().Update(id, body)
			},
			MatchFn: func(raw json.RawMessage) []map[string]interface{} {
				return matchByTitleAndField(raw, title, "project_id", float64(projectID))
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
				Operation:  "task.ensure",
				ResourceID: resourceID,
				Command:    strings.Join(os.Args, " "),
				Before:     nil,
				After:      result.Data,
			})
		}

		return render(cmd, result.Data, &output.Meta{Action: result.Action})
	},
}
