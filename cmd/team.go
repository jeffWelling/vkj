// Package cmd — team subcommands for vkj.
// Implements: vkj team {list,get,create,update,delete,add-member,remove-member}
package cmd

import (
	"encoding/json"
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

var teamCmd = &cobra.Command{
	Use:   "team",
	Short: "Manage teams",
	Long: `Teams are groups of users that can be granted collective access to projects.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	teamCmd.GroupID = "collab"
	rootCmd.AddCommand(teamCmd)
	teamCmd.AddCommand(teamListCmd)
	teamCmd.AddCommand(teamGetCmd)
	teamCmd.AddCommand(teamCreateCmd)
	teamCmd.AddCommand(teamUpdateCmd)
	teamCmd.AddCommand(teamDeleteCmd)
	teamCmd.AddCommand(teamAddMemberCmd)
	teamCmd.AddCommand(teamRemoveMemberCmd)

	// team list flags
	teamListCmd.Flags().Int("page", 1, "Page number (1-based)")
	teamListCmd.Flags().Int("per-page", 20, "Number of results per page")

	// team get flags
	teamGetCmd.Flags().Int64("id", 0, "Team ID (required)")

	// team create flags
	teamCreateCmd.Flags().String("name", "", "Team name (required)")
	teamCreateCmd.Flags().String("description", "", "Team description")

	// team update flags
	teamUpdateCmd.Flags().Int64("id", 0, "Team ID (required)")
	teamUpdateCmd.Flags().String("name", "", "New name")
	teamUpdateCmd.Flags().String("description", "", "New description")

	// team delete flags
	teamDeleteCmd.Flags().Int64("id", 0, "Team ID (required)")

	// team add-member flags
	teamAddMemberCmd.Flags().Int64("id", 0, "Team ID (required)")
	teamAddMemberCmd.Flags().String("username", "", "Username of the member to add (required)")

	// team remove-member flags
	teamRemoveMemberCmd.Flags().Int64("id", 0, "Team ID (required)")
	teamRemoveMemberCmd.Flags().Int64("user-id", 0, "User ID of the member to remove (required)")
}

// ---------------------------------------------------------------------------
// team list
// ---------------------------------------------------------------------------

var teamListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all teams",
	Long: `Retrieve all teams accessible to the authenticated user.

Examples:
  vkj team list
  vkj team list --page 2 --per-page 50`,
	RunE: func(cmd *cobra.Command, args []string) error {
		page, _ := cmd.Flags().GetInt("page")
		perPage, _ := cmd.Flags().GetInt("per-page")

		raw, pagination, err := apiClient.Teams().List(page, perPage)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		result, convErr := responseToMap(raw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}

		meta := &output.Meta{
			Page:    page,
			PerPage: perPage,
		}
		if pagination != nil {
			meta.TotalPages = pagination.TotalPages
			meta.Total = pagination.ResultCount
		}

		return render(cmd, result, meta)
	},
}

// ---------------------------------------------------------------------------
// team get
// ---------------------------------------------------------------------------

var teamGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get a team by ID",
	Long: `Retrieve a single team by its numeric ID.

Examples:
  vkj team get --id 2
  vkj team get --id 2 --output table`,
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		raw, err := apiClient.Teams().Get(id)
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
// team create
// ---------------------------------------------------------------------------

var teamCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new team",
	Long: `Create a new team in Vikunja.

Create from flags:
  vkj team create --name "Engineering" --description "Core engineering team"

Create from JSON:
  vkj team create --json '{"name":"Engineering","description":"Core engineering team"}'

Read JSON from stdin:
  echo '{"name":"Engineering"}' | vkj team create --json -`,
	RunE: func(cmd *cobra.Command, args []string) error {
		var body map[string]interface{}

		if flagJSON != "" {
			raw, err := readJSONInput(flagJSON)
			if err != nil {
				return renderError(output.NewAPIError("validation_error", err.Error(), nil))
			}
			m, convErr := jsonToMap(raw)
			if convErr != nil {
				return renderError(output.NewAPIError("validation_error", convErr.Error(), nil))
			}
			body = m
		} else {
			name, _ := cmd.Flags().GetString("name")
			if name == "" {
				return renderError(output.NewAPIError("validation_error", "--name is required", nil))
			}
			body = map[string]interface{}{"name": name}
			if v, _ := cmd.Flags().GetString("description"); v != "" {
				body["description"] = v
			}
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_create"})
		}

		teamRaw, err := apiClient.Teams().Create(body)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(teamRaw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}
		if cfg.AuditLog && !flagSkipAuditLog {
			var resourceID interface{}
			if m, ok := result.(map[string]interface{}); ok {
				resourceID = m["id"]
			}
			_ = audit.Record(audit.BasePath(), audit.Entry{
				Timestamp:  time.Now().UTC().Format(time.RFC3339),
				Operation:  "team.create",
				ResourceID: resourceID,
				Command:    strings.Join(os.Args, " "),
				Before:     nil,
				After:      result,
			})
		}
		return render(cmd, result, &output.Meta{Action: "created"})
	},
}

// ---------------------------------------------------------------------------
// team update
// ---------------------------------------------------------------------------

var teamUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update an existing team",
	Long: `Modify one or more fields of an existing team.

Update via flags:
  vkj team update --id 2 --name "Platform Engineering"

Update via JSON:
  vkj team update --id 2 --json '{"name":"Platform Engineering","description":"Updated"}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		var body map[string]interface{}

		if flagJSON != "" {
			raw, err := readJSONInput(flagJSON)
			if err != nil {
				return renderError(output.NewAPIError("validation_error", err.Error(), nil))
			}
			m, convErr := jsonToMap(raw)
			if convErr != nil {
				return renderError(output.NewAPIError("validation_error", convErr.Error(), nil))
			}
			body = m
		} else {
			body = make(map[string]interface{})
			if cmd.Flags().Changed("name") {
				v, _ := cmd.Flags().GetString("name")
				body["name"] = v
			}
			if cmd.Flags().Changed("description") {
				v, _ := cmd.Flags().GetString("description")
				body["description"] = v
			}
		}

		if len(body) == 0 {
			return renderError(output.NewAPIError("validation_error", "no fields to update — provide at least one flag or --json", nil))
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_update"})
		}

		// Capture before-state for audit log (best-effort).
		var before interface{}
		if cfg.AuditLog && !flagSkipAuditLog {
			if beforeRaw, beforeErr := apiClient.Teams().Get(id); beforeErr == nil {
				_ = json.Unmarshal(beforeRaw, &before)
			}
		}

		raw, err := apiClient.Teams().Update(id, body)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(raw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}
		if cfg.AuditLog && !flagSkipAuditLog {
			_ = audit.Record(audit.BasePath(), audit.Entry{
				Timestamp:  time.Now().UTC().Format(time.RFC3339),
				Operation:  "team.update",
				ResourceID: id,
				Command:    strings.Join(os.Args, " "),
				Before:     before,
				After:      result,
			})
		}
		return render(cmd, result, &output.Meta{Action: "updated"})
	},
}

// ---------------------------------------------------------------------------
// team delete
// ---------------------------------------------------------------------------

var teamDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a team",
	Long: `Permanently remove a team by ID.

Dry run (shows what would be deleted without acting):
  vkj team delete --id 2 --dry-run

Delete with confirmation bypassed:
  vkj team delete --id 2 --confirm`,
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		if flagDryRun {
			raw, err := apiClient.Teams().Get(id)
			if err != nil {
				return renderError(err.(*output.APIError))
			}
			result, convErr := responseToMap(raw)
			if convErr != nil {
				return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
			}
			return render(cmd, result, &output.Meta{Action: "would_delete"})
		}

		if !flagConfirm {
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to delete this team", nil))
		}

		beforeRaw, err := apiClient.Teams().Get(id)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		_, err = apiClient.Teams().Delete(id)
		if err != nil {
			return renderError(err.(*output.APIError))
		}

		before, convErr := responseToMap(beforeRaw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}
		if cfg.AuditLog && !flagSkipAuditLog {
			_ = audit.Record(audit.BasePath(), audit.Entry{
				Timestamp:  time.Now().UTC().Format(time.RFC3339),
				Operation:  "team.delete",
				ResourceID: id,
				Command:    strings.Join(os.Args, " "),
				Before:     before,
				After:      nil,
			})
		}
		return render(cmd, before, &output.Meta{Action: "deleted"})
	},
}

// ---------------------------------------------------------------------------
// team add-member
// ---------------------------------------------------------------------------

var teamAddMemberCmd = &cobra.Command{
	Use:   "add-member",
	Short: "Add a member to a team",
	Long: `Add a user to a team by username.

Examples:
  vkj team add-member --id 2 --username alice`,
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		username, _ := cmd.Flags().GetString("username")
		if username == "" {
			return renderError(output.NewAPIError("validation_error", "--username is required", nil))
		}

		body := map[string]interface{}{"username": username}

		raw, err := apiClient.Teams().AddMember(id, body)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(raw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}
		if cfg.AuditLog && !flagSkipAuditLog {
			_ = audit.Record(audit.BasePath(), audit.Entry{
				Timestamp:  time.Now().UTC().Format(time.RFC3339),
				Operation:  "team.add_member",
				ResourceID: id,
				Command:    strings.Join(os.Args, " "),
				Before:     nil,
				After:      result,
			})
		}
		return render(cmd, result, &output.Meta{Action: "member_added"})
	},
}

// ---------------------------------------------------------------------------
// team remove-member
// ---------------------------------------------------------------------------

var teamRemoveMemberCmd = &cobra.Command{
	Use:   "remove-member",
	Short: "Remove a member from a team",
	Long: `Remove a user from a team by user ID.

Examples:
  vkj team remove-member --id 2 --user-id 42`,
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetInt64("id")
		if id == 0 {
			return renderError(output.NewAPIError("validation_error", "--id is required and must be non-zero", nil))
		}

		userID, _ := cmd.Flags().GetInt64("user-id")
		if userID == 0 {
			return renderError(output.NewAPIError("validation_error", "--user-id is required and must be non-zero", nil))
		}

		raw, err := apiClient.Teams().RemoveMember(id, userID)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(raw)
		if convErr != nil {
			return renderError(output.NewAPIError("parse_error", convErr.Error(), nil))
		}
		if cfg.AuditLog && !flagSkipAuditLog {
			_ = audit.Record(audit.BasePath(), audit.Entry{
				Timestamp:  time.Now().UTC().Format(time.RFC3339),
				Operation:  "team.remove_member",
				ResourceID: id,
				Command:    strings.Join(os.Args, " "),
				Before:     nil,
				After:      nil,
			})
		}
		return render(cmd, result, &output.Meta{Action: "member_removed"})
	},
}
