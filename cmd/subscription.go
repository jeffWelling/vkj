// Package cmd — subscription subcommands for vkj.
// Implements: vkj subscription {subscribe,unsubscribe}
package cmd

import (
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

var subscriptionCmd = &cobra.Command{
	Use:   "subscription",
	Short: "Manage subscriptions",
	Long: `Subscriptions control which entities (projects, tasks) generate
notifications for you.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	subscriptionCmd.GroupID = "collab"
	rootCmd.AddCommand(subscriptionCmd)
	subscriptionCmd.AddCommand(subscriptionSubscribeCmd)
	subscriptionCmd.AddCommand(subscriptionUnsubscribeCmd)

	// subscribe flags
	subscriptionSubscribeCmd.Flags().String("entity", "", `Entity type to subscribe to: "project" or "task" (required)`)
	subscriptionSubscribeCmd.Flags().Int64("entity-id", 0, "ID of the entity to subscribe to (required)")

	// unsubscribe flags
	subscriptionUnsubscribeCmd.Flags().String("entity", "", `Entity type to unsubscribe from: "project" or "task" (required)`)
	subscriptionUnsubscribeCmd.Flags().Int64("entity-id", 0, "ID of the entity to unsubscribe from (required)")
}

// ---------------------------------------------------------------------------
// subscription subscribe
// ---------------------------------------------------------------------------

var subscriptionSubscribeCmd = &cobra.Command{
	Use:   "subscribe",
	Short: "Subscribe to an entity",
	Long: `Subscribe the authenticated user to a project or task.

Examples:
  vkj subscription subscribe --entity project --entity-id 3
  vkj subscription subscribe --entity task --entity-id 42`,
	RunE: func(cmd *cobra.Command, args []string) error {
		entity, _ := cmd.Flags().GetString("entity")
		if entity == "" {
			return renderError(output.NewAPIError("validation_error", "--entity is required (project or task)", nil))
		}
		if entity != "project" && entity != "task" {
			return renderError(output.NewAPIError("validation_error", "--entity must be \"project\" or \"task\"", nil))
		}

		entityID, _ := cmd.Flags().GetInt64("entity-id")
		if entityID == 0 {
			return renderError(output.NewAPIError("validation_error", "--entity-id is required and must be non-zero", nil))
		}

		raw, err := apiClient.Subscriptions().Subscribe(entity, entityID)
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
				Operation:  "subscription.subscribe",
				ResourceID: entityID,
				Command:    strings.Join(os.Args, " "),
				Before:     nil,
				After:      result,
			})
		}

		return render(cmd, result, &output.Meta{Action: "created"})
	},
}

// ---------------------------------------------------------------------------
// subscription unsubscribe
// ---------------------------------------------------------------------------

var subscriptionUnsubscribeCmd = &cobra.Command{
	Use:   "unsubscribe",
	Short: "Unsubscribe from an entity",
	Long: `Remove the authenticated user's subscription from a project or task.

Unsubscribe with confirmation bypassed:
  vkj subscription unsubscribe --entity project --entity-id 3 --confirm`,
	RunE: func(cmd *cobra.Command, args []string) error {
		entity, _ := cmd.Flags().GetString("entity")
		if entity == "" {
			return renderError(output.NewAPIError("validation_error", "--entity is required (project or task)", nil))
		}
		if entity != "project" && entity != "task" {
			return renderError(output.NewAPIError("validation_error", "--entity must be \"project\" or \"task\"", nil))
		}

		entityID, _ := cmd.Flags().GetInt64("entity-id")
		if entityID == 0 {
			return renderError(output.NewAPIError("validation_error", "--entity-id is required and must be non-zero", nil))
		}

		if !flagConfirm {
			return renderError(output.NewAPIError("confirmation_required", "pass --confirm to unsubscribe from this entity", nil))
		}

		raw, err := apiClient.Subscriptions().Unsubscribe(entity, entityID)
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
				Operation:  "subscription.unsubscribe",
				ResourceID: entityID,
				Command:    strings.Join(os.Args, " "),
				Before:     map[string]interface{}{"entity": entity, "entity_id": entityID},
				After:      nil,
			})
		}

		return render(cmd, result, &output.Meta{Action: "deleted"})
	},
}
