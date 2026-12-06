package cmd

import (
	"encoding/json"

	"github.com/jeffWelling/vkj/output"
	"github.com/spf13/cobra"
)

var timeEntryCmd = &cobra.Command{Use: "time-entry", Short: "Manage time entries", RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() }}

func init() {
	timeEntryCmd.GroupID = "core"
	rootCmd.AddCommand(timeEntryCmd)
	timeEntryCmd.AddCommand(timeEntryListCmd, timeEntryGetCmd, timeEntryCreateCmd, timeEntryUpdateCmd, timeEntryDeleteCmd)

	timeEntryListCmd.Flags().Int64("project-id", 0, "List entries attached to this project")
	timeEntryListCmd.Flags().Int64("task-id", 0, "List entries attached to this task")
	timeEntryListCmd.Flags().Int("page", 1, "Page number")
	timeEntryListCmd.Flags().Int("per-page", 20, "Results per page")
	timeEntryGetCmd.Flags().Int64("id", 0, "Time entry ID (required)")
	for _, command := range []*cobra.Command{timeEntryCreateCmd, timeEntryUpdateCmd} {
		command.Flags().Int64("task-id", 0, "Attach to this task")
		command.Flags().Int64("project-id", 0, "Attach directly to this project")
		command.Flags().String("start", "", "Start time in RFC3339 format")
		command.Flags().String("end", "", "End time in RFC3339 format")
		command.Flags().String("comment", "", "Time entry comment")
	}
	timeEntryUpdateCmd.Flags().Int64("id", 0, "Time entry ID (required)")
	timeEntryDeleteCmd.Flags().Int64("id", 0, "Time entry ID (required)")
}

var timeEntryListCmd = &cobra.Command{
	Use: "list", Short: "List global, project, or task time entries",
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		taskID, _ := cmd.Flags().GetInt64("task-id")
		page, _ := cmd.Flags().GetInt("page")
		perPage, _ := cmd.Flags().GetInt("per-page")
		if projectID != 0 && taskID != 0 {
			return renderError(output.NewAPIError("validation_error", "use only one of --project-id or --task-id", nil))
		}
		if projectID != 0 {
			r, p, err := apiClient.TimeEntries().ListProject(projectID, page, perPage)
			return renderPaginatedRaw(cmd, r, p, err, page, perPage)
		}
		if taskID != 0 {
			r, p, err := apiClient.TimeEntries().ListTask(taskID, page, perPage)
			return renderPaginatedRaw(cmd, r, p, err, page, perPage)
		}
		raw, p, err := apiClient.TimeEntries().List(page, perPage)
		return renderPaginatedRaw(cmd, raw, p, err, page, perPage)
	},
}

var timeEntryGetCmd = &cobra.Command{
	Use: "get", Short: "Get a time entry",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required", nil))
		}
		raw, err := apiClient.TimeEntries().Get(id)
		return renderRawAction(cmd, raw, err, "")
	},
}

func timeEntryBody(cmd *cobra.Command, creating bool) (map[string]interface{}, *output.APIError) {
	if flagJSON != "" {
		raw, err := readJSONInput(flagJSON)
		if err != nil {
			return nil, output.NewAPIError("validation_error", err.Error(), nil)
		}
		body, err := jsonToMap(raw)
		if err != nil {
			return nil, output.NewAPIError("validation_error", err.Error(), nil)
		}
		return body, nil
	}
	body := map[string]interface{}{}
	projectID, _ := cmd.Flags().GetInt64("project-id")
	taskID, _ := cmd.Flags().GetInt64("task-id")
	if projectID != 0 && taskID != 0 {
		return nil, output.NewAPIError("validation_error", "use only one of --project-id or --task-id", nil)
	}
	if creating || cmd.Flags().Changed("project-id") {
		if !creating || projectID != 0 {
			body["project_id"] = projectID
		}
	}
	if creating || cmd.Flags().Changed("task-id") {
		if !creating || taskID != 0 {
			body["task_id"] = taskID
		}
	}
	if creating || cmd.Flags().Changed("start") {
		if value, _ := cmd.Flags().GetString("start"); value != "" {
			body["start_time"] = value
		}
	}
	if creating || cmd.Flags().Changed("end") {
		if value, _ := cmd.Flags().GetString("end"); value != "" {
			body["end_time"] = value
		}
	}
	if creating || cmd.Flags().Changed("comment") {
		if value, _ := cmd.Flags().GetString("comment"); value != "" || cmd.Flags().Changed("comment") {
			body["comment"] = value
		}
	}
	if creating {
		if _, ok := body["start_time"]; !ok {
			return nil, output.NewAPIError("validation_error", "--start is required", nil)
		}
	}
	if len(body) == 0 {
		return nil, output.NewAPIError("validation_error", "provide at least one field or --json", nil)
	}
	return body, nil
}

var timeEntryCreateCmd = &cobra.Command{
	Use: "create", Short: "Create a time entry",
	RunE: func(cmd *cobra.Command, args []string) error {
		body, apiErr := timeEntryBody(cmd, true)
		if apiErr != nil {
			return renderError(apiErr)
		}
		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_create"})
		}
		raw, err := apiClient.TimeEntries().Create(body)
		if err == nil {
			recordMutation("time_entry.create", nil, nil, raw)
		}
		return renderRawAction(cmd, raw, err, "created")
	},
}

var timeEntryUpdateCmd = &cobra.Command{
	Use: "update", Short: "Update a time entry",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required", nil))
		}
		body, apiErr := timeEntryBody(cmd, false)
		if apiErr != nil {
			return renderError(apiErr)
		}
		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_update"})
		}
		var before interface{}
		if beforeRaw, err := apiClient.TimeEntries().Get(id); err == nil {
			_ = json.Unmarshal(beforeRaw, &before)
		}
		raw, err := apiClient.TimeEntries().Update(id, body)
		if err == nil {
			recordMutation("time_entry.update", id, before, raw)
		}
		return renderRawAction(cmd, raw, err, "updated")
	},
}

var timeEntryDeleteCmd = &cobra.Command{
	Use: "delete", Short: "Delete a time entry",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required", nil))
		}
		if !flagConfirm {
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to delete this time entry", nil))
		}
		before, _ := apiClient.TimeEntries().Get(id)
		raw, err := apiClient.TimeEntries().Delete(id)
		if err == nil {
			recordMutation("time_entry.delete", id, before, nil)
		}
		return renderRawAction(cmd, raw, err, "deleted")
	},
}
