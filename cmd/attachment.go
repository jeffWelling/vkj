// Package cmd — attachment subcommands for vkj.
// Implements: vkj attachment {list,upload,download,delete}
package cmd

import (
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

var attachmentCmd = &cobra.Command{
	Use:   "attachment",
	Short: "Manage task attachments",
	Long:  "Attachments are files uploaded to tasks.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	attachmentCmd.GroupID = "core"
	rootCmd.AddCommand(attachmentCmd)
	attachmentCmd.AddCommand(attachmentListCmd)
	attachmentCmd.AddCommand(attachmentUploadCmd)
	attachmentCmd.AddCommand(attachmentDownloadCmd)
	attachmentCmd.AddCommand(attachmentDeleteCmd)

	// attachment list flags
	attachmentListCmd.Flags().Int64("task-id", 0, "Task ID (required)")

	// attachment upload flags
	attachmentUploadCmd.Flags().Int64("task-id", 0, "Task ID (required)")
	attachmentUploadCmd.Flags().String("file", "", "Path to the file to upload (required)")

	// attachment download flags
	attachmentDownloadCmd.Flags().Int64("task-id", 0, "Task ID (required)")
	attachmentDownloadCmd.Flags().Int64("id", 0, "Attachment ID (required)")
	attachmentDownloadCmd.Flags().String("output-file", "", "Path to save the downloaded file (required)")

	// attachment delete flags
	attachmentDeleteCmd.Flags().Int64("task-id", 0, "Task ID (required)")
	attachmentDeleteCmd.Flags().Int64("id", 0, "Attachment ID (required)")
}

// ---------------------------------------------------------------------------
// attachment list
// ---------------------------------------------------------------------------

var attachmentListCmd = &cobra.Command{
	Use:   "list",
	Short: "List attachments on a task",
	Long: `Retrieve all attachments for a given task.

Examples:
  vkj attachment list --task-id 42`,
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required and must be non-zero", nil))
		}

		raw, err := apiClient.Attachments().List(taskID)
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
// attachment upload
// ---------------------------------------------------------------------------

var attachmentUploadCmd = &cobra.Command{
	Use:   "upload",
	Short: "Upload a file attachment to a task",
	Long: `Attach a local file to a task.

Examples:
  vkj attachment upload --task-id 42 --file ./report.pdf`,
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required and must be non-zero", nil))
		}

		filePath, _ := cmd.Flags().GetString("file")
		if filePath == "" {
			return renderError(output.NewAPIError("validation_error", "--file is required", nil))
		}

		// Validate the file exists before touching the API.
		if _, statErr := os.Stat(filePath); os.IsNotExist(statErr) {
			return renderError(output.NewAPIError("validation_error", "--file does not exist: "+filePath, nil))
		}

		raw, err := apiClient.Attachments().Upload(taskID, filePath)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		result, convErr := responseToMap(raw)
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
				Operation:  "attachment.upload",
				ResourceID: resourceID,
				Command:    strings.Join(os.Args, " "),
				Before:     nil,
				After:      result,
			})
		}

		return render(cmd, result, &output.Meta{Action: "uploaded"})
	},
}

// ---------------------------------------------------------------------------
// attachment download
// ---------------------------------------------------------------------------

var attachmentDownloadCmd = &cobra.Command{
	Use:   "download",
	Short: "Download an attachment from a task",
	Long: `Download a task attachment and save it to a local file.

Examples:
  vkj attachment download --task-id 42 --id 7 --output-file ./report.pdf`,
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required and must be non-zero", nil))
		}

		attachmentID, _ := cmd.Flags().GetInt64("id")
		if attachmentID == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		outputFile, _ := cmd.Flags().GetString("output-file")
		if outputFile == "" {
			return renderError(output.NewAPIError("validation_error", "--output-file is required", nil))
		}

		// Validate the output path is writable by attempting a create.
		f, createErr := os.Create(outputFile)
		if createErr != nil {
			return renderError(output.NewAPIError("validation_error", "--output-file is not writable: "+createErr.Error(), nil))
		}
		f.Close() //nolint:errcheck

		if err := apiClient.Attachments().Download(taskID, attachmentID, outputFile); err != nil {
			return renderError(err.(*output.APIError))
		}

		return render(cmd, map[string]interface{}{
			"output_file":   outputFile,
			"task_id":       taskID,
			"attachment_id": attachmentID,
		}, &output.Meta{Action: "downloaded"})
	},
}

// ---------------------------------------------------------------------------
// attachment delete
// ---------------------------------------------------------------------------

var attachmentDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete an attachment from a task",
	Long: `Permanently remove a file attachment from a task.

Delete with confirmation bypassed:
  vkj attachment delete --task-id 42 --id 7 --confirm`,
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, _ := cmd.Flags().GetInt64("task-id")
		if taskID == 0 {
			return renderError(output.NewAPIError("validation_error", "--task-id is required and must be non-zero", nil))
		}

		attachmentID, _ := cmd.Flags().GetInt64("id")
		if attachmentID == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		if !flagConfirm {
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to delete this attachment", nil))
		}

		raw, err := apiClient.Attachments().Delete(taskID, attachmentID)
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
				Operation:  "attachment.delete",
				ResourceID: attachmentID,
				Command:    strings.Join(os.Args, " "),
				Before:     map[string]interface{}{"task_id": taskID, "attachment_id": attachmentID},
				After:      nil,
			})
		}

		return render(cmd, result, &output.Meta{Action: "deleted"})
	},
}
