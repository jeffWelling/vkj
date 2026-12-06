package cmd

import (
	"github.com/jeffWelling/vkj/output"
	"github.com/spf13/cobra"
)

func init() {
	projectCmd.AddCommand(projectTrashCmd, projectUsersCmd)
	projectTrashCmd.AddCommand(projectTrashListCmd, projectTrashCountCmd, projectTrashRestoreCmd, projectTrashPermanentCmd, projectTrashEmptyCmd)
	projectTrashListCmd.Flags().Int("page", 1, "Page number")
	projectTrashListCmd.Flags().Int("per-page", 20, "Results per page")
	projectTrashRestoreCmd.Flags().Int64("id", 0, "Project ID (required)")
	projectTrashPermanentCmd.Flags().Int64("id", 0, "Project ID (required)")

	projectUsersCmd.AddCommand(projectUsersSearchCmd)
	projectUsersSearchCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	projectUsersSearchCmd.Flags().String("query", "", "Search query")
}

var projectTrashCmd = &cobra.Command{Use: "trash", Short: "Manage trashed projects", RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() }}

var projectTrashListCmd = &cobra.Command{
	Use: "list", Short: "List trashed projects",
	RunE: func(cmd *cobra.Command, args []string) error {
		page, _ := cmd.Flags().GetInt("page")
		perPage, _ := cmd.Flags().GetInt("per-page")
		raw, pagination, err := apiClient.Projects().ListDeleted(page, perPage)
		return renderPaginatedRaw(cmd, raw, pagination, err, page, perPage)
	},
}

var projectTrashCountCmd = &cobra.Command{Use: "count", Short: "Count projects that emptying trash would delete", RunE: func(cmd *cobra.Command, args []string) error {
	raw, err := apiClient.Projects().DeletedCount()
	return renderRawAction(cmd, raw, err, "")
}}

var projectTrashRestoreCmd = &cobra.Command{
	Use: "restore", Short: "Restore a trashed project",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required", nil))
		}
		raw, err := apiClient.Projects().Restore(id)
		if err == nil {
			recordMutation("project.restore", id, nil, raw)
		}
		return renderRawAction(cmd, raw, err, "restored")
	},
}

var projectTrashPermanentCmd = &cobra.Command{
	Use: "permanent", Short: "Permanently delete a trashed project",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required", nil))
		}
		if !flagConfirm {
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to permanently delete this project", nil))
		}
		raw, err := apiClient.Projects().PermanentDelete(id)
		if err == nil {
			recordMutation("project.permanent_delete", id, nil, nil)
		}
		return renderRawAction(cmd, raw, err, "deleted")
	},
}

var projectTrashEmptyCmd = &cobra.Command{
	Use: "empty", Short: "Permanently delete every trashed project",
	RunE: func(cmd *cobra.Command, args []string) error {
		if !flagConfirm {
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to empty project trash", nil))
		}
		raw, err := apiClient.Projects().EmptyTrash()
		if err == nil {
			recordMutation("project.trash.empty", "all", nil, nil)
		}
		return renderRawAction(cmd, raw, err, "deleted")
	},
}

var projectUsersCmd = &cobra.Command{Use: "users", Short: "Project-user discovery", RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() }}

var projectUsersSearchCmd = &cobra.Command{
	Use: "search", Short: "Search users who have access to a project",
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required", nil))
		}
		query, _ := cmd.Flags().GetString("query")
		raw, err := apiClient.Projects().SearchUsers(projectID, query)
		return renderRawAction(cmd, raw, err, "")
	},
}
