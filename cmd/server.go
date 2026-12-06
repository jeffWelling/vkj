// Package cmd — server subcommands for vkj.
// Implements: vkj server {info,version,schema}
package cmd

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/jeffWelling/vkj/output"
	"github.com/jeffWelling/vkj/schema"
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
	serverCmd.GroupID = "system"
	rootCmd.AddCommand(serverCmd)
	serverCmd.AddCommand(serverInfoCmd)
	serverCmd.AddCommand(serverVersionCmd)
	serverCmd.AddCommand(serverSchemaCmd)

	// server schema flags
	serverSchemaCmd.Flags().Bool("no-cache", false, "Bypass schema cache and rebuild")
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

// ---------------------------------------------------------------------------
// server schema
// ---------------------------------------------------------------------------

var serverSchemaCmd = &cobra.Command{
	Use:   "schema",
	Short: "Introspect CLI and server schema",
	Long: `Build a schema of the CLI command tree and annotate each command with
server availability information. Results are cached for 24 hours.

Examples:
  vkj server schema
  vkj server schema --no-cache
  vkj server schema --output table`,
	RunE: func(cmd *cobra.Command, args []string) error {
		noCache, _ := cmd.Flags().GetBool("no-cache")
		cacheTTL := 24 * time.Hour

		// Determine cache path based on the configured server URL.
		cachePath := schema.CachePath(cfg.ServerURL)

		// Try loading from cache if not bypassed.
		if !noCache {
			if cached, ok := schema.LoadCache(cachePath, cacheTTL); ok {
				result, convErr := responseToMap(cached)
				if convErr == nil {
					return render(cmd, result, &output.Meta{Action: "cached"})
				}
			}
		}

		// Build static schema from the Cobra command tree.
		staticSchema := schema.BuildSchema(rootCmd)

		// Query server for info and routes (best-effort).
		var serverInfo map[string]interface{}
		if infoRaw, err := apiClient.Server().Info(); err == nil {
			_ = json.Unmarshal(infoRaw, &serverInfo)
		}

		if serverInfo != nil {
			staticSchema["server_info"] = serverInfo
		}

		// Query routes and annotate availability.
		routes := make(map[string]bool)
		if routesRaw, err := apiClient.Server().Routes(); err == nil {
			// Routes may come as an array of route objects or a map.
			var routeList []map[string]interface{}
			if json.Unmarshal(routesRaw, &routeList) == nil {
				for _, r := range routeList {
					if path, ok := r["path"].(string); ok {
						if method, ok := r["method"].(string); ok && method != "" {
							routes[strings.ToUpper(method)+" "+path] = true
						} else {
							routes[path] = true
						}
					}
				}
			} else {
				// Try as a map keyed by path.
				var routeMap map[string]interface{}
				if json.Unmarshal(routesRaw, &routeMap) == nil {
					for path := range routeMap {
						// /routes may return API-token permission groups rather
						// than literal HTTP paths. Only accept path-shaped keys;
						// otherwise leave availability unknown.
						if strings.HasPrefix(path, "/") {
							routes[path] = true
						}
					}
				}
			}
		}

		authMethod := "token"
		if serverInfo != nil {
			if am, ok := serverInfo["auth_method"].(string); ok {
				authMethod = am
			}
		}

		schema.AnnotateAvailability(staticSchema, routes, authMethod)

		// Serialize the result.
		schemaJSON, marshalErr := json.Marshal(staticSchema)
		if marshalErr != nil {
			return renderError(output.NewAPIError("parse_error", marshalErr.Error(), nil))
		}

		// Save to cache (best-effort).
		_ = schema.SaveCache(cachePath, json.RawMessage(schemaJSON))

		result, convErr := responseToMap(json.RawMessage(schemaJSON))
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}

		return render(cmd, result, nil)
	},
}
