// Package cmd — config subcommands for vkj.
// Implements: vkj config {init,show}
package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/jeffWelling/vkj/config"
	"github.com/jeffWelling/vkj/output"
	"github.com/spf13/cobra"
)

// ---------------------------------------------------------------------------
// Parent command
// ---------------------------------------------------------------------------

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage vkj configuration",
	Long:  "Initialize and inspect vkj configuration.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	configCmd.GroupID = "system"
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configInitCmd)
	configCmd.AddCommand(configShowCmd)

	// config init flags
	configInitCmd.Flags().String("url", "", "Vikunja server URL")
	configInitCmd.Flags().String("token", "", "Vikunja API token")
}

// ---------------------------------------------------------------------------
// config init
// ---------------------------------------------------------------------------

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize vkj configuration",
	Long: `Initialize the vkj configuration file at the default path.

Non-interactive (AI-friendly) — provide both flags:
  vkj config init --url https://vikunja.example.com --token <token>

Interactive — omit flags to be prompted:
  vkj config init`,
	RunE: func(cmd *cobra.Command, args []string) error {
		urlFlag, _ := cmd.Flags().GetString("url")
		tokenFlag, _ := cmd.Flags().GetString("token")

		path := config.DefaultPath()

		// Load existing config (or defaults) as the base.
		existing, err := config.LoadOrCreate(path)
		if err != nil {
			return renderError(output.NewAPIError("server_error",
				fmt.Sprintf("failed to load config: %s", err), nil))
		}

		if urlFlag != "" || tokenFlag != "" {
			// Non-interactive: apply flags directly.
			if urlFlag != "" {
				existing.ServerURL = urlFlag
			}
			if tokenFlag != "" {
				existing.Token = tokenFlag
			}
		} else {
			// Interactive: prompt for each value.
			serverURL := existing.ServerURL
			fmt.Fprintf(os.Stderr, "Server URL [%s]: ", serverURL)
			var inputURL string
			fmt.Scanln(&inputURL) //nolint:errcheck
			if inputURL != "" {
				serverURL = inputURL
			}
			existing.ServerURL = serverURL

			fmt.Fprintf(os.Stderr, "API token: ")
			var inputToken string
			fmt.Scanln(&inputToken) //nolint:errcheck
			if inputToken != "" {
				existing.Token = inputToken
			}
		}

		if saveErr := existing.Save(path); saveErr != nil {
			return renderError(output.NewAPIError("server_error",
				fmt.Sprintf("failed to save config: %s", saveErr), nil))
		}

		fmt.Fprintf(os.Stderr, "Config written to %s\n", path)
		return nil
	},
}

// ---------------------------------------------------------------------------
// config show
// ---------------------------------------------------------------------------

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show the resolved configuration",
	Long: `Display the resolved configuration (after env/flag merging) as JSON.
The token is masked for safety.

Examples:
  vkj config show
  vkj config show --url https://other.example.com`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// cfg is initialized by initGlobals; for config subcommands it is set
		// to the on-disk config with env overrides applied but before token
		// validation — exactly what we want to show.
		if cfg == nil {
			return renderError(output.NewAPIError("config_missing",
				"configuration could not be loaded", nil))
		}

		type configView struct {
			ServerURL        string `json:"server_url"`
			Token            string `json:"token"`
			DefaultOutput    string `json:"default_output"`
			Timeout          int    `json:"timeout"`
			SkipVersionCheck bool   `json:"skip_version_check"`
			LogLevel         string `json:"log_level"`
			AuditLog         bool   `json:"audit_log"`
		}

		view := configView{
			ServerURL:        cfg.ServerURL,
			Token:            cfg.MaskedToken(),
			DefaultOutput:    cfg.DefaultOutput,
			Timeout:          cfg.Timeout,
			SkipVersionCheck: cfg.SkipVersionCheck,
			LogLevel:         cfg.LogLevel,
			AuditLog:         cfg.AuditLog,
		}

		data, err := json.MarshalIndent(view, "", "  ")
		if err != nil {
			return renderError(output.NewAPIError("server_error",
				fmt.Sprintf("failed to marshal config: %s", err), nil))
		}
		fmt.Println(string(data))
		return nil
	},
}
