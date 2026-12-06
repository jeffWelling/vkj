// Package cmd — migration subcommands for Vikunja v2.8.
package cmd

import (
	"encoding/json"

	"github.com/jeffWelling/vkj/output"
	"github.com/spf13/cobra"
)

var migrationCmd = &cobra.Command{
	Use:   "migration",
	Short: "Migrate data into Vikunja",
	Long:  "Import data with Vikunja v2.8 migrators: CSV, Planka, TickTick, Vikunja export files, and WeKan.",
	RunE:  func(cmd *cobra.Command, args []string) error { return cmd.Help() },
}

func init() {
	migrationCmd.GroupID = "system"
	rootCmd.AddCommand(migrationCmd)

	migrationCmd.AddCommand(migrationCSVCmd)
	migrationCSVCmd.AddCommand(migrationCSVStatusCmd, migrationCSVDetectCmd, migrationCSVPreviewCmd, migrationCSVMigrateCmd)
	for _, command := range []*cobra.Command{migrationCSVDetectCmd, migrationCSVPreviewCmd, migrationCSVMigrateCmd} {
		command.Flags().String("file", "", "Path to the CSV import file (required)")
	}
	migrationCSVPreviewCmd.Flags().String("config", "", "Import config JSON returned by detect (required)")
	migrationCSVMigrateCmd.Flags().String("config", "", "Import config JSON returned by detect (required)")

	migrationCmd.AddCommand(migrationPlankaCmd)
	migrationPlankaCmd.AddCommand(migrationPlankaStatusCmd, migrationPlankaMigrateCmd)

	for _, provider := range migrationFileProviders {
		migrationCmd.AddCommand(provider.parent)
		provider.parent.AddCommand(provider.status, provider.migrate)
		provider.migrate.Flags().String("file", "", "Path to the export file (required)")
	}
}

func migrationStatusCommand(provider string, statusFn func() (json.RawMessage, error)) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Check " + provider + " migration status",
		RunE: func(cmd *cobra.Command, args []string) error {
			raw, err := statusFn()
			return renderMigration(cmd, raw, err, "")
		},
	}
}

func migrationFileCommand(provider string, migrateFn func(string) (json.RawMessage, error)) *cobra.Command {
	return &cobra.Command{
		Use:   "migrate",
		Short: "Start " + provider + " migration",
		RunE: func(cmd *cobra.Command, args []string) error {
			filePath, _ := cmd.Flags().GetString("file")
			if filePath == "" {
				return renderError(output.NewAPIError("validation_error", "--file is required", nil))
			}
			raw, err := migrateFn(filePath)
			return renderMigration(cmd, raw, err, "migrating")
		},
	}
}

func renderMigration(cmd *cobra.Command, raw json.RawMessage, err error, action string) error {
	if err != nil {
		return renderError(err.(*output.APIError))
	}
	result, convErr := responseToMap(raw)
	if convErr != nil {
		return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
	}
	var meta *output.Meta
	if action != "" {
		meta = &output.Meta{Action: action}
	}
	return render(cmd, result, meta)
}

var migrationCSVCmd = &cobra.Command{Use: "csv", Short: "Import a CSV file", RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() }}
var migrationCSVStatusCmd = migrationStatusCommand("CSV", func() (json.RawMessage, error) { return apiClient.Migrations().CSVStatus() })

var migrationCSVDetectCmd = &cobra.Command{
	Use:   "detect",
	Short: "Detect CSV columns and produce an import config",
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath, _ := cmd.Flags().GetString("file")
		if filePath == "" {
			return renderError(output.NewAPIError("validation_error", "--file is required", nil))
		}
		raw, err := apiClient.Migrations().CSVDetect(filePath)
		return renderMigration(cmd, raw, err, "detected")
	},
}

func runConfiguredCSV(cmd *cobra.Command, migrate bool) error {
	filePath, _ := cmd.Flags().GetString("file")
	configJSON, _ := cmd.Flags().GetString("config")
	if filePath == "" || configJSON == "" {
		return renderError(output.NewAPIError("validation_error", "--file and --config are required", nil))
	}
	if !json.Valid([]byte(configJSON)) {
		return renderError(output.NewAPIError("validation_error", "--config must be valid JSON", nil))
	}
	var raw json.RawMessage
	var err error
	if migrate {
		raw, err = apiClient.Migrations().CSVMigrate(filePath, configJSON)
	} else {
		raw, err = apiClient.Migrations().CSVPreview(filePath, configJSON)
	}
	action := "previewed"
	if migrate {
		action = "migrating"
	}
	return renderMigration(cmd, raw, err, action)
}

var migrationCSVPreviewCmd = &cobra.Command{Use: "preview", Short: "Preview a configured CSV import", RunE: func(cmd *cobra.Command, args []string) error { return runConfiguredCSV(cmd, false) }}
var migrationCSVMigrateCmd = &cobra.Command{Use: "migrate", Short: "Import a configured CSV file", RunE: func(cmd *cobra.Command, args []string) error { return runConfiguredCSV(cmd, true) }}

var migrationPlankaCmd = &cobra.Command{Use: "planka", Short: "Migrate from Planka", RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() }}
var migrationPlankaStatusCmd = migrationStatusCommand("Planka", func() (json.RawMessage, error) { return apiClient.Migrations().PlankaStatus() })
var migrationPlankaMigrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Start a Planka migration",
	Long:  "Provide source url and either token or username/password using --json.",
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagJSON == "" {
			return renderError(output.NewAPIError("validation_error", "--json is required", nil))
		}
		body, err := migrationJSONBody()
		if err != nil {
			return renderError(err)
		}
		raw, apiErr := apiClient.Migrations().PlankaMigrate(body)
		return renderMigration(cmd, raw, apiErr, "migrating")
	},
}

type migrationFileProvider struct {
	parent  *cobra.Command
	status  *cobra.Command
	migrate *cobra.Command
}

var migrationFileProviders = []migrationFileProvider{
	{
		parent:  &cobra.Command{Use: "ticktick", Short: "Migrate from TickTick", RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() }},
		status:  migrationStatusCommand("TickTick", func() (json.RawMessage, error) { return apiClient.Migrations().TickTickStatus() }),
		migrate: migrationFileCommand("TickTick", func(path string) (json.RawMessage, error) { return apiClient.Migrations().TickTickMigrate(path) }),
	},
	{
		parent:  &cobra.Command{Use: "vikunja-file", Short: "Migrate from a Vikunja export", RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() }},
		status:  migrationStatusCommand("Vikunja file", func() (json.RawMessage, error) { return apiClient.Migrations().VikunjaFileStatus() }),
		migrate: migrationFileCommand("Vikunja file", func(path string) (json.RawMessage, error) { return apiClient.Migrations().VikunjaFileMigrate(path) }),
	},
	{
		parent:  &cobra.Command{Use: "wekan", Short: "Migrate from WeKan", RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() }},
		status:  migrationStatusCommand("WeKan", func() (json.RawMessage, error) { return apiClient.Migrations().WekanStatus() }),
		migrate: migrationFileCommand("WeKan", func(path string) (json.RawMessage, error) { return apiClient.Migrations().WekanMigrate(path) }),
	},
}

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
