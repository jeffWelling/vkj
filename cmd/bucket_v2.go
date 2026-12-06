package cmd

import (
	"github.com/jeffWelling/vkj/output"
	"github.com/spf13/cobra"
)

func init() {
	bucketCmd.AddCommand(bucketMoveTaskCmd)
	bucketMoveTaskCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	bucketMoveTaskCmd.Flags().Int64("view-id", 0, "Project view ID (required)")
	bucketMoveTaskCmd.Flags().Int64("bucket-id", 0, "Target bucket ID (required)")
	bucketMoveTaskCmd.Flags().Int64("task-id", 0, "Task ID (required)")
}

var bucketMoveTaskCmd = &cobra.Command{
	Use: "move-task", Short: "Move a task into a kanban bucket",
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		viewID, _ := cmd.Flags().GetInt64("view-id")
		bucketID, _ := cmd.Flags().GetInt64("bucket-id")
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if projectID == 0 || viewID == 0 || bucketID == 0 || taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id, --view-id, --bucket-id, and --task-id are required", nil))
		}
		body := map[string]int64{"task_id": taskID}
		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_move"})
		}
		raw, err := apiClient.Buckets().MoveTask(projectID, viewID, bucketID, taskID)
		if err == nil {
			recordMutation("bucket.task.move", taskID, nil, raw)
		}
		return renderRawAction(cmd, raw, err, "moved")
	},
}
