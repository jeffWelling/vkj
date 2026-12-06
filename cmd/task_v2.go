package cmd

import (
	"encoding/json"

	"github.com/jeffWelling/vkj/client"
	"github.com/jeffWelling/vkj/output"
	"github.com/spf13/cobra"
)

func init() {
	taskCmd.AddCommand(taskDuplicateCmd, taskPositionCmd, taskReadCmd, taskLabelsCmd, taskTrashCmd)

	for _, command := range []*cobra.Command{taskDuplicateCmd, taskPositionCmd, taskReadCmd} {
		command.Flags().Int64("id", 0, "Task ID (required)")
	}
	taskPositionCmd.Flags().Int64("view-id", 0, "Project view ID (required)")
	taskPositionCmd.Flags().Float64("position", 0, "Position within the view (required)")

	taskLabelsCmd.AddCommand(taskLabelsListCmd, taskLabelsAddCmd, taskLabelsRemoveCmd, taskLabelsBulkCmd)
	for _, command := range []*cobra.Command{taskLabelsListCmd, taskLabelsAddCmd, taskLabelsRemoveCmd, taskLabelsBulkCmd} {
		command.Flags().Int64("task-id", 0, "Task ID (required)")
	}
	taskLabelsAddCmd.Flags().Int64("label-id", 0, "Label ID (required)")
	taskLabelsRemoveCmd.Flags().Int64("label-id", 0, "Label ID (required)")
	taskLabelsBulkCmd.Flags().String("label-ids", "", "Complete comma-separated label ID set; empty removes all")

	taskTrashCmd.AddCommand(taskTrashListCmd, taskTrashCountCmd, taskTrashRestoreCmd, taskTrashPermanentCmd, taskTrashEmptyCmd)
	taskTrashListCmd.Flags().Int("page", 1, "Page number")
	taskTrashListCmd.Flags().Int("per-page", 20, "Results per page")
	taskTrashRestoreCmd.Flags().Int64("id", 0, "Task ID (required)")
	taskTrashPermanentCmd.Flags().Int64("id", 0, "Task ID (required)")
}

var taskDuplicateCmd = &cobra.Command{
	Use: "duplicate", Short: "Duplicate a task",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required", nil))
		}
		raw, err := apiClient.Tasks().Duplicate(id)
		if err == nil {
			recordMutation("task.duplicate", id, nil, raw)
		}
		return renderRawAction(cmd, raw, err, "duplicated")
	},
}

var taskPositionCmd = &cobra.Command{
	Use: "position", Short: "Set a task's position in a project view",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		viewID, _ := cmd.Flags().GetInt64("view-id")
		position, _ := cmd.Flags().GetFloat64("position")
		if id == 0 || viewID == 0 || !cmd.Flags().Changed("position") {
			return renderError(output.NewAPIError("validation_error", "--id, --view-id, and --position are required", nil))
		}
		body := map[string]interface{}{"project_view_id": viewID, "position": position}
		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_update"})
		}
		raw, err := apiClient.Tasks().SetPosition(id, body)
		if err == nil {
			recordMutation("task.position", id, nil, raw)
		}
		return renderRawAction(cmd, raw, err, "updated")
	},
}

var taskReadCmd = &cobra.Command{
	Use: "read", Short: "Mark a task as read",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required", nil))
		}
		raw, err := apiClient.Tasks().MarkRead(id)
		if err == nil {
			recordMutation("task.read", id, nil, raw)
		}
		return renderRawAction(cmd, raw, err, "updated")
	},
}

var taskLabelsCmd = &cobra.Command{Use: "labels", Short: "Manage labels attached to a task", RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() }}

var taskLabelsListCmd = &cobra.Command{
	Use: "list", Short: "List labels attached to a task",
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required", nil))
		}
		raw, err := apiClient.TaskLabels().List(taskID)
		return renderRawAction(cmd, raw, err, "")
	},
}

var taskLabelsAddCmd = &cobra.Command{
	Use: "add", Short: "Attach a label to a task",
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		labelID, _ := cmd.Flags().GetInt64("label-id")
		if taskID == 0 || labelID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id and --label-id are required", nil))
		}
		raw, err := apiClient.TaskLabels().Add(taskID, labelID)
		if err == nil {
			recordMutation("task.label.add", taskID, nil, raw)
		}
		return renderRawAction(cmd, raw, err, "added")
	},
}

var taskLabelsRemoveCmd = &cobra.Command{
	Use: "remove", Short: "Remove a label from a task",
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		labelID, _ := cmd.Flags().GetInt64("label-id")
		if taskID == 0 || labelID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id and --label-id are required", nil))
		}
		raw, err := apiClient.TaskLabels().Remove(taskID, labelID)
		if err == nil {
			recordMutation("task.label.remove", taskID, map[string]int64{"label_id": labelID}, nil)
		}
		return renderRawAction(cmd, raw, err, "removed")
	},
}

var taskLabelsBulkCmd = &cobra.Command{
	Use: "bulk", Short: "Replace all labels on a task",
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required", nil))
		}
		var body map[string]interface{}
		if flagJSON != "" {
			raw, err := readJSONInput(flagJSON)
			if err != nil {
				return renderError(output.NewAPIError("validation_error", err.Error(), nil))
			}
			body, err = jsonToMap(raw)
			if err != nil {
				return renderError(output.NewAPIError("validation_error", err.Error(), nil))
			}
		} else {
			ids, apiErr := parseIDList(mustStringFlag(cmd, "label-ids"))
			if apiErr != nil {
				return renderError(apiErr)
			}
			body = map[string]interface{}{"labels": idsAsObjects(ids)}
		}
		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_replace"})
		}
		raw, err := apiClient.TaskLabels().Replace(taskID, body)
		if err == nil {
			recordMutation("task.labels.replace", taskID, nil, raw)
		}
		return renderRawAction(cmd, raw, err, "replaced")
	},
}

func mustStringFlag(cmd *cobra.Command, name string) string {
	value, _ := cmd.Flags().GetString(name)
	return value
}

var taskTrashCmd = &cobra.Command{Use: "trash", Short: "Manage trashed tasks", RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() }}

var taskTrashListCmd = &cobra.Command{
	Use: "list", Short: "List trashed tasks",
	RunE: func(cmd *cobra.Command, args []string) error {
		page, _ := cmd.Flags().GetInt("page")
		perPage, _ := cmd.Flags().GetInt("per-page")
		raw, pagination, err := apiClient.Tasks().ListDeleted(page, perPage)
		return renderPaginatedRaw(cmd, raw, pagination, err, page, perPage)
	},
}

var taskTrashCountCmd = &cobra.Command{Use: "count", Short: "Count tasks that emptying trash would delete", RunE: func(cmd *cobra.Command, args []string) error {
	raw, err := apiClient.Tasks().DeletedCount()
	return renderRawAction(cmd, raw, err, "")
}}

var taskTrashRestoreCmd = &cobra.Command{
	Use: "restore", Short: "Restore a trashed task",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required", nil))
		}
		raw, err := apiClient.Tasks().Restore(id)
		if err == nil {
			recordMutation("task.restore", id, nil, raw)
		}
		return renderRawAction(cmd, raw, err, "restored")
	},
}

var taskTrashPermanentCmd = &cobra.Command{
	Use: "permanent", Short: "Permanently delete a trashed task",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required", nil))
		}
		if !flagConfirm {
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to permanently delete this task", nil))
		}
		raw, err := apiClient.Tasks().PermanentDelete(id)
		if err == nil {
			recordMutation("task.permanent_delete", id, nil, nil)
		}
		return renderRawAction(cmd, raw, err, "deleted")
	},
}

var taskTrashEmptyCmd = &cobra.Command{
	Use: "empty", Short: "Permanently delete every trashed task",
	RunE: func(cmd *cobra.Command, args []string) error {
		if !flagConfirm {
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to empty task trash", nil))
		}
		raw, err := apiClient.Tasks().EmptyTrash()
		if err == nil {
			recordMutation("task.trash.empty", "all", nil, nil)
		}
		return renderRawAction(cmd, raw, err, "deleted")
	},
}

func renderPaginatedRaw(cmd *cobra.Command, raw json.RawMessage, pagination *client.PaginationInfo, err error, page, perPage int) error {
	if err != nil {
		return renderError(err.(*output.APIError))
	}
	result, convErr := responseToMap(raw)
	if convErr != nil {
		return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
	}
	meta := &output.Meta{Page: page, PerPage: perPage}
	if pagination != nil {
		meta.TotalPages = pagination.TotalPages
		meta.Total = pagination.ResultCount
	}
	return render(cmd, result, meta)
}
