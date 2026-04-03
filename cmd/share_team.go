// Package cmd — share-team subcommands for vkj.
// Implements: vkj share-team {list,add,update,remove}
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

var shareTeamCmd = &cobra.Command{
	Use:   "share-team",
	Short: "Manage project team sharing",
	Long:  "Team shares grant an entire team access to a project.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	shareTeamCmd.GroupID = "collab"
	rootCmd.AddCommand(shareTeamCmd)
	shareTeamCmd.AddCommand(shareTeamListCmd)
	shareTeamCmd.AddCommand(shareTeamAddCmd)
	shareTeamCmd.AddCommand(shareTeamUpdateCmd)
	shareTeamCmd.AddCommand(shareTeamRemoveCmd)

	// share-team list flags
	shareTeamListCmd.Flags().Int64("project-id", 0, "Project ID (required)")

	// share-team add flags
	shareTeamAddCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	shareTeamAddCmd.Flags().Int64("team-id", 0, "Team ID to grant access (required)")
	shareTeamAddCmd.Flags().Int("right", 0, "Access right: 0=read, 1=read+write, 2=admin")

	// share-team update flags
	shareTeamUpdateCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	shareTeamUpdateCmd.Flags().Int64("team-id", 0, "Team ID (required)")
	shareTeamUpdateCmd.Flags().Int("right", 0, "New access right: 0=read, 1=read+write, 2=admin")

	// share-team remove flags
	shareTeamRemoveCmd.Flags().Int64("project-id", 0, "Project ID (required)")
	shareTeamRemoveCmd.Flags().Int64("team-id", 0, "Team ID to remove (required)")
}

// ---------------------------------------------------------------------------
// share-team list
// ---------------------------------------------------------------------------

var shareTeamListCmd = &cobra.Command{
	Use:   "list",
	Short: "List teams with access to a project",
	Long: `Retrieve all teams that have been granted access to a project.

Examples:
  vkj share-team list --project-id 5`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
		}

		raw, err := apiClient.ShareTeams().List(projectID)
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
// share-team add
// ---------------------------------------------------------------------------

var shareTeamAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Grant a team access to a project",
	Long: `Add a team to a project with a specified access right.

Add from flags:
  vkj share-team add --project-id 5 --team-id 2 --right 1

Add from JSON:
  vkj share-team add --project-id 5 --json '{"team_id":2,"right":1}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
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
			teamID, _ := cmd.Flags().GetInt64("team-id")
			if teamID == 0 {
				return renderError(output.NewAPIError("validation_error", "--team-id is required and must be non-zero", nil))
			}
			body = make(map[string]interface{})
			body["team_id"] = teamID
			if cmd.Flags().Changed("right") {
				v, _ := cmd.Flags().GetInt("right")
				body["right"] = v
			}
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_add"})
		}

		shareRaw, err := apiClient.ShareTeams().Add(projectID, body)
		if err != nil {
			return renderError(err.(*output.APIError))
		}
		result, convErr := responseToMap(shareRaw)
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
				Operation:  "share-team.add",
				ResourceID: resourceID,
				Command:    strings.Join(os.Args, " "),
				Before:     nil,
				After:      result,
			})
		}
		return render(cmd, result, &output.Meta{Action: "added"})
	},
}

// ---------------------------------------------------------------------------
// share-team update
// ---------------------------------------------------------------------------

var shareTeamUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a team's access rights on a project",
	Long: `Modify the access right for a team that already has access to a project.

Update via flags:
  vkj share-team update --project-id 5 --team-id 2 --right 2

Update via JSON:
  vkj share-team update --project-id 5 --team-id 2 --json '{"right":2}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
		}
		teamID, _ := cmd.Flags().GetInt64("team-id")
		if teamID == 0 {
			return renderError(output.NewAPIError("validation_error", "--team-id is required and must be non-zero", nil))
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
			if cmd.Flags().Changed("right") {
				v, _ := cmd.Flags().GetInt("right")
				body["right"] = v
			}
		}

		if len(body) == 0 {
			return renderError(output.NewAPIError("validation_error", "no fields to update — provide --right or --json", nil))
		}

		if flagDryRun {
			return render(cmd, body, &output.Meta{Action: "would_update"})
		}

		// Capture before-state for audit log (best-effort).
		var before interface{}
		if cfg.AuditLog && !flagSkipAuditLog {
			if listRaw, listErr := apiClient.ShareTeams().List(projectID); listErr == nil {
				_ = json.Unmarshal(listRaw, &before)
			}
		}

		raw, err := apiClient.ShareTeams().Update(projectID, teamID, body)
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
				Operation:  "share-team.update",
				ResourceID: teamID,
				Command:    strings.Join(os.Args, " "),
				Before:     before,
				After:      result,
			})
		}
		return render(cmd, result, &output.Meta{Action: "updated"})
	},
}

// ---------------------------------------------------------------------------
// share-team remove
// ---------------------------------------------------------------------------

var shareTeamRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a team's access to a project",
	Long: `Revoke a team's access to a project.

Examples:
  vkj share-team remove --project-id 5 --team-id 2 --confirm`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetInt64("project-id")
		if projectID == 0 {
			return renderError(output.NewAPIError("validation_error", "--project-id is required and must be non-zero", nil))
		}
		teamID, _ := cmd.Flags().GetInt64("team-id")
		if teamID == 0 {
			return renderError(output.NewAPIError("validation_error", "--team-id is required and must be non-zero", nil))
		}

		if !flagConfirm {
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to remove this team's access", nil))
		}

		raw, err := apiClient.ShareTeams().Remove(projectID, teamID)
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
				Operation:  "share-team.remove",
				ResourceID: teamID,
				Command:    strings.Join(os.Args, " "),
				Before:     map[string]interface{}{"project_id": projectID, "team_id": teamID},
				After:      nil,
			})
		}
		return render(cmd, result, &output.Meta{Action: "removed"})
	},
}
