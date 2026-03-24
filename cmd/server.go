// Package cmd — server subcommands for vkj.
// Implements: vkj server {info,version}
package cmd

import (
	"encoding/json"

	"github.com/jeffWelling/vkj/output"
	"github.com/jeffWelling/vkj/version"
	"github.com/spf13/cobra"
)

// ---------------------------------------------------------------------------
// Parent command
// ---------------------------------------------------------------------------

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Query server information",
	Long:  "Retrieve server info, version, and schema from the Vikunja API.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)
	serverCmd.AddCommand(serverInfoCmd)
	serverCmd.AddCommand(serverVersionCmd)
}

// ---------------------------------------------------------------------------
// server info
// ---------------------------------------------------------------------------

var serverInfoCmd = &cobra.Command{
	Use:   "info",
	Short: "Show server information",
	Long: `Retrieve and display server information from the Vikunja API.

Examples:
  vkj server info
  vkj server info --output table`,
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := apiClient.Server().Info()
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
// server version
// ---------------------------------------------------------------------------

var serverVersionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show CLI and server versions side by side",
	Long: `Display the CLI version alongside the connected server version.

Examples:
  vkj server version
  vkj server version --output table`,
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := apiClient.Server().Info()
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		var info map[string]interface{}
		if jsonErr := json.Unmarshal(raw, &info); jsonErr != nil {
			return renderError(output.NewAPIError("parse_error", jsonErr.Error(), nil))
		}

		serverVersion, _ := info["version"].(string)

		result := map[string]interface{}{
			"cli_version":    version.Version,
			"server_version": serverVersion,
			"git_commit":     version.GitCommit,
			"build_date":     version.BuildDate,
		}

		return render(cmd, result, nil)
	},
}
