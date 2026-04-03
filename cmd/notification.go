// Package cmd — notification subcommands for vkj.
// Implements: vkj notification {list,mark-read}
package cmd

import (
	"github.com/jeffWelling/vkj/output"
	"github.com/spf13/cobra"
)

// ---------------------------------------------------------------------------
// Parent command
// ---------------------------------------------------------------------------

var notificationCmd = &cobra.Command{
	Use:   "notification",
	Short: "Manage notifications",
	Long: `Notifications are server-generated alerts about changes to tasks and
projects you're subscribed to.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	notificationCmd.GroupID = "collab"
	rootCmd.AddCommand(notificationCmd)
	notificationCmd.AddCommand(notificationListCmd)
	notificationCmd.AddCommand(notificationMarkReadCmd)

	// notification list flags
	notificationListCmd.Flags().Int("page", 1, "Page number (1-based)")
	notificationListCmd.Flags().Int("per-page", 20, "Number of results per page")

	// notification mark-read flags
	notificationMarkReadCmd.Flags().Int64("id", 0, "Notification ID (required)")
}

// ---------------------------------------------------------------------------
// notification list
// ---------------------------------------------------------------------------

var notificationListCmd = &cobra.Command{
	Use:   "list",
	Short: "List notifications",
	Long: `Retrieve all notifications for the authenticated user.

Examples:
  vkj notification list
  vkj notification list --page 2 --per-page 50`,
	RunE: func(cmd *cobra.Command, args []string) error {
		page, _ := cmd.Flags().GetInt("page")
		perPage, _ := cmd.Flags().GetInt("per-page")

		raw, pagination, err := apiClient.Notifications().List(page, perPage)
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
// notification mark-read
// ---------------------------------------------------------------------------

var notificationMarkReadCmd = &cobra.Command{
	Use:   "mark-read",
	Short: "Mark a notification as read",
	Long: `Mark a specific notification as read by its ID.

Examples:
  vkj notification mark-read --id 7`,
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		raw, err := apiClient.Notifications().MarkRead(id)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		result, convErr := responseToMap(raw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}

		return render(cmd, result, &output.Meta{Action: "updated"})
	},
}
