// Package cmd — login and logout subcommands for vkj.
// Implements: vkj login, vkj logout
package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/jeffWelling/vkj/client"
	"github.com/jeffWelling/vkj/config"
	"github.com/jeffWelling/vkj/output"
	"github.com/spf13/cobra"
)

// ---------------------------------------------------------------------------
// login
// ---------------------------------------------------------------------------

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Log in to Vikunja and save a JWT session",
	Long: `Authenticate with a Vikunja server using username and password.
On success the JWT is saved to ~/.config/vkj/session.json.

Examples:
  vkj login --username alice --password secret
  vkj login --url https://vikunja.example.com --username alice --password secret`,
	RunE: func(cmd *cobra.Command, args []string) error {
		username, _ := cmd.Flags().GetString("username")
		password, _ := cmd.Flags().GetString("password")

		if username == "" {
			return renderError(output.NewAPIError("validation_error", "--username is required", nil))
		}
		if password == "" {
			return renderError(output.NewAPIError("validation_error", "--password is required", nil))
		}

		// login requires server URL but NOT a pre-existing token.
		if cfg.ServerURL == "" {
			return renderError(output.NewAPIError("config_missing",
				"server URL is not configured — set VIKUNJA_URL or run: vkj config init --url <URL>", nil))
		}

		// Build a minimal client with an empty token (the login endpoint is public).
		loginCfg := &config.Config{
			ServerURL: cfg.ServerURL,
			Token:     "",
			Timeout:   cfg.Timeout,
		}
		if loginCfg.Timeout == 0 {
			loginCfg.Timeout = 30
		}
		loginClient := client.New(loginCfg, logger, flagInsecure)

		raw, err := loginClient.Auth().Login(username, password)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		// Extract the JWT from the response.
		var resp struct {
			Token string `json:"token"`
		}
		if jsonErr := json.Unmarshal(raw, &resp); jsonErr != nil || resp.Token == "" {
			return renderError(output.NewAPIError("parse_error", "login response did not contain a token", nil))
		}

		session := &config.Session{JWT: resp.Token}
		if saveErr := session.Save(config.SessionPath()); saveErr != nil {
			return renderError(output.NewAPIError("server_error",
				fmt.Sprintf("failed to save session: %s", saveErr), nil))
		}

		fmt.Println("Logged in successfully. Session saved.")
		return nil
	},
}

func init() {
	loginCmd.GroupID = "system"
	rootCmd.AddCommand(loginCmd)
	loginCmd.Flags().String("username", "", "Vikunja username (required)")
	loginCmd.Flags().String("password", "", "Vikunja password (required)")
}

// ---------------------------------------------------------------------------
// logout
// ---------------------------------------------------------------------------

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Log out and remove the saved JWT session",
	Long: `Remove the saved session file at ~/.config/vkj/session.json.

Example:
  vkj logout`,
	RunE: func(cmd *cobra.Command, args []string) error {
		config.ClearSession(config.SessionPath())
		fmt.Println("Logged out successfully.")
		return nil
	},
}

func init() {
	logoutCmd.GroupID = "system"
	rootCmd.AddCommand(logoutCmd)
}
