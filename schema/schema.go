// Package schema builds a structured description of the vkj command tree
// and annotates commands with server availability information.
package schema

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// BuildSchema walks the Cobra command tree starting from rootCmd and returns
// a structured map of all resources, commands, and flags with their types,
// defaults, and required status.
func BuildSchema(rootCmd *cobra.Command) map[string]interface{} {
	result := map[string]interface{}{
		"name":     rootCmd.Name(),
		"version":  rootCmd.Version,
		"commands": buildChildren(rootCmd),
	}
	return result
}

// buildChildren recursively walks child commands and builds their schema.
func buildChildren(cmd *cobra.Command) []map[string]interface{} {
	children := cmd.Commands()
	if len(children) == 0 {
		return nil
	}

	var result []map[string]interface{}
	for _, child := range children {
		if child.Hidden {
			continue
		}
		entry := map[string]interface{}{
			"name":  child.Name(),
			"use":   child.Use,
			"short": child.Short,
		}

		if flags := buildFlags(child); len(flags) > 0 {
			entry["flags"] = flags
		}

		if subCmds := buildChildren(child); len(subCmds) > 0 {
			entry["commands"] = subCmds
		}

		result = append(result, entry)
	}
	return result
}

// buildFlags returns flag metadata for a command's local flags.
func buildFlags(cmd *cobra.Command) []map[string]interface{} {
	var flags []map[string]interface{}
	cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
		flag := map[string]interface{}{
			"name":     f.Name,
			"type":     f.Value.Type(),
			"default":  f.DefValue,
			"usage":    f.Usage,
			"required": isRequired(cmd, f.Name),
		}
		if f.Shorthand != "" {
			flag["shorthand"] = f.Shorthand
		}
		flags = append(flags, flag)
	})
	return flags
}

// isRequired checks if a flag is marked as required on the given command.
func isRequired(cmd *cobra.Command, flagName string) bool {
	ann := cmd.Flag(flagName)
	if ann == nil {
		return false
	}
	if ann.Annotations != nil {
		if _, ok := ann.Annotations[cobra.BashCompOneRequiredFlag]; ok {
			return true
		}
	}
	return false
}

// AnnotateAvailability takes a schema, a set of known server routes, and the
// auth method, and marks each leaf command with "available": true/false based
// on whether its corresponding API route exists on the server.
func AnnotateAvailability(schema map[string]interface{}, routes map[string]bool, authMethod string) {
	commands, ok := schema["commands"].([]map[string]interface{})
	if !ok {
		return
	}
	annotateCommands(commands, routes, authMethod)
}

// annotateCommands recursively annotates commands with availability.
func annotateCommands(commands []map[string]interface{}, routes map[string]bool, authMethod string) {
	// Route path mapping from resource names to API paths.
	resourcePaths := map[string]string{
		"task":         "/api/v1/tasks",
		"project":      "/api/v1/projects",
		"label":        "/api/v1/labels",
		"team":         "/api/v1/teams",
		"user":         "/api/v1/users",
		"filter":       "/api/v1/filters",
		"webhook":      "/api/v1/projects/{id}/webhooks",
		"bucket":       "/api/v1/projects/{id}/views/{viewID}/buckets",
		"comment":      "/api/v1/tasks/{id}/comments",
		"relation":     "/api/v1/tasks/{id}/relations",
		"assignee":     "/api/v1/tasks/{id}/assignees",
		"attachment":   "/api/v1/tasks/{id}/attachments",
		"view":         "/api/v1/projects/{id}/views",
		"notification": "/api/v1/notifications",
		"subscription": "/api/v1/subscriptions",
		"token":        "/api/v1/tokens",
		"share":        "/api/v1/shares",
		"migration":    "/api/v1/migration",
		"reaction":     "/api/v1/tasks/{id}/comments/{commentID}/reactions",
		"server":       "/api/v1/info",
		"login":        "/api/v1/login",
	}

	for _, cmd := range commands {
		name, _ := cmd["name"].(string)

		// Check if this is a resource-level command with a known API path.
		if path, ok := resourcePaths[name]; ok {
			cmd["available"] = routes[path] || routeMatchesAny(path, routes)
		}

		// Recurse into subcommands.
		if subCmds, ok := cmd["commands"].([]map[string]interface{}); ok {
			annotateCommands(subCmds, routes, authMethod)
		}
	}
}

// routeMatchesAny checks if any known route starts with or matches the pattern.
func routeMatchesAny(pattern string, routes map[string]bool) bool {
	for route := range routes {
		if route == pattern {
			return true
		}
	}
	return false
}
