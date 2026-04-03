// Package cmd — user subcommands for vkj.
// Implements: vkj user {get,search,settings}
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

var userCmd = &cobra.Command{
	Use:   "user",
	Short: "Manage users",
	Long: `User commands retrieve and update your Vikunja profile and settings.
The settings subcommand requires JWT authentication (use 'vkj login' first).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	userCmd.GroupID = "system"
	rootCmd.AddCommand(userCmd)
	userCmd.AddCommand(userGetCmd)
	userCmd.AddCommand(userSearchCmd)
	userCmd.AddCommand(userSettingsCmd)

	// user search flags
	userSearchCmd.Flags().String("query", "", "Search query string (required)")

	// user settings flags — accepts --json for updating
}

// ---------------------------------------------------------------------------
// user get
// ---------------------------------------------------------------------------

var userGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get the current user",
	Long: `Retrieve information about the currently authenticated user.

Examples:
  vkj user get
  vkj user get --output table`,
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := apiClient.Users().GetCurrent()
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
// user search
// ---------------------------------------------------------------------------

var userSearchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search for users",
	Long: `Search Vikunja users by username or display name.

Examples:
  vkj user search --query alice
  vkj user search --query "alice" --output table`,
	RunE: func(cmd *cobra.Command, args []string) error {
		query, _ := cmd.Flags().GetString("query")
		if query == "" {
			return renderError(output.NewAPIError("validation_error", "--query is required", nil))
		}

		raw, err := apiClient.Users().Search(query)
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
// user settings
// ---------------------------------------------------------------------------

var userSettingsCmd = &cobra.Command{
	Use:   "settings",
	Short: "Update current user settings",
	Long: `Update general settings for the currently authenticated user.

Update via JSON:
  vkj user settings --json '{"language":"en","timezone":"UTC"}'

Read JSON from stdin:
  echo '{"language":"de"}' | vkj user settings --json -`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagJSON == "" {
			return renderError(output.NewAPIError("validation_error", "--json is required to update settings", nil))
		}

		raw, err := readJSONInput(flagJSON)
		if err != nil {
			return renderError(output.NewAPIError("validation_error", err.Error(), nil))
		}

		body, convErr := jsonToMap(raw)
		if convErr != nil {
			return renderError(output.NewAPIError("validation_error", convErr.Error(), nil))
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_update"})
		}

		settingsRaw, apiErr := apiClient.Users().UpdateSettings(body)
		if apiErr != nil {
			return renderError(apiErr.(*output.APIError))
		}

		result, convErr2 := responseToMap(settingsRaw)
		if convErr2 != nil {
			return renderError(output.NewAPIError("parse_error", convErr2.Error(), nil))
		}

		if cfg.AuditLog && !flagSkipAuditLog {
			_ = audit.Record(audit.BasePath(), audit.Entry{
				Timestamp:  time.Now().UTC().Format(time.RFC3339),
				Operation:  "user.settings.update",
				ResourceID: nil,
				Command:    strings.Join(os.Args, " "),
				Before:     nil,
				After:      result,
			})
		}

		return render(cmd, result, &output.Meta{Action: "updated"})
	},
}
