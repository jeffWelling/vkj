// Package cmd — shared ensure logic for idempotent create-or-update operations.
// Used by: task ensure, project ensure, label ensure, webhook ensure,
// filter ensure, bucket ensure.
package cmd

import (
	"encoding/json"
	"fmt"
)

// EnsureResult holds the outcome of an ensure operation.
type EnsureResult struct {
	Data   interface{}
	Action string // "created", "updated", "unchanged"
}

// EnsureOpts configures an ensure operation.
type EnsureOpts struct {
	// QueryFn returns existing resources matching identity keys.
	QueryFn func() (json.RawMessage, error)
	// CreateFn creates a new resource.
	CreateFn func() (json.RawMessage, error)
	// UpdateFn updates an existing resource (receives the matched resource ID).
	UpdateFn func(id int64) (json.RawMessage, error)
	// MatchFn extracts matches from query result (returns matched items as slice of maps).
	MatchFn func(json.RawMessage) []map[string]interface{}
	// Body is the desired state (for diff comparison).
	Body map[string]interface{}
}

// runEnsure executes the idempotent create-or-update logic:
//  1. Call QueryFn to find existing resources.
//  2. Call MatchFn to extract matches.
//  3. If no matches -> call CreateFn -> return action="created".
//  4. If match found -> compare Body fields against first match.
//     If any differ -> call UpdateFn with matched ID -> return action="updated".
//  5. If match found and no diff -> return action="unchanged" with existing data.
func runEnsure(opts EnsureOpts) (*EnsureResult, error) {
	raw, err := opts.QueryFn()
	if err != nil {
		return nil, err
	}

	matches := opts.MatchFn(raw)

	if len(matches) == 0 {
		// No existing resource — create.
		created, createErr := opts.CreateFn()
		if createErr != nil {
			return nil, createErr
		}
		result, convErr := responseToMap(created)
		if convErr != nil {
			return nil, fmt.Errorf("parse error: %w", convErr)
		}
		return &EnsureResult{Data: result, Action: "created"}, nil
	}

	// Match found — check if update is needed.
	existing := matches[0]

	needsUpdate := false
	for key, desired := range opts.Body {
		current, ok := existing[key]
		if !ok {
			needsUpdate = true
			break
		}
		if !valuesEqual(desired, current) {
			needsUpdate = true
			break
		}
	}

	if !needsUpdate {
		return &EnsureResult{Data: existing, Action: "unchanged"}, nil
	}

	// Extract the ID from the matched resource.
	id, idErr := extractID(existing)
	if idErr != nil {
		return nil, idErr
	}

	updated, updateErr := opts.UpdateFn(id)
	if updateErr != nil {
		return nil, updateErr
	}
	result, convErr := responseToMap(updated)
	if convErr != nil {
		return nil, fmt.Errorf("parse error: %w", convErr)
	}
	return &EnsureResult{Data: result, Action: "updated"}, nil
}

// extractID pulls the "id" field from a resource map as an int64.
func extractID(m map[string]interface{}) (int64, error) {
	v, ok := m["id"]
	if !ok {
		return 0, fmt.Errorf("matched resource has no id field")
	}
	switch n := v.(type) {
	case float64:
		return int64(n), nil
	case int64:
		return n, nil
	case json.Number:
		i, err := n.Int64()
		if err != nil {
			return 0, fmt.Errorf("id is not an integer: %w", err)
		}
		return i, nil
	default:
		return 0, fmt.Errorf("id has unexpected type %T", v)
	}
}

// valuesEqual compares two interface{} values for equality, handling the
// float64 JSON number representation and string comparison.
func valuesEqual(a, b interface{}) bool {
	// Handle JSON numbers: both sides may be float64 from json.Unmarshal.
	switch av := a.(type) {
	case float64:
		if bv, ok := b.(float64); ok {
			return av == bv
		}
		// int vs float64 comparison
		if bv, ok := b.(int); ok {
			return av == float64(bv)
		}
		return false
	case int:
		if bv, ok := b.(float64); ok {
			return float64(av) == bv
		}
		if bv, ok := b.(int); ok {
			return av == bv
		}
		return false
	case string:
		if bv, ok := b.(string); ok {
			return av == bv
		}
		return false
	case bool:
		if bv, ok := b.(bool); ok {
			return av == bv
		}
		return false
	case nil:
		return b == nil
	default:
		// Fallback: marshal both to JSON for deep comparison.
		aj, _ := json.Marshal(a)
		bj, _ := json.Marshal(b)
		return string(aj) == string(bj)
	}
}

// matchByTitle returns items from a JSON array whose "title" matches the given title.
func matchByTitle(raw json.RawMessage, title string) []map[string]interface{} {
	var items []map[string]interface{}
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil
	}
	var matches []map[string]interface{}
	for _, item := range items {
		if t, ok := item["title"].(string); ok && t == title {
			matches = append(matches, item)
		}
	}
	return matches
}

// matchByTitleAndField returns items from a JSON array whose "title" matches
// and whose specified field matches the given value.
func matchByTitleAndField(raw json.RawMessage, title, field string, value interface{}) []map[string]interface{} {
	var items []map[string]interface{}
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil
	}
	var matches []map[string]interface{}
	for _, item := range items {
		t, tok := item["title"].(string)
		if !tok || t != title {
			continue
		}
		if valuesEqual(item[field], value) {
			matches = append(matches, item)
		}
	}
	return matches
}

// matchByFieldPair returns items from a JSON array matching two specific field values.
func matchByFieldPair(raw json.RawMessage, field1 string, value1 interface{}, field2 string, value2 interface{}) []map[string]interface{} {
	var items []map[string]interface{}
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil
	}
	var matches []map[string]interface{}
	for _, item := range items {
		if valuesEqual(item[field1], value1) && valuesEqual(item[field2], value2) {
			matches = append(matches, item)
		}
	}
	return matches
}
