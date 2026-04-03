// Package cmd — migration subcommands for vkj.
// Implements: vkj migration {todoist,trello,ticktick,vikunja-file,microsoft-todo} {status,migrate}
package cmd

import (
	"github.com/jeffWelling/vkj/output"
	"github.com/spf13/cobra"
)

// ---------------------------------------------------------------------------
// Parent command
// ---------------------------------------------------------------------------

var migrationCmd = &cobra.Command{
	Use:   "migration",
	Short: "Migrate data into Vikunja from external services",
	Long:  "Import tasks and projects from Todoist, Trello, TickTick, Vikunja file exports, and Microsoft To Do.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	migrationCmd.GroupID = "system"
	rootCmd.AddCommand(migrationCmd)

	// todoist subcommands
	migrationCmd.AddCommand(migrationTodoistCmd)
	migrationTodoistCmd.AddCommand(migrationTodoistStatusCmd)
	migrationTodoistCmd.AddCommand(migrationTodoistMigrateCmd)

	// trello subcommands
	migrationCmd.AddCommand(migrationTrelloCmd)
	migrationTrelloCmd.AddCommand(migrationTrelloStatusCmd)
	migrationTrelloCmd.AddCommand(migrationTrelloMigrateCmd)

	// ticktick subcommands
	migrationCmd.AddCommand(migrationTickTickCmd)
	migrationTickTickCmd.AddCommand(migrationTickTickStatusCmd)
	migrationTickTickCmd.AddCommand(migrationTickTickMigrateCmd)
	migrationTickTickMigrateCmd.Flags().String("file", "", "Path to TickTick CSV export file (required)")

	// vikunja-file subcommands
	migrationCmd.AddCommand(migrationVikunjaFileCmd)
	migrationVikunjaFileCmd.AddCommand(migrationVikunjaFileStatusCmd)
	migrationVikunjaFileCmd.AddCommand(migrationVikunjaFileMigrateCmd)
	migrationVikunjaFileMigrateCmd.Flags().String("file", "", "Path to Vikunja export file (required)")

	// microsoft-todo subcommands
	migrationCmd.AddCommand(migrationMicrosoftTodoCmd)
	migrationMicrosoftTodoCmd.AddCommand(migrationMicrosoftTodoStatusCmd)
	migrationMicrosoftTodoCmd.AddCommand(migrationMicrosoftTodoMigrateCmd)
}

// ---------------------------------------------------------------------------
// todoist
// ---------------------------------------------------------------------------

var migrationTodoistCmd = &cobra.Command{
	Use:   "todoist",
	Short: "Migrate from Todoist",
	Long: `Import tasks and projects from Todoist into Vikunja.

Subcommands:
  status   Check if a migration is in progress
  migrate  Start the import (requires OAuth code via --json)`,
	RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() },
}

var migrationTodoistStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check Todoist migration status",
	Long: `Check whether a Todoist migration is currently running.

Example:
  vkj migration todoist status`,
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := apiClient.Migrations().TodoistStatus()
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

var migrationTodoistMigrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Start Todoist migration",
	Long: `Import tasks from Todoist into Vikunja.

Provide OAuth code or other required parameters via --json:
  vkj migration todoist migrate --json '{"code":"oauth_code"}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		body, err := migrationJSONBody()
		if err != nil {
			return renderError(err)
		}
		raw, apiErr := apiClient.Migrations().TodoistMigrate(body)
		if apiErr != nil {
			return renderError(apiErr.(*output.APIError))
		}
		result, convErr := responseToMap(raw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}
		return render(cmd, result, &output.Meta{Action: "migrating"})
	},
}

// ---------------------------------------------------------------------------
// trello
// ---------------------------------------------------------------------------

var migrationTrelloCmd = &cobra.Command{
	Use:   "trello",
	Short: "Migrate from Trello",
	Long: `Import boards and cards from Trello into Vikunja.

Subcommands:
  status   Check if a migration is in progress
  migrate  Start the import (requires OAuth code via --json)`,
	RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() },
}

var migrationTrelloStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check Trello migration status",
	Long: `Check whether a Trello migration is currently running.

Example:
  vkj migration trello status`,
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := apiClient.Migrations().TrelloStatus()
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

var migrationTrelloMigrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Start Trello migration",
	Long: `Import boards from Trello into Vikunja.

Provide required parameters via --json:
  vkj migration trello migrate --json '{"code":"oauth_code"}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		body, err := migrationJSONBody()
		if err != nil {
			return renderError(err)
		}
		raw, apiErr := apiClient.Migrations().TrelloMigrate(body)
		if apiErr != nil {
			return renderError(apiErr.(*output.APIError))
		}
		result, convErr := responseToMap(raw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}
		return render(cmd, result, &output.Meta{Action: "migrating"})
	},
}

// ---------------------------------------------------------------------------
// ticktick
// ---------------------------------------------------------------------------

var migrationTickTickCmd = &cobra.Command{
	Use:   "ticktick",
	Short: "Migrate from TickTick",
	Long: `Import tasks from TickTick into Vikunja via CSV export.

Subcommands:
  status   Check if a migration is in progress
  migrate  Start the import (requires --file with path to CSV export)`,
	RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() },
}

var migrationTickTickStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check TickTick migration status",
	Long: `Check whether a TickTick migration is currently running.

Example:
  vkj migration ticktick status`,
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := apiClient.Migrations().TickTickStatus()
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

var migrationTickTickMigrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Start TickTick migration from CSV export",
	Long: `Upload a TickTick CSV export file to import tasks into Vikunja.

Example:
  vkj migration ticktick migrate --file /path/to/ticktick-export.csv`,
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath, _ := cmd.Flags().GetString("file")
		if filePath == "" {
			return renderError(output.NewAPIError("validation_error", "--file is required", nil))
		}
		raw, err := apiClient.Migrations().TickTickMigrate(filePath)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(raw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}
		return render(cmd, result, &output.Meta{Action: "migrating"})
	},
}

// ---------------------------------------------------------------------------
// vikunja-file
// ---------------------------------------------------------------------------

var migrationVikunjaFileCmd = &cobra.Command{
	Use:   "vikunja-file",
	Short: "Migrate from a Vikunja export file",
	Long: `Import data from a Vikunja JSON/ZIP export file into this instance.

Subcommands:
  status   Check if a migration is in progress
  migrate  Start the import (requires --file with path to export)`,
	RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() },
}

var migrationVikunjaFileStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check Vikunja file migration status",
	Long: `Check whether a Vikunja file migration is currently running.

Example:
  vkj migration vikunja-file status`,
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := apiClient.Migrations().VikunjaFileStatus()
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

var migrationVikunjaFileMigrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Start migration from a Vikunja export file",
	Long: `Upload a Vikunja export file to import its contents into this instance.

Example:
  vkj migration vikunja-file migrate --file /path/to/vikunja-export.zip`,
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath, _ := cmd.Flags().GetString("file")
		if filePath == "" {
			return renderError(output.NewAPIError("validation_error", "--file is required", nil))
		}
		raw, err := apiClient.Migrations().VikunjaFileMigrate(filePath)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(raw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}
		return render(cmd, result, &output.Meta{Action: "migrating"})
	},
}

// ---------------------------------------------------------------------------
// microsoft-todo
// ---------------------------------------------------------------------------

var migrationMicrosoftTodoCmd = &cobra.Command{
	Use:   "microsoft-todo",
	Short: "Migrate from Microsoft To Do",
	Long: `Import tasks and lists from Microsoft To Do into Vikunja.

Subcommands:
  status   Check if a migration is in progress
  migrate  Start the import (requires OAuth code via --json)`,
	RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() },
}

var migrationMicrosoftTodoStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check Microsoft To Do migration status",
	Long: `Check whether a Microsoft To Do migration is currently running.

Example:
  vkj migration microsoft-todo status`,
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := apiClient.Migrations().MicrosoftTodoStatus()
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

var migrationMicrosoftTodoMigrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Start Microsoft To Do migration",
	Long: `Import tasks from Microsoft To Do into Vikunja.

Provide required parameters via --json:
  vkj migration microsoft-todo migrate --json '{"code":"oauth_code"}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		body, err := migrationJSONBody()
		if err != nil {
			return renderError(err)
		}
		raw, apiErr := apiClient.Migrations().MicrosoftTodoMigrate(body)
		if apiErr != nil {
			return renderError(apiErr.(*output.APIError))
		}
		result, convErr := responseToMap(raw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}
		return render(cmd, result, &output.Meta{Action: "migrating"})
	},
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

// migrationJSONBody parses the --json flag into a map, returning an empty map
// if no JSON was provided (so callers that need no body can still proceed).
func migrationJSONBody() (map[string]interface{}, *output.APIError) {
	if flagJSON == "" {
		return map[string]interface{}{}, nil
	}
	raw, err := readJSONInput(flagJSON)
	if err != nil {
		return nil, output.NewAPIError("validation_error", err.Error(), nil)
	}
	body, convErr := jsonToMap(raw)
	if convErr != nil {
		return nil, output.NewAPIError("validation_error", convErr.Error(), nil)
	}
	return body, nil
}
