package cmd

import (
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jeffWelling/vkj/audit"
	"github.com/jeffWelling/vkj/output"
	"github.com/spf13/cobra"
)

func parseIDList(raw string) ([]int64, *output.APIError) {
	if strings.TrimSpace(raw) == "" {
		return []int64{}, nil
	}
	parts := strings.Split(raw, ",")
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil || id <= 0 {
			return nil, output.NewAPIError("validation_error", "IDs must be a comma-separated list of positive integers", nil)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func idsAsObjects(ids []int64) []map[string]int64 {
	objects := make([]map[string]int64, 0, len(ids))
	for _, id := range ids {
		objects = append(objects, map[string]int64{"id": id})
	}
	return objects
}

func renderRawAction(cmd *cobra.Command, raw json.RawMessage, err error, action string) error {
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

func recordMutation(operation string, resourceID, before, after interface{}) {
	if cfg == nil || !cfg.AuditLog || flagSkipAuditLog {
		return
	}
	_ = audit.Record(audit.BasePath(), audit.Entry{
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Operation:  operation,
		ResourceID: resourceID,
		Command:    strings.Join(os.Args, " "),
		Before:     before,
		After:      after,
	})
}
