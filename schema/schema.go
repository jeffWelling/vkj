// Package schema builds a structured description of the vkj command tree
// and annotates commands with server availability information.
package schema

import (
	"strings"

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
	annotateCommands(commands, routes, authMethod, "")
}

type routeSpec struct {
	method      string
	path        string
	unsupported bool
}

var commandRoutes = map[string]routeSpec{
	"task/list": {"GET", "/api/v1/tasks", false}, "task/get": {"GET", "/api/v1/tasks/{task}", false},
	"task/create": {"POST", "/api/v1/projects/{project}/tasks", false}, "task/update": {"PUT", "/api/v1/tasks/{task}", false},
	"task/delete": {"DELETE", "/api/v1/tasks/{task}", false}, "task/duplicate": {"POST", "/api/v1/tasks/{task}/duplicate", false},
	"task/position": {"PUT", "/api/v1/tasks/{task}/position", false}, "task/read": {"PUT", "/api/v1/tasks/{task}/read", false},
	"task/labels/list": {"GET", "/api/v1/tasks/{task}/labels", false}, "task/labels/add": {"POST", "/api/v1/tasks/{task}/labels", false},
	"task/labels/remove": {"DELETE", "/api/v1/tasks/{task}/labels/{label}", false}, "task/labels/bulk": {"PUT", "/api/v1/tasks/{task}/labels/bulk", false},
	"task/trash/list": {"GET", "/api/v1/tasks/deleted", false}, "task/trash/count": {"GET", "/api/v1/tasks/deleted/count", false},
	"task/trash/restore": {"POST", "/api/v1/tasks/{task}/restore", false}, "task/trash/permanent": {"DELETE", "/api/v1/tasks/{task}/permanent", false},
	"task/trash/empty": {"DELETE", "/api/v1/tasks/deleted", false},
	"project/list":     {"GET", "/api/v1/projects", false}, "project/get": {"GET", "/api/v1/projects/{project}", false},
	"project/create": {"POST", "/api/v1/projects", false}, "project/update": {"PUT", "/api/v1/projects/{project}", false},
	"project/delete": {"DELETE", "/api/v1/projects/{project}", false}, "project/duplicate": {"POST", "/api/v1/projects/{project}/duplicate", false},
	"project/users/search": {"GET", "/api/v1/projects/{project}/users/search", false},
	"project/trash/list":   {"GET", "/api/v1/projects/deleted", false}, "project/trash/count": {"GET", "/api/v1/projects/deleted/count", false},
	"project/trash/restore": {"POST", "/api/v1/projects/{project}/restore", false}, "project/trash/permanent": {"DELETE", "/api/v1/projects/{project}/permanent", false},
	"project/trash/empty": {"DELETE", "/api/v1/projects/deleted", false},
	"label/list":          {"GET", "/api/v1/labels", false}, "label/get": {"GET", "/api/v1/labels/{label}", false},
	"label/create": {"POST", "/api/v1/labels", false}, "label/update": {"PUT", "/api/v1/labels/{label}", false},
	"label/delete": {"DELETE", "/api/v1/labels/{label}", false},
	"team/list":    {"GET", "/api/v1/teams", false}, "team/get": {"GET", "/api/v1/teams/{team}", false},
	"team/create": {"POST", "/api/v1/teams", false}, "team/update": {"PUT", "/api/v1/teams/{team}", false},
	"team/delete": {"DELETE", "/api/v1/teams/{team}", false}, "team/add-member": {"POST", "/api/v1/teams/{team}/members", false},
	"team/remove-member": {"DELETE", "/api/v1/teams/{team}/members/{user}", false},
	"assignee/list":      {"GET", "/api/v1/tasks/{task}/assignees", false}, "assignee/add": {"POST", "/api/v1/tasks/{task}/assignees", false},
	"assignee/remove": {"DELETE", "/api/v1/tasks/{task}/assignees/{user}", false}, "assignee/bulk": {"PUT", "/api/v1/tasks/{task}/assignees/bulk", false},
	"view/list": {"GET", "/api/v1/projects/{project}/views", false}, "view/get": {"GET", "/api/v1/projects/{project}/views/{view}", false},
	"view/create": {"POST", "/api/v1/projects/{project}/views", false}, "view/update": {"PUT", "/api/v1/projects/{project}/views/{view}", false},
	"view/delete":      {"DELETE", "/api/v1/projects/{project}/views/{view}", false},
	"bucket/list":      {"GET", "/api/v1/projects/{project}/views/{view}/buckets", false},
	"bucket/create":    {"POST", "/api/v1/projects/{project}/views/{view}/buckets", false},
	"bucket/update":    {"PUT", "/api/v1/projects/{project}/views/{view}/buckets/{bucket}", false},
	"bucket/delete":    {"DELETE", "/api/v1/projects/{project}/views/{view}/buckets/{bucket}", false},
	"bucket/move-task": {"PUT", "/api/v1/projects/{project}/views/{view}/buckets/{bucket}/tasks", false},
	"filter/list":      {"GET", "/api/v1/filters", false}, "filter/get": {"GET", "/api/v1/filters/{filter}", false},
	"filter/create": {"POST", "/api/v1/filters", false}, "filter/update": {"PUT", "/api/v1/filters/{filter}", false},
	"filter/delete":   {"DELETE", "/api/v1/filters/{filter}", false},
	"webhook/list":    {"GET", "/api/v1/projects/{project}/webhooks", false},
	"webhook/create":  {"POST", "/api/v1/projects/{project}/webhooks", false},
	"webhook/update":  {"PUT", "/api/v1/projects/{project}/webhooks/{webhook}", false},
	"webhook/delete":  {"DELETE", "/api/v1/projects/{project}/webhooks/{webhook}", false},
	"attachment/list": {"GET", "/api/v1/tasks/{task}/attachments", false}, "attachment/upload": {"POST", "/api/v1/tasks/{task}/attachments", false},
	"attachment/download": {"GET", "/api/v1/tasks/{task}/attachments/{attachment}", false}, "attachment/delete": {"DELETE", "/api/v1/tasks/{task}/attachments/{attachment}", false},
	"comment/list": {"GET", "/api/v1/tasks/{task}/comments", false}, "comment/get": {"GET", "/api/v1/tasks/{task}/comments/{comment}", false},
	"comment/create": {"POST", "/api/v1/tasks/{task}/comments", false}, "comment/update": {"PUT", "/api/v1/tasks/{task}/comments/{comment}", false},
	"comment/delete":  {"DELETE", "/api/v1/tasks/{task}/comments/{comment}", false},
	"relation/create": {"POST", "/api/v1/tasks/{task}/relations", false}, "relation/delete": {"DELETE", "/api/v1/tasks/{task}/relations/{kind}/{otherTask}", false},
	"reaction/list": {"GET", "/api/v1/{entitykind}/{entityid}/reactions", false}, "reaction/add": {"POST", "/api/v1/{entitykind}/{entityid}/reactions", false},
	"reaction/remove":   {"POST", "/api/v1/{entitykind}/{entityid}/reactions/delete", false},
	"notification/list": {"GET", "/api/v1/notifications", false}, "notification/mark-read": {"PUT", "/api/v1/notifications/{notificationid}", false},
	"subscription/subscribe": {"POST", "/api/v1/subscriptions/{entity}/{entityID}", false}, "subscription/unsubscribe": {"DELETE", "/api/v1/subscriptions/{entity}/{entityID}", false},
	"share/list": {"GET", "/api/v1/projects/{project}/shares", false}, "share/get": {"GET", "/api/v1/projects/{project}/shares/{share}", false},
	"share/create": {"POST", "/api/v1/projects/{project}/shares", false}, "share/delete": {"DELETE", "/api/v1/projects/{project}/shares/{share}", false},
	"share/update":    {unsupported: true},
	"share-user/list": {"GET", "/api/v1/projects/{project}/users", false}, "share-user/add": {"POST", "/api/v1/projects/{project}/users", false},
	"share-user/update": {"PUT", "/api/v1/projects/{project}/users/{user}", false}, "share-user/remove": {"DELETE", "/api/v1/projects/{project}/users/{user}", false},
	"share-team/list": {"GET", "/api/v1/projects/{project}/teams", false}, "share-team/add": {"POST", "/api/v1/projects/{project}/teams", false},
	"share-team/update": {"PUT", "/api/v1/projects/{project}/teams/{team}", false}, "share-team/remove": {"DELETE", "/api/v1/projects/{project}/teams/{team}", false},
	"user/get": {"GET", "/api/v1/user", false}, "user/search": {"GET", "/api/v1/users", false},
	"user/settings": {"PUT", "/api/v1/user/settings/general", false},
	"token/list":    {"GET", "/api/v1/tokens", false}, "token/create": {"POST", "/api/v1/tokens", false},
	"token/delete": {"DELETE", "/api/v1/tokens/{token}", false},
	"server/info":  {"GET", "/api/v1/info", false}, "server/version": {"GET", "/api/v1/info", false},
	"login":           {"POST", "/api/v1/login", false},
	"time-entry/list": {"GET", "/api/v1/time-entries", false}, "time-entry/get": {"GET", "/api/v1/time-entries/{id}", false},
	"time-entry/create": {"POST", "/api/v1/time-entries", false}, "time-entry/update": {"PUT", "/api/v1/time-entries/{id}", false},
	"time-entry/delete":    {"DELETE", "/api/v1/time-entries/{id}", false},
	"migration/csv/status": {"GET", "/api/v1/migration/csv/status", false}, "migration/csv/detect": {"POST", "/api/v1/migration/csv/detect", false},
	"migration/csv/preview": {"POST", "/api/v1/migration/csv/preview", false}, "migration/csv/migrate": {"POST", "/api/v1/migration/csv/migrate", false},
	"migration/planka/status": {"GET", "/api/v1/migration/planka/status", false}, "migration/planka/migrate": {"POST", "/api/v1/migration/planka/migrate", false},
	"migration/ticktick/status": {"GET", "/api/v1/migration/ticktick/status", false}, "migration/ticktick/migrate": {"POST", "/api/v1/migration/ticktick/migrate", false},
	"migration/vikunja-file/status": {"GET", "/api/v1/migration/vikunja-file/status", false}, "migration/vikunja-file/migrate": {"POST", "/api/v1/migration/vikunja-file/migrate", false},
	"migration/wekan/status": {"GET", "/api/v1/migration/wekan/status", false}, "migration/wekan/migrate": {"POST", "/api/v1/migration/wekan/migrate", false},
}

// commandAlternateRoutes lists the additional concrete routes used by commands
// whose flags select among multiple endpoint scopes.
var commandAlternateRoutes = map[string][]routeSpec{
	"task/list": {
		{"GET", "/api/v1/projects/{project}/views/{view}/tasks", false},
	},
	"time-entry/list": {
		{"GET", "/api/v1/projects/{project}/time-entries", false},
		{"GET", "/api/v1/tasks/{task}/time-entries", false},
	},
}

// annotateCommands recursively annotates leaf commands. Commands without a
// trusted mapping are explicitly unknown instead of being guessed from a
// resource prefix.
func annotateCommands(commands []map[string]interface{}, routes map[string]bool, authMethod, parent string) {
	for _, cmd := range commands {
		name, _ := cmd["name"].(string)
		key := name
		if parent != "" {
			key = parent + "/" + name
		}
		if subCmds, ok := cmd["commands"].([]map[string]interface{}); ok {
			annotateCommands(subCmds, routes, authMethod, key)
			continue
		}

		spec, mapped := commandRoutes[key]
		if !mapped {
			cmd["availability"] = "unknown"
			continue
		}
		if spec.unsupported {
			cmd["availability"] = "unavailable"
			cmd["available"] = false
			continue
		}
		alternates := commandAlternateRoutes[key]
		if len(alternates) == 0 {
			cmd["api"] = map[string]string{"method": spec.method, "path": spec.path}
		} else {
			apiRoutes := make([]map[string]string, 0, len(alternates)+1)
			apiRoutes = append(apiRoutes, map[string]string{"method": spec.method, "path": spec.path})
			for _, alternate := range alternates {
				apiRoutes = append(apiRoutes, map[string]string{"method": alternate.method, "path": alternate.path})
			}
			cmd["api"] = apiRoutes
		}
		if len(routes) == 0 {
			cmd["availability"] = "unknown"
			continue
		}
		available := routeMatches(spec, routes)
		for _, alternate := range alternates {
			available = available && routeMatches(alternate, routes)
		}
		cmd["available"] = available
		if available {
			cmd["availability"] = "available"
		} else {
			cmd["availability"] = "unavailable"
		}
	}
}

func routeMatches(spec routeSpec, routes map[string]bool) bool {
	for route := range routes {
		method := ""
		path := route
		if parts := strings.SplitN(route, " ", 2); len(parts) == 2 {
			method, path = strings.ToUpper(parts[0]), parts[1]
		}
		if method != "" && method != spec.method {
			continue
		}
		if canonicalRoute(path) == canonicalRoute(spec.path) {
			return true
		}
	}
	return false
}

func canonicalRoute(path string) string {
	path = strings.TrimPrefix(path, "/api/v1")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	for i, part := range parts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			parts[i] = "{}"
		}
	}
	return "/" + strings.Join(parts, "/")
}
