// Package cmd implements the vkj CLI command tree.
// All subcommands are registered against rootCmd and share the global
// flags, config, API client, and logger initialized in PersistentPreRunE.
package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jeffWelling/vkj/audit"
	"github.com/jeffWelling/vkj/client"
	"github.com/jeffWelling/vkj/config"
	"github.com/jeffWelling/vkj/logging"
	"github.com/jeffWelling/vkj/output"
	"github.com/jeffWelling/vkj/version"
	"github.com/spf13/cobra"
)

// ---------------------------------------------------------------------------
// Global flag variables — set by cobra flag binding, read by initGlobals and
// subcommands.
// ---------------------------------------------------------------------------

var (
	flagOutput           string
	flagFields           string
	flagQuiet            bool
	flagToken            string
	flagURL              string
	flagTimeout          int
	flagInsecure         bool
	flagJSON             string
	flagDryRun           bool
	flagConfirm          bool
	flagSkipVersionCheck bool
	flagSkipAuditLog     bool
	flagLogFile          string
	flagLogLevel         string
	flagNoColor          bool
)

// ---------------------------------------------------------------------------
// Shared instances — initialized once in PersistentPreRunE and available to
// every subcommand via the package-level variables below.
// ---------------------------------------------------------------------------

var (
	cfg       *config.Config
	apiClient *client.Client
	logger    *logging.Logger
)

// ---------------------------------------------------------------------------
// Root command
// ---------------------------------------------------------------------------

var rootCmd = &cobra.Command{
	Use:   "vkj",
	Short: "AI-friendly CLI client for Vikunja task management",
	Long: `vkj is a fully-featured CLI client for Vikunja task management,
designed primarily for AI agent consumption. All output is structured JSON
by default with consistent success/error envelopes and semantic exit codes.

Use --output table for human-readable output.
Use 'vkj server schema' to discover all available commands and flags.
Use 'vkj <command> --help' for detailed usage of any command.

For more information, visit: https://github.com/jeffWelling/vkj`,
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Skip heavy initialization for built-in commands that don't hit the API.
		name := cmd.Name()
		if name == "completion" || name == "help" {
			return nil
		}
		// logout needs neither server URL nor token.
		if name == "logout" {
			return nil
		}
		return initGlobals(cmd)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
	Version: version.Version,
}

func init() {
	rootCmd.AddGroup(
		&cobra.Group{ID: "core", Title: "Core Resources:"},
		&cobra.Group{ID: "collab", Title: "Collaboration:"},
		&cobra.Group{ID: "system", Title: "System & Config:"},
	)

	pf := rootCmd.PersistentFlags()

	pf.StringVarP(&flagOutput, "output", "o", "", "Output format: json, table, text (default: json)")
	pf.StringVar(&flagFields, "fields", "", "Comma-separated list of fields to include in output")
	pf.BoolVarP(&flagQuiet, "quiet", "q", false, "Quiet mode: output only IDs, one per line")
	pf.StringVar(&flagToken, "token", "", "Vikunja API token (overrides config and VIKUNJA_TOKEN)")
	pf.StringVar(&flagURL, "url", "", "Vikunja server URL (overrides config and VIKUNJA_URL)")
	pf.IntVar(&flagTimeout, "timeout", 0, "Request timeout in seconds (default: 30)")
	pf.BoolVar(&flagInsecure, "insecure", false, "Skip TLS certificate verification")
	pf.StringVar(&flagJSON, "json", "", "JSON payload for create/update commands (\"-\" reads from stdin)")
	pf.BoolVar(&flagDryRun, "dry-run", false, "Print what would be done without making API calls")
	pf.BoolVar(&flagConfirm, "confirm", false, "Skip confirmation prompts")
	pf.BoolVar(&flagSkipVersionCheck, "skip-version-check", false, "Skip server version compatibility check")
	pf.BoolVar(&flagSkipAuditLog, "skip-audit-log", false, "Disable audit log entries for this operation")
	pf.StringVar(&flagLogFile, "log-file", "", "Path to log file (default: disabled)")
	pf.StringVar(&flagLogLevel, "log-level", "", "Log level: error, warn, info, debug (default: error)")
	pf.BoolVar(&flagNoColor, "no-color", false, "Disable color and ANSI escape sequences in output")
}

// Execute runs the root command and returns any error.
func Execute() error {
	return rootCmd.Execute()
}

// ---------------------------------------------------------------------------
// initGlobals — called once per invocation from PersistentPreRunE
// ---------------------------------------------------------------------------

func initGlobals(cmd *cobra.Command) error {
	// 1. Load (or create) config from disk.
	var err error
	cfg, err = config.LoadOrCreate(config.DefaultPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// 2. Apply environment variable overrides.
	cfg.ApplyEnv()

	// 3. Apply flag overrides.
	cfg.ApplyFlags(
		flagURL,
		flagToken,
		flagOutput,
		flagLogLevel,
		flagTimeout,
		flagInsecure,
		flagSkipVersionCheck,
		flagSkipAuditLog,
	)
	if cfg.ServerURL != "" {
		normalized, normalizeErr := config.NormalizeServerURL(cfg.ServerURL)
		if normalizeErr != nil {
			return output.NewAPIError("validation_error", normalizeErr.Error(), nil)
		}
		cfg.ServerURL = normalized
	}

	// 4. Honour NO_COLOR convention (https://no-color.org).
	if os.Getenv("NO_COLOR") != "" {
		flagNoColor = true
	}

	// 5. Resolve effective log level: flag > config default.
	logLevel := flagLogLevel
	if logLevel == "" {
		logLevel = cfg.LogLevel
	}

	// 6. Initialize logger.
	logger, err = logging.FromFile(flagLogFile, logLevel)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}

	// 7. Best-effort audit cleanup on startup (non-blocking).
	if cfg.AuditLog {
		go audit.Cleanup(audit.BasePath(), 90*24*time.Hour)
	}

	// 8. Skip API client setup for config subcommands (they manage creds).
	if isConfigSubcommand(cmd) {
		return nil
	}

	// 9. login only needs the server URL, not a token — RunE handles the rest.
	if cmd.Name() == "login" {
		return nil
	}

	// 10. Validate that URL and token are present before touching the network.
	if cfg.ServerURL == "" {
		return output.NewAPIError(
			"config_missing",
			"server URL is not configured — set VIKUNJA_URL or run: vkj config init --url <URL> --token <TOKEN>",
			nil,
		)
	}
	if cfg.Token == "" {
		return output.NewAPIError(
			"config_missing",
			"API token is not configured — set VIKUNJA_TOKEN or run: vkj config init --url <URL> --token <TOKEN>",
			nil,
		)
	}

	// 11. Build the API client.
	apiClient = client.New(cfg, logger, flagInsecure)

	return nil
}

// isConfigSubcommand returns true when cmd is under the "config" command tree,
// so that initGlobals skips the URL/token validation that would otherwise
// prevent the user from setting those values in the first place.
func isConfigSubcommand(cmd *cobra.Command) bool {
	c := cmd
	for c != nil {
		if c.Name() == "config" {
			return true
		}
		c = c.Parent()
	}
	return false
}

// ---------------------------------------------------------------------------
// render — shared output helper used by every subcommand
// ---------------------------------------------------------------------------

// render writes data+meta to stdout using the configured output format.
// It is the canonical way for subcommands to emit successful results.
func render(cmd *cobra.Command, data interface{}, meta *output.Meta) error {
	// Resolve format: flag > config default > "json".
	format := flagOutput
	if format == "" && cfg != nil {
		format = cfg.DefaultOutput
	}
	if format == "" {
		format = "json"
	}

	// Parse --fields into a string slice.
	var fields []string
	if flagFields != "" {
		for _, f := range strings.Split(flagFields, ",") {
			f = strings.TrimSpace(f)
			if f != "" {
				fields = append(fields, f)
			}
		}
	}

	formatter := output.GetFormatter(format, flagQuiet, flagNoColor)
	return formatter.Format(os.Stdout, data, meta, fields)
}

// renderError writes an error envelope to stdout and returns the error so the
// caller can propagate it (which causes main to exit with a non-zero code).
func renderError(apiErr *output.APIError) error {
	output.WriteError(os.Stdout, apiErr)
	return apiErr
}
