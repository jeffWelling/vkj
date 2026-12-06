package cmd

import (
	"github.com/jeffWelling/vkj/output"
	"github.com/spf13/cobra"
)

func init() {
	assigneeCmd.AddCommand(assigneeBulkCmd)
	assigneeBulkCmd.Flags().Int64("task-id", 0, "Task ID (required)")
	assigneeBulkCmd.Flags().String("user-ids", "", "Complete comma-separated assignee user ID set; empty removes all")
}

var assigneeBulkCmd = &cobra.Command{
	Use: "bulk", Short: "Replace all assignees on a task",
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required", nil))
		}
		ids, apiErr := parseIDList(mustStringFlag(cmd, "user-ids"))
		if apiErr != nil {
			return renderError(apiErr)
		}
		body := map[string]interface{}{"assignees": idsAsObjects(ids)}
		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_replace"})
		}
		raw, err := apiClient.Assignees().Replace(taskID, body)
		if err == nil {
			recordMutation("task.assignees.replace", taskID, nil, raw)
		}
		return renderRawAction(cmd, raw, err, "replaced")
	},
}
