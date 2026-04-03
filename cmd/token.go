// Package cmd — token subcommands for vkj.
// Implements: vkj token {list,create,delete}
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

var tokenCmd = &cobra.Command{
	Use:   "token",
	Short: "Manage API tokens",
	Long: `API tokens provide programmatic access to Vikunja without username/password
credentials. Tokens have scoped permissions and expiration dates.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	tokenCmd.GroupID = "system"
	rootCmd.AddCommand(tokenCmd)
	tokenCmd.AddCommand(tokenListCmd)
	tokenCmd.AddCommand(tokenCreateCmd)
	tokenCmd.AddCommand(tokenDeleteCmd)

	// token create flags
	tokenCreateCmd.Flags().String("title", "", "Token title (required)")

	// token delete flags
	tokenDeleteCmd.Flags().Int64("id", 0, "Token ID (required)")
}

// ---------------------------------------------------------------------------
// token list
// ---------------------------------------------------------------------------

var tokenListCmd = &cobra.Command{
	Use:   "list",
	Short: "List API tokens",
	Long: `Retrieve all API tokens for the current user.

Examples:
  vkj token list
  vkj token list --output table`,
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := apiClient.Tokens().List()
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
// token create
// ---------------------------------------------------------------------------

var tokenCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new API token",
	Long: `Create a new API token for the current user.

Create from flags:
  vkj token create --title "ci-token"

Create from JSON:
  vkj token create --json '{"title":"ci-token","expires_at":"2027-01-01T00:00:00Z"}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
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
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_create"})
		}

		tokenRaw, err := apiClient.Tokens().Create(body)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		result, convErr := responseToMap(tokenRaw)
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
				Operation:  "token.create",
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
// token delete
// ---------------------------------------------------------------------------

var tokenDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete an API token",
	Long: `Permanently remove an API token by ID.

Delete with confirmation bypassed:
  vkj token delete --id 3 --confirm`,
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		if flagDryRun {
			return render(cmd, map[string]interface{}{"token_id": id}, &output.Meta{Action: "would_delete"})
		}

		if !flagConfirm {
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to delete this token", nil))
		}

		_, err := apiClient.Tokens().Delete(id)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		if cfg.AuditLog && !flagSkipAuditLog {
			_ = audit.Record(audit.BasePath(), audit.Entry{
				Timestamp:  time.Now().UTC().Format(time.RFC3339),
				Operation:  "token.delete",
				ResourceID: id,
				Command:    strings.Join(os.Args, " "),
				Before:     map[string]interface{}{"token_id": id},
				After:      nil,
			})
		}

		return render(cmd, map[string]interface{}{"token_id": id}, &output.Meta{Action: "deleted"})
	},
}
